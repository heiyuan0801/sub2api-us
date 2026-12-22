package repository

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/clusterops"
	"github.com/Wei-Shaw/sub2api/internal/config"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/redis/go-redis/v9"
)

type durableImageTaskStore struct {
	db             *sql.DB
	rdb            *redis.Client
	node, instance string
	legacy         service.ImageTaskStore
}

func ProvideImageTaskStore(rdb *redis.Client, db *sql.DB, cfg *config.Config, m *clusterops.Manager) service.ImageTaskStore {
	legacy := NewImageTaskStore(rdb)
	if !cfg.Cluster.HAEnabled {
		return legacy
	}
	return &durableImageTaskStore{db: db, rdb: rdb, node: cfg.Cluster.NodeID, instance: m.InstanceID(), legacy: legacy}
}
func (s *durableImageTaskStore) CompareAndSwap(ctx context.Context, before, after *service.ImageTaskRecord, ttl time.Duration) (bool, error) {
	if before == nil || after == nil || before.ID != after.ID || before.UserID != after.UserID || before.APIKeyID != after.APIKeyID || before.Status != service.ImageTaskStatusProcessing {
		return false, service.ErrImageTaskUnavailable
	}
	oldRaw, err := json.Marshal(before)
	if err != nil {
		return false, err
	}
	nextRaw, err := json.Marshal(after)
	if err != nil {
		return false, err
	}
	var nextExpiresAt any
	if ttl > 0 {
		exp := time.Now().Add(ttl)
		if after.ExpiresAt > 0 {
			exp = time.Unix(after.ExpiresAt, 0)
		}
		nextExpiresAt = exp
	}
	r, err := s.db.ExecContext(ctx, `UPDATE cluster_image_tasks
SET status=$4,
    payload=$5::jsonb || CASE WHEN payload ? '_cluster_attempt_id' THEN jsonb_build_object('_cluster_attempt_id', payload->>'_cluster_attempt_id') ELSE '{}'::jsonb END,
    expires_at=COALESCE($6, expires_at),
    updated_at=NOW()
WHERE task_id=$1
  AND instance_id=$2
  AND status='processing'
  AND expires_at>NOW()
  AND (payload - '_cluster_attempt_id') = $3::jsonb`, before.ID, s.instance, oldRaw, after.Status, nextRaw, nextExpiresAt)
	if err != nil {
		return false, err
	}
	count, err := r.RowsAffected()
	if err != nil {
		return false, err
	}
	if count == 1 {
		return true, nil
	}
	var exists bool
	if err := s.db.QueryRowContext(ctx, `SELECT EXISTS(SELECT 1 FROM cluster_image_tasks WHERE task_id=$1 AND expires_at>NOW())`, before.ID).Scan(&exists); err != nil {
		return false, err
	}
	if exists {
		return false, nil
	}
	if s.rdb != nil && s.legacy != nil {
		return s.legacy.CompareAndSwap(ctx, before, after, ttl)
	}
	return false, service.ErrImageTaskNotFound
}
func (s *durableImageTaskStore) Save(ctx context.Context, t *service.ImageTaskRecord, _ time.Duration) error {
	raw, err := json.Marshal(t)
	if err != nil {
		return err
	}
	r, err := s.db.ExecContext(ctx, `INSERT INTO cluster_image_tasks(task_id,node_id,instance_id,status,payload,expires_at) VALUES($1,$2,$3,$4,$5::jsonb || jsonb_build_object('_cluster_attempt_id',$7::text),$6) ON CONFLICT(task_id) DO UPDATE SET status=EXCLUDED.status,payload=EXCLUDED.payload || jsonb_build_object('_cluster_attempt_id',cluster_image_tasks.payload->>'_cluster_attempt_id'),expires_at=EXCLUDED.expires_at,updated_at=NOW() WHERE cluster_image_tasks.instance_id=EXCLUDED.instance_id AND cluster_image_tasks.status='processing'`, t.ID, s.node, s.instance, t.Status, raw, time.Unix(t.ExpiresAt, 0), clusterops.AttemptID(ctx))
	if err != nil {
		return err
	}
	count, err := r.RowsAffected()
	if err != nil {
		return err
	}
	if count != 1 {
		return service.ErrImageTaskUnavailable
	}
	return nil
}
func (s *durableImageTaskStore) Get(ctx context.Context, id string) (*service.ImageTaskRecord, error) {
	var raw []byte
	err := s.db.QueryRowContext(ctx, `SELECT payload FROM cluster_image_tasks WHERE task_id=$1 AND expires_at>NOW()`, id).Scan(&raw)
	if errors.Is(err, sql.ErrNoRows) {
		return s.legacy.Get(ctx, id)
	}
	if err != nil {
		return nil, err
	}
	var t service.ImageTaskRecord
	if err = json.Unmarshal(raw, &t); err != nil {
		return nil, err
	}
	return &t, nil
}
