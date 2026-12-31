//go:build unit

package service

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

type paymentLockProbe struct {
	key, token string
	ttl        time.Duration
	err        error
	released   bool
}

func (c *paymentLockProbe) TryAcquirePaymentLock(_ context.Context, key, token string, ttl time.Duration) (bool, error) {
	c.key, c.token, c.ttl = key, token, ttl
	return c.err == nil, c.err
}
func (c *paymentLockProbe) ReleasePaymentLock(ctx context.Context, key, token string) error {
	c.released = ctx.Err() == nil && key == c.key && token == c.token
	return nil
}

func TestAutoPaymentLocksKeepScopeAndFailClosed(t *testing.T) {
	for _, tc := range []struct {
		name, key string
		ttl       time.Duration
		service   func(AutoPaymentLockCache) func(context.Context, int64) (func(), bool)
	}{
		{"top-up", "autotopup:lock:user:42", time.Minute, func(c AutoPaymentLockCache) func(context.Context, int64) (func(), bool) {
			return (&AutoTopUpService{paymentLocks: c}).acquireUserLock
		}},
		{"renewal", "subscription:auto_renew:lock:42", 90 * time.Second, func(c AutoPaymentLockCache) func(context.Context, int64) (func(), bool) {
			return (&SubscriptionAutoRenewService{paymentLocks: c}).acquireSubLock
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			cache := &paymentLockProbe{}
			acquire := tc.service(cache)
			ctx, cancel := context.WithCancel(context.Background())
			release, ok := acquire(ctx, 42)
			cancel()
			require.True(t, ok)
			require.Equal(t, tc.key, cache.key)
			require.Equal(t, tc.ttl, cache.ttl)
			require.NotEmpty(t, cache.token)
			release()
			require.True(t, cache.released)
			cache.err = errors.New("offline")
			_, ok = acquire(context.Background(), 42)
			require.False(t, ok)
			local := tc.service(nil)
			unlock, ok := local(context.Background(), 42)
			require.True(t, ok)
			_, ok = local(context.Background(), 42)
			require.False(t, ok)
			unlock()
			unlock, ok = local(context.Background(), 42)
			require.True(t, ok)
			unlock()
		})
	}
}
