//go:build unit

package repository

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func TestAutoPaymentLockRetainsExistingKeysAndProtectsNewHolder(t *testing.T) {
	ctx := context.Background()
	base, mr := newLeaderLockTestCache(t)
	cache := NewAutoPaymentLockCache(base.rdb)
	for _, key := range []string{"autotopup:lock:user:42", "subscription:auto_renew:lock:42"} {
		ok, err := cache.TryAcquirePaymentLock(ctx, key, "original", time.Minute)
		require.NoError(t, err)
		require.True(t, ok)
		require.Equal(t, time.Minute, mr.TTL(key))
		ok, err = cache.TryAcquirePaymentLock(ctx, key, "concurrent", time.Minute)
		require.NoError(t, err)
		require.False(t, ok)
		mr.FastForward(61 * time.Second)
		ok, err = cache.TryAcquirePaymentLock(ctx, key, "new", time.Minute)
		require.NoError(t, err)
		require.True(t, ok)
		require.NoError(t, cache.ReleasePaymentLock(ctx, key, "original"))
		holder, err := mr.Get(key)
		require.NoError(t, err)
		require.Equal(t, "new", holder)
		require.NoError(t, cache.ReleasePaymentLock(ctx, key, "new"))
		require.False(t, mr.Exists(key))
	}
}
