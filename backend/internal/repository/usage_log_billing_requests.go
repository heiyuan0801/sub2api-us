package repository

import (
	"context"

	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/lib/pq"
)

func (r *usageLogRepository) ListByAPIKeyAndRequestIDs(ctx context.Context, userID, apiKeyID int64, requestIDs []string) ([]*service.UsageLog, error) {
	const query = `SELECT request_id, COALESCE(NULLIF(requested_model, ''), model),
		input_tokens, output_tokens, cache_creation_tokens, cache_read_tokens,
		input_cost, output_cost, cache_creation_cost, cache_read_cost,
		total_cost, actual_cost, rate_multiplier, billing_type, billing_mode, created_at
		FROM usage_logs
		WHERE request_id = ANY($1) AND api_key_id = $2 AND user_id = $3`
	rows, err := r.sql.QueryContext(ctx, query, pq.Array(requestIDs), apiKeyID, userID)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	items := make([]*service.UsageLog, 0, len(requestIDs))
	for rows.Next() {
		row := &service.UsageLog{UserID: userID, APIKeyID: apiKeyID}
		if err := rows.Scan(&row.RequestID, &row.Model, &row.InputTokens, &row.OutputTokens, &row.CacheCreationTokens, &row.CacheReadTokens,
			&row.InputCost, &row.OutputCost, &row.CacheCreationCost, &row.CacheReadCost, &row.TotalCost, &row.ActualCost,
			&row.RateMultiplier, &row.BillingType, &row.BillingMode, &row.CreatedAt); err != nil {
			return nil, err
		}
		items = append(items, row)
	}
	return items, rows.Err()
}
