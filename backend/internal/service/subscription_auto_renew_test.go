//go:build unit

package service

import (
	"context"
	"crypto"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"crypto/x509"
	"database/sql"
	"encoding/base64"
	"encoding/json"
	"encoding/pem"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strconv"
	"testing"
	"time"

	"entgo.io/ent/dialect"
	entsql "entgo.io/ent/dialect/sql"
	dbent "github.com/Wei-Shaw/sub2api/ent"
	"github.com/Wei-Shaw/sub2api/ent/enttest"
	"github.com/Wei-Shaw/sub2api/ent/paymentorder"
	"github.com/Wei-Shaw/sub2api/ent/usersubscription"
	"github.com/Wei-Shaw/sub2api/internal/payment"
	"github.com/Wei-Shaw/sub2api/internal/payment/provider"
	infraerrors "github.com/Wei-Shaw/sub2api/internal/pkg/errors"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	_ "modernc.org/sqlite"
)

// entTestUserSubRepo wraps *dbent.Client for SQLite tests (without PostgreSQL FOR UPDATE).
type entTestUserSubRepo struct {
	UserSubscriptionRepository
	client *dbent.Client
	groups map[int64]*Group
}

func (r *entTestUserSubRepo) c(ctx context.Context) *dbent.Client {
	if tx := dbent.TxFromContext(ctx); tx != nil {
		return tx.Client()
	}
	return r.client
}

func (r *entTestUserSubRepo) toModel(m *dbent.UserSubscription) *UserSubscription {
	if m == nil {
		return nil
	}
	sub := &UserSubscription{
		ID:                          m.ID,
		UserID:                      m.UserID,
		GroupID:                     m.GroupID,
		StartsAt:                    m.StartsAt,
		ExpiresAt:                   m.ExpiresAt,
		Status:                      m.Status,
		WindowStart:                 m.WindowStart,
		DailyWindowStart:            m.DailyWindowStart,
		WeeklyWindowStart:           m.WeeklyWindowStart,
		MonthlyWindowStart:          m.MonthlyWindowStart,
		WindowUsageUSD:              m.WindowUsageUsd,
		DailyUsageUSD:               m.DailyUsageUsd,
		WeeklyUsageUSD:              m.WeeklyUsageUsd,
		MonthlyUsageUSD:             m.MonthlyUsageUsd,
		OverflowToBalance:           m.OverflowToBalance,
		AutoRenew:                   m.AutoRenew,
		AutoRenewPlanID:             m.AutoRenewPlanID,
		AutoRenewProvider:           m.AutoRenewProvider,
		AutoRenewExternalID:         m.AutoRenewExternalID,
		AutoRenewExternalStatus:     m.AutoRenewExternalStatus,
		AutoRenewProviderInstanceID: m.AutoRenewProviderInstanceID,
		AutoRenewFailedCount:        m.AutoRenewFailedCount,
		AutoRenewLastError:          m.AutoRenewLastError,
		AutoRenewLastAttemptAt:      m.AutoRenewLastAttemptAt,
		AssignedBy:                  m.AssignedBy,
		AssignedAt:                  m.AssignedAt,
		CreatedAt:                   m.CreatedAt,
		UpdatedAt:                   m.UpdatedAt,
	}
	if m.Notes != nil {
		sub.Notes = *m.Notes
	}
	if g, ok := r.groups[m.GroupID]; ok {
		cloned := *g
		sub.Group = &cloned
	}
	return sub
}

func (r *entTestUserSubRepo) Create(ctx context.Context, sub *UserSubscription) error {
	b := r.c(ctx).UserSubscription.Create().
		SetUserID(sub.UserID).
		SetGroupID(sub.GroupID).
		SetStartsAt(sub.StartsAt).
		SetExpiresAt(sub.ExpiresAt).
		SetStatus(sub.Status).
		SetOverflowToBalance(sub.OverflowToBalance).
		SetAutoRenew(sub.AutoRenew).
		SetNillableAutoRenewPlanID(sub.AutoRenewPlanID).
		SetAutoRenewProvider(sub.AutoRenewProvider).
		SetAutoRenewExternalID(sub.AutoRenewExternalID).
		SetAutoRenewExternalStatus(sub.AutoRenewExternalStatus).
		SetAutoRenewProviderInstanceID(sub.AutoRenewProviderInstanceID).
		SetAutoRenewFailedCount(sub.AutoRenewFailedCount).
		SetAutoRenewLastError(sub.AutoRenewLastError).
		SetNillableAutoRenewLastAttemptAt(sub.AutoRenewLastAttemptAt).
		SetNillableAssignedBy(sub.AssignedBy).
		SetAssignedAt(sub.AssignedAt).
		SetNotes(sub.Notes)
	m, err := b.Save(ctx)
	if err != nil {
		return err
	}
	sub.ID = m.ID
	return nil
}

func (r *entTestUserSubRepo) GetByID(ctx context.Context, id int64) (*UserSubscription, error) {
	m, err := r.c(ctx).UserSubscription.Get(ctx, id)
	if err != nil {
		if dbent.IsNotFound(err) {
			return nil, ErrSubscriptionNotFound
		}
		return nil, err
	}
	return r.toModel(m), nil
}

func (r *entTestUserSubRepo) GetByIDForUpdate(ctx context.Context, id int64) (*UserSubscription, error) {
	return r.GetByID(ctx, id)
}

func (r *entTestUserSubRepo) GetByUserIDAndGroupID(ctx context.Context, userID, groupID int64) (*UserSubscription, error) {
	m, err := r.c(ctx).UserSubscription.Query().
		Where(
			usersubscription.UserIDEQ(userID),
			usersubscription.GroupIDEQ(groupID),
		).
		Only(ctx)
	if err != nil {
		if dbent.IsNotFound(err) {
			return nil, ErrSubscriptionNotFound
		}
		return nil, err
	}
	return r.toModel(m), nil
}

func (r *entTestUserSubRepo) Update(ctx context.Context, sub *UserSubscription) error {
	_, err := r.c(ctx).UserSubscription.UpdateOneID(sub.ID).
		SetStartsAt(sub.StartsAt).
		SetExpiresAt(sub.ExpiresAt).
		SetStatus(sub.Status).
		SetWindowUsageUsd(sub.WindowUsageUSD).
		SetDailyUsageUsd(sub.DailyUsageUSD).
		SetWeeklyUsageUsd(sub.WeeklyUsageUSD).
		SetMonthlyUsageUsd(sub.MonthlyUsageUSD).
		SetNotes(sub.Notes).
		Save(ctx)
	return err
}

func (r *entTestUserSubRepo) ExtendExpiry(ctx context.Context, id int64, newExpiresAt time.Time) error {
	_, err := r.c(ctx).UserSubscription.UpdateOneID(id).
		SetExpiresAt(newExpiresAt).
		SetStatus(SubscriptionStatusActive).
		Save(ctx)
	return err
}

func (r *entTestUserSubRepo) UpdateNotes(ctx context.Context, id int64, notes string) error {
	_, err := r.c(ctx).UserSubscription.UpdateOneID(id).
		SetNotes(notes).
		Save(ctx)
	return err
}

type entTestUserRepo struct {
	UserRepository
	client *dbent.Client
}

func (r *entTestUserRepo) GetByID(ctx context.Context, id int64) (*User, error) {
	u, err := r.client.User.Get(ctx, id)
	if err != nil {
		if dbent.IsNotFound(err) {
			return nil, ErrUserNotFound
		}
		return nil, err
	}
	return &User{
		ID:       u.ID,
		Email:    u.Email,
		Username: u.Username,
		Balance:  u.Balance,
		Status:   u.Status,
	}, nil
}

func (r *entTestUserRepo) UpdateBalance(ctx context.Context, id int64, amount float64) error {
	u, err := r.client.User.Get(ctx, id)
	if err != nil {
		return err
	}
	_, err = r.client.User.UpdateOneID(id).SetBalance(u.Balance + amount).Save(ctx)
	return err
}

type entTestGroupRepo struct {
	GroupRepository
	groups map[int64]*Group
}

func (r *entTestGroupRepo) GetByID(_ context.Context, id int64) (*Group, error) {
	g, ok := r.groups[id]
	if !ok {
		return nil, ErrGroupNotFound
	}
	cloned := *g
	return &cloned, nil
}

type autoRenewTestHarness struct {
	client       *dbent.Client
	now          time.Time
	user         *dbent.User
	group        *dbent.Group
	plan         *dbent.SubscriptionPlan
	waffoPlan    *dbent.SubscriptionPlan
	subSvc       *SubscriptionService
	paymentSvc   *PaymentService
	autoTopUpSvc *AutoTopUpService
	autoRenewSvc *SubscriptionAutoRenewService
	stripeStub   *stubStripeAutoTopUpClient
	waffoKey     *rsa.PrivateKey
	waffoSrv     *httptest.Server
	waffoStoreID string
}

func newAutoRenewTestHarness(t *testing.T, name string) *autoRenewTestHarness {
	t.Helper()
	db, err := sql.Open("sqlite", fmt.Sprintf("file:%s?mode=memory&cache=shared", name))
	require.NoError(t, err)
	t.Cleanup(func() { _ = db.Close() })
	_, err = db.Exec("PRAGMA foreign_keys = ON")
	require.NoError(t, err)

	drv := entsql.OpenDB(dialect.SQLite, db)
	client := enttest.NewClient(t, enttest.WithOptions(dbent.Driver(drv)))
	t.Cleanup(func() { _ = client.Close() })

	ctx := context.Background()
	ensurePaymentAuditOrderActionUniqueIndex(t, ctx, client)

	u, err := client.User.Create().
		SetEmail("renew@example.com").
		SetPasswordHash("hash").
		SetUsername("renew_user").
		SetBalance(30.0).
		SetStatus(StatusActive).
		Save(ctx)
	require.NoError(t, err)

	gEnt, err := client.Group.Create().
		SetName("Go Monthly").
		SetPlatform(PlatformAnthropic).
		SetSubscriptionType(SubscriptionTypeSubscription).
		SetStatus(StatusActive).
		SetRateMultiplier(1.0).
		Save(ctx)
	require.NoError(t, err)

	gModel := &Group{
		ID:               gEnt.ID,
		Name:             gEnt.Name,
		Platform:         PlatformAnthropic,
		SubscriptionType: SubscriptionTypeSubscription,
		Status:           StatusActive,
		RateMultiplier:   1.0,
	}

	plan, err := client.SubscriptionPlan.Create().
		SetGroupID(gEnt.ID).
		SetName("Go Monthly").
		SetPrice(19.90).
		SetCurrency("USD").
		SetValidityDays(30).
		SetValidityUnit("days").
		SetForSale(true).
		Save(ctx)
	require.NoError(t, err)

	waffoPlan, err := client.SubscriptionPlan.Create().
		SetGroupID(gEnt.ID).
		SetName("Go Monthly (Waffo Recurring)").
		SetPrice(19.90).
		SetCurrency("USD").
		SetValidityDays(30).
		SetValidityUnit("days").
		SetWaffoProductID("PRD_waffo_go_monthly").
		SetForSale(true).
		Save(ctx)
	require.NoError(t, err)

	// RSA keys for Waffo mock server & webhook signing
	merchantKey, err := rsa.GenerateKey(rand.Reader, 2048)
	require.NoError(t, err)
	merchantPKCS8, err := x509.MarshalPKCS8PrivateKey(merchantKey)
	require.NoError(t, err)
	merchantPEM := string(pem.EncodeToMemory(&pem.Block{Type: "PRIVATE KEY", Bytes: merchantPKCS8}))

	waffoKey, err := rsa.GenerateKey(rand.Reader, 2048)
	require.NoError(t, err)
	waffoSPKI, err := x509.MarshalPKIXPublicKey(&waffoKey.PublicKey)
	require.NoError(t, err)
	waffoPubPEM := string(pem.EncodeToMemory(&pem.Block{Type: "PUBLIC KEY", Bytes: waffoSPKI}))

	storeID := "STO_test_store_00000000001"
	waffoSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		if r.URL.Path == "/v1/actions/auth/issue-session-token" {
			_ = json.NewEncoder(w).Encode(map[string]any{
				"data": map[string]any{
					"token":     "tok_portal_123",
					"expiresAt": time.Now().Add(15 * time.Minute).UTC().Format(time.RFC3339),
					"portalUrl": "https://portal.waffo.ai/portal",
				},
			})
			return
		}
		w.WriteHeader(http.StatusNotFound)
	}))
	t.Cleanup(waffoSrv.Close)

	waffoProv, err := provider.NewWaffoWithHTTPClient("99", map[string]string{
		"merchantId":       "MER_test_merchant_00000001",
		"storeId":          storeID,
		"privateKey":       merchantPEM,
		"webhookPublicKey": waffoPubPEM,
		"environment":      "prod",
		"apiBase":          waffoSrv.URL,
	}, waffoSrv.Client())
	require.NoError(t, err)

	registry := payment.NewRegistry()
	registry.Register(waffoProv)

	groupRepo := &entTestGroupRepo{groups: map[int64]*Group{gEnt.ID: gModel}}
	userRepo := &entTestUserRepo{client: client}
	userSubRepo := &entTestUserSubRepo{client: client, groups: groupRepo.groups}

	h := &autoRenewTestHarness{
		client:       client,
		now:          time.Now().UTC().Truncate(time.Second),
		user:         u,
		group:        gEnt,
		plan:         plan,
		waffoPlan:    waffoPlan,
		waffoKey:     waffoKey,
		waffoSrv:     waffoSrv,
		waffoStoreID: storeID,
	}

	subSvc := NewSubscriptionService(groupRepo, userSubRepo, nil, client, nil)
	subSvc.now = func() time.Time { return h.now }
	t.Cleanup(subSvc.Stop)

	settingRepo := &receiptTestSettingRepo{values: map[string]string{
		SettingKeySiteName: "OpenMo",
	}}
	configSvc := NewPaymentConfigService(client, settingRepo, nil)
	redeemSvc := NewRedeemService(&paymentFulfillmentRedeemRepo{}, userRepo, nil, nil, nil, client, nil, nil)
	paymentSvc := NewPaymentService(client, registry, nil, redeemSvc, subSvc, configSvc, userRepo, groupRepo, nil)

	stripeStub := &stubStripeAutoTopUpClient{
		instanceID:     "9",
		publishableKey: "pk_live_test",
		customerID:     "cus_renew_1",
		pmMap: map[string]*provider.StripePaymentMethodSummary{
			"pm_saved_card": {
				ID:         "pm_saved_card",
				CustomerID: "cus_renew_1",
				Type:       "card",
				Brand:      "visa",
				Last4:      "4242",
				ExpMonth:   12,
				ExpYear:    2029,
			},
		},
	}

	autoTopUpSvc := NewAutoTopUpService(client, paymentSvc, nil, userRepo, nil)
	autoTopUpSvc.nowFn = func() time.Time { return h.now }
	autoTopUpSvc.providerFactory = func(_ context.Context, _ string) (stripeAutoTopUpClient, string, string, error) {
		return stripeStub, stripeStub.instanceID, "USD", nil
	}

	autoRenewSvc := NewSubscriptionAutoRenewService(
		client,
		paymentSvc,
		autoTopUpSvc,
		subSvc,
		nil,
		nil,
		userRepo,
		groupRepo,
		nil,
		nil,
		nil,
	)
	autoRenewSvc.nowFn = func() time.Time { return h.now }

	h.subSvc = subSvc
	h.paymentSvc = paymentSvc
	h.autoTopUpSvc = autoTopUpSvc
	h.autoRenewSvc = autoRenewSvc
	h.stripeStub = stripeStub
	return h
}

func (h *autoRenewTestHarness) signWaffoWebhook(t *testing.T, payload map[string]any) (string, map[string]string) {
	t.Helper()
	rawBytes, err := json.Marshal(payload)
	require.NoError(t, err)
	rawBody := string(rawBytes)
	tsStr := strconv.FormatInt(time.Now().UnixMilli(), 10)
	digest := sha256.Sum256([]byte(tsStr + "." + rawBody))
	sig, err := rsa.SignPKCS1v15(rand.Reader, h.waffoKey, crypto.SHA256, digest[:])
	require.NoError(t, err)
	return rawBody, map[string]string{
		"x-waffo-signature": fmt.Sprintf("t=%s,v1=%s", tsStr, base64.StdEncoding.EncodeToString(sig)),
	}
}

func TestSubscriptionAutoRenew_WalletAndStripeFallbackAndCircuitBreaker(t *testing.T) {
	h := newAutoRenewTestHarness(t, "sub_auto_renew_wallet_stripe")
	ctx := context.Background()

	// 1. Wallet Balance Auto-Renew (deducts $19.90 from $30 -> $10.10, extends 30 days)
	origExpires := h.now.Add(6 * time.Hour)
	sub, err := h.client.UserSubscription.Create().
		SetUserID(h.user.ID).
		SetGroupID(h.group.ID).
		SetStartsAt(h.now.Add(-29 * 24 * time.Hour)).
		SetExpiresAt(origExpires).
		SetStatus(SubscriptionStatusActive).
		SetAutoRenew(true).
		SetAutoRenewPlanID(h.plan.ID).
		SetAutoRenewProvider(AutoRenewProviderWallet).
		SetAssignedAt(h.now.Add(-29 * 24 * time.Hour)).
		Save(ctx)
	require.NoError(t, err)

	h.autoRenewSvc.RunOnce(ctx)

	updatedUser, err := h.client.User.Get(ctx, h.user.ID)
	require.NoError(t, err)
	assert.InDelta(t, 10.10, updatedUser.Balance, 1e-6)

	updatedSub, err := h.client.UserSubscription.Get(ctx, sub.ID)
	require.NoError(t, err)
	assert.True(t, updatedSub.ExpiresAt.Equal(origExpires.AddDate(0, 0, 30)), "expected 30d extension, got %v", updatedSub.ExpiresAt)
	assert.Equal(t, 0, updatedSub.AutoRenewFailedCount)
	assert.Empty(t, updatedSub.AutoRenewLastError)

	orders, err := h.client.PaymentOrder.Query().Where(paymentorder.UserIDEQ(h.user.ID)).All(ctx)
	require.NoError(t, err)
	require.Len(t, orders, 1)
	assert.Equal(t, OrderStatusCompleted, orders[0].Status)
	assert.Equal(t, AutoRenewProviderWallet, orders[0].PaymentType)
	assert.InDelta(t, 19.90, orders[0].PayAmount, 1e-6)

	// 2. Wallet insufficient ($10.10 < $19.90) -> falls back to saved Stripe card off-session charge!
	_, err = h.autoTopUpSvc.CreateSetupIntent(ctx, h.user.ID)
	require.NoError(t, err)
	_, err = h.autoTopUpSvc.UpdateConfig(ctx, h.user.ID, UpdateAutoTopUpRequest{
		Enabled:         false, // Even if low-balance auto-topup is disabled, saved card still backs subscription renewal!
		ThresholdAmount: 5,
		TopupAmount:     20,
		MonthlyCap:      100,
		PaymentMethodID: "pm_saved_card",
	})
	require.NoError(t, err)

	// Advance clock to 6h before new expiry
	h.now = updatedSub.ExpiresAt.Add(-6 * time.Hour)
	h.autoRenewSvc.RunOnce(ctx)

	require.Len(t, h.stripeStub.chargeCalls, 1)
	assert.Equal(t, "cus_renew_1", h.stripeStub.chargeCalls[0].CustomerID)
	assert.Equal(t, "pm_saved_card", h.stripeStub.chargeCalls[0].PaymentMethodID)
	assert.Equal(t, "19.90", h.stripeStub.chargeCalls[0].Amount)

	subAfterCard, err := h.client.UserSubscription.Get(ctx, sub.ID)
	require.NoError(t, err)
	assert.True(t, subAfterCard.ExpiresAt.Equal(updatedSub.ExpiresAt.AddDate(0, 0, 30)))

	// Wallet untouched during Stripe fallback
	uAfterCard, err := h.client.User.Get(ctx, h.user.ID)
	require.NoError(t, err)
	assert.InDelta(t, 10.10, uAfterCard.Balance, 1e-6)

	// 3. Remove card + insufficient wallet -> 4h retry cooldown & 3-strike auto-pause!
	_, err = h.autoTopUpSvc.RemovePaymentMethod(ctx, h.user.ID)
	require.NoError(t, err)

	h.now = subAfterCard.ExpiresAt.Add(-18 * time.Hour)
	h.autoRenewSvc.RunOnce(ctx)
	s1, err := h.client.UserSubscription.Get(ctx, sub.ID)
	require.NoError(t, err)
	assert.Equal(t, 1, s1.AutoRenewFailedCount)
	assert.True(t, s1.AutoRenew)
	assert.Contains(t, s1.AutoRenewLastError, "Insufficient wallet balance")

	// Within 4h cooldown: second run is skipped
	h.now = h.now.Add(2 * time.Hour)
	h.autoRenewSvc.RunOnce(ctx)
	s1Cooldown, err := h.client.UserSubscription.Get(ctx, sub.ID)
	require.NoError(t, err)
	assert.Equal(t, 1, s1Cooldown.AutoRenewFailedCount)

	// Failure #2 after cooldown
	h.now = h.now.Add(3 * time.Hour)
	h.autoRenewSvc.RunOnce(ctx)
	s2, err := h.client.UserSubscription.Get(ctx, sub.ID)
	require.NoError(t, err)
	assert.Equal(t, 2, s2.AutoRenewFailedCount)
	assert.True(t, s2.AutoRenew)

	// Failure #3 -> circuit breaker sets auto_renew=false
	h.now = h.now.Add(5 * time.Hour)
	h.autoRenewSvc.RunOnce(ctx)
	s3, err := h.client.UserSubscription.Get(ctx, sub.ID)
	require.NoError(t, err)
	assert.Equal(t, 3, s3.AutoRenewFailedCount)
	assert.False(t, s3.AutoRenew)
}

func TestSubscriptionAutoRenew_SkipsWaffoManagedSubscription(t *testing.T) {
	h := newAutoRenewTestHarness(t, "sub_auto_renew_skip_waffo")
	ctx := context.Background()

	origExpires := h.now.Add(2 * time.Hour)
	_, err := h.client.UserSubscription.Create().
		SetUserID(h.user.ID).
		SetGroupID(h.group.ID).
		SetStartsAt(h.now.Add(-29 * 24 * time.Hour)).
		SetExpiresAt(origExpires).
		SetStatus(SubscriptionStatusActive).
		SetAutoRenew(true).
		SetAutoRenewPlanID(h.waffoPlan.ID).
		SetAutoRenewProvider(AutoRenewProviderWaffo).
		SetAutoRenewExternalID("SUB_waffo_managed_1").
		SetAutoRenewExternalStatus(AutoRenewExternalStatusActive).
		SetAssignedAt(h.now.Add(-29 * 24 * time.Hour)).
		Save(ctx)
	require.NoError(t, err)

	h.autoRenewSvc.RunOnce(ctx)

	// Wallet balance must remain untouched ($30) and no order created!
	u, err := h.client.User.Get(ctx, h.user.ID)
	require.NoError(t, err)
	assert.InDelta(t, 30.0, u.Balance, 1e-6)

	count, err := h.client.PaymentOrder.Query().Count(ctx)
	require.NoError(t, err)
	assert.Equal(t, 0, count)
}

func TestWaffoSubscriptionWebhookLifecycleAndPortalAndToggle(t *testing.T) {
	h := newAutoRenewTestHarness(t, "sub_auto_renew_waffo_lifecycle")
	ctx := context.Background()

	// Create initial pending Waffo subscription order
	initialOrder, err := h.client.PaymentOrder.Create().
		SetUserID(h.user.ID).
		SetUserEmail(h.user.Email).
		SetUserName(h.user.Username).
		SetAmount(19.90).
		SetPayAmount(19.90).
		SetFeeRate(0).
		SetBonusAmount(0).
		SetRechargeCode("").
		SetOutTradeNo("sub2_waffo_init_001").
		SetPaymentType(payment.TypeWaffo).
		SetPaymentTradeNo("").
		SetOrderType(payment.OrderTypeSubscription).
		SetPlanID(h.waffoPlan.ID).
		SetSubscriptionGroupID(h.group.ID).
		SetSubscriptionDays(30).
		SetStatus(OrderStatusPending).
		SetExpiresAt(h.now.Add(30 * time.Minute)).
		SetClientIP("127.0.0.1").
		SetSrcHost("openmo.dev").
		SetProviderKey(payment.TypeWaffo).
		Save(ctx)
	require.NoError(t, err)

	// 1. subscription.activated -> completes initial order & binds Waffo external subscription
	cycle1End := h.now.AddDate(0, 0, 30)
	raw1, hdr1 := h.signWaffoWebhook(t, map[string]any{
		"eventId":   "EVT_act_1",
		"eventType": "subscription.activated",
		"storeId":   h.waffoStoreID,
		"mode":      "prod",
		"data": map[string]any{
			"subscriptionId":          "SUB_waffo_001",
			"orderId":                 "ORD_waffo_cycle1",
			"paymentId":               "PAY_waffo_cycle1",
			"productId":               "PRD_waffo_go_monthly",
			"status":                  "active",
			"orderMerchantExternalId": initialOrder.OutTradeNo,
			"currentPeriodEnd":        cycle1End.Format(time.RFC3339),
			"planPrice":               map[string]any{"amount": "19.90", "currency": "USD"},
		},
	})
	require.NoError(t, h.paymentSvc.HandleWaffoSubscriptionWebhook(ctx, raw1, hdr1))

	ordAfterAct, err := h.client.PaymentOrder.Get(ctx, initialOrder.ID)
	require.NoError(t, err)
	assert.Equal(t, OrderStatusCompleted, ordAfterAct.Status)

	subAfterAct, err := h.client.UserSubscription.Query().
		Where(usersubscription.UserIDEQ(h.user.ID), usersubscription.GroupIDEQ(h.group.ID)).
		Only(ctx)
	require.NoError(t, err)
	assert.True(t, subAfterAct.AutoRenew)
	assert.Equal(t, AutoRenewProviderWaffo, subAfterAct.AutoRenewProvider)
	assert.Equal(t, "SUB_waffo_001", subAfterAct.AutoRenewExternalID)
	assert.Equal(t, AutoRenewExternalStatusActive, subAfterAct.AutoRenewExternalStatus)
	require.NotNil(t, subAfterAct.AutoRenewPlanID)
	assert.Equal(t, h.waffoPlan.ID, *subAfterAct.AutoRenewPlanID)
	expAfterAct := subAfterAct.ExpiresAt

	// 2. Companion Cycle-1 subscription.payment_succeeded -> deduplicated (no double extension!)
	raw1Pay, hdr1Pay := h.signWaffoWebhook(t, map[string]any{
		"eventId":   "EVT_pay_1",
		"eventType": "subscription.payment_succeeded",
		"storeId":   h.waffoStoreID,
		"mode":      "prod",
		"data": map[string]any{
			"subscriptionId":          "SUB_waffo_001",
			"orderId":                 "ORD_waffo_cycle1",
			"paymentId":               "PAY_waffo_cycle1",
			"productId":               "PRD_waffo_go_monthly",
			"status":                  "active",
			"orderMerchantExternalId": initialOrder.OutTradeNo,
			"currentPeriodEnd":        cycle1End.Format(time.RFC3339),
			"planPrice":               map[string]any{"amount": "19.90", "currency": "USD"},
		},
	})
	require.NoError(t, h.paymentSvc.HandleWaffoSubscriptionWebhook(ctx, raw1Pay, hdr1Pay))

	subAfterCycle1Pay, err := h.client.UserSubscription.Get(ctx, subAfterAct.ID)
	require.NoError(t, err)
	assert.True(t, subAfterCycle1Pay.ExpiresAt.Equal(expAfterAct), "cycle-1 companion webhook must not double-extend")
	ordCount, err := h.client.PaymentOrder.Query().Count(ctx)
	require.NoError(t, err)
	assert.Equal(t, 1, ordCount)

	// 3. Cycle-2 subscription.payment_succeeded -> creates WREN_* renewal order & extends to currentPeriodEnd
	cycle2End := expAfterAct.AddDate(0, 0, 30).UTC().Truncate(time.Second)
	raw2, hdr2 := h.signWaffoWebhook(t, map[string]any{
		"eventId":   "EVT_pay_2",
		"eventType": "subscription.payment_succeeded",
		"storeId":   h.waffoStoreID,
		"mode":      "prod",
		"data": map[string]any{
			"subscriptionId":   "SUB_waffo_001",
			"orderId":          "ORD_waffo_cycle2",
			"paymentId":        "PAY_waffo_cycle2",
			"productId":        "PRD_waffo_go_monthly",
			"status":           "active",
			"currentPeriodEnd": cycle2End.Format(time.RFC3339),
			"planPrice":        map[string]any{"amount": "19.90", "currency": "USD"},
		},
	})
	require.NoError(t, h.paymentSvc.HandleWaffoSubscriptionWebhook(ctx, raw2, hdr2))

	subAfterCycle2, err := h.client.UserSubscription.Get(ctx, subAfterAct.ID)
	require.NoError(t, err)
	assert.True(t, subAfterCycle2.ExpiresAt.Equal(cycle2End))
	ordCount, err = h.client.PaymentOrder.Query().Count(ctx)
	require.NoError(t, err)
	assert.Equal(t, 2, ordCount)

	// Duplicate replay of Cycle-2 webhook -> idempotent no-op!
	require.NoError(t, h.paymentSvc.HandleWaffoSubscriptionWebhook(ctx, raw2, hdr2))
	ordCount, err = h.client.PaymentOrder.Query().Count(ctx)
	require.NoError(t, err)
	assert.Equal(t, 2, ordCount)

	// 4. User toggle blocked for Waffo-managed recurring subscription (WAFFO_PORTAL_REQUIRED)
	_, err = h.paymentSvc.SetSubscriptionAutoRenew(ctx, h.user.ID, subAfterAct.ID, false, nil)
	var appErr *infraerrors.ApplicationError
	require.True(t, errors.As(err, &appErr))
	assert.Equal(t, "WAFFO_PORTAL_REQUIRED", appErr.Reason)

	// Non-owner gets ErrSubscriptionNotFound
	_, err = h.paymentSvc.SetSubscriptionAutoRenew(ctx, h.user.ID+999, subAfterAct.ID, false, nil)
	assert.ErrorIs(t, err, ErrSubscriptionNotFound)

	// 5. Waffo Customer Portal URL issued for owner, rejected for non-owner
	portalURL, err := h.paymentSvc.CreateWaffoSubscriptionPortalURL(ctx, h.user.ID, subAfterAct.ID)
	require.NoError(t, err)
	assert.Equal(t, "https://portal.waffo.ai/portal#token=tok_portal_123", portalURL)

	_, err = h.paymentSvc.CreateWaffoSubscriptionPortalURL(ctx, h.user.ID+999, subAfterAct.ID)
	assert.ErrorIs(t, err, ErrSubscriptionNotFound)

	// 6. Lifecycle status transitions: past_due -> recovered -> canceling -> canceled
	sendStatus := func(evType string) {
		raw, hdr := h.signWaffoWebhook(t, map[string]any{
			"eventId":   "EVT_" + evType,
			"eventType": evType,
			"storeId":   h.waffoStoreID,
			"mode":      "prod",
			"data":      map[string]any{"subscriptionId": "SUB_waffo_001"},
		})
		require.NoError(t, h.paymentSvc.HandleWaffoSubscriptionWebhook(ctx, raw, hdr))
	}

	sendStatus("subscription.past_due")
	sPastDue, _ := h.client.UserSubscription.Get(ctx, subAfterAct.ID)
	assert.Equal(t, AutoRenewExternalStatusPastDue, sPastDue.AutoRenewExternalStatus)
	assert.Equal(t, 1, sPastDue.AutoRenewFailedCount)

	sendStatus("subscription.recovered")
	sRec, _ := h.client.UserSubscription.Get(ctx, subAfterAct.ID)
	assert.Equal(t, AutoRenewExternalStatusActive, sRec.AutoRenewExternalStatus)
	assert.Equal(t, 0, sRec.AutoRenewFailedCount)
	assert.Empty(t, sRec.AutoRenewLastError)

	sendStatus("subscription.canceling")
	sCanceling, _ := h.client.UserSubscription.Get(ctx, subAfterAct.ID)
	assert.Equal(t, AutoRenewExternalStatusCanceling, sCanceling.AutoRenewExternalStatus)
	assert.False(t, sCanceling.AutoRenew)

	sendStatus("subscription.canceled")
	sCanceled, _ := h.client.UserSubscription.Get(ctx, subAfterAct.ID)
	assert.Equal(t, AutoRenewExternalStatusCanceled, sCanceled.AutoRenewExternalStatus)
	assert.False(t, sCanceled.AutoRenew)

	// 7. Once Waffo subscription is canceled, user can enable Wallet/Card auto-renew on the same subscription!
	pid := h.plan.ID
	toggled, err := h.paymentSvc.SetSubscriptionAutoRenew(ctx, h.user.ID, subAfterAct.ID, true, &pid)
	require.NoError(t, err)
	assert.True(t, toggled.AutoRenew)
	assert.Equal(t, AutoRenewProviderWallet, toggled.AutoRenewProvider)
	assert.Empty(t, toggled.AutoRenewExternalID)
	require.NotNil(t, toggled.AutoRenewPlanID)
	assert.Equal(t, h.plan.ID, *toggled.AutoRenewPlanID)

	// And toggle back OFF
	toggledOff, err := h.paymentSvc.SetSubscriptionAutoRenew(ctx, h.user.ID, subAfterAct.ID, false, nil)
	require.NoError(t, err)
	assert.False(t, toggledOff.AutoRenew)
}
