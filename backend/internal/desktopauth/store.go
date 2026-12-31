package desktopauth

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"encoding/json"
	"errors"
	"strconv"
	"time"

	"github.com/redis/go-redis/v9"
)

const (
	RequestTTL       = 5 * time.Minute
	SessionTTL       = 30 * 24 * time.Hour
	Pending          = "pending"
	Approved         = "approved"
	Denied           = "denied"
	Expired          = "expired"
	prefix           = "openmo:desktop:v1:"
	tokenPrefix      = "omd_"
	ModelTokenPrefix = "omk."
)

var (
	ErrInvalid      = errors.New("invalid desktop authorization request")
	ErrUnauthorized = errors.New("invalid desktop authorization credential")
	ErrUnavailable  = errors.New("desktop authorization unavailable")
)

type Store struct {
	client *redis.Client
}

func NewStore(client *redis.Client) *Store {
	return &Store{client: client}
}

type Identity struct {
	UserID       int64
	TokenVersion int64
	Generation   string
	Model        *ModelGrant
}

type request struct {
	Status      string
	Code        string
	Challenge   string
	Identity    Identity
	ModelAccess bool
}

type Ticket struct {
	ModelAccess bool   `json:"-"`
	RequestID   string `json:"request_id,omitempty"`
	UserCode    string `json:"user_code"`
	ExpiresIn   int64  `json:"expires_in"`
	Status      string `json:"status,omitempty"`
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

func validSecret(value string) bool {
	if len(value) != 43 {
		return false
	}
	decoded, err := base64.RawURLEncoding.Strict().DecodeString(value)
	return err == nil && len(decoded) == sha256.Size
}

func requestKey(id string) string    { return prefix + "request:" + digest(id) }
func sessionKey(token string) string { return prefix + "session:" + digest(token) }

func GenerationKey(userID int64) string {
	return prefix + "generation:" + strconv.FormatInt(userID, 10)
}

func (s *Store) Start(ctx context.Context, challenge string, modelAccess bool) (Ticket, error) {
	if !validSecret(challenge) {
		return Ticket{}, ErrInvalid
	}
	id, err := randomSecret()
	if err != nil {
		return Ticket{}, err
	}
	code := rand.Text()
	req := request{Status: Pending, Code: code[:4] + "-" + code[4:8], Challenge: challenge, ModelAccess: modelAccess}
	encoded, err := json.Marshal(req)
	if err != nil {
		return Ticket{}, err
	}
	ok, err := s.client.SetNX(ctx, requestKey(id), encoded, RequestTTL).Result()
	if err != nil || !ok {
		return Ticket{}, ErrUnavailable
	}
	return Ticket{RequestID: id, UserCode: req.Code, ExpiresIn: int64(RequestTTL / time.Second)}, nil
}

func (s *Store) read(ctx context.Context, id string) (request, string, int64, error) {
	if !validSecret(id) {
		return request{}, "", 0, ErrInvalid
	}
	key := requestKey(id)
	pipe := s.client.Pipeline()
	value := pipe.Get(ctx, key)
	ttl := pipe.PTTL(ctx, key)
	_, err := pipe.Exec(ctx)
	if err != nil && !errors.Is(err, redis.Nil) {
		return request{}, "", 0, ErrUnavailable
	}
	if errors.Is(value.Err(), redis.Nil) || ttl.Val() <= 0 {
		return request{Status: Expired}, "", 0, nil
	}
	var req request
	if err := json.Unmarshal([]byte(value.Val()), &req); err != nil {
		return request{}, "", 0, ErrUnavailable
	}
	return req, value.Val(), int64((ttl.Val() + time.Second - 1) / time.Second), nil
}

func (s *Store) Info(ctx context.Context, id string) (Ticket, error) {
	req, _, expires, err := s.read(ctx, id)
	return Ticket{UserCode: req.Code, Status: req.Status, ExpiresIn: expires, ModelAccess: req.ModelAccess && req.Status == Pending}, err
}

var generationScript = redis.NewScript(`
local generation = redis.call('GET', KEYS[1]) or ARGV[1]
redis.call('SET', KEYS[1], generation, 'EX', ARGV[2])
return generation
`)

var decideScript = redis.NewScript(`
if redis.call('GET', KEYS[1]) ~= ARGV[1] then return 0 end
local ttl = redis.call('PTTL', KEYS[1])
if ttl <= 0 then return 0 end
redis.call('SET', KEYS[1], ARGV[2], 'PX', ttl)
return 1
`)

func (s *Store) Decide(ctx context.Context, id string, approval *Identity) (string, error) {
	req, raw, _, err := s.read(ctx, id)
	if err != nil || req.Status != Pending {
		return Expired, err
	}
	req.Status = Denied
	if approval != nil {
		if approval.UserID <= 0 || (approval.Model != nil && !req.ModelAccess) {
			return "", ErrInvalid
		}
		generation, err := randomSecret()
		if err != nil {
			return "", err
		}
		req.Status = Approved
		req.Identity = *approval
		req.Identity.Generation, err = generationScript.Run(ctx, s.client, []string{GenerationKey(approval.UserID)}, generation, int64((SessionTTL+RequestTTL)/time.Second)).Text()
		if err != nil {
			return "", ErrUnavailable
		}
	}
	encoded, err := json.Marshal(req)
	if err != nil {
		return "", err
	}
	ok, err := decideScript.Run(ctx, s.client, []string{requestKey(id)}, raw, encoded).Int()
	if err != nil {
		return "", ErrUnavailable
	}
	if ok != 1 {
		return Expired, nil
	}
	return req.Status, nil
}

var redeemScript = redis.NewScript(`
if redis.call('GET', KEYS[1]) ~= ARGV[1] then return 0 end
if redis.call('GET', KEYS[2]) ~= ARGV[2] then return 0 end
if #KEYS == 4 and redis.call('EXISTS', KEYS[4]) == 1 then return 0 end
if not redis.call('SET', KEYS[3], ARGV[3], 'EX', ARGV[4], 'NX') then return 0 end
if #KEYS == 4 then redis.call('SET', KEYS[4], KEYS[3], 'EX', ARGV[4]) end
redis.call('DEL', KEYS[1])
return 1
`)

type Credentials struct {
	Session string
	Model   string
}

func (s *Store) Exchange(ctx context.Context, id, verifier string, verify func(Identity) error) (string, Credentials, error) {
	if !validSecret(verifier) {
		return "", Credentials{}, ErrInvalid
	}
	req, raw, _, err := s.read(ctx, id)
	if err != nil || req.Status == Expired {
		return Expired, Credentials{}, err
	}
	if subtle.ConstantTimeCompare([]byte(req.Challenge), []byte(digest(verifier))) != 1 {
		return "", Credentials{}, ErrUnauthorized
	}
	if req.Status != Approved {
		return req.Status, Credentials{}, nil
	}
	if err := verify(req.Identity); err != nil {
		return "", Credentials{}, err
	}
	encoded, err := json.Marshal(req.Identity)
	if err != nil {
		return "", Credentials{}, err
	}
	secret, err := randomSecret()
	if err != nil {
		return "", Credentials{}, err
	}
	tokens := Credentials{Session: tokenPrefix + secret}
	keys := []string{requestKey(id), GenerationKey(req.Identity.UserID), sessionKey(tokens.Session)}
	if req.Identity.Model != nil {
		modelSecret, err := randomSecret()
		if err != nil {
			return "", Credentials{}, err
		}
		tokens.Model = ModelTokenPrefix + modelSecret
		keys = append(keys, modelKey(tokens.Model))
	}
	ok, err := redeemScript.Run(ctx, s.client, keys, raw, req.Identity.Generation, encoded, int64(SessionTTL/time.Second)).Int()
	if err != nil {
		return "", Credentials{}, ErrUnavailable
	}
	if ok != 1 {
		return Expired, Credentials{}, nil
	}
	return Approved, tokens, nil
}

func validToken(token string) bool {
	return len(token) == len(tokenPrefix)+43 && token[:len(tokenPrefix)] == tokenPrefix && validSecret(token[len(tokenPrefix):])
}

func (s *Store) Session(ctx context.Context, token string) (Identity, error) {
	if !validToken(token) {
		return Identity{}, ErrUnauthorized
	}
	return s.readSession(ctx, sessionKey(token))
}

func (s *Store) SessionByDigest(ctx context.Context, d string) (Identity, error) {
	if !validSecret(d) {
		return Identity{}, ErrUnauthorized
	}
	return s.readSession(ctx, prefix+"session:"+d)
}

func (s *Store) readSession(ctx context.Context, key string) (Identity, error) {
	raw, err := s.client.Get(ctx, key).Bytes()
	if errors.Is(err, redis.Nil) {
		return Identity{}, ErrUnauthorized
	}
	var identity Identity
	if err != nil || json.Unmarshal(raw, &identity) != nil || identity.UserID <= 0 || identity.Generation == "" {
		return Identity{}, ErrUnavailable
	}
	generation, err := s.client.Get(ctx, GenerationKey(identity.UserID)).Result()
	if err != nil && !errors.Is(err, redis.Nil) {
		return Identity{}, ErrUnavailable
	}
	if generation != identity.Generation {
		return Identity{}, ErrUnauthorized
	}
	return identity, nil
}

func (s *Store) Logout(ctx context.Context, token string) error {
	if !validToken(token) {
		return ErrUnauthorized
	}
	n, err := s.client.Del(ctx, sessionKey(token)).Result()
	if err != nil {
		return ErrUnavailable
	}
	if n == 0 {
		return ErrUnauthorized
	}
	return nil
}
