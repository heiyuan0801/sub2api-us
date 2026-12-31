package service

import (
	"context"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/hex"
	"errors"
	"time"

	entsql "entgo.io/ent/dialect/sql"
	dbent "github.com/Wei-Shaw/sub2api/ent"
	"github.com/Wei-Shaw/sub2api/internal/mobileauth"
)

type DeletionReceipt struct {
	RequestID       string    `json:"request_id"`
	Status          string    `json:"status"`
	ScheduledAt     time.Time `json:"scheduled_at"`
	CompletedAt     time.Time `json:"completed_at"`
	RetentionNotice string    `json:"retention_notice"`
	Manual          bool      `json:"manual_apple_revocation_required"`
	StatusToken     string    `json:"status_token,omitempty"`
}

type mobileDeletion struct {
	receipt DeletionReceipt
	key     string
	version int64
	cipher  string
}

func receiptHash(secret string) string {
	sum := sha256.Sum256([]byte(secret))
	return hex.EncodeToString(sum[:])
}

func (m *mobileDeletion) save(ctx context.Context, db *dbent.Client, userID int64, now time.Time) error {
	bound, cipher, err := readAppleToken(ctx, db, userID)
	if err != nil {
		return err
	}
	m.cipher = cipher
	r := &m.receipt
	r.ScheduledAt = now
	r.CompletedAt = now
	r.Manual = bound
	var result entsql.Result
	return db.Driver().Exec(ctx, `INSERT INTO account_deletion_requests
 (request_id,user_id,idempotency_key,status,manual_apple_revocation_required,retention_notice,status_token_hash,created_at,completed_at)
 VALUES($1,$2,$3,$4,$5,$6,$7,$8,$9)`,
		[]any{r.RequestID, userID, m.key, r.Status, r.Manual, r.RetentionNotice, receiptHash(r.StatusToken), now, now}, &result)
}

func (s *GDPRService) lookupReceipt(ctx context.Context, where string, args []any, secret string) (*DeletionReceipt, error) {
	if s == nil || s.entClient == nil {
		return nil, ErrServiceUnavailable
	}
	var rows entsql.Rows
	if err := s.entClient.Driver().Query(ctx, `SELECT request_id,status,created_at,completed_at,retention_notice,manual_apple_revocation_required,status_token_hash FROM account_deletion_requests WHERE `+where, args, &rows); err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	if !rows.Next() {
		return nil, rows.Err()
	}
	var r DeletionReceipt
	var hash string
	if err := rows.Scan(&r.RequestID, &r.Status, &r.ScheduledAt, &r.CompletedAt, &r.RetentionNotice, &r.Manual, &hash); err != nil {
		return nil, err
	}
	if secret != "" && (subtle.ConstantTimeCompare([]byte(receiptHash(secret)), []byte(hash)) != 1 || time.Since(r.CompletedAt) > 24*time.Hour) {
		return nil, nil
	}
	return &r, nil
}

func (s *GDPRService) ReceiptForRequest(ctx context.Context, id int64, key string) (*DeletionReceipt, error) {
	return s.lookupReceipt(ctx, "user_id=$1 AND idempotency_key=$2", []any{id, key}, "")
}

func (s *GDPRService) ReceiptByToken(ctx context.Context, id, secret string) (*DeletionReceipt, error) {
	if len(id) != 32 || len(secret) != 64 {
		return nil, nil
	}
	return s.lookupReceipt(ctx, "request_id=$1", []any{id}, secret)
}

type MobileDeletionCleanup struct {
	Store            *mobileauth.Store
	Apple            *MobileApple
	RemovePushTokens func(context.Context, int64) error
}

func (s *GDPRService) DeleteAccountByReauth(ctx context.Context, proof mobileauth.Action, key string, cleanup MobileDeletionCleanup) (*DeletionReceipt, error) {
	if proof.Purpose != mobileauth.DeleteConfirm || proof.SessionID == "" || proof.UserID <= 0 || key == "" {
		return nil, errors.New("invalid proof")
	}
	if existing, err := s.ReceiptForRequest(ctx, proof.UserID, key); err != nil || existing != nil {
		return existing, err
	}
	id, err := randomHexString(16)
	if err != nil {
		return nil, err
	}
	secret, err := randomHexString(32)
	if err != nil {
		return nil, err
	}
	record := &mobileDeletion{key: key, version: proof.TokenVersion, receipt: DeletionReceipt{
		RequestID: id, Status: "completed", StatusToken: secret, RetentionNotice: MobileRetentionNotice,
	}}
	if err := s.deleteAccount(ctx, proof.UserID, GDPRDeleteAccountRequest{}, record); err != nil {
		if existing, e := s.ReceiptForRequest(ctx, proof.UserID, key); e == nil && existing != nil {
			return existing, nil
		}
		return nil, err
	}
	post, cancel := context.WithTimeout(context.WithoutCancel(ctx), 16*time.Second)
	defer cancel()
	if cleanup.Store != nil {
		_ = cleanup.Store.RevokeAllForUser(post, proof.UserID)
	}
	if cleanup.RemovePushTokens != nil {
		_ = cleanup.RemovePushTokens(post, proof.UserID)
	}
	if record.receipt.Manual && record.cipher != "" && cleanup.Apple.revoke(post, record.cipher) == nil {
		var result entsql.Result
		if s.entClient.Driver().Exec(post, "UPDATE account_deletion_requests SET manual_apple_revocation_required=false WHERE request_id=$1", []any{id}, &result) == nil {
			record.receipt.Manual = false
		}
	}
	return &record.receipt, nil
}
