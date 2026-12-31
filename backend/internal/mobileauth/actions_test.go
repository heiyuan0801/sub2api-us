package mobileauth

import (
	"context"
	"testing"
	"time"

	"github.com/alicebob/miniredis/v2"
	"github.com/redis/go-redis/v9"
	"github.com/stretchr/testify/require"
)

func TestMobileActionsAreBoundToOneSessionAndPurpose(t *testing.T) {
	cache := miniredis.RunT(t)
	client := redis.NewClient(&redis.Options{Addr: cache.Addr(), MaxRetries: -1})
	t.Cleanup(func() { require.NoError(t, client.Close()) })
	s := NewStore(client)
	ctx := context.Background()
	session := Session{SessionID: "one", UserID: 42, ClientID: ClientIOS, TokenVersion: 5}
	for _, purpose := range []string{AppleBind, DeleteStart, DeleteConfirm} {
		key, a, err := s.IssueAction(ctx, NewAction(session, purpose))
		require.NoError(t, err)
		require.True(t, a.Matches(session))
		require.Equal(t, purpose == AppleBind, a.Nonce != "")
		for _, change := range []func(*Session){
			func(v *Session) { v.UserID++ }, func(v *Session) { v.ClientID = ClientAndroid },
			func(v *Session) { v.SessionID = "two" }, func(v *Session) { v.TokenVersion++ },
		} {
			other := session
			change(&other)
			require.False(t, a.Matches(other))
		}
		_, err = s.ReadAction(ctx, "invalid", key, true)
		require.ErrorIs(t, err, ErrUnauthorized)
		got, err := s.ReadAction(ctx, purpose, key, true)
		require.NoError(t, err)
		require.Equal(t, a, got)
		_, err = s.ReadAction(ctx, purpose, key, true)
		require.ErrorIs(t, err, ErrUnauthorized)
		key, _, err = s.IssueAction(ctx, a)
		require.NoError(t, err)
		cache.FastForward(5*time.Minute + time.Second)
		_, err = s.ReadAction(ctx, purpose, key, false)
		require.ErrorIs(t, err, ErrUnauthorized)
	}
}
