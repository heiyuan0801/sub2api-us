//go:build unit

package repository

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"os"
	"testing"
	"time"

	"entgo.io/ent/dialect"
	entsql "entgo.io/ent/dialect/sql"
	dbent "github.com/Wei-Shaw/sub2api/ent"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/google/uuid"
	"github.com/stretchr/testify/require"
)

func TestFestivalBudgetAndLifecycle(t *testing.T) {
	dsn := os.Getenv("SUB2API_REWARD_TEST_DSN")
	if dsn == "" {
		t.Skip("requires isolated sub2api_reward_test")
	}
	ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
	defer cancel()
	db, err := sql.Open("postgres", dsn)
	require.NoError(t, err)
	defer db.Close()
	var name string
	require.NoError(t, db.QueryRow("SELECT current_database()").Scan(&name))
	require.Equal(t, "sub2api_reward_test", name)
	require.NoError(t, ApplyMigrations(ctx, db))
	repo := NewRewardActivityRepository(db)
	daily, err := repo.GetConfig(ctx)
	require.NoError(t, err)
	defer repo.SaveConfig(ctx, daily)
	daily.CheckIn.Enabled = true
	require.NoError(t, repo.SaveConfig(ctx, daily))
	initial, err := repo.Festival(ctx, -1)
	require.NoError(t, err)
	require.Empty(t, initial.Config.Revision)
	c := initial.Config
	require.False(t, c.Enabled)
	require.NoError(t, c.Validate())
	c.Key = uuid.NewString()
	c.Enabled = true
	c.Ops = service.DefaultFestivalOptions()
	c.StartsAt = time.Now().Add(-time.Hour)
	c.EndsAt = time.Now().Add(time.Hour)
	c.Invite = false
	c.DailyCents = 10
	c.TotalCents = 10
	c.Ops.Shop = nil
	c.Activities.CheckIn.MaxRewardCents = 10
	c.Activities.CheckIn.MinRewardCents = 10
	c.Activities.Wheel.Enabled = false
	require.NoError(t, c.Validate())
	require.NoError(t, repo.SaveFestival(ctx, c))
	defer db.Exec("DELETE FROM settings WHERE key=$1", service.FestivalSettingKey)
	defer db.Exec("DELETE FROM festival_grants WHERE campaign_key=$1", c.Key)
	require.ErrorIs(t, repo.SaveFestival(ctx, c), service.ErrFestivalChanged)
	v, err := repo.Festival(ctx, -1)
	require.NoError(t, err)
	claimCtx := service.WithFestivalRevision(ctx, v.Config.Revision)
	type result struct {
		id  int64
		req uuid.UUID
		err error
	}
	ch := make(chan result, 2)
	var users []int64
	billing := NewUsageBillingRepository(nil, db)
	for i := 0; i < 2; i++ {
		var uid, kid int64
		require.NoError(t, db.QueryRow("INSERT INTO users(email,password_hash,balance) VALUES ($1,'fixture',10) RETURNING id", uuid.NewString()+"@example.test").Scan(&uid))
		defer db.Exec("DELETE FROM users WHERE id=$1", uid)
		require.NoError(t, db.QueryRow("INSERT INTO api_keys(user_id,key,name) VALUES ($1,$2,'test') RETURNING id", uid, uuid.NewString()).Scan(&kid))
		cmd := &service.UsageBillingCommand{RequestID: uuid.NewString(), UserID: uid, APIKeyID: kid, BalanceCost: 2}
		for j := 0; j < 2; j++ {
			_, err = billing.Apply(ctx, cmd)
			require.NoError(t, err)
		}
		st, err := repo.Status(ctx, uid)
		require.NoError(t, err)
		require.EqualValues(t, 200, st.SpentCents)
		users = append(users, uid)
	}
	for _, id := range users {
		go func(uid int64) {
			req := uuid.New()
			_, err := repo.Claim(claimCtx, uid, service.RewardCheckIn, req)
			ch <- result{uid, req, err}
		}(id)
	}
	winner, other := <-ch, <-ch
	if winner.err != nil {
		winner, other = other, winner
	}
	require.NoError(t, winner.err)
	require.ErrorIs(t, other.err, service.ErrFestivalBudget)
	_, err = repo.Claim(claimCtx, winner.id, service.RewardCheckIn, winner.req)
	require.NoError(t, err)
	_, err = repo.Claim(claimCtx, winner.id, service.RewardCheckIn, uuid.New())
	require.ErrorIs(t, err, service.ErrRewardAlreadyCheckedIn)
	v, err = repo.Festival(ctx, winner.id)
	require.NoError(t, err)
	require.True(t, v.Exhausted)
	require.EqualValues(t, 10, v.Stats.Earned)
	require.Len(t, v.Stats.Entries, 1)
	v.Config.EndsAt = time.Now().Add(-time.Second)
	require.NoError(t, repo.SaveFestival(ctx, v.Config))
	_, err = repo.Claim(claimCtx, other.id, service.RewardCheckIn, uuid.New())
	require.ErrorIs(t, err, service.ErrFestivalChanged)
	st, err := repo.Status(ctx, winner.id)
	require.NoError(t, err)
	require.Equal(t, daily, st.Config)
	require.False(t, st.CheckedIn)
	require.Zero(t, st.SpentCents)
}

func TestFestivalInvitesAndPaymentReservations(t *testing.T) {
	dsn := os.Getenv("SUB2API_REWARD_TEST_DSN")
	if dsn == "" {
		t.Skip("requires isolated sub2api_reward_test")
	}
	ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
	defer cancel()
	db, err := sql.Open("postgres", dsn)
	require.NoError(t, err)
	defer db.Close()
	var name string
	require.NoError(t, db.QueryRow("SELECT current_database()").Scan(&name))
	require.Equal(t, "sub2api_reward_test", name)
	require.NoError(t, ApplyMigrations(ctx, db))
	client := dbent.NewClient(dbent.Driver(entsql.OpenDB(dialect.Postgres, db)))
	settings := NewSettingRepository(client)
	require.NoError(t, settings.SetMultiple(ctx, map[string]string{
		service.SettingKeyAffiliateEnabled: "true", service.SettingKeyAffiliateRebateRate: "10",
	}))
	defer db.Exec("DELETE FROM settings WHERE key IN ($1,$2)", service.SettingKeyAffiliateEnabled, service.SettingKeyAffiliateRebateRate)
	repo := NewRewardActivityRepository(db)
	c := service.ChristmasPreset()
	c.Key = uuid.NewString()
	c.Enabled = true
	c.Ops = service.DefaultFestivalOptions()
	c.StartsAt = time.Now().Add(-time.Hour)
	c.EndsAt = time.Now().Add(time.Hour)
	require.NoError(t, repo.SaveFestival(ctx, c))
	defer db.Exec("DELETE FROM settings WHERE key=$1", service.FestivalSettingKey)
	defer db.Exec("DELETE FROM festival_grants WHERE campaign_key=$1", c.Key)
	svc := service.NewAffiliateService(NewAffiliateRepository(client, db), service.NewSettingService(settings, nil), nil, nil)
	var owner, friend int64
	for _, uid := range []*int64{&owner, &friend} {
		require.NoError(t, db.QueryRow("INSERT INTO users(email,password_hash,balance) VALUES ($1,'fixture',0) RETURNING id", uuid.NewString()+"@example.test").Scan(uid))
		defer db.Exec("DELETE FROM users WHERE id=$1", *uid)
	}
	detail, err := svc.GetAffiliateDetail(ctx, owner)
	require.NoError(t, err)
	require.Zero(t, detail.EffectiveRebateRatePercent)
	for range 2 {
		require.NoError(t, svc.BindInviterByCode(ctx, friend, detail.AffCode))
	}
	var id int64
	require.NoError(t, db.QueryRow("INSERT INTO payment_orders(user_id,amount,pay_amount,recharge_code,out_trade_no,expires_at) VALUES($1,10.5,10,$2,$2,NOW()) RETURNING id", friend, uuid.NewString()).Scan(&id))
	defer db.Exec("DELETE FROM payment_orders WHERE id=$1", id)
	v, err := repo.Festival(ctx, friend)
	require.NoError(t, err)
	require.EqualValues(t, 100, v.Stats.Earned)
	require.EqualValues(t, 200, v.Stats.Used)
	tx, err := client.Tx(ctx)
	require.NoError(t, err)
	require.NoError(t, v.Config.Reserve(ctx, tx.Client(), service.FestivalGrant{Kind: "topup", UserID: friend, Source: uuid.NewString(), Amount: 50, OrderID: &id}))
	require.NoError(t, tx.Commit())
	v, err = repo.Festival(ctx, friend)
	require.NoError(t, err)
	require.EqualValues(t, 50, v.Stats.Reserved)
	require.EqualValues(t, 100, v.Stats.Earned)
	_, err = db.Exec("UPDATE payment_orders SET status='CANCELLED' WHERE id=$1", id)
	require.NoError(t, err)
	v, err = repo.Festival(ctx, friend)
	require.NoError(t, err)
	require.Zero(t, v.Stats.Reserved)
	require.EqualValues(t, 200, v.Stats.Used)
	_, err = db.Exec("UPDATE payment_orders SET status='COMPLETED' WHERE id=$1", id)
	require.NoError(t, err)
	for _, want := range []float64{2, 0} {
		total, err := svc.AccrueInviteRebateForOrder(ctx, friend, 10, &id, true)
		require.NoError(t, err)
		require.Equal(t, want, total)
	}
	v, err = repo.Festival(ctx, friend)
	require.NoError(t, err)
	require.Zero(t, v.Stats.Reserved)
	require.EqualValues(t, 450, v.Stats.Used)
	require.EqualValues(t, 250, v.Stats.Earned)
	v, err = repo.Festival(ctx, owner)
	require.NoError(t, err)
	require.EqualValues(t, 200, v.Stats.Earned)
	require.EqualValues(t, 1, v.Stats.Invited)
	_, err = db.Exec("UPDATE payment_orders SET status='REFUNDED',refund_amount=amount WHERE id=$1", id)
	require.NoError(t, err)
	for range 2 {
		_, err = repo.FestivalTick(ctx)
		require.NoError(t, err)
	}
	v, err = repo.Festival(ctx, friend)
	require.NoError(t, err)
	require.EqualValues(t, 100, v.Stats.Earned)
	require.EqualValues(t, 200, v.Stats.Used)
	for _, uid := range []int64{owner, friend} {
		var balance float64
		require.NoError(t, db.QueryRow("SELECT aff_quota+aff_frozen_quota FROM user_affiliates WHERE user_id=$1", uid).Scan(&balance))
		require.Equal(t, 1.0, balance)
	}
	other := v.Config
	other.Key = uuid.NewString()
	other.Revision = ""
	other.StartsAt = c.EndsAt
	other.EndsAt = c.EndsAt.Add(time.Hour)
	require.NoError(t, repo.SaveFestival(ctx, other))
	otherView, e := repo.Festival(service.WithCampaign(ctx, other.Key), owner)
	require.NoError(t, e)
	require.Zero(t, otherView.Stats.Invited)
	require.Empty(t, otherView.Stats.Winners)
	_, e = db.Exec("INSERT INTO festival_badges(user_id,campaign_key,title) VALUES ($1,$2,$3)", owner, c.Key, c.Ops.Badge)
	require.NoError(t, e)
	defer db.Exec("DELETE FROM festival_badges WHERE user_id=$1", owner)
	progress, e := repo.FestivalUser(ctx, owner, other.Key, "")
	require.NoError(t, e)
	require.NotContains(t, string(progress.(json.RawMessage)), c.Ops.Badge)
	sig := service.WithFestivalContext(ctx, service.FestivalSignal{Device: "device-test-fixture", IP: "192.0.2.50"})
	for i := 0; i < 2; i++ {
		var uid int64
		require.NoError(t, db.QueryRow("INSERT INTO users(email,password_hash) VALUES($1,'test') RETURNING id", uuid.NewString()+"@example.test").Scan(&uid))
		defer db.Exec("DELETE FROM users WHERE id=$1", uid)
		require.NoError(t, svc.BindInviterByCode(sig, uid, detail.AffCode))
	}
	var blocked int
	require.NoError(t, db.QueryRow("SELECT count(*) FROM festival_events WHERE kind='risk' AND campaign_key=$1", c.Key).Scan(&blocked))
	require.Equal(t, 1, blocked)
	_, err = repo.FestivalReport(ctx, service.FestivalQuery{Key: c.Key})
	require.NoError(t, err)
}

func TestFestivalShopWorkerAndSchedule(t *testing.T) {
	dsn := os.Getenv("SUB2API_REWARD_TEST_DSN")
	if dsn == "" {
		t.Skip("requires isolated sub2api_reward_test")
	}
	db, err := sql.Open("postgres", dsn)
	require.NoError(t, err)
	defer db.Close()
	var name string
	require.NoError(t, db.QueryRow("SELECT current_database()").Scan(&name))
	require.Equal(t, "sub2api_reward_test", name)
	ctx := context.Background()
	require.NoError(t, ApplyMigrations(ctx, db))
	repo := NewRewardActivityRepository(db)
	c := service.ChristmasPreset()
	c.Ops = service.DefaultFestivalOptions()
	c.Key = uuid.NewString()
	c.Enabled = true
	c.StartsAt = time.Now().Add(-time.Hour)
	c.EndsAt = time.Now().Add(time.Hour)
	c.Ops.Login = 80
	c.Ops.Shop[0].Stock = 1
	c.Ops.Ranking = []int64{150}
	c.Ops.PacketStart = time.Now().Add(-time.Minute).Format(time.RFC3339)
	c.Ops.PacketMin = 10
	c.Ops.PacketMax = 10
	require.NoError(t, repo.SaveFestival(ctx, c))
	defer db.Exec("DELETE FROM settings WHERE key=$1", service.FestivalSettingKey)
	defer db.Exec("DELETE FROM festival_grants WHERE campaign_key=$1", c.Key)
	defer db.Exec("DELETE FROM festival_coupons WHERE campaign_key=$1", c.Key)
	defer db.Exec("DELETE FROM festival_events WHERE campaign_key=$1", c.Key)
	v, err := repo.Festival(ctx, -1)
	require.NoError(t, err)
	c = v.Config
	clone := c
	clone.Key = uuid.NewString()
	clone.Revision = ""
	require.Error(t, repo.SaveFestival(ctx, clone))
	clone.Enabled = false
	require.NoError(t, repo.SaveFestival(ctx, clone))
	var uid, kid, account int64
	require.NoError(t, db.QueryRow("INSERT INTO users(email,password_hash,balance) VALUES($1,'fixture',0) RETURNING id", uuid.NewString()+"@example.test").Scan(&uid))
	defer db.Exec("DELETE FROM users WHERE id=$1", uid)
	require.NoError(t, db.QueryRow("INSERT INTO api_keys(user_id,key,name) VALUES($1,$2,'test') RETURNING id", uid, uuid.NewString()).Scan(&kid))
	require.NoError(t, db.QueryRow("INSERT INTO accounts(name,platform,type) VALUES('test','openai','apikey') RETURNING id").Scan(&account))
	defer db.Exec("DELETE FROM accounts WHERE id=$1", account)
	claim := func(kind, item string) error {
		_, e := repo.Participate(ctx, uid, service.FestivalAction{Key: c.Key, Revision: c.Revision, Kind: kind, Item: item, Request: uuid.NewString()})
		return e
	}
	for _, kind := range []string{"login", "calendar", "packet"} {
		require.NoError(t, claim(kind, ""))
		require.Error(t, claim(kind, ""))
	}
	results := make(chan error, 2)
	for range 2 {
		go func() { results <- claim("shop", "credit") }()
	}
	a, b := <-results, <-results
	require.True(t, (a == nil) != (b == nil))
	require.NoError(t, claim("shop", "spin"))
	_, err = repo.Claim(service.WithFestivalRevision(ctx, c.Revision), uid, service.RewardWheel, uuid.New())
	require.NoError(t, err)
	_, err = repo.Claim(service.WithFestivalRevision(ctx, c.Revision), uid, service.RewardWheel, uuid.New())
	require.Error(t, err)
	t.Run("daily API call accepts text without a model or spend restriction", func(t *testing.T) {
		var userID, keyID int64
		require.NoError(t, db.QueryRow("INSERT INTO users(email,password_hash,balance) VALUES($1,'fixture',0) RETURNING id", uuid.NewString()+"@example.test").Scan(&userID))
		defer db.Exec("DELETE FROM users WHERE id=$1", userID)
		defer db.Exec("DELETE FROM festival_badges WHERE user_id=$1", userID)
		require.NoError(t, db.QueryRow("INSERT INTO api_keys(user_id,key,name) VALUES($1,$2,'text') RETURNING id", userID, uuid.NewString()).Scan(&keyID))
		type progress struct {
			Tasks struct {
				APICall bool `json:"api_call"`
			} `json:"tasks"`
			Done []string `json:"done"`
		}
		read := func() progress {
			data, e := repo.FestivalUser(ctx, userID, c.Key, "")
			require.NoError(t, e)
			var p progress
			require.NoError(t, json.Unmarshal(data.(json.RawMessage), &p))
			return p
		}
		logCall := func(at time.Time) {
			_, e := db.Exec(`INSERT INTO usage_logs(user_id,api_key_id,account_id,request_id,model,input_tokens,output_tokens,actual_cost,created_at)
    VALUES($1,$2,$3,$4,'deepseek-chat',10,1,0,$5)`, userID, keyID, account, uuid.NewString(), at)
			require.NoError(t, e)
		}
		task := service.FestivalAction{Key: c.Key, Revision: c.Revision, Kind: "api_call"}
		logCall(time.Now().Add(-24 * time.Hour))
		require.False(t, read().Tasks.APICall)
		_, e := repo.Participate(ctx, userID, task)
		require.ErrorIs(t, e, service.ErrFestivalUnavailable)
		logCall(time.Now())
		require.True(t, read().Tasks.APICall)
		day := c.Day(time.Now()).Date
		for _, old := range []string{"image", "video"} {
			_, e = db.Exec(`INSERT INTO festival_events(campaign_key,user_id,kind,source,delta) VALUES($1,$2,$3,$4,2)`, c.Key, userID, old, day)
			require.NoError(t, e)
			require.Contains(t, read().Done, "api_call")
			_, e = repo.Participate(ctx, userID, task)
			require.ErrorIs(t, e, service.ErrFestivalUnavailable)
			_, e = db.Exec("DELETE FROM festival_events WHERE campaign_key=$1 AND user_id=$2 AND kind=$3", c.Key, userID, old)
			require.NoError(t, e)
		}
		result, e := repo.Participate(ctx, userID, task)
		require.NoError(t, e)
		require.Equal(t, c.Ops.APICall, result.Stars)
		logCall(time.Now())
		require.Contains(t, read().Done, "api_call")
		_, e = repo.Participate(ctx, userID, task)
		require.ErrorIs(t, e, service.ErrFestivalUnavailable)
	})
	require.NoError(t, claim("shop", "photo"))
	require.Error(t, claim("api_call", ""))
	_, err = db.Exec(`INSERT INTO usage_logs(user_id,api_key_id,account_id,request_id,model,actual_cost,image_count,billing_type) VALUES($1,$2,$3,$4,'gpt-image-2',0.38,2,0)`, uid, kid, account, uuid.NewString())
	require.NoError(t, err)
	require.NoError(t, claim("api_call", ""))
	require.Error(t, claim("api_call", ""))
	require.Error(t, claim("image", ""))
	require.Error(t, claim("video", ""))
	ids, err := repo.FestivalTick(ctx)
	require.NoError(t, err)
	require.Contains(t, ids, uid)
	var amount int
	require.NoError(t, db.QueryRow("SELECT amount_cents FROM festival_grants WHERE campaign_key=$1 AND kind='voucher' AND redeemed_at IS NOT NULL", c.Key).Scan(&amount))
	require.Equal(t, 19, amount)
	_, err = repo.FestivalUser(ctx, uid, c.Key, "")
	require.NoError(t, err)
	_, err = db.Exec(`INSERT INTO festival_events(campaign_key,user_id,kind,source) VALUES($1,$2,'assist','999')`, c.Key, uid)
	require.NoError(t, err)
	require.NoError(t, claim("friends", ""))
	require.Error(t, claim("friends", ""))
	c.Paused = true
	require.NoError(t, repo.SaveFestival(ctx, c))
	v, err = repo.Festival(ctx, -1)
	require.NoError(t, err)
	c = v.Config
	require.ErrorIs(t, claim("shop", "photo"), service.ErrFestivalPaused)
	c.Paused = false
	c.EndsAt = time.Now().Add(-time.Second)
	require.NoError(t, repo.SaveFestival(ctx, c))
	ids, err = repo.FestivalTick(ctx)
	require.NoError(t, err)
	require.Contains(t, ids, uid)
	ids, err = repo.FestivalTick(ctx)
	require.NoError(t, err)
	require.Empty(t, ids)
}

func TestFestivalShareAndBargain(t *testing.T) {
	dsn := os.Getenv("SUB2API_REWARD_TEST_DSN")
	if dsn == "" {
		t.Skip("requires isolated sub2api_reward_test")
	}
	db, err := sql.Open("postgres", dsn)
	require.NoError(t, err)
	defer db.Close()
	var name string
	require.NoError(t, db.QueryRow("SELECT current_database()").Scan(&name))
	require.Equal(t, "sub2api_reward_test", name)
	ctx := context.Background()
	require.NoError(t, ApplyMigrations(ctx, db))
	repo := NewRewardActivityRepository(db)
	c := service.ChristmasPreset()
	c.Ops = service.DefaultFestivalOptions()
	c.Key = uuid.NewString()
	c.Enabled = true
	c.StartsAt = time.Now().Add(-time.Hour)
	c.EndsAt = time.Now().Add(time.Hour)
	c.Ops.Social = &service.FestivalSocial{BoostEnabled: true, BoostStars: 4, BoostLimit: 2, CutEnabled: true, CutCents: 100, CutMin: 60, CutMax: 60, HelpLimit: 1}
	save := func() {
		require.NoError(t, repo.SaveFestival(ctx, c))
		v, e := repo.Festival(ctx, -1)
		require.NoError(t, e)
		c = v.Config
	}
	save()
	defer db.Exec("DELETE FROM settings WHERE key=$1", service.FestivalSettingKey)
	for _, table := range []string{"festival_events", "festival_grants", "festival_badges", "festival_meters"} {
		defer db.Exec("DELETE FROM "+table+" WHERE campaign_key=$1", c.Key)
	}
	var owner, friend, other, last int64
	for _, id := range []*int64{&owner, &friend, &other, &last} {
		require.NoError(t, db.QueryRow("INSERT INTO users(email,password_hash,balance) VALUES($1,'fixture',0) RETURNING id", uuid.NewString()+"@example.test").Scan(id))
		defer db.Exec("DELETE FROM users WHERE id=$1", *id)
	}
	call := func(id int64, kind, code string, device int64) (service.FestivalResult, error) {
		local := service.WithFestivalContext(ctx, service.FestivalSignal{IP: "192.0.2.50", Device: fmt.Sprintf("sample-browser-%d", device)})
		return repo.Participate(local, id, service.FestivalAction{Key: c.Key, Revision: c.Revision, Kind: kind, Share: code})
	}
	do := func(id int64, kind, code string) service.FestivalResult {
		result, e := call(id, kind, code, id)
		require.NoError(t, e)
		return result
	}
	progress := func(id int64, code string) map[string]any {
		data, e := repo.FestivalUser(ctx, id, c.Key, code)
		require.NoError(t, e)
		var v map[string]any
		require.NoError(t, json.Unmarshal(data.(json.RawMessage), &v))
		return v
	}
	boost := do(owner, "boost_start", "").Share
	cut := do(owner, "cut_start", "").Share
	require.NotEqual(t, boost, cut)
	require.Equal(t, cut, do(owner, "cut_start", "").Share)
	require.Empty(t, progress(friend, "")["shares"])
	require.Len(t, progress(friend, boost)["shares"], 1)
	_, err = call(owner, "boost", boost, owner)
	require.ErrorIs(t, err, errSelfHelp)
	_, err = call(owner, "cut", cut, owner)
	require.ErrorIs(t, err, errSelfHelp)
	_, err = call(friend, "cut", boost, friend)
	require.ErrorIs(t, err, errInvalidShare)
	_, err = call(friend, "boost", uuid.NewString(), friend)
	require.ErrorIs(t, err, errInvalidShare)
	require.Equal(t, 4, do(friend, "boost", boost).Boost)
	_, err = call(friend, "boost", boost, friend)
	require.ErrorIs(t, err, errHelped)
	_, err = call(other, "boost", boost, friend)
	require.ErrorIs(t, err, errHelpRestricted)
	another := do(last, "boost_start", "").Share
	_, err = call(friend, "boost", another, friend)
	require.ErrorIs(t, err, errHelpLimit)
	c.Ops.Social.CutCents = 300
	c.Ops.Social.BoostStars = 10
	save()
	require.Equal(t, 4, do(other, "boost", boost).Boost)
	_, err = call(last, "boost", boost, last)
	require.ErrorIs(t, err, errHelpFull)
	state := progress(owner, "")
	require.Equal(t, float64(8), state["stars"])
	require.Empty(t, state["board"])
	require.Equal(t, int64(60), do(friend, "cut", cut).Cut)
	_, err = call(friend, "cut", cut, friend)
	require.ErrorIs(t, err, errHelped)
	_, err = call(owner, "bargain", "", owner)
	require.ErrorIs(t, err, service.ErrFestivalUnavailable)
	c.Paused = true
	save()
	_, err = call(last, "cut", cut, last)
	require.ErrorIs(t, err, service.ErrFestivalPaused)
	c.Paused = false
	c.Ops.Social.CutEnabled = false
	save()
	_, err = call(last, "cut", cut, last)
	require.ErrorIs(t, err, errInvalidShare)
	c.Ops.Social.CutEnabled = true
	save()
	// Two concurrent helpers compete for a 40-cent remainder, then two concurrent redemptions.
	type attempt struct {
		res service.FestivalResult
		err error
	}
	race := func(kind, code string, x, y int64) attempt {
		ch := make(chan attempt, 2)
		for _, id := range []int64{x, y} {
			go func() { r, e := call(id, kind, code, id); ch <- attempt{r, e} }()
		}
		a, b := <-ch, <-ch
		if a.err != nil {
			a, b = b, a
		}
		require.NoError(t, a.err)
		require.Error(t, b.err)
		return a
	}
	require.Equal(t, int64(40), race("cut", cut, other, last).res.Cut)
	_, err = call(friend, "bargain", cut, friend)
	require.ErrorIs(t, err, service.ErrFestivalUnavailable)
	_, err = db.Exec("INSERT INTO festival_grants(campaign_key,kind,source,user_id,amount_cents) VALUES ($1,'packet','hold',$2,$3)", c.Key, owner, c.DailyCents)
	require.NoError(t, err)
	_, err = call(owner, "bargain", "", owner)
	require.ErrorIs(t, err, service.ErrFestivalBudget)
	_, err = db.Exec("DELETE FROM festival_grants WHERE campaign_key=$1 AND source='hold'", c.Key)
	require.NoError(t, err)
	require.Equal(t, int64(100), race("bargain", "", owner, owner).res.Cents)
	var balance float64
	require.NoError(t, db.QueryRow("SELECT balance FROM users WHERE id=$1", owner).Scan(&balance))
	require.Equal(t, 1.0, balance)
	link := progress(friend, cut)["shares"].([]any)[0].(map[string]any)
	require.Equal(t, true, link["claimed"])
	require.Equal(t, true, link["helped"])
	require.Equal(t, float64(100), link["saved"])
	require.NotContains(t, link, "user_id")
	report, e := repo.FestivalReport(ctx, service.FestivalQuery{Key: c.Key})
	require.NoError(t, e)
	var stats struct {
		Social struct{ Boosts, Cuts, Claims, Paid, Stars int }
	}
	require.NoError(t, json.Unmarshal(report.(json.RawMessage), &stats))
	require.Equal(t, []int{2, 2, 1, 100, 8}, []int{stats.Social.Boosts, stats.Social.Cuts, stats.Social.Claims, stats.Social.Paid, stats.Social.Stars})
}

// Only run the rollback rehearsal in a separate empty test database.
func TestFestivalMigrationReplay(t *testing.T) {
	dsn := os.Getenv("SUB2API_FESTIVAL_REPLAY_TEST_DSN")
	if dsn == "" {
		t.Skip("requires an empty festival replay database")
	}
	db, err := sql.Open("postgres", dsn)
	require.NoError(t, err)
	t.Cleanup(func() { _ = db.Close() })
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()
	var tables int
	require.NoError(t, db.QueryRowContext(ctx, "SELECT count(*) FROM information_schema.tables WHERE table_schema='public'").Scan(&tables))
	require.Zero(t, tables, "festival replay requires an empty database")
	require.NoError(t, ApplyMigrations(ctx, db))

	_, err = db.ExecContext(ctx, `INSERT INTO festival_grants(campaign_key,user_id,kind,source,amount_cents)
		VALUES ('gift-replay',1,'bargain','cut',100)`)
	require.NoError(t, err)
	for _, name := range []string{"278_festival_social.sql", "277_festival_operations.sql", "276_festival_campaign.sql"} {
		script, err := os.ReadFile("../../migrations/rollback/" + name)
		require.NoError(t, err)
		_, err = db.ExecContext(ctx, string(script))
		require.NoError(t, err, name)
		var recorded bool
		require.NoError(t, db.QueryRowContext(ctx, "SELECT EXISTS(SELECT 1 FROM schema_migrations WHERE filename=$1)", name).Scan(&recorded))
		require.False(t, recorded, name)
	}
	require.NoError(t, ApplyMigrations(ctx, db))
	require.NoError(t, ApplyMigrations(ctx, db))
	var cents int
	require.NoError(t, db.QueryRowContext(ctx, `SELECT cost FROM festival_costs
		WHERE campaign_key='gift-replay' AND kind='bargain' AND source='cut'`).Scan(&cents))
	require.Equal(t, 100, cents)
	var valid bool
	require.NoError(t, db.QueryRowContext(ctx, `SELECT convalidated FROM pg_constraint
		WHERE conrelid='festival_grants'::regclass AND conname='festival_grants_kind_check'`).Scan(&valid))
	require.True(t, valid)
}

func TestFestivalReminderDeliveryAndWarmupSignup(t *testing.T) {
	dsn := os.Getenv("SUB2API_FESTIVAL_REMINDER_TEST_DSN")
	if dsn == "" {
		t.Skip("requires an empty reminder test database")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()
	db, err := sql.Open("postgres", dsn)
	require.NoError(t, err)
	t.Cleanup(func() { _ = db.Close() })
	var tables int
	require.NoError(t, db.QueryRow("SELECT count(*) FROM information_schema.tables WHERE table_schema='public'").Scan(&tables))
	require.Zero(t, tables)
	require.NoError(t, ApplyMigrations(ctx, db))
	client := dbent.NewClient(dbent.Driver(entsql.OpenDB(dialect.Postgres, db)))
	settings := NewSettingRepository(client)
	require.NoError(t, settings.SetMultiple(ctx, map[string]string{
		service.SettingKeyAffiliateEnabled:      "true",
		service.SettingKeyAffiliateFixedRewards: `{"signup":{"inviter":4,"invitee":4}}`,
	}))
	repo := NewRewardActivityRepository(db).(*rewardActivityRepository)
	c := service.ChristmasPreset()
	c.Enabled = true
	c.Ops.PacketStart = ""
	c.Ops.Days = nil
	c.Ops.Reminders.Warmup.Notify = true
	c.StartsAt = time.Now().Add(time.Hour)
	c.EndsAt = time.Now().Add(72 * time.Hour)
	save := func() {
		require.NoError(t, repo.SaveFestival(ctx, c))
		view, e := repo.Festival(ctx, -1)
		require.NoError(t, e)
		c.Revision = view.Config.Revision
	}
	save()
	var owner, friend, other int64
	for _, uid := range []*int64{&owner, &friend, &other} {
		require.NoError(t, db.QueryRow("INSERT INTO users(email,password_hash,balance) VALUES ($1,'test',0) RETURNING id", uuid.NewString()+"@example.invalid").Scan(uid))
	}
	svc := service.NewAffiliateService(NewAffiliateRepository(client, db), service.NewSettingService(settings, nil), nil, nil)
	detail, err := svc.GetAffiliateDetail(ctx, owner)
	require.NoError(t, err)
	v, err := repo.Festival(ctx, owner)
	require.NoError(t, err)
	require.True(t, v.WarmupInvite)
	require.False(t, v.Config.Active(v.Now))
	for range 2 {
		require.NoError(t, svc.BindInviterByCode(ctx, friend, detail.AffCode))
	}
	for _, id := range []int64{owner, friend} {
		var total float64
		require.NoError(t, db.QueryRow("SELECT aff_quota+aff_frozen_quota FROM user_affiliates WHERE user_id=$1", id).Scan(&total))
		require.Equal(t, 1.0, total)
	}
	v, err = repo.Festival(ctx, owner)
	require.NoError(t, err)
	require.Equal(t, int64(200), v.Stats.Used)
	require.Equal(t, int64(1), v.Stats.Invited)
	require.Len(t, v.Stats.Entries, 1)
	require.Equal(t, "signup", v.Stats.Entries[0].Kind)
	require.Equal(t, int64(100), v.Stats.Entries[0].Cents)
	guest, err := repo.Festival(ctx, 0)
	require.NoError(t, err)
	require.False(t, guest.Exhausted)
	require.Empty(t, guest.Stats)

	c.DailyCents = 200
	c.TotalCents = 200
	c.Ops.Ranking = nil
	c.Ops.Shop = nil
	c.Activities.Wheel.Enabled = false
	c.Ops.PacketMax = 1
	c.Ops.PacketMin = 1
	save()
	require.NoError(t, svc.BindInviterByCode(ctx, other, detail.AffCode))
	for _, uid := range []int64{0, owner} {
		view, e := repo.Festival(ctx, uid)
		require.NoError(t, e)
		require.True(t, view.Exhausted)
	}
	var extra float64
	require.NoError(t, db.QueryRow("SELECT aff_quota+aff_frozen_quota FROM user_affiliates WHERE user_id=$1", other).Scan(&extra))
	require.Zero(t, extra)
	deliver := NewAnnouncementDeliveryRepository(db)
	check := func(total int64) {
		errs := make(chan error, 3)
		for range 3 {
			go func() { errs <- repo.queueFestivalReminder(ctx) }()
		}
		for range 3 {
			require.NoError(t, <-errs)
		}
		_, e := deliver.Dispatch(ctx, 0)
		require.NoError(t, e)
		items, n, unread, e := deliver.ListForUser(ctx, friend, time.Now(), false, false, 0, 20)
		require.NoError(t, e)
		require.Equal(t, total, n)
		require.Equal(t, total, unread)
		if total > 0 {
			require.Equal(t, "silent", items[0].Announcement.NotifyMode)
			require.Contains(t, items[0].Announcement.Content, "/festival?key="+c.Key)
		}
	}
	check(1)
	save()
	check(1)
	c.StartsAt = time.Now().Add(-2 * time.Hour)
	c.Paused = true
	save()
	check(1)
	c.Paused = false
	save()
	check(2)
	c.EndsAt = time.Now().Add(time.Hour)
	save()
	check(3)
	c.EndsAt = time.Now().Add(-time.Minute)
	save()
	check(3)
}
