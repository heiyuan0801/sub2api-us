//go:build unit

package service

import (
	"context"
	"encoding/json"
	"testing"
	"time"

	dbent "github.com/Wei-Shaw/sub2api/ent"
	"github.com/Wei-Shaw/sub2api/internal/payment"
	infraerrors "github.com/Wei-Shaw/sub2api/internal/pkg/errors"
	"github.com/stretchr/testify/require"
)

func TestCalculateCreateOrderPayAmountWithRate(t *testing.T) {
	t.Run("balance order converts USD base to CNY when method exchange rate is set", func(t *testing.T) {
		payStr, payAmt, err := calculateCreateOrderPayAmountWithRate(10, 0, "CNY", payment.OrderTypeBalance, 0, 7.2)
		require.NoError(t, err)
		require.Equal(t, "72.00", payStr)
		require.Equal(t, 72.0, payAmt)
	})

	t.Run("balance order applies fee rate after USD-to-CNY conversion", func(t *testing.T) {
		payStr, payAmt, err := calculateCreateOrderPayAmountWithRate(10, 2.5, "CNY", payment.OrderTypeBalance, 0, 7.2)
		require.NoError(t, err)
		require.Equal(t, "73.80", payStr)
		require.Equal(t, 73.8, payAmt)
	})

	t.Run("balance order preserves legacy straight CNY when rate is 0", func(t *testing.T) {
		payStr, payAmt, err := calculateCreateOrderPayAmountWithRate(10, 0, "CNY", payment.OrderTypeBalance, 7.15, 0)
		require.NoError(t, err)
		require.Equal(t, "10.00", payStr)
		require.Equal(t, 10.0, payAmt)
	})

	t.Run("subscription falls back to method exchange rate when global subscription rate is unset", func(t *testing.T) {
		payStr, payAmt, err := calculateCreateOrderPayAmountWithRate(20, 0, "CNY", payment.OrderTypeSubscription, 0, 7.2)
		require.NoError(t, err)
		require.Equal(t, "144.00", payStr)
		require.Equal(t, 144.0, payAmt)
	})

	t.Run("subscription prefers explicit global subscription rate over method exchange rate", func(t *testing.T) {
		payStr, payAmt, err := calculateCreateOrderPayAmountWithRate(20, 0, "CNY", payment.OrderTypeSubscription, 7.15, 7.2)
		require.NoError(t, err)
		require.Equal(t, "143.00", payStr)
		require.Equal(t, 143.0, payAmt)
	})

	t.Run("USD currency method never converts even if rate passed", func(t *testing.T) {
		payStr, payAmt, err := calculateCreateOrderPayAmountWithRate(10, 0, "USD", payment.OrderTypeBalance, 0, 7.2)
		require.NoError(t, err)
		require.Equal(t, "10.00", payStr)
		require.Equal(t, 10.0, payAmt)
	})
}

func TestEasyPayExchangeRateMethodLimitsAndConsistency(t *testing.T) {
	ctx := context.Background()
	client := newPaymentConfigServiceTestClient(t)
	cfgSvc := NewPaymentConfigService(client, newStubSettingRepo(), nil)

	easyCfg, err := json.Marshal(map[string]string{
		"pid":          "1130",
		"pkey":         "test-key",
		"apiBase":      "https://api.keyingpay.org",
		"notifyUrl":    "https://openmo.dev/api/v1/payment/webhook/easypay",
		"returnUrl":    "https://openmo.dev/payment/result",
		"usdToCnyRate": "7.2",
	})
	require.NoError(t, err)

	_, err = client.PaymentProviderInstance.Create().
		SetProviderKey(payment.TypeEasyPay).
		SetName("KeyingPay").
		SetConfig(string(easyCfg)).
		SetSupportedTypes("alipay,wxpay").
		SetEnabled(true).
		SetPaymentMode("qrcode").
		Save(ctx)
	require.NoError(t, err)

	waffoCfg, err := json.Marshal(map[string]string{
		"currency": "USD",
	})
	require.NoError(t, err)
	_, err = client.PaymentProviderInstance.Create().
		SetProviderKey(payment.TypeWaffo).
		SetName("Waffo").
		SetConfig(string(waffoCfg)).
		SetSupportedTypes("waffo").
		SetEnabled(true).
		SetPaymentMode("redirect").
		Save(ctx)
	require.NoError(t, err)

	limits, err := cfgSvc.GetAvailableMethodLimits(ctx)
	require.NoError(t, err)
	require.Contains(t, limits.Methods, payment.TypeAlipay)
	require.Equal(t, "CNY", limits.Methods[payment.TypeAlipay].Currency)
	require.Equal(t, 7.2, limits.Methods[payment.TypeAlipay].ExchangeRate)
	require.Contains(t, limits.Methods, payment.TypeWxpay)
	require.Equal(t, 7.2, limits.Methods[payment.TypeWxpay].ExchangeRate)
	require.Contains(t, limits.Methods, payment.TypeWaffo)
	require.Equal(t, "USD", limits.Methods[payment.TypeWaffo].Currency)
	require.Equal(t, 0.0, limits.Methods[payment.TypeWaffo].ExchangeRate)

	cur, rate, err := cfgSvc.ValidateMethodCurrencyAndRateConsistency(ctx, payment.TypeAlipay)
	require.NoError(t, err)
	require.Equal(t, "CNY", cur)
	require.Equal(t, 7.2, rate)

	// Adding a second enabled EasyPay instance with a different exchange rate causes a conflict.
	easyCfg2, err := json.Marshal(map[string]string{
		"pid":          "1131",
		"pkey":         "test-key-2",
		"apiBase":      "https://api2.example.com",
		"notifyUrl":    "https://openmo.dev/api/v1/payment/webhook/easypay",
		"returnUrl":    "https://openmo.dev/payment/result",
		"usdToCnyRate": "7.5",
	})
	require.NoError(t, err)
	_, err = client.PaymentProviderInstance.Create().
		SetProviderKey(payment.TypeEasyPay).
		SetName("OtherEasyPay").
		SetConfig(string(easyCfg2)).
		SetSupportedTypes("alipay").
		SetEnabled(true).
		SetPaymentMode("qrcode").
		Save(ctx)
	require.NoError(t, err)

	_, _, err = cfgSvc.ValidateMethodCurrencyAndRateConsistency(ctx, payment.TypeAlipay)
	require.Error(t, err)
	require.Equal(t, "PAYMENT_METHOD_EXCHANGE_RATE_CONFLICT", infraerrors.Reason(err))
}

func TestEasyPayExchangeRateSnapshotSubjectDailyLimitAndFulfillment(t *testing.T) {
	ctx := context.Background()
	client := newPaymentConfigServiceTestClient(t)
	ensurePaymentAuditOrderActionUniqueIndex(t, ctx, client)

	user, err := client.User.Create().
		SetEmail("buyer@example.com").
		SetPasswordHash("hash").
		SetUsername("buyer").
		Save(ctx)
	require.NoError(t, err)

	sel := &payment.InstanceSelection{
		InstanceID:  "3",
		ProviderKey: payment.TypeEasyPay,
		PaymentMode: "qrcode",
		Config: map[string]string{
			"pid":          "1130",
			"usdToCnyRate": "7.2",
		},
	}
	snapshot := buildPaymentOrderProviderSnapshot(sel, CreateOrderRequest{PaymentType: payment.TypeAlipay})
	require.Equal(t, "CNY", snapshot["currency"])
	require.Equal(t, 7.2, snapshot["exchange_rate"])

	// Subject uses USD when EasyPay instance converts from USD, and CNY otherwise.
	svc := &PaymentService{entClient: client}
	require.Equal(t, "Sub2API 10.00 USD", svc.buildPaymentSubject(nil, 10, &PaymentConfig{}, sel))
	plainSel := &payment.InstanceSelection{
		InstanceID:  "4",
		ProviderKey: payment.TypeEasyPay,
		Config:      map[string]string{"pid": "1130"},
	}
	require.Equal(t, "Sub2API 10.00 CNY", svc.buildPaymentSubject(nil, 10, &PaymentConfig{}, plainSel))

	// Create a converted EasyPay balance order: $10 paid + $1 bonus = $11 credited, ¥72.00 payable.
	order, err := client.PaymentOrder.Create().
		SetUserID(user.ID).
		SetUserEmail(user.Email).
		SetUserName(user.Username).
		SetAmount(11.00).
		SetPayAmount(72.00).
		SetFeeRate(0).
		SetBonusAmount(1.00).
		SetRechargeCode("PAY-FX-1").
		SetOutTradeNo("ORD-FX-1001").
		SetPaymentType(payment.TypeAlipay).
		SetPaymentTradeNo("").
		SetOrderType(payment.OrderTypeBalance).
		SetStatus(OrderStatusPending).
		SetExpiresAt(time.Now().Add(30 * time.Minute)).
		SetClientIP("127.0.0.1").
		SetSrcHost("openmo.dev").
		SetProviderInstanceID("3").
		SetProviderKey(payment.TypeEasyPay).
		SetProviderSnapshot(snapshot).
		Save(ctx)
	require.NoError(t, err)

	require.Equal(t, "CNY", PaymentOrderCurrency(order))
	require.Equal(t, 10.00, paymentOrderDailyLimitContribution(order))
	require.Equal(t, 10.00, affiliateRebateBaseAmount(order))
	require.Equal(t, 36.00, calculateGatewayRefundAmount(order.Amount, order.PayAmount, 5.50, PaymentOrderCurrency(order)))

	// Unconverted legacy order preserves PayAmount directly for daily limit.
	legacyOrder := &dbent.PaymentOrder{OrderType: payment.OrderTypeBalance, PayAmount: 50.00}
	require.Equal(t, 50.00, paymentOrderDailyLimitContribution(legacyOrder))

	// Webhook mismatch: paying ¥10.00 for a ¥72.00 order must be rejected.
	var credited float64
	userRepo := &mockUserRepo{
		getByIDUser: &User{ID: user.ID, Email: user.Email, Status: payment.EntityStatusActive},
		updateBalanceFn: func(_ context.Context, _ int64, delta float64) error {
			credited += delta
			return nil
		},
	}
	svc.userRepo = userRepo
	svc.redeemService = NewRedeemService(&paymentFulfillmentRedeemRepo{}, userRepo, nil, &paymentFulfillmentRedeemCacheStub{}, nil, client, nil, nil)

	err = svc.HandlePaymentNotification(ctx, &payment.PaymentNotification{
		OrderID:  "ORD-FX-1001",
		TradeNo:  "KP-BAD-1",
		Amount:   10.00,
		Status:   payment.NotificationStatusSuccess,
		Metadata: map[string]string{"pid": "1130"},
	}, payment.TypeEasyPay)
	require.Error(t, err)
	require.Contains(t, err.Error(), "amount mismatch")
	require.Equal(t, 0.0, credited)

	// Webhook match: paying ¥72.00 fulfills and credits $11.00 USD (NOT $72.00).
	err = svc.HandlePaymentNotification(ctx, &payment.PaymentNotification{
		OrderID:  "ORD-FX-1001",
		TradeNo:  "KP-OK-1",
		Amount:   72.00,
		Status:   payment.NotificationStatusSuccess,
		Metadata: map[string]string{"pid": "1130"},
	}, payment.TypeEasyPay)
	require.NoError(t, err)
	require.Equal(t, 11.00, credited)

	reloaded, err := client.PaymentOrder.Get(ctx, order.ID)
	require.NoError(t, err)
	require.Equal(t, OrderStatusCompleted, reloaded.Status)
}
