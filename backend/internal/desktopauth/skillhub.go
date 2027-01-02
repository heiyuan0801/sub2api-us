package desktopauth

import (
	"context"
	"encoding/json"
	"errors"
	"strconv"
	"strings"
	"time"

	"github.com/redis/go-redis/v9"
)

const (
	SkillHubAudience  = "https://relay.openmo.dev/skills-hub"
	SkillHubScope     = "skillhub:write"
	SkillHubTicketTTL = 45 * time.Second
	skillHubPrefix    = "omst_"
)

var ErrSkillHubRateLimited = errors.New("skill ticket limit reached")

var skillHubRate = redis.NewScript(`
local n = redis.call('INCR', KEYS[1])
if n == 1 then redis.call('EXPIRE', KEYS[1], 60) end
return n
`)

type skillHubGrant struct {
	UserID        int64  `json:"account_id"`
	SessionDigest string `json:"session_digest"`
	Audience      string `json:"audience"`
	Scope         string `json:"scope"`
}

func skillHubKey(ticket string) string {
	return "openmo:skillhub:ticket:v1:" + digest(ticket)
}

func (s *Store) IssueSkillHubTicket(ctx context.Context, token string, verify func(Identity) error) (string, int64, error) {
	if s.client == nil || verify == nil {
		return "", 0, ErrUnavailable
	}
	id, err := s.Session(ctx, token)
	if err != nil {
		return "", 0, err
	}
	if err = verify(id); err != nil {
		return "", 0, err
	}
	key := "openmo:skillhub:rate:v1:" + digest(strconv.FormatInt(id.UserID, 10))
	count, err := skillHubRate.Run(ctx, s.client, []string{key}).Int()
	if err != nil {
		return "", 0, ErrUnavailable
	}
	if count > 12 {
		return "", 0, ErrSkillHubRateLimited
	}
	secret, err := randomSecret()
	if err != nil {
		return "", 0, err
	}
	grant := skillHubGrant{UserID: id.UserID, SessionDigest: digest(token), Audience: SkillHubAudience, Scope: SkillHubScope}
	raw, err := json.Marshal(grant)
	if err != nil {
		return "", 0, ErrUnavailable
	}
	ticket := skillHubPrefix + secret
	ok, err := s.client.SetNX(ctx, skillHubKey(ticket), raw, SkillHubTicketTTL).Result()
	if err != nil || !ok {
		return "", 0, ErrUnavailable
	}
	return ticket, id.UserID, nil
}

func (s *Store) ConsumeSkillHubTicket(ctx context.Context, ticket string) (Identity, error) {
	secret, ok := strings.CutPrefix(ticket, skillHubPrefix)
	if !ok || !validSecret(secret) {
		return Identity{}, ErrUnauthorized
	}
	if s.client == nil {
		return Identity{}, ErrUnavailable
	}
	raw, err := s.client.GetDel(ctx, skillHubKey(ticket)).Bytes()
	if errors.Is(err, redis.Nil) {
		return Identity{}, ErrUnauthorized
	}
	var grant skillHubGrant
	if err != nil || json.Unmarshal(raw, &grant) != nil {
		return Identity{}, ErrUnavailable
	}
	if grant.Audience != SkillHubAudience || grant.Scope != SkillHubScope || grant.UserID <= 0 {
		return Identity{}, ErrUnauthorized
	}
	id, err := s.SessionByDigest(ctx, grant.SessionDigest)
	if err != nil {
		return Identity{}, err
	}
	if id.UserID != grant.UserID {
		return Identity{}, ErrUnauthorized
	}
	return id, nil
}
