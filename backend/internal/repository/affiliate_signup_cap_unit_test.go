//go:build unit

package repository

import (
	"context"
	"testing"
	"time"

	"entgo.io/ent/dialect"
	entsql "entgo.io/ent/dialect/sql"
	"github.com/DATA-DOG/go-sqlmock"
	dbent "github.com/Wei-Shaw/sub2api/ent"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/stretchr/testify/require"
)

func newMockAffiliateRepo(t *testing.T) (*affiliateRepository, sqlmock.Sqlmock) {
	t.Helper()
	db, mock, err := sqlmock.New()
	require.NoError(t, err)
	t.Cleanup(func() { _ = db.Close() })
	drv := entsql.OpenDB(dialect.Postgres, db)
	client := dbent.NewClient(dbent.Driver(drv))
	return &affiliateRepository{client: client}, mock
}

func expectBindInviterPrelude(mock sqlmock.Sqlmock, inviteeID, inviterID int64) {
	now := time.Now()
	cols := []string{
		"user_id", "aff_code", "aff_code_custom", "aff_rebate_rate_percent",
		"inviter_id", "aff_count", "aff_quota", "aff_frozen_quota", "aff_history_quota",
		"created_at", "updated_at",
	}
	mock.ExpectBegin()
	// ensureUserAffiliateWithClient(inviteeID)
	mock.ExpectQuery(`SELECT user_id, aff_code, aff_code_custom, aff_rebate_rate_percent, inviter_id, aff_count`).
		WithArgs(inviteeID).
		WillReturnRows(sqlmock.NewRows(cols).AddRow(inviteeID, "FRIEND", false, nil, nil, 0, 0.0, 0.0, 0.0, now, now))
	// ensureUserAffiliateWithClient(inviterID)
	mock.ExpectQuery(`SELECT user_id, aff_code, aff_code_custom, aff_rebate_rate_percent, inviter_id, aff_count`).
		WithArgs(inviterID).
		WillReturnRows(sqlmock.NewRows(cols).AddRow(inviterID, "OWNER", false, nil, nil, 20, 20.0, 0.0, 20.0, now, now))
	// Bind inviter
	mock.ExpectExec(`UPDATE user_affiliates SET inviter_id = \$1, updated_at = NOW\(\) WHERE user_id = \$2 AND inviter_id IS NULL`).
		WithArgs(inviterID, inviteeID).
		WillReturnResult(sqlmock.NewResult(0, 1))
	// Row-lock inviter before cap count check
	mock.ExpectExec(`UPDATE user_affiliates SET aff_count = aff_count \+ 1, updated_at = NOW\(\) WHERE user_id = \$1`).
		WithArgs(inviterID).
		WillReturnResult(sqlmock.NewResult(0, 1))
}

func TestBindInviter_SignupInviterLimit_RegularAffiliateAtCap(t *testing.T) {
	repo, mock := newMockAffiliateRepo(t)
	const (
		inviterID int64 = 174
		inviteeID int64 = 2500
	)
	expectBindInviterPrelude(mock, inviteeID, inviterID)

	// Already reached cap of 20 inviter signup rewards -> inviter bonus zeroed, invitee still paid.
	mock.ExpectQuery(`SELECT COUNT\(\*\) FROM user_affiliate_ledger WHERE user_id = \$1 AND action = 'accrue' AND operation_id LIKE 'invite:signup:%:inviter' AND amount > 0`).
		WithArgs(inviterID).
		WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(20))

	// Only invitee receives $1; inviter creditAffiliate is skipped cleanly.
	mock.ExpectExec(`INSERT INTO user_affiliate_ledger`).
		WithArgs(inviteeID, 1.0, inviterID, nil, 0, "invite:signup:2500:invitee").
		WillReturnResult(sqlmock.NewResult(1, 1))
	mock.ExpectExec(`UPDATE user_affiliates SET`).
		WithArgs(1.0, inviteeID, 0).
		WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectCommit()

	bound, err := repo.BindInviter(context.Background(), inviteeID, inviterID, service.AffiliateAccrual{
		Fixed:              service.AffiliateRewardPair{Inviter: 1, Invitee: 1},
		SignupInviterLimit: 20,
	})
	require.NoError(t, err)
	require.True(t, bound)
	require.NoError(t, mock.ExpectationsWereMet())
}

func TestBindInviter_SignupInviterLimit_RegularAffiliateBelowCap(t *testing.T) {
	repo, mock := newMockAffiliateRepo(t)
	const (
		inviterID int64 = 174
		inviteeID int64 = 2501
	)
	expectBindInviterPrelude(mock, inviteeID, inviterID)

	// Below cap (19 < 20) -> both invitee and inviter credited.
	mock.ExpectQuery(`SELECT COUNT\(\*\) FROM user_affiliate_ledger WHERE user_id = \$1 AND action = 'accrue' AND operation_id LIKE 'invite:signup:%:inviter' AND amount > 0`).
		WithArgs(inviterID).
		WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(19))

	mock.ExpectExec(`INSERT INTO user_affiliate_ledger`).
		WithArgs(inviteeID, 1.0, inviterID, nil, 0, "invite:signup:2501:invitee").
		WillReturnResult(sqlmock.NewResult(1, 1))
	mock.ExpectExec(`UPDATE user_affiliates SET`).
		WithArgs(1.0, inviteeID, 0).
		WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectExec(`INSERT INTO user_affiliate_ledger`).
		WithArgs(inviterID, 1.0, inviteeID, nil, 0, "invite:signup:2501:inviter").
		WillReturnResult(sqlmock.NewResult(2, 1))
	mock.ExpectExec(`UPDATE user_affiliates SET`).
		WithArgs(1.0, inviterID, 0).
		WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectCommit()

	bound, err := repo.BindInviter(context.Background(), inviteeID, inviterID, service.AffiliateAccrual{
		Fixed:              service.AffiliateRewardPair{Inviter: 1, Invitee: 1},
		SignupInviterLimit: 20,
	})
	require.NoError(t, err)
	require.True(t, bound)
	require.NoError(t, mock.ExpectationsWereMet())
}

func TestBindInviter_SignupInviterLimit_FestivalScopedAtCap(t *testing.T) {
	repo, mock := newMockAffiliateRepo(t)
	const (
		inviterID int64 = 174
		inviteeID int64 = 2502
	)
	festival := &service.FestivalConfig{
		Key:        "christmas-2026",
		Revision:   "rev-1",
		Enabled:    true,
		DailyCents: 50000,
		TotalCents: 300000,
	}
	expectBindInviterPrelude(mock, inviteeID, inviterID)

	// Festival per-campaign count already at 20 -> inviter capped to 0 cents.
	mock.ExpectQuery(`SELECT COUNT\(\*\) FROM festival_grants WHERE campaign_key = \$1 AND user_id = \$2 AND kind = 'signup' AND amount_cents > 0 AND released_at IS NULL`).
		WithArgs("christmas-2026", inviterID).
		WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(20))

	// festivalInviteAllowed: locks settings + records assist event + checks risk flag
	mock.ExpectExec(`SELECT id FROM settings WHERE key=\$1 FOR UPDATE`).
		WithArgs(service.FestivalSettingKey).
		WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectExec(`INSERT INTO festival_events`).
		WithArgs("christmas-2026", inviterID, inviteeID, "rev-1").
		WillReturnResult(sqlmock.NewResult(1, 1))
	mock.ExpectQuery(`SELECT NOT EXISTS\(SELECT FROM festival_events WHERE campaign_key=\$1 AND user_id=\$2 AND kind='risk'\)`).
		WithArgs("christmas-2026", inviteeID).
		WillReturnRows(sqlmock.NewRows([]string{"allowed"}).AddRow(true))

	// Reserve locks settings row and inserts amount_cents=0, friend_cents=100, total=100.
	mock.ExpectExec(`SELECT id FROM settings WHERE key=\$1 FOR UPDATE`).
		WithArgs(service.FestivalSettingKey).
		WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectExec(`INSERT INTO festival_grants`).
		WithArgs("christmas-2026", "rev-1", "signup", "invite:signup:2502", inviterID, inviteeID, int64(0), int64(100), nil, int64(100), int64(50000)).
		WillReturnResult(sqlmock.NewResult(1, 1))

	// Only invitee credited; inviter skipped.
	mock.ExpectExec(`INSERT INTO user_affiliate_ledger`).
		WithArgs(inviteeID, 1.0, inviterID, nil, 0, "invite:signup:2502:invitee").
		WillReturnResult(sqlmock.NewResult(1, 1))
	mock.ExpectExec(`UPDATE user_affiliates SET`).
		WithArgs(1.0, inviteeID, 0).
		WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectCommit()

	bound, err := repo.BindInviter(context.Background(), inviteeID, inviterID, service.AffiliateAccrual{
		Festival:           festival,
		Fixed:              service.AffiliateRewardPair{Inviter: 1, Invitee: 1},
		SignupInviterLimit: 20,
	})
	require.NoError(t, err)
	require.True(t, bound)
	require.NoError(t, mock.ExpectationsWereMet())
}
