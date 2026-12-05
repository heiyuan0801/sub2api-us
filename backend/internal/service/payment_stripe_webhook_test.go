//go:build unit

package service

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"strconv"
	"testing"
	"time"

	"github.com/Wei-Shaw/sub2api/ent/paymentauditlog"
	"github.com/Wei-Shaw/sub2api/internal/payment"
	"github.com/stretchr/testify/require"
)

func signStripeWebhookForServiceTest(payload, secret string, ts time.Time) string {
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write([]byte(fmt.Sprintf("%d.%s", ts.Unix(), payload)))
	return fmt.Sprintf("t=%d,v1=%s", ts.Unix(), hex.EncodeToString(mac.Sum(nil)))
}

func TestHandleStripeWebhookProcessingAndEarlyFraudWarning(t *testing.T) {
	ctx := context.Background()
	client := newPaymentConfigServiceTestClient(t)
	ensurePaymentAuditOrderActionUniqueIndex(t, ctx, client)

	webhookSecret := "whsec_service_unit_test"
	inst, err := client.PaymentProviderInstance.Create().
		SetProviderKey(payment.TypeStripe).
		SetName("stripe-us").
		SetConfig(encryptWebhookProviderConfig(t, map[string]string{
			"secretKey":     "sk_test_service_unit",
			"webhookSecret": webhookSecret,
			"currency":      "USD",
		})).
		SetSupportedTypes("card,link").
		SetEnabled(true).
		Save(ctx)
	require.NoError(t, err)

	dbUser, err := client.User.Create().
		SetEmail("radar@example.com").
		SetPasswordHash("hash").
		SetUsername("radar_user").
		SetBalance(0).
		SetStatus(StatusActive).
		Save(ctx)
	require.NoError(t, err)

	instIDStr := strconv.FormatInt(inst.ID, 10)
	order, err := client.PaymentOrder.Create().
		SetUserID(dbUser.ID).
		SetUserEmail(dbUser.Email).
		SetUserName(dbUser.Username).
		SetAmount(25).
		SetPayAmount(25).
		SetFeeRate(0).
		SetRechargeCode("PAY-RADAR-1").
		SetOutTradeNo("sub2_radar_order_1").
		SetPaymentType(payment.TypeStripe).
		SetPaymentTradeNo("pi_radar_matched_1").
		SetOrderType(payment.OrderTypeBalance).
		SetStatus(OrderStatusPending).
		SetExpiresAt(time.Now().Add(30 * time.Minute)).
		SetClientIP("127.0.0.1").
		SetSrcHost("localhost").
		SetProviderInstanceID(instIDStr).
		SetProviderKey(payment.TypeStripe).
		Save(ctx)
	require.NoError(t, err)

	svc := &PaymentService{
		entClient:    client,
		registry:     payment.NewRegistry(),
		loadBalancer: newWebhookProviderTestLoadBalancer(client),
	}
	now := time.Now().UTC()

	t.Run("payment_intent.processing returns nil and keeps order PENDING", func(t *testing.T) {
		payload := fmt.Sprintf(`{
			"id": "evt_proc_svc_1",
			"object": "event",
			"api_version": "2024-06-20",
			"type": "payment_intent.processing",
			"created": %d,
			"livemode": false,
			"data": {
				"object": {
					"id": "pi_radar_matched_1",
					"object": "payment_intent",
					"amount": 2500,
					"amount_received": 0,
					"currency": "usd",
					"status": "processing",
					"metadata": {"orderId": "sub2_radar_order_1"}
				}
			}
		}`, now.Unix())
		sig := signStripeWebhookForServiceTest(payload, webhookSecret, now)

		err := svc.HandleStripeWebhook(ctx, payload, map[string]string{"stripe-signature": sig})
		require.NoError(t, err)

		reloaded, err := client.PaymentOrder.Get(ctx, order.ID)
		require.NoError(t, err)
		require.Equal(t, OrderStatusPending, reloaded.Status)
	})

	t.Run("radar.early_fraud_warning.created records audit entry for matched order and is idempotent", func(t *testing.T) {
		payload := fmt.Sprintf(`{
			"id": "evt_efw_svc_1",
			"object": "event",
			"api_version": "2024-06-20",
			"type": "radar.early_fraud_warning.created",
			"created": %d,
			"livemode": false,
			"data": {
				"object": {
					"id": "issfr_matched_1",
					"object": "radar.early_fraud_warning",
					"actionable": true,
					"charge": "ch_matched_1",
					"payment_intent": "pi_radar_matched_1",
					"fraud_type": "made_with_stolen_card",
					"created": %d,
					"livemode": false
				}
			}
		}`, now.Unix(), now.Unix())
		sig := signStripeWebhookForServiceTest(payload, webhookSecret, now)

		require.NoError(t, svc.HandleStripeWebhook(ctx, payload, map[string]string{"stripe-signature": sig}))
		// Duplicate delivery must also return nil cleanly.
		require.NoError(t, svc.HandleStripeWebhook(ctx, payload, map[string]string{"stripe-signature": sig}))

		logs, err := client.PaymentAuditLog.Query().
			Where(
				paymentauditlog.OrderIDEQ(strconv.FormatInt(order.ID, 10)),
				paymentauditlog.ActionEQ("STRIPE_EARLY_FRAUD_WARNING"),
			).
			All(ctx)
		require.NoError(t, err)
		require.Len(t, logs, 1)
		require.Equal(t, "stripe_radar", logs[0].Operator)

		var detail map[string]any
		require.NoError(t, json.Unmarshal([]byte(logs[0].Detail), &detail))
		require.Equal(t, "issfr_matched_1", detail["warning_id"])
		require.Equal(t, "pi_radar_matched_1", detail["payment_intent_id"])
		require.Equal(t, "ch_matched_1", detail["charge_id"])
		require.Equal(t, "made_with_stolen_card", detail["fraud_type"])
		require.Equal(t, true, detail["actionable"])
		require.Equal(t, float64(order.ID), detail["order_id"])
	})

	t.Run("radar.early_fraud_warning.created handles unmatched order safely without panicking", func(t *testing.T) {
		payload := fmt.Sprintf(`{
			"id": "evt_efw_unmatched_1",
			"object": "event",
			"api_version": "2024-06-20",
			"type": "radar.early_fraud_warning.created",
			"created": %d,
			"livemode": false,
			"data": {
				"object": {
					"id": "issfr_unmatched_99",
					"object": "radar.early_fraud_warning",
					"actionable": false,
					"charge": "ch_unknown_99",
					"payment_intent": "pi_unknown_99",
					"fraud_type": "misc",
					"created": %d,
					"livemode": false
				}
			}
		}`, now.Unix(), now.Unix())
		sig := signStripeWebhookForServiceTest(payload, webhookSecret, now)

		require.NoError(t, svc.HandleStripeWebhook(ctx, payload, map[string]string{"stripe-signature": sig}))

		logs, err := client.PaymentAuditLog.Query().
			Where(
				paymentauditlog.OrderIDEQ("issfr_unmatched_99"),
				paymentauditlog.ActionEQ("STRIPE_EARLY_FRAUD_WARNING"),
			).
			All(ctx)
		require.NoError(t, err)
		require.Len(t, logs, 1)
		require.Equal(t, "stripe_radar", logs[0].Operator)
	})
}

func TestLookupStripeCustomerIDForInstance(t *testing.T) {
	ctx := context.Background()
	client := newPaymentConfigServiceTestClient(t)

	_, err := client.UserAutoTopUpConfig.Create().
		SetUserID(88).
		SetEnabled(true).
		SetProviderInstanceID("15").
		SetStripeCustomerID("cus_inst_15").
		Save(ctx)
	require.NoError(t, err)

	svc := &PaymentService{entClient: client}

	// Matching provider instance returns saved Stripe Customer ID.
	require.Equal(t, "cus_inst_15", svc.lookupStripeCustomerIDForInstance(ctx, 88, "15"))
	// Different Stripe provider instance must NEVER receive another instance's Customer ID.
	require.Equal(t, "", svc.lookupStripeCustomerIDForInstance(ctx, 88, "16"))
	// User with no auto-topup record returns empty string without error.
	require.Equal(t, "", svc.lookupStripeCustomerIDForInstance(ctx, 999, "15"))

	// buildProviderCreatePaymentRequest forwards UserID.
	req := buildProviderCreatePaymentRequest(CreateOrderRequest{
		UserID:       88,
		PaymentType:  payment.TypeStripe,
		ReceiptEmail: "user88@example.com",
	}, &payment.InstanceSelection{
		InstanceID:     "15",
		ProviderKey:    payment.TypeStripe,
		SupportedTypes: "card,link",
	}, "sub2_order_88", "10.00", "Sub2API 10.00 USD")
	require.Equal(t, int64(88), req.UserID)
}
