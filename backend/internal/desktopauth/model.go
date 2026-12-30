package desktopauth

import (
	"context"
	"encoding/json"
	"errors"
	"strconv"
	"strings"

	"github.com/redis/go-redis/v9"
)

type ModelGrant struct {
	KeyID    int64
	GroupID  int64
	Platform string
}

func modelKey(token string) string { return prefix + "model:" + digest(token) }

func choicesKey(id string, userID int64) string {
	return prefix + "choices:" + digest(id) + ":" + strconv.FormatInt(userID, 10)
}

func (s *Store) RecordChoices(ctx context.Context, id string, userID int64, grants []ModelGrant) error {
	encoded, err := json.Marshal(grants)
	if err != nil {
		return err
	}
	if err := s.client.Set(ctx, choicesKey(id, userID), encoded, RequestTTL).Err(); err != nil {
		return ErrUnavailable
	}
	return nil
}

func (s *Store) Offered(ctx context.Context, id string, userID, keyID int64) (ModelGrant, error) {
	if !validSecret(id) || keyID <= 0 {
		return ModelGrant{}, ErrInvalid
	}
	raw, err := s.client.Get(ctx, choicesKey(id, userID)).Bytes()
	if errors.Is(err, redis.Nil) {
		return ModelGrant{}, ErrInvalid
	}
	var grants []ModelGrant
	if err != nil || json.Unmarshal(raw, &grants) != nil {
		return ModelGrant{}, ErrUnavailable
	}
	for _, grant := range grants {
		if grant.KeyID == keyID {
			return grant, nil
		}
	}
	return ModelGrant{}, ErrInvalid
}

func (s *Store) ModelSession(ctx context.Context, token string) (Identity, error) {
	secret, ok := strings.CutPrefix(token, ModelTokenPrefix)
	if !ok || !validSecret(secret) {
		return Identity{}, ErrUnauthorized
	}
	key, err := s.client.Get(ctx, modelKey(token)).Result()
	if errors.Is(err, redis.Nil) {
		return Identity{}, ErrUnauthorized
	}
	if err != nil || !strings.HasPrefix(key, prefix+"session:") {
		return Identity{}, ErrUnavailable
	}
	identity, err := s.readSession(ctx, key)
	if err != nil {
		return Identity{}, err
	}
	if identity.Model == nil || identity.Model.KeyID <= 0 || identity.Model.GroupID <= 0 {
		return Identity{}, ErrUnauthorized
	}
	return identity, nil
}
