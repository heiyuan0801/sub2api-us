package repository

import (
	"context"
	"regexp"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/stretchr/testify/require"
)

func TestMobileBillingRecordsQuery(t *testing.T) {
	db, mock := newSQLMock(t)
	repo := newUsageLogRepositoryWithSQL(nil, db)
	require.Contains(t, mobileBillingQuery, "WHERE user_id = $1 AND created_at >= $2")
	require.Contains(t, mobileBillingQuery, "ORDER BY created_at DESC, id DESC")
	require.Contains(t, mobileBillingQuery, "COALESCE(NULLIF(requested_model, ''), model)")
	require.Contains(t, mobileBillingQuery, "LIMIT $3 OFFSET $4")
	require.NotRegexp(t, "upstream|account_|channel_|api_key|ip_address|user_agent|model_mapping_chain", mobileBillingQuery)
	since := time.Now().UTC()
	for _, n := range []int{0, 1, 2} {
		rows := sqlmock.NewRows([]string{"id", "request_id", "model", "input_tokens", "output_tokens", "cache_read_tokens", "cache_creation_tokens", "total_cost", "actual_cost", "rate_multiplier", "cache_read_cost", "cache_creation_cost", "billing_type", "billing_mode", "created_at"})
		for i := 0; i < n; i++ {
			rows.AddRow(3-i, "client:00000001", "visible", 2, 3, 4, 5, 1.22, .61, .5, .009, .008, 0, nil, since)
		}
		mock.ExpectQuery(regexp.QuoteMeta(mobileBillingQuery)).WithArgs(int64(42), since, 2, 2).WillReturnRows(rows).RowsWillBeClosed()
		bills, more, err := repo.ListMobileBillingRecords(context.Background(), 42, since, 3, 1)
		require.NoError(t, err)
		require.Equal(t, n > 1, more)
		if n == 0 {
			require.Empty(t, bills)
			continue
		}
		require.Len(t, bills, 1)
		require.Equal(t, int64(42), bills[0].UserID)
		require.Equal(t, .61, bills[0].ActualCost)
		require.Equal(t, 4, bills[0].CacheReadTokens)
	}
	require.NoError(t, mock.ExpectationsWereMet())
}
