//go:build unit

package service

import (
	"context"
	"database/sql"
	"errors"
	"strconv"
	"testing"
	"time"

	dbent "github.com/Wei-Shaw/sub2api/ent"
	"github.com/Wei-Shaw/sub2api/ent/enttest"
	"github.com/Wei-Shaw/sub2api/internal/payment"
	"github.com/Wei-Shaw/sub2api/internal/payment/provider"
	infraerrors "github.com/Wei-Shaw/sub2api/internal/pkg/errors"
	"github.com/stretchr/testify/require"
	stripe "github.com/stripe/stripe-go/v85"

	"entgo.io/ent/dialect"
	entsql "entgo.io/ent/dialect/sql"
	_ "modernc.org/sqlite"
)

type stubStripeAutoTopUpClient struct {
	instanceID     string
	publishableKey string
	customerID     string
	pmMap          map[string]*provider.StripePaymentMethodSummary
	detachedPMs    []string
	chargeCalls    []provider.StripeOffSessionChargeRequest
	chargeErr      error
	chargeStatus   string
}

func (c *stubStripeAutoTopUpClient) StripeInstanceID() string { return c.instanceID }
func (c *stubStripeAutoTopUpClient) GetPublishableKey() string {
	return c.publishableKey
}
func (c *stubStripeAutoTopUpClient) CreateCustomerAndSetupIntent(_ context.Context, existingCustomerID, _, _ string, _ int64) (*provider.StripeSetupIntentResult, error) {
	cid := existingCustomerID
	if cid == "" {
		cid = c.customerID
	}
	return &provider.StripeSetupIntentResult{
		CustomerID:     cid,
		SetupIntentID:  "seti_1",
		ClientSecret:   "seti_1_secret",
		PublishableKey: c.publishableKey,
	}, nil
}
func (c *stubStripeAutoTopUpClient) RetrievePaymentMethod(_ context.Context, pmID string) (*provider.StripePaymentMethodSummary, error) {
	pm, ok := c.pmMap[pmID]
	if !ok {
		return nil, errors.New("not found")
	}
	return pm, nil
}
func (c *stubStripeAutoTopUpClient) DetachPaymentMethod(_ context.Context, pmID string) error {
	c.detachedPMs = append(c.detachedPMs, pmID)
	return nil
}
func (c *stubStripeAutoTopUpClient) ChargeOffSession(_ context.Context, req provider.StripeOffSessionChargeRequest) (*provider.StripeOffSessionChargeResult, error) {
	c.chargeCalls = append(c.chargeCalls, req)
	if c.chargeErr != nil {
		return nil, c.chargeErr
	}
	status := c.chargeStatus
	if status == "" {
		status = payment.ProviderStatusPaid
	}
	amt := 50.0
	if parsed, err := strconv.ParseFloat(req.Amount, 64); err == nil && parsed > 0 {
		amt = parsed
	}
	return &provider.StripeOffSessionChargeResult{
		TradeNo:  "pi_auto_" + req.OrderID,
		Status:   status,
		Currency: "USD",
		Amount:   amt,
	}, nil
}

type autoTopUpTestUserRepo struct {
	UserRepository
	users map[int64]*User
}

func (r *autoTopUpTestUserRepo) GetByID(_ context.Context, id int64) (*User, error) {
	u, ok := r.users[id]
	if !ok {
		return nil, ErrUserNotFound
	}
	cloned := *u
	return &cloned, nil
}
func (r *autoTopUpTestUserRepo) UpdateBalance(_ context.Context, id int64, amount float64) error {
	if u, ok := r.users[id]; ok {
		u.Balance += amount
	}
	return nil
}

func TestAutoTopUpServiceLifecycleAndSafetyRails(t *testing.T) {
	t.Parallel()

	db, err := sql.Open("sqlite", "file:auto_topup_service_test?mode=memory&cache=shared")
	require.NoError(t, err)
	t.Cleanup(func() { _ = db.Close() })
	_, err = db.Exec("PRAGMA foreign_keys = ON")
	require.NoError(t, err)

	drv := entsql.OpenDB(dialect.SQLite, db)
	client := enttest.NewClient(t, enttest.WithOptions(dbent.Driver(drv)))
	t.Cleanup(func() { _ = client.Close() })

	ctx := context.Background()
	dbUser, err := client.User.Create().
		SetEmail("autotopup@example.com").
		SetPasswordHash("hash").
		SetUsername("auto_user").
		SetBalance(5).
		SetStatus(StatusActive).
		Save(ctx)
	require.NoError(t, err)

	userRepo := &autoTopUpTestUserRepo{
		users: map[int64]*User{
			dbUser.ID: {
				ID:       dbUser.ID,
				Email:    dbUser.Email,
				Username: dbUser.Username,
				Balance:  5.0,
				Status:   StatusActive,
			},
		},
	}

	settingRepo := &receiptTestSettingRepo{values: map[string]string{
		SettingKeySiteName: "Sub2API US",
	}}
	ensurePaymentAuditOrderActionUniqueIndex(t, ctx, client)
	configSvc := NewPaymentConfigService(client, settingRepo, nil)
	redeemRepo := &paymentFulfillmentRedeemRepo{}
	redeemSvc := NewRedeemService(redeemRepo, userRepo, nil, nil, nil, client, nil, nil)
	paymentSvc := NewPaymentService(client, payment.NewRegistry(), nil, redeemSvc, nil, configSvc, userRepo, nil, nil)

	stripeStub := &stubStripeAutoTopUpClient{
		instanceID:     "9",
		publishableKey: "pk_live_abc",
		customerID:     "cus_owner_1",
		pmMap: map[string]*provider.StripePaymentMethodSummary{
			"pm_mine": {
				ID:         "pm_mine",
				CustomerID: "cus_owner_1",
				Type:       "card",
				Brand:      "visa",
				Last4:      "4242",
				ExpMonth:   12,
				ExpYear:    2028,
			},
			"pm_other_customer": {
				ID:         "pm_other_customer",
				CustomerID: "cus_someone_else",
				Type:       "card",
				Brand:      "mastercard",
				Last4:      "9999",
			},
		},
	}

	now := time.Date(2026, 7, 10, 12, 0, 0, 0, time.UTC)
	svc := NewAutoTopUpService(client, paymentSvc, nil, userRepo, nil)
	svc.nowFn = func() time.Time { return now }
	svc.providerFactory = func(_ context.Context, preferredInstanceID string) (stripeAutoTopUpClient, string, string, error) {
		if preferredInstanceID != "" && preferredInstanceID != stripeStub.instanceID {
			return nil, "", "", errors.New("instance mismatch")
		}
		return stripeStub, stripeStub.instanceID, "USD", nil
	}

	// 1. SetupIntent creates customer and persists instance ID
	setupResp, err := svc.CreateSetupIntent(ctx, dbUser.ID)
	require.NoError(t, err)
	require.Equal(t, "cus_owner_1", setupResp.CustomerID)
	require.Equal(t, "seti_1_secret", setupResp.ClientSecret)

	// 2. Rejects attaching a payment method owned by a different Stripe customer (403)
	_, err = svc.UpdateConfig(ctx, dbUser.ID, UpdateAutoTopUpRequest{
		Enabled:         true,
		ThresholdAmount: 10,
		TopupAmount:     50,
		MonthlyCap:      100,
		PaymentMethodID: "pm_other_customer",
	})
	var appErr *infraerrors.ApplicationError
	require.True(t, errors.As(err, &appErr))
	require.Equal(t, int32(403), appErr.Code)

	// 3. Rejects invalid amounts (monthly_cap < topup_amount)
	_, err = svc.UpdateConfig(ctx, dbUser.ID, UpdateAutoTopUpRequest{
		Enabled:         true,
		ThresholdAmount: 10,
		TopupAmount:     50,
		MonthlyCap:      20,
		PaymentMethodID: "pm_mine",
	})
	require.True(t, errors.As(err, &appErr))
	require.Equal(t, int32(400), appErr.Code)

	// 4. Valid UpdateConfig saves card and enables auto top-up
	status, err := svc.UpdateConfig(ctx, dbUser.ID, UpdateAutoTopUpRequest{
		Enabled:         true,
		ThresholdAmount: 10,
		TopupAmount:     50,
		MonthlyCap:      75,
		PaymentMethodID: "pm_mine",
	})
	require.NoError(t, err)
	require.True(t, status.Enabled)
	require.True(t, status.HasPaymentMethod)
	require.Equal(t, "visa", status.CardBrand)
	require.Equal(t, "4242", status.CardLast4)

	// 5. Trigger executes charge, creates real PaymentOrder, credits balance, and supports PDF Receipt!
	require.NoError(t, svc.tryExecuteAutoTopUp(ctx, dbUser.ID, 5.0))
	require.Len(t, stripeStub.chargeCalls, 1)
	require.Equal(t, "autotopup@example.com", stripeStub.chargeCalls[0].ReceiptEmail)
	require.InDelta(t, 55.0, userRepo.users[dbUser.ID].Balance, 1e-6)

	orders, err := client.PaymentOrder.Query().All(ctx)
	require.NoError(t, err)
	require.Len(t, orders, 1)
	require.Equal(t, OrderStatusCompleted, orders[0].Status)
	require.True(t, isAutoTopUpOrder(orders[0]))

	receipt, err := paymentSvc.GetOrderReceipt(ctx, orders[0].ID, dbUser.ID)
	require.NoError(t, err)
	require.Equal(t, "Payment Receipt", receipt.DocumentTitle)
	require.Equal(t, 50.0, receipt.PayAmount)

	// 6. Cooldown blocks immediate second trigger even if balance drops below threshold
	userRepo.users[dbUser.ID].Balance = 2.0
	now = now.Add(2 * time.Minute)
	require.NoError(t, svc.tryExecuteAutoTopUp(ctx, dbUser.ID, 2.0))
	require.Len(t, stripeStub.chargeCalls, 1)

	// 7. Monthly cap ($75) blocks second $50 charge after cooldown (50 + 50 > 75)
	now = now.Add(10 * time.Minute)
	require.NoError(t, svc.tryExecuteAutoTopUp(ctx, dbUser.ID, 2.0))
	require.Len(t, stripeStub.chargeCalls, 1)

	// 8. Raise monthly cap to $500 and simulate 3 consecutive failures -> auto-pauses/disables!
	_, err = svc.UpdateConfig(ctx, dbUser.ID, UpdateAutoTopUpRequest{
		Enabled:         true,
		ThresholdAmount: 10,
		TopupAmount:     50,
		MonthlyCap:      500,
	})
	require.NoError(t, err)

	stripeStub.chargeErr = errors.New("card declined: insufficient_funds")
	for i := 0; i < 3; i++ {
		now = now.Add(10 * time.Minute)
		_ = svc.tryExecuteAutoTopUp(ctx, dbUser.ID, 2.0)
	}
	status, err = svc.GetConfig(ctx, dbUser.ID)
	require.NoError(t, err)
	require.False(t, status.Enabled)
	require.True(t, status.Paused)
	require.Equal(t, 3, status.ConsecutiveFailures)
	require.Contains(t, status.LastError, "insufficient_funds")

	// 8b. Explicit 3DS2 (authentication_required) error records structured recovery guidance
	_, err = svc.UpdateConfig(ctx, dbUser.ID, UpdateAutoTopUpRequest{
		Enabled:         true,
		ThresholdAmount: 10,
		TopupAmount:     50,
		MonthlyCap:      500,
	})
	require.NoError(t, err)
	stripeStub.chargeErr = &stripe.Error{
		Code: stripe.ErrorCodeAuthenticationRequired,
		Msg:  "This transaction requires 3D Secure authentication.",
	}
	now = now.Add(10 * time.Minute)
	err = svc.tryExecuteAutoTopUp(ctx, dbUser.ID, 2.0)
	require.Error(t, err)
	status, err = svc.GetConfig(ctx, dbUser.ID)
	require.NoError(t, err)
	require.Equal(t, "authentication_required: Bank requires 3D Secure verification to authorize this charge", status.LastError)

	// 9. RemovePaymentMethod detaches PM and resets state
	status, err = svc.RemovePaymentMethod(ctx, dbUser.ID)
	require.NoError(t, err)
	require.False(t, status.HasPaymentMethod)
	require.False(t, status.Enabled)
	require.Equal(t, 0, status.ConsecutiveFailures)
	require.Equal(t, []string{"pm_mine"}, stripeStub.detachedPMs)
}
