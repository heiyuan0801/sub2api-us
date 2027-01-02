package repository

import (
	"context"
	"testing"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/alicebob/miniredis/v2"
	"github.com/redis/go-redis/v9"
	"github.com/stretchr/testify/require"
)

func TestGatewayCacheVideoRelayPendingIndexAndBilledStatus(t *testing.T) {
	redisServer := miniredis.RunT(t)
	client := redis.NewClient(&redis.Options{Addr: redisServer.Addr()})
	rawCache := NewGatewayCache(client)
	idx, ok := rawCache.(service.VideoRelayPendingIndexCache)
	require.True(t, ok)

	ctx := context.Background()
	key := "10:20:video:task-1"
	now := time.Now().UTC().Truncate(time.Millisecond)

	// Unclaimed initially.
	billed, err := idx.IsGrokVideoBilled(ctx, key)
	require.NoError(t, err)
	require.False(t, billed)

	// Enqueue task due in the future -> not listed yet.
	payload := []byte(`{"task_key":"video:task-1","user_id":10,"api_key_id":20}`)
	require.NoError(t, idx.UpsertVideoRelayReconcileTask(ctx, key, payload, now.Add(30*time.Second), time.Hour))

	due, err := idx.ListDueVideoRelayReconcileTasks(ctx, now, 10)
	require.NoError(t, err)
	require.Empty(t, due)

	// Expedite to due now -> appears in due list and payload matches.
	require.NoError(t, idx.UpsertVideoRelayReconcileTask(ctx, key, payload, now.Add(-time.Second), time.Hour))
	due, err = idx.ListDueVideoRelayReconcileTasks(ctx, now, 10)
	require.NoError(t, err)
	require.Equal(t, []string{key}, due)

	loaded, err := idx.GetVideoRelayReconcileTask(ctx, key)
	require.NoError(t, err)
	require.Equal(t, payload, loaded)

	// Claiming marks IsGrokVideoBilled = true; releasing resets to false.
	claimed, err := rawCache.ClaimGrokVideoBilled(ctx, key, time.Hour)
	require.NoError(t, err)
	require.True(t, claimed)
	billed, err = idx.IsGrokVideoBilled(ctx, key)
	require.NoError(t, err)
	require.True(t, billed)

	require.NoError(t, rawCache.ReleaseGrokVideoBilled(ctx, key))
	billed, err = idx.IsGrokVideoBilled(ctx, key)
	require.NoError(t, err)
	require.False(t, billed)

	// Removal deletes both ZSET index and payload key.
	require.NoError(t, idx.RemoveVideoRelayReconcileTask(ctx, key))
	due, err = idx.ListDueVideoRelayReconcileTasks(ctx, now.Add(time.Hour), 10)
	require.NoError(t, err)
	require.Empty(t, due)
	loaded, err = idx.GetVideoRelayReconcileTask(ctx, key)
	require.NoError(t, err)
	require.Nil(t, loaded)
}
