//go:build unit

package repository

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/stretchr/testify/require"
)

func TestBillingRequestsSQLScope(t *testing.T) {
	db, mock := newSQLMock(t)
	repo := newUsageLogRepositoryWithSQL(nil, db)
	const query = `(?s)SELECT request_id, COALESCE\(NULLIF\(requested_model, ''\), model\).* FROM usage_logs WHERE request_id = ANY\(\$1\) AND api_key_id = \$2 AND user_id = \$3`
	now := time.Now().UTC()
	mock.ExpectQuery(query).WithArgs(`{"client:00000001","client:00000002"}`, int64(31), int64(45)).WillReturnRows(
		sqlmock.NewRows([]string{"request_id", "model", "input_tokens", "output_tokens", "cache_creation_tokens", "cache_read_tokens", "input_cost", "output_cost", "cache_creation_cost", "cache_read_cost", "total_cost", "actual_cost", "rate_multiplier", "billing_type", "billing_mode", "created_at"}).
			AddRow("client:00000002", "model", 1, 2, 3, 4, .1, .2, .3, .4, 1, .5, .5, 0, nil, now))
	rows, err := repo.ListByAPIKeyAndRequestIDs(context.Background(), 45, 31, []string{"client:00000001", "client:00000002"})
	require.NoError(t, err)
	require.Len(t, rows, 1)
	require.Equal(t, "client:00000002", rows[0].RequestID)
	require.Equal(t, int64(31), rows[0].APIKeyID)
	require.Equal(t, int64(45), rows[0].UserID)
	require.Equal(t, .4, rows[0].CacheReadCost)
	require.Equal(t, .5, rows[0].ActualCost)
	require.Equal(t, now, rows[0].CreatedAt)
	require.Nil(t, rows[0].BillingMode)
	mock.ExpectQuery(query).WillReturnError(errors.New("unavailable"))
	_, err = repo.ListByAPIKeyAndRequestIDs(context.Background(), 45, 31, []string{"client:00000002"})
	require.Error(t, err)
	require.NoError(t, mock.ExpectationsWereMet())
}
