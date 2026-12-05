//go:build unit

package provider

import (
	"bytes"
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"testing"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/payment"
	"github.com/stretchr/testify/require"
	stripe "github.com/stripe/stripe-go/v85"
)

type stripeRefundBackend struct {
	params []*stripe.RefundCreateParams
}

func (b *stripeRefundBackend) Call(_ string, _ string, _ string, params stripe.ParamsContainer, v stripe.LastResponseSetter) error {
	b.params = append(b.params, params.(*stripe.RefundCreateParams))
	refund := v.(*stripe.Refund)
	refund.ID = "re_123"
	refund.Status = stripe.RefundStatusSucceeded
	return nil
}

func (*stripeRefundBackend) CallStreaming(string, string, string, stripe.ParamsContainer, stripe.StreamingLastResponseSetter) error {
	return nil
}

func (*stripeRefundBackend) CallRaw(string, string, string, []byte, *stripe.Params, stripe.LastResponseSetter) error {
	return nil
}

func (*stripeRefundBackend) CallMultipart(string, string, string, string, *bytes.Buffer, *stripe.Params, stripe.LastResponseSetter) error {
	return nil
}

func (*stripeRefundBackend) SetMaxNetworkRetries(int64) {}

func TestStripeRefundUsesStableAmountSpecificIdempotencyKey(t *testing.T) {
	backend := &stripeRefundBackend{}
	client := stripe.NewClient("sk_test", stripe.WithBackends(&stripe.Backends{API: backend}))
	provider := &Stripe{
		config:      map[string]string{"currency": "CNY"},
		initialized: true,
		sc:          client,
	}

	refund := func(amount string) {
		_, err := provider.Refund(context.Background(), payment.RefundRequest{
			TradeNo: "pi_123",
			OrderID: "sub2_order_456",
			Amount:  amount,
		})
		require.NoError(t, err)
	}

	refund("12.34")
	refund("12.34")
	refund("12.35")

	require.Len(t, backend.params, 3)
	require.Equal(t, int64(1234), *backend.params[0].Amount)
	require.Equal(t, "re-sub2_order_456-1234", *backend.params[0].IdempotencyKey)
	require.Equal(t, backend.params[0].IdempotencyKey, backend.params[1].IdempotencyKey)
	require.Equal(t, int64(1235), *backend.params[2].Amount)
	require.Equal(t, "re-sub2_order_456-1235", *backend.params[2].IdempotencyKey)
	require.NotEqual(t, *backend.params[0].IdempotencyKey, *backend.params[2].IdempotencyKey)
}

type stripePaymentIntentBackend struct {
	params []*stripe.PaymentIntentCreateParams
}

func (b *stripePaymentIntentBackend) Call(_ string, _ string, _ string, params stripe.ParamsContainer, v stripe.LastResponseSetter) error {
	b.params = append(b.params, params.(*stripe.PaymentIntentCreateParams))
	pi := v.(*stripe.PaymentIntent)
	pi.ID = "pi_test_123"
	pi.ClientSecret = "pi_test_123_secret_abc"
	return nil
}

func (*stripePaymentIntentBackend) CallStreaming(string, string, string, stripe.ParamsContainer, stripe.StreamingLastResponseSetter) error {
	return nil
}

func (*stripePaymentIntentBackend) CallRaw(string, string, string, []byte, *stripe.Params, stripe.LastResponseSetter) error {
	return nil
}

func (*stripePaymentIntentBackend) CallMultipart(string, string, string, string, *bytes.Buffer, *stripe.Params, stripe.LastResponseSetter) error {
	return nil
}

func (*stripePaymentIntentBackend) SetMaxNetworkRetries(int64) {}

func TestStripeCreatePaymentSetsReceiptEmailWhenProvided(t *testing.T) {
	backend := &stripePaymentIntentBackend{}
	client := stripe.NewClient("sk_test", stripe.WithBackends(&stripe.Backends{API: backend}))
	prov := &Stripe{
		config:      map[string]string{"currency": "USD"},
		initialized: true,
		sc:          client,
	}

	resp, err := prov.CreatePayment(context.Background(), payment.CreatePaymentRequest{
		OrderID:      "sub2_order_1",
		Amount:       "25.00",
		PaymentType:  payment.TypeStripe,
		Subject:      "API Credit Top-up",
		ReceiptEmail: "  alice@example.com ",
	})
	require.NoError(t, err)
	require.Equal(t, "pi_test_123", resp.TradeNo)
	require.Len(t, backend.params, 1)
	require.NotNil(t, backend.params[0].ReceiptEmail)
	require.Equal(t, "alice@example.com", *backend.params[0].ReceiptEmail)

	_, err = prov.CreatePayment(context.Background(), payment.CreatePaymentRequest{
		OrderID:      "sub2_order_2",
		Amount:       "10.00",
		PaymentType:  payment.TypeStripe,
		Subject:      "API Credit Top-up",
		ReceiptEmail: "   ",
	})
	require.NoError(t, err)
	require.Len(t, backend.params, 2)
	require.Nil(t, backend.params[1].ReceiptEmail)
}

type stripeAutoTopUpMockBackend struct {
	customerParams *stripe.CustomerCreateParams
	setupParams    *stripe.SetupIntentCreateParams
	piParams       *stripe.PaymentIntentCreateParams
	detachedPath   string
}

func (b *stripeAutoTopUpMockBackend) Call(_ string, path string, _ string, params stripe.ParamsContainer, v stripe.LastResponseSetter) error {
	switch target := v.(type) {
	case *stripe.Customer:
		if p, ok := params.(*stripe.CustomerCreateParams); ok {
			b.customerParams = p
		}
		target.ID = "cus_test_1"
	case *stripe.SetupIntent:
		if p, ok := params.(*stripe.SetupIntentCreateParams); ok {
			b.setupParams = p
		}
		target.ID = "seti_test_1"
		target.ClientSecret = "seti_test_1_secret_xyz"
	case *stripe.PaymentMethod:
		if path == "/v1/payment_methods/pm_test_1/detach" {
			b.detachedPath = path
		}
		target.ID = "pm_test_1"
		target.Type = stripe.PaymentMethodTypeCard
		target.Customer = &stripe.Customer{ID: "cus_test_1"}
		target.Card = &stripe.PaymentMethodCard{
			Brand:    stripe.PaymentMethodCardBrandVisa,
			Last4:    "4242",
			ExpMonth: 12,
			ExpYear:  2028,
		}
	case *stripe.PaymentIntent:
		if p, ok := params.(*stripe.PaymentIntentCreateParams); ok {
			b.piParams = p
		}
		target.ID = "pi_autotopup_1"
		target.Status = stripe.PaymentIntentStatusSucceeded
		target.Currency = "usd"
		target.Amount = 5000
	}
	return nil
}

func (*stripeAutoTopUpMockBackend) CallStreaming(string, string, string, stripe.ParamsContainer, stripe.StreamingLastResponseSetter) error {
	return nil
}
func (*stripeAutoTopUpMockBackend) CallRaw(string, string, string, []byte, *stripe.Params, stripe.LastResponseSetter) error {
	return nil
}
func (*stripeAutoTopUpMockBackend) CallMultipart(string, string, string, string, *bytes.Buffer, *stripe.Params, stripe.LastResponseSetter) error {
	return nil
}
func (*stripeAutoTopUpMockBackend) SetMaxNetworkRetries(int64) {}

func TestStripeAutoTopUpMethods(t *testing.T) {
	backend := &stripeAutoTopUpMockBackend{}
	client := stripe.NewClient("sk_test", stripe.WithBackends(&stripe.Backends{API: backend}))
	prov := &Stripe{
		instanceID:  "7",
		config:      map[string]string{"currency": "USD", "publishableKey": "pk_test_123"},
		initialized: true,
		sc:          client,
	}

	setupRes, err := prov.CreateCustomerAndSetupIntent(context.Background(), "", "dev@example.com", "dev", 42)
	require.NoError(t, err)
	require.Equal(t, "cus_test_1", setupRes.CustomerID)
	require.Equal(t, "seti_test_1_secret_xyz", setupRes.ClientSecret)
	require.Equal(t, "pk_test_123", setupRes.PublishableKey)
	require.NotNil(t, backend.customerParams)
	require.Equal(t, "dev@example.com", *backend.customerParams.Email)
	require.NotNil(t, backend.customerParams.IdempotencyKey)
	require.Equal(t, "cus-u42-7", *backend.customerParams.IdempotencyKey)
	require.NotNil(t, backend.setupParams)
	require.Equal(t, "cus_test_1", *backend.setupParams.Customer)

	pm, err := prov.RetrievePaymentMethod(context.Background(), "pm_test_1")
	require.NoError(t, err)
	require.Equal(t, "cus_test_1", pm.CustomerID)
	require.Equal(t, "visa", pm.Brand)
	require.Equal(t, "4242", pm.Last4)
	require.Equal(t, 12, pm.ExpMonth)
	require.Equal(t, 2028, pm.ExpYear)

	chargeRes, err := prov.ChargeOffSession(context.Background(), StripeOffSessionChargeRequest{
		OrderID:         "sub2_auto_1",
		CustomerID:      "cus_test_1",
		PaymentMethodID: "pm_test_1",
		Amount:          "50.00",
		Subject:         "Auto Top-Up ($50.00 USD)",
		ReceiptEmail:    "dev@example.com",
	})
	require.NoError(t, err)
	require.Equal(t, "pi_autotopup_1", chargeRes.TradeNo)
	require.Equal(t, payment.ProviderStatusPaid, chargeRes.Status)
	require.Equal(t, "USD", chargeRes.Currency)
	require.Equal(t, 50.0, chargeRes.Amount)
	require.NotNil(t, backend.piParams)
	require.True(t, *backend.piParams.Confirm)
	require.True(t, *backend.piParams.OffSession)
	require.Equal(t, "autotopup-sub2_auto_1", *backend.piParams.IdempotencyKey)
	require.Equal(t, "dev@example.com", *backend.piParams.ReceiptEmail)

	require.NoError(t, prov.DetachPaymentMethod(context.Background(), "pm_test_1"))
	require.Equal(t, "/v1/payment_methods/pm_test_1/detach", backend.detachedPath)
}

func TestStripeCreatePaymentAutomaticPaymentMethods(t *testing.T) {
	t.Run("enabled omits payment_method_types and sets automatic_payment_methods", func(t *testing.T) {
		backend := &stripePaymentIntentBackend{}
		client := stripe.NewClient("sk_test", stripe.WithBackends(&stripe.Backends{API: backend}))
		prov := &Stripe{
			config: map[string]string{
				"currency":                "USD",
				"automaticPaymentMethods": "true",
			},
			initialized: true,
			sc:          client,
		}

		resp, err := prov.CreatePayment(context.Background(), payment.CreatePaymentRequest{
			OrderID:            "sub2_auto_pm_1",
			Amount:             "15.00",
			PaymentType:        payment.TypeStripe,
			Subject:            "Top-up",
			InstanceSubMethods: "card,wxpay",
		})
		require.NoError(t, err)
		require.Equal(t, "pi_test_123", resp.TradeNo)
		require.Len(t, backend.params, 1)
		require.NotNil(t, backend.params[0].AutomaticPaymentMethods)
		require.NotNil(t, backend.params[0].AutomaticPaymentMethods.Enabled)
		require.True(t, *backend.params[0].AutomaticPaymentMethods.Enabled)
		require.Empty(t, backend.params[0].PaymentMethodTypes)
		require.Nil(t, backend.params[0].PaymentMethodOptions)
	})

	t.Run("default false preserves explicit payment_method_types", func(t *testing.T) {
		backend := &stripePaymentIntentBackend{}
		client := stripe.NewClient("sk_test", stripe.WithBackends(&stripe.Backends{API: backend}))
		prov := &Stripe{
			config: map[string]string{
				"currency": "USD",
			},
			initialized: true,
			sc:          client,
		}

		_, err := prov.CreatePayment(context.Background(), payment.CreatePaymentRequest{
			OrderID:            "sub2_explicit_pm_1",
			Amount:             "15.00",
			PaymentType:        payment.TypeStripe,
			Subject:            "Top-up",
			InstanceSubMethods: "card,link",
		})
		require.NoError(t, err)
		require.Len(t, backend.params, 1)
		require.Nil(t, backend.params[0].AutomaticPaymentMethods)
		require.Len(t, backend.params[0].PaymentMethodTypes, 2)
		require.Equal(t, "card", *backend.params[0].PaymentMethodTypes[0])
		require.Equal(t, "link", *backend.params[0].PaymentMethodTypes[1])
	})
}

func TestStripeCreatePaymentSetsRadarUserIDAndCustomer(t *testing.T) {
	backend := &stripePaymentIntentBackend{}
	client := stripe.NewClient("sk_test", stripe.WithBackends(&stripe.Backends{API: backend}))
	prov := &Stripe{
		config:      map[string]string{"currency": "USD"},
		initialized: true,
		sc:          client,
	}

	_, err := prov.CreatePayment(context.Background(), payment.CreatePaymentRequest{
		OrderID:     "sub2_radar_1",
		Amount:      "20.00",
		PaymentType: payment.TypeStripe,
		Subject:     "API Credits",
		UserID:      101,
		CustomerID:  "  cus_radar_101  ",
	})
	require.NoError(t, err)
	require.Len(t, backend.params, 1)
	require.Equal(t, "101", backend.params[0].Metadata["user_id"])
	require.Equal(t, "sub2_radar_1", backend.params[0].Metadata["orderId"])
	require.NotNil(t, backend.params[0].Customer)
	require.Equal(t, "cus_radar_101", *backend.params[0].Customer)

	_, err = prov.CreatePayment(context.Background(), payment.CreatePaymentRequest{
		OrderID:     "sub2_radar_2",
		Amount:      "10.00",
		PaymentType: payment.TypeStripe,
		Subject:     "API Credits",
		UserID:      0,
		CustomerID:  "   ",
	})
	require.NoError(t, err)
	require.Len(t, backend.params, 2)
	_, hasUserID := backend.params[1].Metadata["user_id"]
	require.False(t, hasUserID)
	require.Nil(t, backend.params[1].Customer)
}

type stripeErrorBackend struct {
	err    error
	status stripe.PaymentIntentStatus
}

func (b *stripeErrorBackend) Call(_ string, _ string, _ string, _ stripe.ParamsContainer, v stripe.LastResponseSetter) error {
	if b.err != nil {
		return b.err
	}
	if pi, ok := v.(*stripe.PaymentIntent); ok {
		pi.ID = "pi_err_1"
		pi.Status = b.status
		pi.Currency = "usd"
		pi.Amount = 5000
	}
	return nil
}
func (*stripeErrorBackend) CallStreaming(string, string, string, stripe.ParamsContainer, stripe.StreamingLastResponseSetter) error {
	return nil
}
func (*stripeErrorBackend) CallRaw(string, string, string, []byte, *stripe.Params, stripe.LastResponseSetter) error {
	return nil
}
func (*stripeErrorBackend) CallMultipart(string, string, string, string, *bytes.Buffer, *stripe.Params, stripe.LastResponseSetter) error {
	return nil
}
func (*stripeErrorBackend) SetMaxNetworkRetries(int64) {}

func TestStripeChargeOffSessionAuthenticationRequired(t *testing.T) {
	cases := []struct {
		name    string
		backend *stripeErrorBackend
	}{
		{
			name: "stripe error code authentication_required",
			backend: &stripeErrorBackend{
				err: &stripe.Error{
					Code: stripe.ErrorCodeAuthenticationRequired,
					Msg:  "This transaction requires authentication.",
				},
			},
		},
		{
			name: "stripe decline code authentication_required",
			backend: &stripeErrorBackend{
				err: &stripe.Error{
					Code:        stripe.ErrorCodeCardDeclined,
					DeclineCode: stripe.DeclineCodeAuthenticationRequired,
					Msg:         "Card requires 3DS.",
				},
			},
		},
		{
			name: "payment intent status requires_action",
			backend: &stripeErrorBackend{
				status: stripe.PaymentIntentStatusRequiresAction,
			},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			client := stripe.NewClient("sk_test", stripe.WithBackends(&stripe.Backends{API: tc.backend}))
			prov := &Stripe{
				instanceID:  "7",
				config:      map[string]string{"currency": "USD"},
				initialized: true,
				sc:          client,
			}

			_, err := prov.ChargeOffSession(context.Background(), StripeOffSessionChargeRequest{
				OrderID:         "sub2_auto_3ds",
				CustomerID:      "cus_3ds",
				PaymentMethodID: "pm_3ds",
				Amount:          "50.00",
				Subject:         "Auto Top-Up",
			})
			require.Error(t, err)
			require.True(t, IsStripeAuthenticationRequired(err))
			require.Equal(t, "authentication_required: Bank requires 3D Secure verification to authorize this charge", err.Error())
		})
	}
}

func signStripeTestWebhook(payload, secret string, ts time.Time) string {
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write([]byte(fmt.Sprintf("%d.%s", ts.Unix(), payload)))
	sig := hex.EncodeToString(mac.Sum(nil))
	return fmt.Sprintf("t=%d,v1=%s", ts.Unix(), sig)
}

func TestStripeVerifyNotificationProcessingAndEarlyFraudWarning(t *testing.T) {
	secret := "whsec_unit_test_secret"
	prov := &Stripe{
		instanceID: "12",
		config: map[string]string{
			"secretKey":     "sk_test_unit",
			"webhookSecret": secret,
			"currency":      "USD",
		},
	}
	now := time.Now().UTC()

	t.Run("payment_intent.processing returns pending notification", func(t *testing.T) {
		payload := fmt.Sprintf(`{
			"id": "evt_proc_1",
			"object": "event",
			"api_version": "2024-06-20",
			"type": "payment_intent.processing",
			"created": %d,
			"livemode": false,
			"data": {
				"object": {
					"id": "pi_proc_1",
					"object": "payment_intent",
					"amount": 2500,
					"amount_received": 0,
					"currency": "usd",
					"status": "processing",
					"metadata": {"orderId": "sub2_proc_1"}
				}
			}
		}`, now.Unix())
		sig := signStripeTestWebhook(payload, secret, now)

		n, err := prov.VerifyNotification(context.Background(), payload, map[string]string{"stripe-signature": sig})
		require.NoError(t, err)
		require.NotNil(t, n)
		require.Equal(t, payment.ProviderStatusPending, n.Status)
		require.Equal(t, "pi_proc_1", n.TradeNo)
		require.Equal(t, "sub2_proc_1", n.OrderID)
		require.InDelta(t, 25.0, n.Amount, 1e-6)
		require.NotNil(t, n.Stripe)
		require.Equal(t, "payment_intent.processing", n.Stripe.EventType)
		require.Equal(t, "pi_proc_1", n.Stripe.PaymentIntentID)
	})

	t.Run("radar.early_fraud_warning.created extracts EFW fields", func(t *testing.T) {
		payload := fmt.Sprintf(`{
			"id": "evt_efw_1",
			"object": "event",
			"api_version": "2024-06-20",
			"type": "radar.early_fraud_warning.created",
			"created": %d,
			"livemode": false,
			"data": {
				"object": {
					"id": "issfr_12345",
					"object": "radar.early_fraud_warning",
					"actionable": true,
					"charge": "ch_efw_1",
					"payment_intent": "pi_efw_1",
					"fraud_type": "made_with_stolen_card",
					"created": %d,
					"livemode": false
				}
			}
		}`, now.Unix(), now.Unix())
		sig := signStripeTestWebhook(payload, secret, now)

		n, err := prov.VerifyNotification(context.Background(), payload, map[string]string{"stripe-signature": sig})
		require.NoError(t, err)
		require.NotNil(t, n)
		require.Equal(t, payment.ProviderStatusPending, n.Status)
		require.Equal(t, "pi_efw_1", n.TradeNo)
		require.NotNil(t, n.Stripe)
		require.Equal(t, "radar.early_fraud_warning.created", n.Stripe.EventType)
		require.Equal(t, "ch_efw_1", n.Stripe.ChargeID)
		require.Equal(t, "pi_efw_1", n.Stripe.PaymentIntentID)
		require.NotNil(t, n.Stripe.EarlyFraudWarning)
		require.Equal(t, "issfr_12345", n.Stripe.EarlyFraudWarning.ID)
		require.Equal(t, "ch_efw_1", n.Stripe.EarlyFraudWarning.ChargeID)
		require.Equal(t, "pi_efw_1", n.Stripe.EarlyFraudWarning.PaymentIntentID)
		require.Equal(t, "made_with_stolen_card", n.Stripe.EarlyFraudWarning.FraudType)
		require.True(t, n.Stripe.EarlyFraudWarning.Actionable)
	})
}
