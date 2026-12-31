package service

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"log/slog"
	"sync"
	"time"
)

type AutoPaymentLockCache interface {
	TryAcquirePaymentLock(ctx context.Context, key, token string, ttl time.Duration) (bool, error)
	ReleasePaymentLock(ctx context.Context, key, token string) error
}

func acquireAutoPaymentLock(ctx context.Context, cache AutoPaymentLockCache, local *sync.Map, id int64, key string, ttl time.Duration) (func(), bool) {
	if cache == nil {
		value, _ := local.LoadOrStore(id, &sync.Mutex{})
		mu, ok := value.(*sync.Mutex)
		if !ok || !mu.TryLock() {
			return func() {}, false
		}
		return mu.Unlock, true
	}
	var tokenBytes [16]byte
	_, _ = rand.Read(tokenBytes[:])
	token := hex.EncodeToString(tokenBytes[:])
	acquired, err := cache.TryAcquirePaymentLock(ctx, key, token, ttl)
	if err != nil {
		slog.Warn("auto payment lock unavailable, skipping trigger", "error", err)
		return func() {}, false
	}
	if !acquired {
		return func() {}, false
	}
	return func() {
		unlockCtx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
		defer cancel()
		if err := cache.ReleasePaymentLock(unlockCtx, key, token); err != nil {
			slog.Warn("auto payment lock release failed", "error", err)
		}
	}, true
}
