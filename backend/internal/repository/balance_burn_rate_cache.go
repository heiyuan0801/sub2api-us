package repository

import (
	"context"
	"encoding/json"
	"fmt"
	"strconv"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/redis/go-redis/v9"
)

const (
	balanceBurnBucketsTTL = 75 * time.Minute
	balanceRunwayStateTTL = 48 * time.Hour
)

type balanceBurnRateCache struct {
	rdb *redis.Client
}

func NewBalanceBurnRateCache(rdb *redis.Client) service.BalanceBurnRateCache {
	if rdb == nil {
		return nil
	}
	return &balanceBurnRateCache{rdb: rdb}
}

func balanceBurnBucketKey(userID int64) string {
	return fmt.Sprintf("balance_notify:burn:u:%d", userID)
}

func balanceBurnLastKey(userID int64) string {
	return fmt.Sprintf("balance_notify:last_spend:u:%d", userID)
}

func balanceRunwayStateKey(userID int64) string {
	return fmt.Sprintf("balance_notify:runway:u:%d", userID)
}

func balanceLowCooldownKey(userID int64) string {
	return fmt.Sprintf("balance_notify:low_cd:u:%d", userID)
}

func (c *balanceBurnRateCache) RecordSpend(ctx context.Context, userID int64, microUSD int64, now time.Time) error {
	if c == nil || c.rdb == nil || userID <= 0 || microUSD <= 0 {
		return nil
	}
	minuteField := strconv.FormatInt(now.Unix()/60, 10)
	pipe := c.rdb.Pipeline()
	pipe.HIncrBy(ctx, balanceBurnBucketKey(userID), minuteField, microUSD)
	pipe.Expire(ctx, balanceBurnBucketKey(userID), balanceBurnBucketsTTL)
	pipe.Set(ctx, balanceBurnLastKey(userID), strconv.FormatInt(now.Unix(), 10), balanceBurnBucketsTTL)
	_, err := pipe.Exec(ctx)
	return err
}

func (c *balanceBurnRateCache) GetSpendBuckets(ctx context.Context, userID int64) (map[int64]int64, time.Time, error) {
	if c == nil || c.rdb == nil || userID <= 0 {
		return nil, time.Time{}, nil
	}
	pipe := c.rdb.Pipeline()
	hCmd := pipe.HGetAll(ctx, balanceBurnBucketKey(userID))
	lCmd := pipe.Get(ctx, balanceBurnLastKey(userID))
	_, _ = pipe.Exec(ctx)

	rawMap, err := hCmd.Result()
	if err != nil && err != redis.Nil {
		return nil, time.Time{}, err
	}
	buckets := make(map[int64]int64, len(rawMap))
	for k, v := range rawMap {
		m, err1 := strconv.ParseInt(k, 10, 64)
		u, err2 := strconv.ParseInt(v, 10, 64)
		if err1 == nil && err2 == nil && u > 0 {
			buckets[m] = u
		}
	}
	var lastSpend time.Time
	if rawLast, err := lCmd.Result(); err == nil {
		if sec, pErr := strconv.ParseInt(rawLast, 10, 64); pErr == nil && sec > 0 {
			lastSpend = time.Unix(sec, 0).UTC()
		}
	}
	return buckets, lastSpend, nil
}

func (c *balanceBurnRateCache) GetRunwayState(ctx context.Context, userID int64) (service.RunwayTierState, error) {
	var state service.RunwayTierState
	if c == nil || c.rdb == nil || userID <= 0 {
		return state, nil
	}
	raw, err := c.rdb.Get(ctx, balanceRunwayStateKey(userID)).Result()
	if err == redis.Nil || raw == "" {
		return state, nil
	}
	if err != nil {
		return state, err
	}
	if err := json.Unmarshal([]byte(raw), &state); err != nil {
		return service.RunwayTierState{}, nil
	}
	return state, nil
}

func (c *balanceBurnRateCache) SaveRunwayState(ctx context.Context, userID int64, state service.RunwayTierState) error {
	if c == nil || c.rdb == nil || userID <= 0 {
		return nil
	}
	data, err := json.Marshal(state)
	if err != nil {
		return err
	}
	return c.rdb.Set(ctx, balanceRunwayStateKey(userID), string(data), balanceRunwayStateTTL).Err()
}

func (c *balanceBurnRateCache) TryAcquireLowCooldown(ctx context.Context, userID int64, ttl time.Duration) (bool, error) {
	if c == nil || c.rdb == nil || userID <= 0 {
		return true, nil
	}
	return c.rdb.SetNX(ctx, balanceLowCooldownKey(userID), "1", ttl).Result()
}

func (c *balanceBurnRateCache) LowCooldownRemaining(ctx context.Context, userID int64) (time.Duration, error) {
	if c == nil || c.rdb == nil || userID <= 0 {
		return 0, nil
	}
	ttl, err := c.rdb.TTL(ctx, balanceLowCooldownKey(userID)).Result()
	if err != nil || ttl <= 0 {
		return 0, err
	}
	return ttl, nil
}
