package mobileauth

import (
	"context"
	"encoding/json"
	"errors"
	"strconv"
	"time"

	"github.com/redis/go-redis/v9"
)

const (
	ActionTTL     = 5 * time.Minute
	AppleBind     = "apple_bind"
	DeleteStart   = "deletion_start"
	DeleteConfirm = "account_deletion"
)

type Action struct {
	UserID       int64
	ClientID     string
	SessionID    string
	TokenVersion int64
	Purpose      string
	Nonce        string
}

func (a Action) Matches(s Session) bool {
	return s.UserID > 0 && a.UserID == s.UserID && a.ClientID == s.ClientID && a.SessionID == s.SessionID && a.TokenVersion == s.TokenVersion
}

func NewAction(s Session, purpose string) Action {
	return Action{UserID: s.UserID, ClientID: s.ClientID, SessionID: s.SessionID, TokenVersion: s.TokenVersion, Purpose: purpose}
}

func actionKey(purpose, id string) string { return prefix + "action:" + purpose + ":" + digest(id) }

func (s *Store) IssueAction(ctx context.Context, a Action) (string, Action, error) {
	if a.UserID <= 0 || !ValidClient(a.ClientID) || a.SessionID == "" || (a.Purpose != AppleBind && a.Purpose != DeleteStart && a.Purpose != DeleteConfirm) {
		return "", Action{}, ErrInvalid
	}
	id, err := randomSecret()
	if err != nil {
		return "", Action{}, err
	}
	if a.Purpose == AppleBind {
		a.Nonce, err = randomSecret()
		if err != nil {
			return "", Action{}, err
		}
	}
	data, err := json.Marshal(a)
	if err != nil || s == nil || s.client == nil {
		return "", Action{}, ErrUnavailable
	}
	ok, err := s.client.SetNX(ctx, actionKey(a.Purpose, id), data, ActionTTL).Result()
	if err != nil || !ok {
		return "", Action{}, ErrUnavailable
	}
	return id, a, nil
}

func (s *Store) ReadAction(ctx context.Context, purpose, id string, consume bool) (Action, error) {
	if !validPrefixedToken(id, "") {
		return Action{}, ErrUnauthorized
	}
	if s == nil || s.client == nil {
		return Action{}, ErrUnavailable
	}
	key := actionKey(purpose, id)
	var data []byte
	var err error
	if consume {
		data, err = s.client.GetDel(ctx, key).Bytes()
	} else {
		data, err = s.client.Get(ctx, key).Bytes()
	}
	if errors.Is(err, redis.Nil) {
		return Action{}, ErrUnauthorized
	}
	if err != nil {
		return Action{}, ErrUnavailable
	}
	var a Action
	if json.Unmarshal(data, &a) != nil || a.Purpose != purpose || a.UserID <= 0 || a.SessionID == "" || !ValidClient(a.ClientID) {
		return Action{}, ErrUnauthorized
	}
	return a, nil
}

func userFamilies(uid int64) string { return prefix + "by-user:" + strconv.FormatInt(uid, 10) }

func (s *Store) RevokeAllForUser(ctx context.Context, uid int64) error {
	if uid <= 0 || s == nil || s.client == nil {
		return ErrInvalid
	}
	if err := s.client.Del(ctx, GenerationKey(uid)).Err(); err != nil {
		return ErrUnavailable
	}
	key := userFamilies(uid)
	for {
		ids, err := s.client.SPopN(ctx, key, 64).Result()
		if err != nil && !errors.Is(err, redis.Nil) {
			return ErrUnavailable
		}
		if len(ids) == 0 {
			return nil
		}
		for _, id := range ids {
			if err := s.revokeFamily(ctx, id); err != nil {
				return err
			}
		}
	}
}
