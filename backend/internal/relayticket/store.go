package relayticket

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"strings"
	"time"

	"github.com/redis/go-redis/v9"
)

const Lifetime = 45 * time.Second

var (
	ErrInvalid     = errors.New("invalid or expired relay ticket")
	ErrUnavailable = errors.New("relay tickets unavailable")
)

type Store struct{ client *redis.Client }

func NewStore(client *redis.Client) *Store { return &Store{client: client} }

type Grant struct {
	DeviceID      string `json:"device_id"`
	PublicKey     string `json:"public_key"`
	Mobile        bool   `json:"mobile"`
	SessionDigest string `json:"session_digest"`
}

func Digest(s string) string {
	hash := sha256.Sum256([]byte(s))
	return base64.RawURLEncoding.EncodeToString(hash[:])
}

func ticketKey(ticket string) string { return "openmo:relay:ticket:v1:" + Digest(ticket) }

func ValidKey(s string) bool {
	if len(s) != 43 {
		return false
	}
	key, err := base64.RawURLEncoding.Strict().DecodeString(s)
	return err == nil && len(key) == 32
}

func (s *Store) Issue(ctx context.Context, grant Grant) (string, error) {
	var secret [32]byte
	if _, err := rand.Read(secret[:]); err != nil {
		return "", ErrUnavailable
	}
	ticket := "omrt_" + base64.RawURLEncoding.EncodeToString(secret[:])
	data, err := json.Marshal(grant)
	if err != nil || s.client == nil {
		return "", ErrUnavailable
	}
	ok, err := s.client.SetNX(ctx, ticketKey(ticket), data, Lifetime).Result()
	if err != nil || !ok {
		return "", ErrUnavailable
	}
	return ticket, nil
}

func (s *Store) Consume(ctx context.Context, ticket string) (Grant, error) {
	secret, ok := strings.CutPrefix(ticket, "omrt_")
	if !ok || !ValidKey(secret) {
		return Grant{}, ErrInvalid
	}
	if s.client == nil {
		return Grant{}, ErrUnavailable
	}
	data, err := s.client.GetDel(ctx, ticketKey(ticket)).Bytes()
	if errors.Is(err, redis.Nil) {
		return Grant{}, ErrInvalid
	}
	var grant Grant
	if err != nil || json.Unmarshal(data, &grant) != nil || !ValidKey(grant.PublicKey) || !ValidKey(grant.SessionDigest) {
		return Grant{}, ErrUnavailable
	}
	return grant, nil
}
