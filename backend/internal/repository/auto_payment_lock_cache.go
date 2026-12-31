package repository

import (
	"context"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/redis/go-redis/v9"
)

type autoPaymentLockCache struct{ rdb *redis.Client }

func NewAutoPaymentLockCache(rdb *redis.Client) service.AutoPaymentLockCache {
	if rdb == nil {
		return nil
	}
	return &autoPaymentLockCache{rdb: rdb}
}

func (c *autoPaymentLockCache) TryAcquirePaymentLock(ctx context.Context, key, token string, ttl time.Duration) (bool, error) {
	return c.rdb.SetNX(ctx, key, token, ttl).Result()
}

func (c *autoPaymentLockCache) ReleasePaymentLock(ctx context.Context, key, token string) error {
	return leaderLockReleaseScript.Run(ctx, c.rdb, []string{key}, token).Err()
}
