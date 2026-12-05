//go:build unit

package service

import (
	"context"
	"database/sql"
	"errors"
	"testing"
	"time"

	dbent "github.com/Wei-Shaw/sub2api/ent"
	"github.com/Wei-Shaw/sub2api/ent/enttest"
	"github.com/Wei-Shaw/sub2api/internal/payment"
	infraerrors "github.com/Wei-Shaw/sub2api/internal/pkg/errors"
	"github.com/stretchr/testify/require"

	"entgo.io/ent/dialect"
	entsql "entgo.io/ent/dialect/sql"
	_ "modernc.org/sqlite"
)

type receiptTestSettingRepo struct {
	SettingRepository
	values map[string]string
}

func (r *receiptTestSettingRepo) GetMultiple(_ context.Context, keys []string) (map[string]string, error) {
	out := make(map[string]string, len(keys))
	for _, k := range keys {
		if v, ok := r.values[k]; ok {
			out[k] = v
		}
	}
	return out, nil
}

func (r *receiptTestSettingRepo) GetValue(_ context.Context, key string) (string, error) {
	return r.values[key], nil
}

type receiptTestUserRepo struct {
	UserRepository
	users map[int64]*User
}

func (r *receiptTestUserRepo) GetByID(_ context.Context, id int64) (*User, error) {
	u, ok := r.users[id]
	if !ok {
		return nil, ErrUserNotFound
	}
	cloned := *u
	return &cloned, nil
}

func TestResolvePaymentReceiptEmail(t *testing.T) {
	t.Parallel()

	require.Equal(t, "alice@example.com", resolvePaymentReceiptEmail("  alice@example.com  "))
	require.Equal(t, "", resolvePaymentReceiptEmail(""))
	require.Equal(t, "", resolvePaymentReceiptEmail("not-an-email"))
	require.Equal(t, "", resolvePaymentReceiptEmail("Alice <alice@example.com>"))
	require.Equal(t, "", resolvePaymentReceiptEmail("linuxdo-123@linuxdo-connect.invalid"))
	require.Equal(t, "", resolvePaymentReceiptEmail("user@example.invalid"))
}

func TestBuildProviderCreatePaymentRequestPassesReceiptEmail(t *testing.T) {
	t.Parallel()

	req := buildProviderCreatePaymentRequest(CreateOrderRequest{
		PaymentType:  payment.TypeStripe,
		ReceiptEmail: "  buyer@example.com ",
	}, &payment.InstanceSelection{SupportedTypes: "card,link"}, "sub2_123", "50.00", "Sub2API 50.00 USD")

	require.Equal(t, "buyer@example.com", req.ReceiptEmail)
	require.Equal(t, "card,link", req.InstanceSubMethods)

	reqSynthetic := buildProviderCreatePaymentRequest(CreateOrderRequest{
		PaymentType:  payment.TypeStripe,
		ReceiptEmail: "wechat-99@wechat-connect.invalid",
	}, nil, "sub2_124", "10.00", "Sub2API 10.00 USD")
	require.Equal(t, "", reqSynthetic.ReceiptEmail)
}

func TestPaymentServiceGetOrderReceipt(t *testing.T) {
	t.Parallel()

	db, err := sql.Open("sqlite", "file:payment_receipt_service_test?mode=memory&cache=shared")
	require.NoError(t, err)
	t.Cleanup(func() { _ = db.Close() })
	_, err = db.Exec("PRAGMA foreign_keys = ON")
	require.NoError(t, err)

	drv := entsql.OpenDB(dialect.SQLite, db)
	client := enttest.NewClient(t, enttest.WithOptions(dbent.Driver(drv)))
	t.Cleanup(func() { _ = client.Close() })

	ctx := context.Background()
	owner, err := client.User.Create().
		SetEmail("owner@example.com").
		SetPasswordHash("hash").
		SetUsername("owner_user").
		Save(ctx)
	require.NoError(t, err)

	other, err := client.User.Create().
		SetEmail("other@example.com").
		SetPasswordHash("hash").
		SetUsername("other_user").
		Save(ctx)
	require.NoError(t, err)

	paidAt := time.Date(2026, 5, 18, 14, 30, 0, 0, time.UTC)
	completedOrder, err := client.PaymentOrder.Create().
		SetUserID(owner.ID).
		SetUserEmail(owner.Email).
		SetUserName(owner.Username).
		SetAmount(55).
		SetPayAmount(50).
		SetBonusAmount(5).
		SetFeeRate(0).
		SetRechargeCode("RC-1").
		SetOutTradeNo("sub2_20260518ABCDEFGH").
		SetPaymentType(payment.TypeStripe).
		SetPaymentTradeNo("pi_receipt_1").
		SetOrderType(payment.OrderTypeBalance).
		SetStatus(OrderStatusCompleted).
		SetPaidAt(paidAt).
		SetExpiresAt(paidAt.Add(time.Hour)).
		SetClientIP("127.0.0.1").
		SetSrcHost("api.example.com").
		SetProviderSnapshot(map[string]any{"currency": "USD"}).
		Save(ctx)
	require.NoError(t, err)

	pendingOrder, err := client.PaymentOrder.Create().
		SetUserID(owner.ID).
		SetUserEmail(owner.Email).
		SetUserName(owner.Username).
		SetAmount(25).
		SetPayAmount(25).
		SetFeeRate(0).
		SetRechargeCode("RC-2").
		SetOutTradeNo("sub2_20260518PENDING1").
		SetPaymentType(payment.TypeStripe).
		SetPaymentTradeNo("pi_receipt_2").
		SetOrderType(payment.OrderTypeBalance).
		SetStatus(OrderStatusPending).
		SetExpiresAt(paidAt.Add(time.Hour)).
		SetClientIP("127.0.0.1").
		SetSrcHost("api.example.com").
		SetProviderSnapshot(map[string]any{"currency": "USD"}).
		Save(ctx)
	require.NoError(t, err)

	refundedOrder, err := client.PaymentOrder.Create().
		SetUserID(owner.ID).
		SetUserEmail("linuxdo-1@linuxdo-connect.invalid").
		SetUserName("synth_user").
		SetAmount(100).
		SetPayAmount(100).
		SetRefundAmount(40).
		SetFeeRate(0).
		SetRechargeCode("RC-3").
		SetOutTradeNo("sub2_20260518PARTREF1").
		SetPaymentType(payment.TypeStripe).
		SetPaymentTradeNo("pi_receipt_3").
		SetOrderType(payment.OrderTypeBalance).
		SetStatus(OrderStatusPartiallyRefunded).
		SetPaidAt(paidAt).
		SetExpiresAt(paidAt.Add(time.Hour)).
		SetClientIP("127.0.0.1").
		SetSrcHost("api.example.com").
		SetProviderSnapshot(map[string]any{"currency": "USD"}).
		Save(ctx)
	require.NoError(t, err)

	settingRepo := &receiptTestSettingRepo{values: map[string]string{
		SettingKeySiteName:               "CloudRelay AI",
		SettingKeySupportEmail:           "support@cloudrelay.ai",
		SettingKeyReceiptMerchantAddress: "100 Market St, San Francisco, CA",
		SettingKeyReceiptMerchantTaxID:   "US-EIN-12-3456789",
		SettingKeyReceiptFooterNote:      "Thank you for your purchase.",
	}}
	configSvc := NewPaymentConfigService(client, settingRepo, nil)
	userRepo := &receiptTestUserRepo{users: map[int64]*User{
		owner.ID: {
			ID:             owner.ID,
			Email:          owner.Email,
			Username:       owner.Username,
			BillingName:    "Acme Labs Inc.",
			BillingAddress: "500 Howard St, SF",
			BillingCountry: "United States",
			BillingTaxID:   "EU123456789",
		},
	}}
	svc := NewPaymentService(client, payment.NewRegistry(), nil, nil, nil, configSvc, userRepo, nil, nil)

	// 1. Completed order returns full receipt with seller fallback to site_name & support_email
	receipt, err := svc.GetOrderReceipt(ctx, completedOrder.ID, owner.ID)
	require.NoError(t, err)
	require.Equal(t, "Payment Receipt", receipt.DocumentTitle)
	require.Equal(t, "REC-1-20260518", receipt.ReceiptNumber)
	require.Equal(t, completedOrder.ID, receipt.OrderID)
	require.Equal(t, "sub2_20260518ABCDEFGH", receipt.OutTradeNo)
	require.Equal(t, "USD", receipt.Currency)
	require.Equal(t, 50.0, receipt.PayAmount)
	require.Equal(t, 55.0, receipt.CreditAmount)
	require.Equal(t, 5.0, receipt.BonusAmount)
	require.Equal(t, 0.0, receipt.RefundAmount)
	require.Equal(t, "CloudRelay AI", receipt.Seller.Name)
	require.Equal(t, "support@cloudrelay.ai", receipt.Seller.Email)
	require.Equal(t, "100 Market St, San Francisco, CA", receipt.Seller.Address)
	require.Equal(t, "US-EIN-12-3456789", receipt.Seller.TaxID)
	require.Equal(t, "Thank you for your purchase.", receipt.Seller.FooterNote)
	require.Equal(t, "Acme Labs Inc.", receipt.Buyer.Name)
	require.Equal(t, "owner@example.com", receipt.Buyer.Email)
	require.Equal(t, "500 Howard St, SF", receipt.Buyer.Address)
	require.Equal(t, "United States", receipt.Buyer.Country)
	require.Equal(t, "EU123456789", receipt.Buyer.TaxID)

	// 2. Explicit receipt_merchant_name & receipt_merchant_email override fallbacks
	settingRepo.values[SettingKeyReceiptMerchantName] = "CloudRelay LLC"
	settingRepo.values[SettingKeyReceiptMerchantEmail] = "billing@cloudrelay.ai"
	receipt2, err := svc.GetOrderReceipt(ctx, completedOrder.ID, owner.ID)
	require.NoError(t, err)
	require.Equal(t, "CloudRelay LLC", receipt2.Seller.Name)
	require.Equal(t, "billing@cloudrelay.ai", receipt2.Seller.Email)

	// 3. Partially refunded order is eligible; synthetic email is stripped and buyer falls back to username
	userRepo.users[owner.ID] = &User{
		ID:       owner.ID,
		Email:    "linuxdo-1@linuxdo-connect.invalid",
		Username: "synth_user",
	}
	receipt3, err := svc.GetOrderReceipt(ctx, refundedOrder.ID, owner.ID)
	require.NoError(t, err)
	require.Equal(t, OrderStatusPartiallyRefunded, receipt3.Status)
	require.Equal(t, 40.0, receipt3.RefundAmount)
	require.Equal(t, "synth_user", receipt3.Buyer.Name)
	require.Equal(t, "", receipt3.Buyer.Email)

	// 4. Other user cannot access receipt (403)
	_, err = svc.GetOrderReceipt(ctx, completedOrder.ID, other.ID)
	var appErr *infraerrors.ApplicationError
	require.True(t, errors.As(err, &appErr))
	require.Equal(t, int32(403), appErr.Code)

	// 5. Pending order cannot generate receipt (400)
	_, err = svc.GetOrderReceipt(ctx, pendingOrder.ID, owner.ID)
	require.True(t, errors.As(err, &appErr))
	require.Equal(t, int32(400), appErr.Code)
	require.Equal(t, "RECEIPT_NOT_AVAILABLE", appErr.Reason)

	// 6. Missing order returns 404
	_, err = svc.GetOrderReceipt(ctx, 999999, owner.ID)
	require.True(t, errors.As(err, &appErr))
	require.Equal(t, int32(404), appErr.Code)
}
