package mobileauth

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"encoding/json"
	"errors"
	"strconv"
	"strings"
	"time"

	"github.com/redis/go-redis/v9"
)

const (
	CodeTTL       = 60 * time.Second
	AccessTTL     = 15 * time.Minute
	RefreshTTL    = 30 * 24 * time.Hour
	ClientIOS     = "openmo-ios"
	ClientAndroid = "openmo-android"
	RedirectURI   = "openmo://auth"
	prefix        = "openmo:mobile:v1:"
	CodePrefix    = "omc_"
	AccessPrefix  = "oma_"
	RefreshPrefix = "omr_"
)

var (
	ErrInvalid      = errors.New("invalid mobile oauth request")
	ErrInvalidClient = errors.New("invalid mobile oauth client")
	ErrUnauthorized = errors.New("invalid or expired mobile oauth grant")
	ErrUnavailable  = errors.New("mobile oauth temporarily unavailable")
)

var allowedScopeOrder = []string{"profile", "offline_access", "devices", "billing:read"}
var allowedScopeSet = map[string]struct{}{
	"profile":        {},
	"offline_access": {},
	"devices":        {},
	"billing:read":   {},
}

type Store struct {
	client *redis.Client
}

func NewStore(client *redis.Client) *Store {
	return &Store{client: client}
}

type AuthCode struct {
	ClientID     string `json:"client_id"`
	RedirectURI  string `json:"redirect_uri"`
	Challenge    string `json:"challenge"`
	Scope        string `json:"scope"`
	UserID       int64  `json:"user_id"`
	TokenVersion int64  `json:"token_version"`
	Generation   string `json:"generation"`
}

type Session struct {
	SessionID            string `json:"session_id"`
	UserID               int64  `json:"user_id"`
	TokenVersion         int64  `json:"token_version"`
	Generation           string `json:"generation"`
	ClientID             string `json:"client_id"`
	DeviceID             string `json:"device_id"`
	Scope                string `json:"scope"`
	CurrentRefreshDigest string `json:"current_refresh_digest"`
	CurrentAccessDigest  string `json:"current_access_digest"`
}

type TokenPair struct {
	AccessToken      string
	RefreshToken     string
	SessionID        string
	Scope            string
	ExpiresIn        int64
	RefreshExpiresIn int64
	Session          Session
}

func ValidClient(clientID string) bool {
	return clientID == ClientIOS || clientID == ClientAndroid
}

func ValidRedirectURI(uri string) bool {
	return uri == RedirectURI
}

func ValidChallenge(challenge string) bool {
	if len(challenge) != 43 {
		return false
	}
	decoded, err := base64.RawURLEncoding.Strict().DecodeString(challenge)
	return err == nil && len(decoded) == sha256.Size
}

func ValidVerifier(verifier string) bool {
	if len(verifier) < 43 || len(verifier) > 128 {
		return false
	}
	for i := 0; i < len(verifier); i++ {
		c := verifier[i]
		if (c >= 'A' && c <= 'Z') || (c >= 'a' && c <= 'z') || (c >= '0' && c <= '9') ||
			c == '-' || c == '.' || c == '_' || c == '~' {
			continue
		}
		return false
	}
	return true
}

func validPrintableASCII(value string, minLen, maxLen int) bool {
	if len(value) < minLen || len(value) > maxLen {
		return false
	}
	for i := 0; i < len(value); i++ {
		if value[i] < 0x21 || value[i] > 0x7e {
			return false
		}
	}
	return true
}

func ValidState(state string) bool {
	return validPrintableASCII(state, 1, 512)
}

func ValidDeviceID(deviceID string) bool {
	return validPrintableASCII(deviceID, 1, 128)
}

func NormalizeScope(raw string) (string, error) {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return "profile", nil
	}
	seen := make(map[string]struct{}, len(allowedScopeOrder))
	for _, item := range strings.Fields(trimmed) {
		if _, ok := allowedScopeSet[item]; !ok {
			return "", ErrInvalid
		}
		seen[item] = struct{}{}
	}
	normalized := make([]string, 0, len(seen))
	for _, item := range allowedScopeOrder {
		if _, ok := seen[item]; ok {
			normalized = append(normalized, item)
		}
	}
	return strings.Join(normalized, " "), nil
}

func HasScope(scopeList, required string) bool {
	for _, item := range strings.Fields(scopeList) {
		if item == required {
			return true
		}
	}
	return false
}

func randomSecret() (string, error) {
	var b [32]byte
	if _, err := rand.Read(b[:]); err != nil {
		return "", ErrUnavailable
	}
	return base64.RawURLEncoding.EncodeToString(b[:]), nil
}

func digest(value string) string {
	sum := sha256.Sum256([]byte(value))
	return base64.RawURLEncoding.EncodeToString(sum[:])
}

func validPrefixedToken(token, pfx string) bool {
	secret, ok := strings.CutPrefix(token, pfx)
	if !ok || len(secret) != 43 {
		return false
	}
	decoded, err := base64.RawURLEncoding.Strict().DecodeString(secret)
	return err == nil && len(decoded) == sha256.Size
}

func GenerationKey(userID int64) string {
	return prefix + "generation:" + strconv.FormatInt(userID, 10)
}

func codeKey(code string) string               { return prefix + "code:" + digest(code) }
func familyKey(sessionID string) string        { return prefix + "family:" + sessionID }
func refreshKeyByDigest(d string) string       { return prefix + "refresh:" + d }
func usedRefreshKeyByDigest(d string) string   { return prefix + "used:" + d }
func accessKeyByDigest(d string) string        { return prefix + "access:" + d }

var generationScript = redis.NewScript(`
local generation = redis.call('GET', KEYS[1]) or ARGV[1]
redis.call('SET', KEYS[1], generation, 'EX', ARGV[2])
return generation
`)

var consumeCodeScript = redis.NewScript(`
local value = redis.call('GET', KEYS[1])
if not value then return nil end
redis.call('DEL', KEYS[1])
return value
`)

var consumeRefreshScript = redis.NewScript(`
local sid = redis.call('GET', KEYS[1])
if sid then
  redis.call('DEL', KEYS[1])
  redis.call('SET', KEYS[2], sid, 'EX', ARGV[1])
  return {'ok', sid}
end
local replayed = redis.call('GET', KEYS[2])
if replayed then
  return {'replayed', replayed}
end
return {'missing', ''}
`)

var commitRotationScript = redis.NewScript(`
local raw = redis.call('GET', KEYS[1])
if not raw then return 0 end
local decoded = cjson.decode(raw)
if decoded.current_refresh_digest ~= ARGV[1] then return 0 end
if redis.call('GET', KEYS[2]) ~= ARGV[2] then return 0 end
if ARGV[6] ~= '' then redis.call('DEL', KEYS[5]) end
redis.call('SET', KEYS[1], ARGV[3], 'EX', ARGV[4])
redis.call('SET', KEYS[3], decoded.session_id, 'EX', ARGV[4])
redis.call('SET', KEYS[4], decoded.session_id, 'EX', ARGV[5])
return 1
`)

func (s *Store) ensureGeneration(ctx context.Context, userID int64) (string, error) {
	if s == nil || s.client == nil {
		return "", ErrUnavailable
	}
	candidate, err := randomSecret()
	if err != nil {
		return "", err
	}
	ttl := int64((RefreshTTL + CodeTTL) / time.Second)
	gen, err := generationScript.Run(ctx, s.client, []string{GenerationKey(userID)}, candidate, ttl).Text()
	if err != nil {
		return "", ErrUnavailable
	}
	return gen, nil
}

func (s *Store) IssueCode(ctx context.Context, clientID, redirectURI, challenge, scope string, userID, tokenVersion int64) (string, error) {
	if s == nil || s.client == nil {
		return "", ErrUnavailable
	}
	if !ValidClient(clientID) {
		return "", ErrInvalidClient
	}
	if !ValidRedirectURI(redirectURI) || !ValidChallenge(challenge) || userID <= 0 {
		return "", ErrInvalid
	}
	normalizedScope, err := NormalizeScope(scope)
	if err != nil {
		return "", err
	}
	gen, err := s.ensureGeneration(ctx, userID)
	if err != nil {
		return "", err
	}
	secret, err := randomSecret()
	if err != nil {
		return "", err
	}
	code := CodePrefix + secret
	payload, err := json.Marshal(AuthCode{
		ClientID:     clientID,
		RedirectURI:  redirectURI,
		Challenge:    challenge,
		Scope:        normalizedScope,
		UserID:       userID,
		TokenVersion: tokenVersion,
		Generation:   gen,
	})
	if err != nil {
		return "", err
	}
	ok, err := s.client.SetNX(ctx, codeKey(code), payload, CodeTTL).Result()
	if err != nil || !ok {
		return "", ErrUnavailable
	}
	return code, nil
}

func (s *Store) ExchangeCode(
	ctx context.Context,
	clientID, redirectURI, code, verifier, deviceID string,
	verify func(userID, tokenVersion int64) error,
) (TokenPair, error) {
	if s == nil || s.client == nil {
		return TokenPair{}, ErrUnavailable
	}
	if !ValidClient(clientID) {
		return TokenPair{}, ErrInvalidClient
	}
	if !ValidRedirectURI(redirectURI) || !ValidVerifier(verifier) || !ValidDeviceID(deviceID) {
		return TokenPair{}, ErrInvalid
	}
	if !validPrefixedToken(code, CodePrefix) {
		return TokenPair{}, ErrUnauthorized
	}
	raw, err := consumeCodeScript.Run(ctx, s.client, []string{codeKey(code)}).Text()
	if errors.Is(err, redis.Nil) {
		return TokenPair{}, ErrUnauthorized
	}
	if err != nil {
		return TokenPair{}, ErrUnavailable
	}
	var record AuthCode
	if json.Unmarshal([]byte(raw), &record) != nil {
		return TokenPair{}, ErrUnauthorized
	}
	if record.ClientID != clientID || record.RedirectURI != redirectURI {
		return TokenPair{}, ErrUnauthorized
	}
	if subtle.ConstantTimeCompare([]byte(record.Challenge), []byte(digest(verifier))) != 1 {
		return TokenPair{}, ErrUnauthorized
	}
	currentGen, err := s.client.Get(ctx, GenerationKey(record.UserID)).Result()
	if errors.Is(err, redis.Nil) || (err == nil && currentGen != record.Generation) {
		return TokenPair{}, ErrUnauthorized
	}
	if err != nil {
		return TokenPair{}, ErrUnavailable
	}
	if err := verify(record.UserID, record.TokenVersion); err != nil {
		return TokenPair{}, err
	}

	sessionID, err := randomSecret()
	if err != nil {
		return TokenPair{}, err
	}
	accessSecret, err := randomSecret()
	if err != nil {
		return TokenPair{}, err
	}
	refreshSecret, err := randomSecret()
	if err != nil {
		return TokenPair{}, err
	}
	accessToken := AccessPrefix + accessSecret
	refreshToken := RefreshPrefix + refreshSecret
	accessDigest := digest(accessToken)
	refreshDigest := digest(refreshToken)

	session := Session{
		SessionID:            sessionID,
		UserID:               record.UserID,
		TokenVersion:         record.TokenVersion,
		Generation:           record.Generation,
		ClientID:             clientID,
		DeviceID:             deviceID,
		Scope:                record.Scope,
		CurrentRefreshDigest: refreshDigest,
		CurrentAccessDigest:  accessDigest,
	}
	encoded, err := json.Marshal(session)
	if err != nil {
		return TokenPair{}, err
	}
	pipe := s.client.Pipeline()
	pipe.Set(ctx, familyKey(sessionID), encoded, RefreshTTL)
	pipe.SAdd(ctx, userFamilies(session.UserID), sessionID)
	pipe.Expire(ctx, userFamilies(session.UserID), RefreshTTL)
	pipe.Set(ctx, refreshKeyByDigest(refreshDigest), sessionID, RefreshTTL)
	pipe.Set(ctx, accessKeyByDigest(accessDigest), sessionID, AccessTTL)
	if _, err := pipe.Exec(ctx); err != nil {
		return TokenPair{}, ErrUnavailable
	}
	return TokenPair{
		AccessToken:      accessToken,
		RefreshToken:     refreshToken,
		SessionID:        sessionID,
		Scope:            record.Scope,
		ExpiresIn:        int64(AccessTTL / time.Second),
		RefreshExpiresIn: int64(RefreshTTL / time.Second),
		Session:          session,
	}, nil
}

func (s *Store) revokeFamily(ctx context.Context, sessionID string) error {
	if s == nil || s.client == nil || sessionID == "" {
		return nil
	}
	raw, err := s.client.Get(ctx, familyKey(sessionID)).Bytes()
	if errors.Is(err, redis.Nil) {
		return nil
	}
	if err != nil {
		return ErrUnavailable
	}
	var session Session
	keys := []string{familyKey(sessionID)}
	if json.Unmarshal(raw, &session) == nil {
		if session.CurrentRefreshDigest != "" {
			keys = append(keys, refreshKeyByDigest(session.CurrentRefreshDigest))
		}
		if session.CurrentAccessDigest != "" {
			keys = append(keys, accessKeyByDigest(session.CurrentAccessDigest))
		}
	}
	if err := s.client.Del(ctx, keys...).Err(); err != nil {
		return ErrUnavailable
	}
	if session.UserID > 0 {
		s.client.SRem(ctx, userFamilies(session.UserID), sessionID)
	}
	return nil
}

func (s *Store) Refresh(
	ctx context.Context,
	clientID, refreshToken, deviceID string,
	verify func(userID, tokenVersion int64) error,
) (TokenPair, error) {
	if s == nil || s.client == nil {
		return TokenPair{}, ErrUnavailable
	}
	if !ValidClient(clientID) {
		return TokenPair{}, ErrInvalidClient
	}
	if !ValidDeviceID(deviceID) {
		return TokenPair{}, ErrInvalid
	}
	if !validPrefixedToken(refreshToken, RefreshPrefix) {
		return TokenPair{}, ErrUnauthorized
	}

	oldDigest := digest(refreshToken)
	res, err := consumeRefreshScript.Run(
		ctx,
		s.client,
		[]string{refreshKeyByDigest(oldDigest), usedRefreshKeyByDigest(oldDigest)},
		int64(RefreshTTL/time.Second),
	).StringSlice()
	if err != nil || len(res) != 2 {
		return TokenPair{}, ErrUnavailable
	}
	status, sessionID := res[0], res[1]
	switch status {
	case "replayed":
		_ = s.revokeFamily(ctx, sessionID)
		return TokenPair{}, ErrUnauthorized
	case "ok":
	default:
		return TokenPair{}, ErrUnauthorized
	}

	raw, err := s.client.Get(ctx, familyKey(sessionID)).Bytes()
	if errors.Is(err, redis.Nil) {
		return TokenPair{}, ErrUnauthorized
	}
	if err != nil {
		return TokenPair{}, ErrUnavailable
	}
	var session Session
	if json.Unmarshal(raw, &session) != nil || session.UserID <= 0 {
		_ = s.revokeFamily(ctx, sessionID)
		return TokenPair{}, ErrUnauthorized
	}
	if session.ClientID != clientID || session.DeviceID != deviceID || session.CurrentRefreshDigest != oldDigest {
		_ = s.revokeFamily(ctx, sessionID)
		return TokenPair{}, ErrUnauthorized
	}
	currentGen, err := s.client.Get(ctx, GenerationKey(session.UserID)).Result()
	if errors.Is(err, redis.Nil) || (err == nil && currentGen != session.Generation) {
		_ = s.revokeFamily(ctx, sessionID)
		return TokenPair{}, ErrUnauthorized
	}
	if err != nil {
		return TokenPair{}, ErrUnavailable
	}
	if err := verify(session.UserID, session.TokenVersion); err != nil {
		if errors.Is(err, ErrUnauthorized) {
			_ = s.revokeFamily(ctx, sessionID)
		}
		return TokenPair{}, err
	}

	newAccessSecret, err := randomSecret()
	if err != nil {
		return TokenPair{}, err
	}
	newRefreshSecret, err := randomSecret()
	if err != nil {
		return TokenPair{}, err
	}
	newAccess := AccessPrefix + newAccessSecret
	newRefresh := RefreshPrefix + newRefreshSecret
	newAccessDigest := digest(newAccess)
	newRefreshDigest := digest(newRefresh)

	prevAccessDigest := session.CurrentAccessDigest
	session.CurrentAccessDigest = newAccessDigest
	session.CurrentRefreshDigest = newRefreshDigest
	encoded, err := json.Marshal(session)
	if err != nil {
		return TokenPair{}, err
	}

	prevAccessKey := accessKeyByDigest(prevAccessDigest)
	if prevAccessDigest == "" {
		prevAccessKey = prefix + "noop"
	}
	committed, err := commitRotationScript.Run(
		ctx,
		s.client,
		[]string{
			familyKey(sessionID),
			GenerationKey(session.UserID),
			refreshKeyByDigest(newRefreshDigest),
			accessKeyByDigest(newAccessDigest),
			prevAccessKey,
		},
		oldDigest,
		session.Generation,
		string(encoded),
		int64(RefreshTTL/time.Second),
		int64(AccessTTL/time.Second),
		prevAccessDigest,
	).Int()
	if err != nil {
		return TokenPair{}, ErrUnavailable
	}
	if committed != 1 {
		return TokenPair{}, ErrUnauthorized
	}
	index := s.client.Pipeline()
	index.SAdd(ctx, userFamilies(session.UserID), sessionID)
	index.Expire(ctx, userFamilies(session.UserID), RefreshTTL)
	_, _ = index.Exec(ctx)
	return TokenPair{
		AccessToken:      newAccess,
		RefreshToken:     newRefresh,
		SessionID:        sessionID,
		Scope:            session.Scope,
		ExpiresIn:        int64(AccessTTL / time.Second),
		RefreshExpiresIn: int64(RefreshTTL / time.Second),
		Session:          session,
	}, nil
}

func (s *Store) Revoke(ctx context.Context, clientID, token string) error {
	if s == nil || s.client == nil {
		return ErrUnavailable
	}
	if !ValidClient(clientID) {
		return ErrInvalidClient
	}
	if token == "" {
		return nil
	}
	var sessionID string
	switch {
	case validPrefixedToken(token, RefreshPrefix):
		d := digest(token)
		if sid, err := s.client.Get(ctx, refreshKeyByDigest(d)).Result(); err == nil {
			sessionID = sid
		} else if !errors.Is(err, redis.Nil) {
			return ErrUnavailable
		} else if sid, err := s.client.Get(ctx, usedRefreshKeyByDigest(d)).Result(); err == nil {
			sessionID = sid
		} else if !errors.Is(err, redis.Nil) {
			return ErrUnavailable
		}
	case validPrefixedToken(token, AccessPrefix):
		d := digest(token)
		if sid, err := s.client.Get(ctx, accessKeyByDigest(d)).Result(); err == nil {
			sessionID = sid
		} else if !errors.Is(err, redis.Nil) {
			return ErrUnavailable
		}
	default:
		return nil
	}
	if sessionID == "" {
		return nil
	}
	raw, err := s.client.Get(ctx, familyKey(sessionID)).Bytes()
	if errors.Is(err, redis.Nil) {
		return nil
	}
	if err != nil {
		return ErrUnavailable
	}
	var session Session
	if json.Unmarshal(raw, &session) != nil || session.ClientID != clientID {
		return nil
	}
	return s.revokeFamily(ctx, sessionID)
}

func (s *Store) AccessSession(ctx context.Context, accessToken string) (Session, error) {
	if s == nil || s.client == nil {
		return Session{}, ErrUnavailable
	}
	if !validPrefixedToken(accessToken, AccessPrefix) {
		return Session{}, ErrUnauthorized
	}
	return s.AccessSessionByDigest(ctx, digest(accessToken))
}

func (s *Store) AccessSessionByDigest(ctx context.Context, d string) (Session, error) {
	if s == nil || s.client == nil {
		return Session{}, ErrUnavailable
	}
	if !validPrefixedToken(d, "") {
		return Session{}, ErrUnauthorized
	}
	sessionID, err := s.client.Get(ctx, accessKeyByDigest(d)).Result()
	if errors.Is(err, redis.Nil) {
		return Session{}, ErrUnauthorized
	}
	if err != nil {
		return Session{}, ErrUnavailable
	}
	raw, err := s.client.Get(ctx, familyKey(sessionID)).Bytes()
	if errors.Is(err, redis.Nil) {
		return Session{}, ErrUnauthorized
	}
	if err != nil {
		return Session{}, ErrUnavailable
	}
	var session Session
	if json.Unmarshal(raw, &session) != nil || session.UserID <= 0 || session.CurrentAccessDigest != d {
		return Session{}, ErrUnauthorized
	}
	currentGen, err := s.client.Get(ctx, GenerationKey(session.UserID)).Result()
	if errors.Is(err, redis.Nil) || (err == nil && currentGen != session.Generation) {
		return Session{}, ErrUnauthorized
	}
	if err != nil {
		return Session{}, ErrUnavailable
	}
	return session, nil
}
