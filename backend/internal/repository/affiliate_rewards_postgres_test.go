package repository

import (
	"context"
	"database/sql"
	"os"
	"testing"
	"time"

	dbent "github.com/Wei-Shaw/sub2api/ent"
	"github.com/Wei-Shaw/sub2api/internal/service"

	"entgo.io/ent/dialect"
	entsql "entgo.io/ent/dialect/sql"
	"github.com/stretchr/testify/require"
)

func TestAffiliateRewardsPostgres(t *testing.T) {
	dsn := os.Getenv("SUB2API_AFFILIATE_REWARDS_TEST_DSN")
	if dsn == "" {
		t.Skip("set SUB2API_AFFILIATE_REWARDS_TEST_DSN to an empty, disposable PostgreSQL database")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 45*time.Second)
	defer cancel()
	db, err := sql.Open("postgres", dsn)
	require.NoError(t, err)
	defer func() { _ = db.Close() }()
	var usersTable sql.NullString
	require.NoError(t, db.QueryRowContext(ctx, "SELECT to_regclass('users')::text").Scan(&usersTable))
	require.False(t, usersTable.Valid, "test requires an empty, disposable database")
	require.NoError(t, ApplyMigrations(ctx, db))

	client := dbent.NewClient(dbent.Driver(entsql.OpenDB(dialect.Postgres, db)))
	repo := newUserRepositoryWithSQL(client, db)

	create := func(email string) int64 {
		u := &service.User{Email: email, PasswordHash: "test", Role: service.RoleUser, Status: service.StatusActive, Concurrency: 1}
		require.NoError(t, repo.CreateWithEmailAliasGuard(ctx, u))
		return u.ID
	}
	inviter, friend := create("invite@example.org"), create("friend@example.org")
	settings := NewSettingRepository(client)
	require.NoError(t, settings.SetMultiple(ctx, map[string]string{
		service.SettingKeyAffiliateEnabled:           "true",
		service.SettingKeyAffiliateRebateRate:        "0",
		service.SettingKeyAffiliateRebateFreezeHours: "1",
		service.SettingKeyAffiliateFixedRewards:      `{"signup":{"inviter":1,"invitee":2},"recharge":{"inviter":3,"invitee":4},"min_recharge":10}`,
	}))
	affiliates := NewAffiliateRepository(client, db)
	svc := service.NewAffiliateService(affiliates, service.NewSettingService(settings, nil), nil, nil)
	detail, err := svc.GetAffiliateDetail(ctx, inviter)
	require.NoError(t, err)
	require.Equal(t, 4.0, detail.FixedRewards.Recharge.Invitee)
	require.ErrorIs(t, svc.BindInviterByCode(ctx, inviter, detail.AffCode), service.ErrAffiliateCodeInvalid)
	for range 2 {
		require.NoError(t, svc.BindInviterByCode(ctx, friend, detail.AffCode))
	}
	check := func(id int64, balance, frozen float64) {
		s, err := svc.GetAffiliateDetail(ctx, id)
		require.NoError(t, err)
		require.Equal(t, balance, s.AffQuota)
		require.Equal(t, frozen, s.AffFrozenQuota)
		require.Equal(t, balance+frozen, s.AffHistoryQuota)
	}
	check(inviter, 0, 1)
	check(friend, 0, 2)
	require.NoError(t, settings.Set(ctx, service.SettingKeyAffiliateRebateFreezeHours, "0"))
	order := func(code string) int64 {
		var id int64
		require.NoError(t, db.QueryRowContext(ctx, `INSERT INTO payment_orders(user_id,amount,pay_amount,recharge_code,out_trade_no,expires_at) VALUES($1,10,10,$2,$2,NOW()) RETURNING id`, friend, code).Scan(&id))
		return id
	}
	// Failed transactions must not consume the first reward.
	first, second := order("invite-one"), order("invite-two")
	tx, err := client.Tx(ctx)
	require.NoError(t, err)
	amount, err := svc.AccrueInviteRebateForOrder(dbent.NewTxContext(ctx, tx), friend, 10, &first, true)
	require.NoError(t, err)
	require.Equal(t, 7.0, amount)
	require.NoError(t, tx.Rollback())
	check(friend, 0, 2)
	type outcome struct {
		total float64
		err   error
	}
	settled := make(chan outcome, 4)
	for _, id := range []int64{first, second, first, second} {
		go func() {
			total, err := svc.AccrueInviteRebateForOrder(ctx, friend, 10, &id, true)
			settled <- outcome{total, err}
		}()
	}
	var paid float64
	for range 4 {
		result := <-settled
		require.NoError(t, result.err)
		paid += result.total
	}
	require.Equal(t, 7.0, paid)
	check(inviter, 3, 1)
	check(friend, 4, 2)
	require.NoError(t, settings.SetMultiple(ctx, map[string]string{
		service.SettingKeyAffiliateFixedRewards:        `{"recharge":{"inviter":3,"invitee":4},"min_recharge":10,"every_recharge":true}`,
		service.SettingKeyAffiliateRebateRate:          "10",
		service.SettingKeyAffiliateRebatePerInviteeCap: "7.5",
	}))
	third := order("invite-three")
	for _, expected := range []float64{7.5, 0} {
		amount, err = svc.AccrueInviteRebateForOrder(ctx, friend, 10, &third, true)
		require.NoError(t, err)
		require.Equal(t, expected, amount)
	}
	check(inviter, 6.5, 1)
	check(friend, 8, 2)
	rows, total, err := affiliates.ListAffiliateRebateRecords(ctx, service.AffiliateRecordFilter{Page: 1, PageSize: 20})
	require.NoError(t, err)
	require.EqualValues(t, 7, total)
	counts := map[string]int{}
	for _, row := range rows {
		require.Equal(t, inviter, row.InviterID)
		require.NotNil(t, row.InviteeID)
		require.Equal(t, friend, *row.InviteeID)
		counts[row.RewardKind+"/"+row.Recipient]++
	}
	require.Equal(t, map[string]int{"signup/inviter": 1, "signup/invitee": 1, "recharge/inviter": 2, "recharge/invitee": 2, "rate/inviter": 1}, counts)
	overview, err := affiliates.GetAffiliateUserOverview(ctx, friend)
	require.NoError(t, err)
	require.Zero(t, overview.RebatedInviteeCount)
	detail, err = svc.GetAffiliateDetail(ctx, inviter)
	require.NoError(t, err)
	require.Len(t, detail.Invitees, 1)
	require.Equal(t, 7.5, detail.Invitees[0].TotalRebate)

	// A capped inviter must not prevent the friend from getting an award.
	fourth := order("invite-four")
	amount, err = svc.AccrueInviteRebateForOrder(ctx, friend, 10, &fourth, true)
	require.NoError(t, err)
	require.Equal(t, 4.0, amount)
	check(inviter, 6.5, 1)
	check(friend, 12, 2)
	// Transferring rewards must never trigger another top-up award.
	transferred, _, err := svc.TransferAffiliateQuota(ctx, friend)
	require.NoError(t, err)
	require.Equal(t, 12.0, transferred)
	_, _, err = svc.TransferAffiliateQuota(ctx, friend)
	require.ErrorIs(t, err, service.ErrAffiliateQuotaEmpty)
	_, err = db.ExecContext(ctx, "UPDATE user_affiliate_ledger SET frozen_until=NOW()-INTERVAL '1 second' WHERE user_id=$1 AND frozen_until IS NOT NULL", friend)
	require.NoError(t, err)
	thawed, err := svc.GetAffiliateDetail(ctx, friend)
	require.NoError(t, err)
	require.Equal(t, 2.0, thawed.AffQuota)
	require.Zero(t, thawed.AffFrozenQuota)
	require.Equal(t, 14.0, thawed.AffHistoryQuota)
	check(inviter, 6.5, 1)
}
