package service

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"strconv"
	"strings"
	"time"

	dbent "github.com/Wei-Shaw/sub2api/ent"
	"github.com/Wei-Shaw/sub2api/ent/paymentorder"
	"github.com/Wei-Shaw/sub2api/ent/paymentproviderinstance"
	"github.com/Wei-Shaw/sub2api/internal/payment"
)

var ErrStripeSignature = errors.New("no Stripe provider verified the webhook")

type stripeChargeLookup interface {
	StripeChargePaymentIntent(context.Context, string) (string, error)
}

type verifiedStripeNotification struct {
	provider payment.Provider
	event    *payment.PaymentNotification
}

// HandleStripeWebhook verifies the exact request body before acting on any order or dispute.
// Retired instances can still receive events for payments already made with their credentials.
func (s *PaymentService) HandleStripeWebhook(ctx context.Context, body string, headers map[string]string) error {
	instances, err := s.entClient.PaymentProviderInstance.Query().
		Where(paymentproviderinstance.ProviderKeyEQ(payment.TypeStripe)).
		All(ctx)
	if err != nil {
		return err
	}
	var verified []verifiedStripeNotification
	var configErr error
	for _, instance := range instances {
		prov, err := s.createProviderFromInstance(ctx, instance)
		if err != nil {
			configErr = err
			slog.Warn("Stripe webhook provider configuration unavailable", "instance_id", instance.ID)
			continue
		}
		event, err := prov.VerifyNotification(ctx, body, headers)
		if err != nil {
			continue
		}
		if event == nil {
			return nil
		}
		verified = append(verified, verifiedStripeNotification{provider: prov, event: event})
	}
	if len(verified) == 0 {
		if configErr != nil {
			return fmt.Errorf("load Stripe webhook configuration: %w", configErr)
		}
		return ErrStripeSignature
	}

	// Multiple instances can share a signing secret. Associate an event only when
	// one of those instances also owns the locally recorded PaymentIntent.
	match := verified[0]
	if len(verified) > 1 {
		resolved, err := s.resolveSharedStripeSignature(ctx, verified)
		if err != nil {
			return err
		}
		if resolved == nil {
			event := *match.event.Stripe
			event.ProviderInstanceID = ""
			if event.Dispute != nil {
				for _, candidate := range verified {
					id, err := strconv.ParseInt(candidate.event.Stripe.ProviderInstanceID, 10, 64)
					if err != nil || id <= 0 {
						return errors.New("verified Stripe provider has invalid instance ID")
					}
					event.VerifiedProviderIDs = append(event.VerifiedProviderIDs, id)
				}
				return s.recordStripeDispute(ctx, 0, &event, nil)
			}
			if event.EarlyFraudWarning != nil {
				s.handleStripeEarlyFraudWarning(ctx, 0, &event, nil)
				return nil
			}
			if match.event.Status != payment.NotificationStatusSuccess {
				return nil
			}
			return s.recordStripePaymentException(ctx, 0, match.event, nil, "ambiguous_provider")
		}
		match = *resolved
	}
	n := match.event
	providerID, err := strconv.ParseInt(n.Stripe.ProviderInstanceID, 10, 64)
	if err != nil || providerID <= 0 {
		return errors.New("verified Stripe provider has invalid instance ID")
	}
	if n.Stripe.Dispute != nil {
		return s.handleStripeDispute(ctx, providerID, n.Stripe, match.provider)
	}
	if n.Stripe.EarlyFraudWarning != nil {
		s.handleStripeEarlyFraudWarning(ctx, providerID, n.Stripe, match.provider)
		return nil
	}
	if n.Status == payment.ProviderStatusPending {
		slog.Info("Stripe payment intent processing; keeping order pending",
			"event_id", n.Stripe.EventID,
			"payment_intent_id", n.Stripe.PaymentIntentID,
			"order_ref", n.OrderID,
			"provider_instance_id", providerID,
		)
		return nil
	}
	if n.Status != payment.NotificationStatusSuccess {
		return nil
	}
	order, err := s.findStripeOrder(ctx, providerID, n.Stripe)
	if err != nil {
		return err
	}
	if order == nil {
		order, err = s.findUnboundStripePaymentOrder(ctx, providerID, n)
		if err != nil {
			return err
		}
	}
	if order == nil {
		reason := "unmatched_payment_intent"
		if n.Stripe.Account != "" {
			reason = "unsupported_stripe_account"
		}
		return s.recordStripePaymentException(ctx, providerID, n, nil, reason)
	}
	if n.OrderID != "" && n.OrderID != order.OutTradeNo && n.OrderID != orderIDPrefix+strconv.FormatInt(order.ID, 10) {
		return s.recordStripePaymentException(ctx, providerID, n, &order.ID, "order_reference_mismatch")
	}
	if err := validateProviderNotificationMetadata(order, payment.TypeStripe, n.Metadata); err != nil {
		return s.recordStripePaymentException(ctx, providerID, n, &order.ID, "currency_mismatch")
	}
	if !isValidProviderAmount(n.Amount) || !paymentOrderAmountMatches(order, n.Amount) {
		return s.recordStripePaymentException(ctx, providerID, n, &order.ID, "amount_mismatch")
	}
	if order.PaymentTradeNo == "" {
		claimed, err := s.entClient.PaymentOrder.Update().
			Where(paymentorder.IDEQ(order.ID), paymentorder.PaymentTradeNoEQ("")).
			SetPaymentTradeNo(n.TradeNo).Save(ctx)
		if err != nil {
			return err
		}
		if claimed == 0 {
			order, err = s.findStripeOrder(ctx, providerID, n.Stripe)
			if err != nil {
				return err
			}
			if order == nil {
				return s.recordStripePaymentException(ctx, providerID, n, nil, "unmatched_payment_intent")
			}
		}
	}
	if err := s.rememberStripeCharge(ctx, providerID, n.Stripe); err != nil {
		if errors.Is(err, errStripeChargeMismatch) {
			return s.recordStripePaymentException(ctx, providerID, n, &order.ID, "charge_mismatch")
		}
		return err
	}
	if err := s.attachStripeDisputesForOrder(ctx, providerID, order, n.Stripe); err != nil {
		return err
	}
	if order.Status == OrderStatusExpired && order.UpdatedAt.Before(time.Now().Add(-paymentGraceMinutes*time.Minute)) {
		return s.recordStripePaymentException(ctx, providerID, n, &order.ID, "payment_after_expiry")
	}
	return s.confirmPayment(ctx, order.ID, n.TradeNo, n.Amount, payment.TypeStripe, n.Metadata)
}

// Some historical orders lack a saved PaymentIntent. Only an exact merchant
// order reference and an explicit same-instance binding can recover them.
func (s *PaymentService) findUnboundStripePaymentOrder(ctx context.Context, providerID int64, n *payment.PaymentNotification) (*dbent.PaymentOrder, error) {
	if n.OrderID == "" || n.Stripe.Account != "" || !strings.HasPrefix(n.TradeNo, "pi_") {
		return nil, nil
	}
	order, err := s.entClient.PaymentOrder.Query().Where(
		paymentorder.OutTradeNoEQ(n.OrderID), paymentorder.PaymentTradeNoEQ(""),
	).Only(ctx)
	if id, ok := parseLegacyPaymentOrderID(n.OrderID, err); ok {
		order, err = s.entClient.PaymentOrder.Query().Where(
			paymentorder.IDEQ(id), paymentorder.OutTradeNoEQ(""), paymentorder.PaymentTradeNoEQ(""),
		).Only(ctx)
	}
	if dbent.IsNotFound(err) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	if !psHasPinnedProviderInstance(order) {
		return nil, nil
	}
	instance, err := s.getOrderProviderInstance(ctx, order)
	if err != nil {
		return nil, err
	}
	if instance == nil || instance.ID != providerID || instance.ProviderKey != payment.TypeStripe {
		return nil, nil
	}
	return order, nil
}

func (s *PaymentService) resolveSharedStripeSignature(ctx context.Context, verified []verifiedStripeNotification) (*verifiedStripeNotification, error) {
	var match *verifiedStripeNotification
	for i := range verified {
		event := verified[i].event.Stripe
		providerID, err := strconv.ParseInt(event.ProviderInstanceID, 10, 64)
		if err != nil {
			return nil, err
		}
		if event.PaymentIntentID == "" && (event.Dispute != nil || event.EarlyFraudWarning != nil) && event.Account == "" {
			intent, err := s.loadKnownStripeCharge(ctx, providerID, event)
			if err != nil {
				if event.Dispute != nil {
					return nil, err
				}
			} else {
				event.PaymentIntentID = intent
			}
		}
		order, err := s.findStripeOrder(ctx, providerID, event)
		if err != nil {
			return nil, err
		}
		if order != nil {
			if match != nil {
				return nil, nil
			}
			match = &verified[i]
		}
	}
	return match, nil
}

// Stripe order association uses a PaymentIntent already saved by checkout.
// Metadata, amount and a signed event alone cannot establish order ownership.
func (s *PaymentService) findStripeOrder(ctx context.Context, providerID int64, event *payment.StripeNotification) (*dbent.PaymentOrder, error) {
	if providerID <= 0 || event.Account != "" || !strings.HasPrefix(event.PaymentIntentID, "pi_") {
		return nil, nil
	}
	orders, err := s.entClient.PaymentOrder.Query().
		Where(paymentorder.PaymentTradeNoNEQ(""), paymentorder.PaymentTradeNoEQ(event.PaymentIntentID)).
		All(ctx)
	if err != nil {
		return nil, err
	}
	var matched *dbent.PaymentOrder
	for _, order := range orders {
		if !psHasPinnedProviderInstance(order) && expectedNotificationProviderKeyForOrder(s.registry, order, "") != payment.TypeStripe {
			continue
		}
		instance, err := s.getOrderProviderInstance(ctx, order)
		if dbent.IsNotFound(err) {
			continue
		}
		if err != nil {
			return nil, err
		}
		if instance == nil || instance.ID != providerID || instance.ProviderKey != payment.TypeStripe {
			continue
		}
		if matched != nil {
			return nil, nil
		}
		matched = order
	}
	return matched, nil
}

func (s *PaymentService) handleStripeDispute(ctx context.Context, providerID int64, event *payment.StripeNotification, prov payment.Provider) error {
	if event.Account == "" {
		intent, err := s.loadKnownStripeCharge(ctx, providerID, event)
		if err != nil {
			return err
		}
		switch {
		case intent != "" && event.PaymentIntentID != "" && intent != event.PaymentIntentID:
			// Keep the verified identifiers for review without associating a disputed charge
			// with a different PaymentIntent from the one Stripe previously reported.
			return s.recordStripeDispute(ctx, providerID, event, nil)
		case event.PaymentIntentID == "":
			event.PaymentIntentID = intent
		}
		if event.PaymentIntentID == "" {
			if lookup, ok := prov.(stripeChargeLookup); ok {
				lookupCtx, cancel := context.WithTimeout(ctx, 2*time.Second)
				intent, err := lookup.StripeChargePaymentIntent(lookupCtx, event.ChargeID)
				cancel()
				if err == nil {
					event.PaymentIntentID = intent
				} else {
					slog.Warn("Stripe dispute charge lookup deferred", "dispute_id", event.Dispute.ID)
				}
			}
		}
	}
	order, err := s.findStripeOrder(ctx, providerID, event)
	if err != nil {
		return err
	}
	return s.recordStripeDispute(ctx, providerID, event, order)
}

func (s *PaymentService) handleStripeEarlyFraudWarning(ctx context.Context, providerID int64, event *payment.StripeNotification, prov payment.Provider) {
	if event == nil || event.EarlyFraudWarning == nil {
		return
	}
	efw := event.EarlyFraudWarning
	if event.PaymentIntentID == "" && efw.ChargeID != "" && event.Account == "" {
		if providerID > 0 {
			if intent, err := s.loadKnownStripeCharge(ctx, providerID, event); err == nil && intent != "" {
				event.PaymentIntentID = intent
			}
		}
		if event.PaymentIntentID == "" && prov != nil {
			if lookup, ok := prov.(stripeChargeLookup); ok {
				lookupCtx, cancel := context.WithTimeout(ctx, 2*time.Second)
				intent, err := lookup.StripeChargePaymentIntent(lookupCtx, efw.ChargeID)
				cancel()
				if err == nil && intent != "" {
					event.PaymentIntentID = intent
				} else if err != nil {
					slog.Warn("Stripe early fraud warning charge lookup failed", "warning_id", efw.ID, "charge_id", efw.ChargeID, "error", err)
				}
			}
		}
	}

	var order *dbent.PaymentOrder
	if providerID > 0 && event.PaymentIntentID != "" {
		found, err := s.findStripeOrder(ctx, providerID, event)
		if err != nil {
			slog.Warn("Stripe early fraud warning order lookup failed",
				"warning_id", efw.ID,
				"payment_intent_id", event.PaymentIntentID,
				"error", err,
			)
		} else {
			order = found
		}
	}

	var orderID int64
	var userID int64
	if order != nil {
		orderID = order.ID
		userID = order.UserID
	}
	slog.Warn("Stripe Radar early fraud warning received",
		"event_id", event.EventID,
		"warning_id", efw.ID,
		"payment_intent_id", event.PaymentIntentID,
		"charge_id", efw.ChargeID,
		"fraud_type", efw.FraudType,
		"actionable", efw.Actionable,
		"provider_instance_id", providerID,
		"order_id", orderID,
		"user_id", userID,
		"livemode", event.Livemode,
	)

	if s == nil || s.entClient == nil {
		return
	}
	detail := map[string]any{
		"event_id":          event.EventID,
		"warning_id":        efw.ID,
		"payment_intent_id": event.PaymentIntentID,
		"charge_id":         efw.ChargeID,
		"fraud_type":        efw.FraudType,
		"actionable":        efw.Actionable,
		"livemode":          event.Livemode,
	}
	if providerID > 0 {
		detail["provider_instance_id"] = providerID
	}
	if order != nil {
		detail["order_id"] = order.ID
		detail["user_id"] = order.UserID
		detail["out_trade_no"] = order.OutTradeNo
	}

	auditOrderID := strings.TrimSpace(efw.ID)
	if order != nil {
		auditOrderID = strconv.FormatInt(order.ID, 10)
	} else if auditOrderID == "" {
		auditOrderID = strings.TrimSpace(event.PaymentIntentID)
	}
	if len(auditOrderID) > 64 {
		auditOrderID = auditOrderID[:64]
	}
	if auditOrderID == "" {
		return
	}
	dj, _ := json.Marshal(detail)
	if _, err := s.entClient.PaymentAuditLog.Create().
		SetOrderID(auditOrderID).
		SetAction("STRIPE_EARLY_FRAUD_WARNING").
		SetDetail(string(dj)).
		SetOperator("stripe_radar").
		Save(ctx); err != nil && !dbent.IsConstraintError(err) {
		slog.Error("failed to record Stripe early fraud warning audit log",
			"order_id", auditOrderID,
			"warning_id", efw.ID,
			"error", err,
		)
	}
}
