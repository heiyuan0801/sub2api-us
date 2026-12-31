package repository

import (
	"context"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/service"
)

const mobileBillingQuery = `SELECT id, CASE WHEN request_id LIKE 'client:%' THEN request_id ELSE '' END,
	COALESCE(NULLIF(requested_model, ''), model),
	input_tokens, output_tokens, cache_read_tokens, cache_creation_tokens,
	total_cost, actual_cost, rate_multiplier, cache_read_cost, cache_creation_cost,
	billing_type, billing_mode, created_at
	FROM usage_logs
	WHERE user_id = $1 AND created_at >= $2
	ORDER BY created_at DESC, id DESC
	LIMIT $3 OFFSET $4`

func (r *usageLogRepository) ListMobileBillingRecords(ctx context.Context, userID int64, since time.Time, page, pageSize int) ([]*service.UsageLog, bool, error) {
	rows, err := r.sql.QueryContext(ctx, mobileBillingQuery, userID, since, pageSize+1, (page-1)*pageSize)
	if err != nil {
		return nil, false, err
	}
	defer func() { _ = rows.Close() }()
	records := make([]*service.UsageLog, 0, pageSize)
	for rows.Next() {
		if len(records) == pageSize {
			return records, true, nil
		}
		row := &service.UsageLog{UserID: userID}
		err = rows.Scan(&row.ID, &row.RequestID, &row.Model,
			&row.InputTokens, &row.OutputTokens, &row.CacheReadTokens, &row.CacheCreationTokens,
			&row.TotalCost, &row.ActualCost, &row.RateMultiplier, &row.CacheReadCost, &row.CacheCreationCost,
			&row.BillingType, &row.BillingMode, &row.CreatedAt)
		if err != nil {
			return nil, false, err
		}
		records = append(records, row)
	}
	return records, false, rows.Err()
}
