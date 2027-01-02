package desktopauth

import (
	"encoding/json"
	"testing"

	"github.com/alicebob/miniredis/v2"
	"github.com/redis/go-redis/v9"
	"github.com/stretchr/testify/require"
)

func TestSkillHubTicketBinding(t *testing.T) {
	cache := miniredis.RunT(t)
	client := redis.NewClient(&redis.Options{Addr: cache.Addr(), MaxRetries: -1})
	t.Cleanup(func() { _ = client.Close() })
	store := NewStore(client)
	secret, err := randomSecret()
	require.NoError(t, err)
	token := tokenPrefix + secret
	session := Identity{UserID: 7, Generation: "current"}
	encoded, err := json.Marshal(session)
	require.NoError(t, err)
	require.NoError(t, cache.Set(sessionKey(token), string(encoded)))
	require.NoError(t, cache.Set(GenerationKey(session.UserID), session.Generation))

	for _, test := range []struct {
		name   string
		change func(*skillHubGrant)
	}{
		{"wrong account", func(g *skillHubGrant) { g.UserID++ }},
		{"wrong audience", func(g *skillHubGrant) { g.Audience = "https://relay.openmo.dev" }},
		{"wrong scope", func(g *skillHubGrant) { g.Scope = "devices" }},
		{"invalid session", func(g *skillHubGrant) { g.SessionDigest = "" }},
	} {
		t.Run(test.name, func(t *testing.T) {
			ticket, account, err := store.IssueSkillHubTicket(t.Context(), token, func(Identity) error { return nil })
			require.NoError(t, err)
			require.Equal(t, session.UserID, account)
			key := skillHubKey(ticket)
			require.Equal(t, SkillHubTicketTTL, cache.TTL(key))
			raw, err := cache.Get(key)
			require.NoError(t, err)
			var grant skillHubGrant
			require.NoError(t, json.Unmarshal([]byte(raw), &grant))
			require.Equal(t, skillHubGrant{UserID: session.UserID, SessionDigest: digest(token),
				Audience: SkillHubAudience, Scope: SkillHubScope}, grant)
			test.change(&grant)
			modified, err := json.Marshal(grant)
			require.NoError(t, err)
			require.NoError(t, cache.Set(key, string(modified)))
			_, err = store.ConsumeSkillHubTicket(t.Context(), ticket)
			require.ErrorIs(t, err, ErrUnauthorized)
			require.False(t, cache.Exists(key))
		})
	}
}
