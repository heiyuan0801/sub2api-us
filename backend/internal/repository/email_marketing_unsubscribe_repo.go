package repository

import (
	"context"
	"database/sql"
	"strings"

	"github.com/Wei-Shaw/sub2api/internal/service"
)

type emailMarketingUnsubscribeRepository struct {
	db *sql.DB
}

// NewEmailMarketingUnsubscribeRepository constructs a Postgres-backed marketing unsubscribe repository.
func NewEmailMarketingUnsubscribeRepository(db *sql.DB) service.MarketingUnsubscribeRepository {
	return &emailMarketingUnsubscribeRepository{db: db}
}

func (r *emailMarketingUnsubscribeRepository) ListUnsubscribedEmails(ctx context.Context) (map[string]struct{}, error) {
	if r == nil || r.db == nil {
		return map[string]struct{}{}, nil
	}
	rows, err := r.db.QueryContext(ctx, `SELECT email FROM email_marketing_unsubscribes`)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()

	result := make(map[string]struct{})
	for rows.Next() {
		var email string
		if err := rows.Scan(&email); err != nil {
			return nil, err
		}
		if normalized := strings.ToLower(strings.TrimSpace(email)); normalized != "" {
			result[normalized] = struct{}{}
		}
	}
	return result, rows.Err()
}

func (r *emailMarketingUnsubscribeRepository) Unsubscribe(ctx context.Context, email, reason string) error {
	if r == nil || r.db == nil {
		return nil
	}
	normalized := strings.ToLower(strings.TrimSpace(email))
	if normalized == "" {
		return nil
	}
	_, err := r.db.ExecContext(ctx, `
		INSERT INTO email_marketing_unsubscribes (email, reason, unsubscribed_at)
		VALUES ($1, $2, NOW())
		ON CONFLICT (email) DO UPDATE
		SET reason = CASE WHEN EXCLUDED.reason <> '' THEN EXCLUDED.reason ELSE email_marketing_unsubscribes.reason END,
		    unsubscribed_at = NOW()
	`, normalized, strings.TrimSpace(reason))
	return err
}

func (r *emailMarketingUnsubscribeRepository) Count(ctx context.Context) (int64, error) {
	if r == nil || r.db == nil {
		return 0, nil
	}
	var count int64
	if err := r.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM email_marketing_unsubscribes`).Scan(&count); err != nil {
		return 0, err
	}
	return count, nil
}
