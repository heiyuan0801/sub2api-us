package service

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"math"
	"strconv"
	"strings"
	"sync"
	"time"

	"entgo.io/ent/dialect"
	dbent "github.com/Wei-Shaw/sub2api/ent"
	"github.com/Wei-Shaw/sub2api/ent/paymentauditlog"
	"github.com/Wei-Shaw/sub2api/ent/paymentorder"
	"github.com/Wei-Shaw/sub2api/ent/paymentproviderinstance"
	"github.com/Wei-Shaw/sub2api/ent/subscriptionplan"
	"github.com/Wei-Shaw/sub2api/ent/user"
	"github.com/Wei-Shaw/sub2api/ent/usersubscription"
	"github.com/Wei-Shaw/sub2api/internal/payment"
	"github.com/Wei-Shaw/sub2api/internal/payment/provider"
	infraerrors "github.com/Wei-Shaw/sub2api/internal/pkg/errors"
	"github.com/google/uuid"
	"github.com/redis/go-redis/v9"
)

const (
	autoRenewLeadWindow    = 24 * time.Hour
	autoRenewRetryCooldown = 4 * time.Hour
	autoRenewMaxFailures   = 3
	autoRenewScanInterval  = 5 * time.Minute
	autoRenewLockTTL       = 90 * time.Second
	autoRenewLeaderLockKey = "subscription:auto_renew:leader"
	autoRenewLeaderLockTTL = 4 * time.Minute
)

// ErrWaffoWebhookSignature indicates that no Waffo provider instance could verify
// the cryptographic signature / store / mode of an incoming Waffo webhook.
var ErrWaffoWebhookSignature = errors.New("waffo webhook signature verification failed")

// SetSubscriptionAutoRenew enables or disables wallet/saved-card auto-renewal on a user's
// own subscription. Waffo-managed active recurring subscriptions must be managed via the
// Waffo Customer Portal (returns WAFFO_PORTAL_REQUIRED).
func (s *PaymentService) SetSubscriptionAutoRenew(ctx context.Context, userID, subscriptionID int64, enabled bool, planID *int64) (*UserSubscription, error) {
	if s == nil || s.entClient == nil || s.subscriptionSvc == nil {
		return nil, infraerrors.ServiceUnavailable("SERVICE_UNAVAILABLE", "subscription auto-renew service is unavailable")
	}

	sub, err := s.subscriptionSvc.GetByID(ctx, subscriptionID)
	if err != nil || sub == nil || sub.UserID != userID {
		return nil, ErrSubscriptionNotFound
	}

	if sub.IsWaffoManagedRecurring() {
		return nil, infraerrors.BadRequest(
			"WAFFO_PORTAL_REQUIRED",
			"This subscription is billed automatically by Waffo; please manage or cancel renewal in the Waffo Customer Portal",
		)
	}

	now := time.Now()
	if enabled {
		if sub.Status != SubscriptionStatusActive || !sub.ExpiresAt.After(now) {
			return nil, infraerrors.BadRequest("SUBSCRIPTION_NOT_ACTIVE", "only active subscriptions can enable auto-renewal")
		}
		targetPlan, err := s.resolveRenewalPlanForUser(ctx, userID, sub.GroupID, planID, sub.AutoRenewPlanID)
		if err != nil {
			return nil, err
		}
		_, err = s.entClient.UserSubscription.UpdateOneID(sub.ID).
			SetAutoRenew(true).
			SetAutoRenewPlanID(targetPlan.ID).
			SetAutoRenewProvider(AutoRenewProviderWallet).
			SetAutoRenewExternalID("").
			SetAutoRenewExternalStatus("").
			SetAutoRenewProviderInstanceID("").
			SetAutoRenewFailedCount(0).
			SetAutoRenewLastError("").
			ClearAutoRenewLastAttemptAt().
			Save(ctx)
		if err != nil {
			return nil, fmt.Errorf("enable subscription auto-renew: %w", err)
		}
	} else {
		upd := s.entClient.UserSubscription.UpdateOneID(sub.ID).
			SetAutoRenew(false).
			SetAutoRenewLastError("")
		if planID != nil && *planID > 0 {
			if targetPlan, resolveErr := s.resolveRenewalPlanForUser(ctx, userID, sub.GroupID, planID, nil); resolveErr == nil && targetPlan != nil {
				upd = upd.SetAutoRenewPlanID(targetPlan.ID)
			}
		}
		if _, err := upd.Save(ctx); err != nil {
			return nil, fmt.Errorf("disable subscription auto-renew: %w", err)
		}
	}

	_ = s.subscriptionSvc.invalidateSubscriptionCaches(sub.UserID, sub.GroupID)
	return s.subscriptionSvc.GetByID(ctx, sub.ID)
}

func (s *PaymentService) resolveRenewalPlanForUser(ctx context.Context, userID, groupID int64, requestedPlanID, currentPlanID *int64) (*dbent.SubscriptionPlan, error) {
	loadIfValid := func(pid int64) (*dbent.SubscriptionPlan, error) {
		p, err := s.entClient.SubscriptionPlan.Get(ctx, pid)
		if err != nil {
			return nil, err
		}
		if !p.ForSale || p.GroupID != groupID || p.Price <= 0 {
			return nil, infraerrors.BadRequest("PLAN_NOT_AVAILABLE", "selected renewal plan is not available for this subscription")
		}
		if err := checkPaymentPlanAccess(ctx, s.entClient, p, userID); err != nil {
			return nil, err
		}
		return p, nil
	}

	if requestedPlanID != nil && *requestedPlanID > 0 {
		p, err := loadIfValid(*requestedPlanID)
		if err != nil {
			if dbent.IsNotFound(err) {
				return nil, infraerrors.BadRequest("PLAN_NOT_AVAILABLE", "selected renewal plan not found")
			}
			return nil, err
		}
		return p, nil
	}

	if currentPlanID != nil && *currentPlanID > 0 {
		if p, err := loadIfValid(*currentPlanID); err == nil && p != nil {
			return p, nil
		}
	}

	plans, err := s.entClient.SubscriptionPlan.Query().
		Where(
			subscriptionplan.GroupIDEQ(groupID),
			subscriptionplan.ForSaleEQ(true),
		).
		Order(subscriptionplan.BySortOrder(), subscriptionplan.ByID()).
		All(ctx)
	if err != nil {
		return nil, fmt.Errorf("query renewal plans: %w", err)
	}
	for _, p := range plans {
		if p.Price <= 0 {
			continue
		}
		if err := checkPaymentPlanAccess(ctx, s.entClient, p, userID); err == nil {
			return p, nil
		}
	}
	return nil, infraerrors.BadRequest("NO_RENEWAL_PLAN_AVAILABLE", "no purchasable plan is available for auto-renewal on this group")
}

// CreateWaffoSubscriptionPortalURL mints a short-lived signed Waffo Pancake Customer Portal URL
// for the owner of a Waffo-managed recurring subscription.
func (s *PaymentService) CreateWaffoSubscriptionPortalURL(ctx context.Context, userID, subscriptionID int64) (string, error) {
	if s == nil || s.entClient == nil || s.subscriptionSvc == nil {
		return "", infraerrors.ServiceUnavailable("SERVICE_UNAVAILABLE", "payment service is unavailable")
	}
	sub, err := s.subscriptionSvc.GetByID(ctx, subscriptionID)
	if err != nil || sub == nil || sub.UserID != userID {
		return "", ErrSubscriptionNotFound
	}
	if !strings.EqualFold(strings.TrimSpace(sub.AutoRenewProvider), AutoRenewProviderWaffo) {
		return "", infraerrors.BadRequest("NOT_WAFFO_SUBSCRIPTION", "this subscription is not managed by Waffo")
	}

	waffoProv, err := s.resolveWaffoProviderForInstance(ctx, sub.AutoRenewProviderInstanceID)
	if err != nil {
		return "", infraerrors.ServiceUnavailable("WAFFO_UNAVAILABLE", "Waffo billing portal is currently unavailable")
	}
	portalURL, err := waffoProv.IssueCustomerPortalURL(ctx, userID)
	if err != nil {
		slog.Warn("waffo customer portal token failed", "user_id", userID, "subscription_id", subscriptionID, "error", err)
		return "", infraerrors.ServiceUnavailable("WAFFO_PORTAL_FAILED", "failed to create Waffo customer portal session")
	}
	return portalURL, nil
}

func (s *PaymentService) resolveWaffoProviderForInstance(ctx context.Context, instanceID string) (*provider.Waffo, error) {
	instanceID = strings.TrimSpace(instanceID)
	if instanceID != "" {
		if id, parseErr := strconv.ParseInt(instanceID, 10, 64); parseErr == nil && id > 0 {
			inst, err := s.entClient.PaymentProviderInstance.Get(ctx, id)
			if err == nil && inst != nil && inst.ProviderKey == payment.TypeWaffo {
				prov, createErr := s.createProviderFromInstance(ctx, inst)
				if createErr == nil {
					if wp, ok := prov.(*provider.Waffo); ok {
						return wp, nil
					}
				}
			}
		}
	}
	if provs, err := s.getEnabledWebhookProvidersByKey(ctx, payment.TypeWaffo); err == nil {
		for _, p := range provs {
			if wp, ok := p.(*provider.Waffo); ok {
				return wp, nil
			}
		}
	}
	if s.registry != nil {
		s.EnsureProviders(ctx)
		if regProv, regErr := s.registry.GetProviderByKey(payment.TypeWaffo); regErr == nil {
			if wp, ok := regProv.(*provider.Waffo); ok {
				return wp, nil
			}
		}
	}
	return nil, payment.ErrProviderNotFound
}

// HandleWaffoSubscriptionWebhook verifies and processes Waffo Pancake subscription.*
// lifecycle webhooks (subscription.activated, subscription.payment_succeeded,
// subscription.past_due, subscription.recovered, subscription.canceling,
// subscription.uncanceled, subscription.canceled, subscription.expired, subscription.updated).
func (s *PaymentService) HandleWaffoSubscriptionWebhook(ctx context.Context, rawBody string, headers map[string]string) error {
	if s == nil || s.entClient == nil {
		return errors.New("payment service unavailable")
	}

	event, err := s.verifyWaffoSubscriptionWebhook(ctx, rawBody, headers)
	if err != nil {
		return err
	}
	if event == nil {
		return nil
	}

	return s.processWaffoSubscriptionEvent(ctx, event)
}

func (s *PaymentService) verifyWaffoSubscriptionWebhook(ctx context.Context, rawBody string, headers map[string]string) (*provider.WaffoSubscriptionEvent, error) {
	var outTradeNo string
	var peek struct {
		Data struct {
			OrderMerchantExternalID string            `json:"orderMerchantExternalId"`
			OrderMetadata           map[string]string `json:"orderMetadata"`
			Metadata                map[string]string `json:"metadata"`
		} `json:"data"`
	}
	if err := json.Unmarshal([]byte(rawBody), &peek); err == nil {
		for _, candidate := range []string{
			peek.Data.OrderMerchantExternalID,
			peek.Data.OrderMetadata["sub2api_order_id"],
			peek.Data.Metadata["sub2api_order_id"],
		} {
			if trimmed := strings.TrimSpace(candidate); trimmed != "" {
				outTradeNo = trimmed
				break
			}
		}
	}

	candidates := make([]payment.Provider, 0, 2)
	if outTradeNo != "" {
		if orderProvs, err := s.GetWebhookProviders(ctx, payment.TypeWaffo, outTradeNo); err == nil {
			candidates = append(candidates, orderProvs...)
		}
	}
	if len(candidates) == 0 {
		if enabledProvs, err := s.getEnabledWebhookProvidersByKey(ctx, payment.TypeWaffo); err == nil {
			candidates = append(candidates, enabledProvs...)
		} else if s.registry != nil {
			s.EnsureProviders(ctx)
			if regProv, regErr := s.registry.GetProviderByKey(payment.TypeWaffo); regErr == nil {
				candidates = append(candidates, regProv)
			}
		}
	}
	if len(candidates) == 0 {
		return nil, payment.ErrProviderNotFound
	}

	var lastErr error
	for _, prov := range candidates {
		wp, ok := prov.(*provider.Waffo)
		if !ok || wp == nil {
			continue
		}
		ev, err := wp.ParseSubscriptionWebhook(rawBody, headers)
		if err != nil {
			lastErr = err
			continue
		}
		return ev, nil
	}
	if lastErr != nil {
		return nil, fmt.Errorf("%w: %v", ErrWaffoWebhookSignature, lastErr)
	}
	return nil, ErrWaffoWebhookSignature
}

func (s *PaymentService) processWaffoSubscriptionEvent(ctx context.Context, event *provider.WaffoSubscriptionEvent) error {
	if event == nil {
		return nil
	}
	switch event.EventType {
	case "subscription.activated":
		return s.handleWaffoSubscriptionActivated(ctx, event)
	case "subscription.payment_succeeded":
		return s.handleWaffoSubscriptionPaymentSucceeded(ctx, event)
	case "subscription.past_due":
		return s.updateWaffoSubscriptionStatus(ctx, event, func(u *dbent.UserSubscriptionUpdateOne, cur *dbent.UserSubscription) {
			u.SetAutoRenewExternalStatus(AutoRenewExternalStatusPastDue).
				SetAutoRenewFailedCount(cur.AutoRenewFailedCount + 1).
				SetAutoRenewLastError("Waffo renewal payment failed; awaiting automatic retry").
				SetAutoRenewLastAttemptAt(time.Now())
		})
	case "subscription.recovered":
		return s.updateWaffoSubscriptionStatus(ctx, event, func(u *dbent.UserSubscriptionUpdateOne, _ *dbent.UserSubscription) {
			u.SetAutoRenew(true).
				SetAutoRenewExternalStatus(AutoRenewExternalStatusActive).
				SetAutoRenewFailedCount(0).
				SetAutoRenewLastError("")
		})
	case "subscription.canceling":
		return s.updateWaffoSubscriptionStatus(ctx, event, func(u *dbent.UserSubscriptionUpdateOne, _ *dbent.UserSubscription) {
			u.SetAutoRenew(false).
				SetAutoRenewExternalStatus(AutoRenewExternalStatusCanceling)
		})
	case "subscription.uncanceled":
		return s.updateWaffoSubscriptionStatus(ctx, event, func(u *dbent.UserSubscriptionUpdateOne, _ *dbent.UserSubscription) {
			u.SetAutoRenew(true).
				SetAutoRenewExternalStatus(AutoRenewExternalStatusActive)
		})
	case "subscription.canceled", "subscription.expired":
		return s.updateWaffoSubscriptionStatus(ctx, event, func(u *dbent.UserSubscriptionUpdateOne, _ *dbent.UserSubscription) {
			u.SetAutoRenew(false).
				SetAutoRenewExternalStatus(AutoRenewExternalStatusCanceled)
		})
	case "subscription.updated":
		return s.updateWaffoSubscriptionStatus(ctx, event, func(u *dbent.UserSubscriptionUpdateOne, _ *dbent.UserSubscription) {
			if event.CancelAtPeriodEnd {
				u.SetAutoRenew(false).SetAutoRenewExternalStatus(AutoRenewExternalStatusCanceling)
			} else if event.SubscriptionStatus != "" {
				u.SetAutoRenewExternalStatus(normalizeWaffoExternalStatus(event.SubscriptionStatus))
				if strings.EqualFold(event.SubscriptionStatus, "active") {
					u.SetAutoRenew(true)
				}
			}
		})
	default:
		slog.Info("waffo webhook: ignoring unhandled subscription event", "event_type", event.EventType, "subscription_id", event.SubscriptionID)
		return nil
	}
}

func (s *PaymentService) handleWaffoSubscriptionActivated(ctx context.Context, event *provider.WaffoSubscriptionEvent) error {
	var initialOrder *dbent.PaymentOrder
	if event.OrderMerchantExternalID != "" {
		o, err := s.entClient.PaymentOrder.Query().
			Where(paymentorder.OutTradeNoEQ(event.OrderMerchantExternalID)).
			Only(ctx)
		if err == nil {
			initialOrder = o
		}
	}

	if initialOrder != nil {
		if initialOrder.Status != OrderStatusCompleted {
			paidAmt := event.Amount
			if paidAmt <= 0 {
				paidAmt = initialOrder.PayAmount
			}
			tradeNo := firstNonEmptyStr(event.OrderID, event.PaymentID, event.SubscriptionID, event.EventID)
			if err := s.toPaid(ctx, initialOrder, tradeNo, paidAmt, payment.TypeWaffo); err != nil {
				return fmt.Errorf("waffo subscription.activated fulfill initial order: %w", err)
			}
		}
		if initialOrder.SubscriptionGroupID != nil {
			if err := s.bindWaffoSubscriptionMetadata(ctx, initialOrder.UserID, *initialOrder.SubscriptionGroupID, initialOrder.PlanID, event); err != nil {
				return err
			}
		}
		s.writeAuditLog(ctx, initialOrder.ID, "WAFFO_SUB_ACTIVATED", payment.TypeWaffo, map[string]any{
			"waffo_subscription_id": event.SubscriptionID,
			"waffo_order_id":        event.OrderID,
			"waffo_payment_id":      event.PaymentID,
			"waffo_event_id":        event.EventID,
		})
		return nil
	}

	// Fallback: resolve subscription directly if initial order wasn't matched.
	sub, err := s.findSubscriptionForWaffoEvent(ctx, event)
	if err != nil || sub == nil {
		slog.Warn("waffo subscription.activated: no matching order or subscription found",
			"subscription_id", event.SubscriptionID,
			"external_order_id", event.OrderMerchantExternalID,
		)
		return nil
	}
	return s.bindWaffoSubscriptionMetadata(ctx, sub.UserID, sub.GroupID, sub.AutoRenewPlanID, event)
}

func (s *PaymentService) handleWaffoSubscriptionPaymentSucceeded(ctx context.Context, event *provider.WaffoSubscriptionEvent) error {
	// 1. Check if this corresponds to the initial checkout order (Cycle 1).
	var initialOrder *dbent.PaymentOrder
	if event.OrderMerchantExternalID != "" {
		o, err := s.entClient.PaymentOrder.Query().
			Where(paymentorder.OutTradeNoEQ(event.OrderMerchantExternalID)).
			Only(ctx)
		if err == nil {
			initialOrder = o
		}
	}

	if initialOrder != nil {
		if initialOrder.Status != OrderStatusCompleted {
			paidAmt := event.Amount
			if paidAmt <= 0 {
				paidAmt = initialOrder.PayAmount
			}
			tradeNo := firstNonEmptyStr(event.PaymentID, event.OrderID, event.SubscriptionID, event.EventID)
			if err := s.toPaid(ctx, initialOrder, tradeNo, paidAmt, payment.TypeWaffo); err != nil {
				return fmt.Errorf("waffo subscription.payment_succeeded fulfill initial order: %w", err)
			}
			if initialOrder.SubscriptionGroupID != nil {
				_ = s.bindWaffoSubscriptionMetadata(ctx, initialOrder.UserID, *initialOrder.SubscriptionGroupID, initialOrder.PlanID, event)
			}
			return nil
		}

		// Initial order is already COMPLETED: check if this is simply Cycle 1's companion
		// payment_succeeded webhook (same order/payment as activation) to avoid double-extending!
		if s.isWaffoInitialCyclePayment(ctx, initialOrder, event) {
			if initialOrder.SubscriptionGroupID != nil {
				_ = s.bindWaffoSubscriptionMetadata(ctx, initialOrder.UserID, *initialOrder.SubscriptionGroupID, initialOrder.PlanID, event)
			}
			return nil
		}
	}

	// 2. Cycle 2+ recurring renewal: deduplicate deterministically per Waffo payment/order/event.
	dedupToken := firstNonEmptyStr(event.PaymentID, event.OrderID, event.EventID)
	if dedupToken == "" {
		return errors.New("waffo subscription.payment_succeeded missing payment/order/event id")
	}
	renewalOutTradeNo := waffoRenewalOutTradeNo(event.SubscriptionID, dedupToken)

	if existingOrder, err := s.entClient.PaymentOrder.Query().
		Where(paymentorder.OutTradeNoEQ(renewalOutTradeNo)).
		Only(ctx); err == nil && existingOrder != nil {
		if existingOrder.Status == OrderStatusCompleted {
			return nil
		}
	}

	sub, err := s.findSubscriptionForWaffoEvent(ctx, event)
	if err != nil {
		return err
	}
	if sub == nil && initialOrder != nil && initialOrder.SubscriptionGroupID != nil {
		sub, _ = s.entClient.UserSubscription.Query().
			Where(
				usersubscription.UserIDEQ(initialOrder.UserID),
				usersubscription.GroupIDEQ(*initialOrder.SubscriptionGroupID),
			).
			Only(ctx)
	}
	if sub == nil {
		slog.Warn("waffo subscription.payment_succeeded: no matching subscription found",
			"subscription_id", event.SubscriptionID,
			"external_order_id", event.OrderMerchantExternalID,
		)
		return nil
	}

	plan := s.lookupPlanForWaffoEvent(ctx, sub, event)
	validityDays := 30
	paidAmt := event.Amount
	var planID *int64
	if plan != nil {
		pid := plan.ID
		planID = &pid
		validityDays = psComputeValidityDays(plan.ValidityDays, plan.ValidityUnit)
		if paidAmt <= 0 {
			paidAmt = plan.Price
		}
	}
	if paidAmt <= 0 {
		paidAmt = 0
	}

	u, err := s.userRepo.GetByID(ctx, sub.UserID)
	if err != nil || u == nil {
		return fmt.Errorf("waffo renewal user %d not found: %w", sub.UserID, err)
	}

	now := time.Now()
	tradeNo := firstNonEmptyStr(event.PaymentID, event.OrderID, event.EventID)
	snapshot := map[string]any{
		"schema_version":        2,
		"provider_instance_id":  event.InstanceID,
		"provider_key":          payment.TypeWaffo,
		"currency":              event.Currency,
		"auto_renew":            true,
		"source":                "waffo_recurring",
		"waffo_subscription_id": event.SubscriptionID,
		"waffo_order_id":        event.OrderID,
		"waffo_payment_id":      event.PaymentID,
		"waffo_event_id":        event.EventID,
		"subscription_id":       sub.ID,
	}

	tx, err := s.entClient.Tx(ctx)
	if err != nil {
		return fmt.Errorf("begin waffo renewal tx: %w", err)
	}
	defer func() { _ = tx.Rollback() }()
	txCtx := dbent.NewTxContext(ctx, tx)
	txClient := tx.Client()

	// Double-check idempotency inside transaction.
	exists, err := txClient.PaymentOrder.Query().
		Where(paymentorder.OutTradeNoEQ(renewalOutTradeNo)).
		Exist(txCtx)
	if err != nil {
		return fmt.Errorf("check waffo renewal idempotency: %w", err)
	}
	if exists {
		return nil
	}

	orderBuilder := txClient.PaymentOrder.Create().
		SetUserID(u.ID).
		SetUserEmail(u.Email).
		SetUserName(u.Username).
		SetAmount(paidAmt).
		SetPayAmount(paidAmt).
		SetFeeRate(0).
		SetBonusAmount(0).
		SetRechargeCode("").
		SetOutTradeNo(renewalOutTradeNo).
		SetPaymentType(payment.TypeWaffo).
		SetPaymentTradeNo(tradeNo).
		SetOrderType(payment.OrderTypeSubscription).
		SetSubscriptionGroupID(sub.GroupID).
		SetSubscriptionDays(validityDays).
		SetStatus(OrderStatusCompleted).
		SetExpiresAt(now.Add(30 * time.Minute)).
		SetPaidAt(now).
		SetCompletedAt(now).
		SetClientIP("waffo-webhook").
		SetSrcHost("waffo-webhook").
		SetNillableProviderInstanceID(psNilIfEmpty(event.InstanceID)).
		SetProviderKey(payment.TypeWaffo).
		SetProviderSnapshot(snapshot)
	if planID != nil {
		orderBuilder.SetPlanID(*planID)
	}
	renewalOrder, err := orderBuilder.Save(txCtx)
	if err != nil {
		if dbent.IsConstraintError(err) {
			return nil
		}
		return fmt.Errorf("create waffo renewal order: %w", err)
	}
	code := fmt.Sprintf("WAFFO-%d-%d", renewalOrder.ID, now.UnixNano()%100000)
	renewalOrder, err = txClient.PaymentOrder.UpdateOneID(renewalOrder.ID).SetRechargeCode(code).Save(txCtx)
	if err != nil {
		return fmt.Errorf("set waffo renewal recharge code: %w", err)
	}

	// Extend subscription (prefer exact Waffo currentPeriodEnd if in the future beyond current ExpiresAt).
	note := fmt.Sprintf("waffo recurring renewal order %d", renewalOrder.ID)
	if event.CurrentPeriodEnd != nil && event.CurrentPeriodEnd.After(sub.ExpiresAt) && event.CurrentPeriodEnd.After(now) {
		newExp := *event.CurrentPeriodEnd
		if newExp.After(MaxExpiresAt) {
			newExp = MaxExpiresAt
		}
		upd := txClient.UserSubscription.UpdateOneID(sub.ID).
			SetExpiresAt(newExp).
			SetStatus(SubscriptionStatusActive).
			SetAutoRenew(true).
			SetAutoRenewProvider(AutoRenewProviderWaffo).
			SetAutoRenewExternalStatus(AutoRenewExternalStatusActive).
			SetAutoRenewFailedCount(0).
			SetAutoRenewLastError("").
			SetAutoRenewLastAttemptAt(now).
			SetNotes(appendSubscriptionNotes(derefStringPtr(sub.Notes), note))
		if event.SubscriptionID != "" {
			upd.SetAutoRenewExternalID(event.SubscriptionID)
		}
		if event.InstanceID != "" {
			upd.SetAutoRenewProviderInstanceID(event.InstanceID)
		}
		if planID != nil {
			upd.SetAutoRenewPlanID(*planID)
		}
		if !sub.ExpiresAt.After(now) {
			// Was expired before this renewal: reset usage windows for the new billing cycle.
			dailyStart := now.Truncate(24 * time.Hour)
			upd.SetStartsAt(now).
				ClearWindowStart().
				SetWindowUsageUsd(0).
				SetDailyWindowStart(dailyStart).
				SetWeeklyWindowStart(now).
				SetMonthlyWindowStart(now).
				SetDailyUsageUsd(0).
				SetWeeklyUsageUsd(0).
				SetMonthlyUsageUsd(0)
		}
		if _, err := upd.Save(txCtx); err != nil {
			return fmt.Errorf("extend waffo subscription to currentPeriodEnd: %w", err)
		}
	} else {
		if _, _, err := s.subscriptionSvc.assignOrExtendSubscription(txCtx, &AssignSubscriptionInput{
			UserID:       sub.UserID,
			GroupID:      sub.GroupID,
			ValidityDays: validityDays,
			AssignedBy:   0,
			Notes:        note,
		}, true); err != nil {
			return fmt.Errorf("extend waffo subscription by validityDays: %w", err)
		}
		upd := txClient.UserSubscription.UpdateOneID(sub.ID).
			SetAutoRenew(true).
			SetAutoRenewProvider(AutoRenewProviderWaffo).
			SetAutoRenewExternalStatus(AutoRenewExternalStatusActive).
			SetAutoRenewFailedCount(0).
			SetAutoRenewLastError("").
			SetAutoRenewLastAttemptAt(now)
		if event.SubscriptionID != "" {
			upd.SetAutoRenewExternalID(event.SubscriptionID)
		}
		if event.InstanceID != "" {
			upd.SetAutoRenewProviderInstanceID(event.InstanceID)
		}
		if planID != nil {
			upd.SetAutoRenewPlanID(*planID)
		}
		if _, err := upd.Save(txCtx); err != nil {
			return fmt.Errorf("update waffo renewal metadata: %w", err)
		}
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit waffo renewal tx: %w", err)
	}

	if s.subscriptionSvc != nil {
		_ = s.subscriptionSvc.invalidateSubscriptionCaches(sub.UserID, sub.GroupID)
	}
	s.writeAuditLog(ctx, renewalOrder.ID, "SUBSCRIPTION_SUCCESS", payment.TypeWaffo, map[string]any{
		"source":                "waffo_recurring",
		"waffo_subscription_id": event.SubscriptionID,
		"waffo_payment_id":      event.PaymentID,
		"amount":                paidAmt,
	})
	s.dispatchPaymentFulfillmentNotification(renewalOrder, "SUBSCRIPTION_SUCCESS")
	return nil
}

func (s *PaymentService) isWaffoInitialCyclePayment(ctx context.Context, initialOrder *dbent.PaymentOrder, event *provider.WaffoSubscriptionEvent) bool {
	if initialOrder == nil || event == nil {
		return false
	}
	tradeNo := strings.TrimSpace(initialOrder.PaymentTradeNo)
	if tradeNo != "" {
		if event.OrderID != "" && event.OrderID == tradeNo {
			return true
		}
		if event.PaymentID != "" && event.PaymentID == tradeNo {
			return true
		}
	}
	// Check WAFFO_SUB_ACTIVATED audit log for matching Waffo orderId/paymentId.
	logs, err := s.entClient.PaymentAuditLog.Query().
		Where(
			paymentauditlog.OrderIDEQ(strconv.FormatInt(initialOrder.ID, 10)),
			paymentauditlog.ActionEQ("WAFFO_SUB_ACTIVATED"),
		).
		All(ctx)
	if err == nil {
		for _, l := range logs {
			var detail map[string]string
			if json.Unmarshal([]byte(l.Detail), &detail) == nil {
				if event.OrderID != "" && detail["waffo_order_id"] == event.OrderID {
					return true
				}
				if event.PaymentID != "" && detail["waffo_payment_id"] == event.PaymentID {
					return true
				}
			}
		}
	}
	// If the event carries the initial orderMerchantExternalId and no distinct order/payment ID,
	// or arrived within 15 minutes of the initial checkout completion, treat as Cycle 1 duplicate.
	if event.OrderMerchantExternalID != "" && event.OrderMerchantExternalID == initialOrder.OutTradeNo {
		if initialOrder.PaidAt != nil && time.Since(*initialOrder.PaidAt) < 15*time.Minute {
			return true
		}
	}
	return false
}

func (s *PaymentService) bindWaffoSubscriptionMetadata(ctx context.Context, userID, groupID int64, planID *int64, event *provider.WaffoSubscriptionEvent) error {
	sub, err := s.entClient.UserSubscription.Query().
		Where(
			usersubscription.UserIDEQ(userID),
			usersubscription.GroupIDEQ(groupID),
		).
		Only(ctx)
	if err != nil {
		if dbent.IsNotFound(err) {
			return nil
		}
		return fmt.Errorf("lookup subscription for waffo binding: %w", err)
	}
	upd := s.entClient.UserSubscription.UpdateOneID(sub.ID).
		SetAutoRenew(true).
		SetAutoRenewProvider(AutoRenewProviderWaffo).
		SetAutoRenewExternalStatus(AutoRenewExternalStatusActive).
		SetAutoRenewFailedCount(0).
		SetAutoRenewLastError("")
	if event.SubscriptionID != "" {
		upd.SetAutoRenewExternalID(event.SubscriptionID)
	}
	if event.InstanceID != "" {
		upd.SetAutoRenewProviderInstanceID(event.InstanceID)
	}
	if planID != nil && *planID > 0 {
		upd.SetAutoRenewPlanID(*planID)
	}
	if _, err := upd.Save(ctx); err != nil {
		return fmt.Errorf("bind waffo subscription metadata: %w", err)
	}
	if s.subscriptionSvc != nil {
		_ = s.subscriptionSvc.invalidateSubscriptionCaches(userID, groupID)
	}
	return nil
}

func (s *PaymentService) updateWaffoSubscriptionStatus(ctx context.Context, event *provider.WaffoSubscriptionEvent, mutate func(*dbent.UserSubscriptionUpdateOne, *dbent.UserSubscription)) error {
	sub, err := s.findSubscriptionForWaffoEvent(ctx, event)
	if err != nil {
		return err
	}
	if sub == nil {
		slog.Warn("waffo webhook: no subscription found for status update",
			"event_type", event.EventType,
			"subscription_id", event.SubscriptionID,
		)
		return nil
	}
	upd := s.entClient.UserSubscription.UpdateOneID(sub.ID)
	mutate(upd, sub)
	if _, err := upd.Save(ctx); err != nil {
		return fmt.Errorf("update waffo subscription status (%s): %w", event.EventType, err)
	}
	if s.subscriptionSvc != nil {
		_ = s.subscriptionSvc.invalidateSubscriptionCaches(sub.UserID, sub.GroupID)
	}
	return nil
}

func (s *PaymentService) findSubscriptionForWaffoEvent(ctx context.Context, event *provider.WaffoSubscriptionEvent) (*dbent.UserSubscription, error) {
	if event.SubscriptionID != "" {
		sub, err := s.entClient.UserSubscription.Query().
			Where(usersubscription.AutoRenewExternalIDEQ(event.SubscriptionID)).
			Only(ctx)
		if err == nil {
			return sub, nil
		}
		if !dbent.IsNotFound(err) {
			return nil, fmt.Errorf("query subscription by waffo external id: %w", err)
		}
	}
	if event.Metadata != nil {
		uid, uErr := strconv.ParseInt(strings.TrimSpace(event.Metadata["sub2api_user_id"]), 10, 64)
		gid, gErr := strconv.ParseInt(strings.TrimSpace(event.Metadata["sub2api_group_id"]), 10, 64)
		if uErr == nil && gErr == nil && uid > 0 && gid > 0 {
			sub, err := s.entClient.UserSubscription.Query().
				Where(
					usersubscription.UserIDEQ(uid),
					usersubscription.GroupIDEQ(gid),
				).
				Only(ctx)
			if err == nil {
				return sub, nil
			}
			if !dbent.IsNotFound(err) {
				return nil, fmt.Errorf("query subscription by waffo metadata: %w", err)
			}
		}
	}
	return nil, nil
}

func (s *PaymentService) lookupPlanForWaffoEvent(ctx context.Context, sub *dbent.UserSubscription, event *provider.WaffoSubscriptionEvent) *dbent.SubscriptionPlan {
	if sub != nil && sub.AutoRenewPlanID != nil && *sub.AutoRenewPlanID > 0 {
		if p, err := s.entClient.SubscriptionPlan.Get(ctx, *sub.AutoRenewPlanID); err == nil && p != nil {
			return p
		}
	}
	if event != nil && event.ProductID != "" {
		if p, err := s.entClient.SubscriptionPlan.Query().
			Where(subscriptionplan.WaffoProductIDEQ(event.ProductID)).
			First(ctx); err == nil && p != nil {
			return p
		}
	}
	return nil
}

func waffoRenewalOutTradeNo(subscriptionID, token string) string {
	sum := sha256.Sum256([]byte(strings.TrimSpace(subscriptionID) + ":" + strings.TrimSpace(token)))
	return "WREN_" + hex.EncodeToString(sum[:12])
}

func normalizeWaffoExternalStatus(raw string) string {
	switch strings.ToLower(strings.TrimSpace(raw)) {
	case "active", "trialing":
		return AutoRenewExternalStatusActive
	case "past_due":
		return AutoRenewExternalStatusPastDue
	case "canceling":
		return AutoRenewExternalStatusCanceling
	case "canceled", "cancelled", "expired", "closed":
		return AutoRenewExternalStatusCanceled
	default:
		return strings.ToLower(strings.TrimSpace(raw))
	}
}

func firstNonEmptyStr(vals ...string) string {
	for _, v := range vals {
		if t := strings.TrimSpace(v); t != "" {
			return t
		}
	}
	return ""
}

func derefStringPtr(s *string) string {
	if s == nil {
		return ""
	}
	return *s
}

// ── Periodic Scheduler: Wallet Balance + Saved Stripe Card Auto-Renewal ──────

// SubscriptionAutoRenewService scans active subscriptions nearing expiration with
// auto_renew=true (non-Waffo) and renews them automatically:
//  1. First tries atomic wallet balance deduction (works for all top-up channels:
//     Waffo, Alipay, WeChat Pay, USDT, Stripe, Redeem).
//  2. Falls back to the user's saved Stripe payment method (via AutoTopUpService)
//     if wallet balance is insufficient.
type SubscriptionAutoRenewService struct {
	entClient                *dbent.Client
	paymentService           *PaymentService
	autoTopUpService         *AutoTopUpService
	subscriptionService      *SubscriptionService
	billingCacheService      *BillingCacheService
	authCacheInvalidator     APIKeyAuthCacheInvalidator
	userRepo                 UserRepository
	groupRepo                GroupRepository
	redisClient              *redis.Client
	lockCache                LeaderLockCache
	db                       *sql.DB
	instanceID               string
	localLocks               sync.Map // map[int64]*sync.Mutex
	mu                       sync.Mutex
	lastScanAt               time.Time
	nowFn                    func() time.Time
}

// NewSubscriptionAutoRenewService creates a SubscriptionAutoRenewService.
func NewSubscriptionAutoRenewService(
	entClient *dbent.Client,
	paymentService *PaymentService,
	autoTopUpService *AutoTopUpService,
	subscriptionService *SubscriptionService,
	billingCacheService *BillingCacheService,
	authCacheInvalidator APIKeyAuthCacheInvalidator,
	userRepo UserRepository,
	groupRepo GroupRepository,
	redisClient *redis.Client,
	lockCache LeaderLockCache,
	db *sql.DB,
) *SubscriptionAutoRenewService {
	return &SubscriptionAutoRenewService{
		entClient:            entClient,
		paymentService:       paymentService,
		autoTopUpService:     autoTopUpService,
		subscriptionService:  subscriptionService,
		billingCacheService:  billingCacheService,
		authCacheInvalidator: authCacheInvalidator,
		userRepo:             userRepo,
		groupRepo:            groupRepo,
		redisClient:          redisClient,
		lockCache:            lockCache,
		db:                   db,
		instanceID:           uuid.NewString(),
		nowFn:                time.Now,
	}
}

func (s *SubscriptionAutoRenewService) now() time.Time {
	if s != nil && s.nowFn != nil {
		return s.nowFn()
	}
	return time.Now()
}

// RunPeriodic is invoked by SubscriptionExpiryService every tick and throttles itself
// to autoRenewScanInterval under a multi-instance leader lock.
func (s *SubscriptionAutoRenewService) RunPeriodic(ctx context.Context) {
	if s == nil || s.entClient == nil {
		return
	}
	now := s.now()
	s.mu.Lock()
	if !s.lastScanAt.IsZero() && now.Sub(s.lastScanAt) < autoRenewScanInterval {
		s.mu.Unlock()
		return
	}
	s.lastScanAt = now
	s.mu.Unlock()

	release, ok := tryAcquireSingletonLeaderLock(ctx, s.lockCache, s.db, autoRenewLeaderLockKey, s.instanceID, autoRenewLeaderLockTTL)
	if !ok {
		return
	}
	defer release()

	s.RunOnce(ctx)
}

// RunOnce processes all due non-Waffo auto-renew subscriptions immediately (callable in tests).
func (s *SubscriptionAutoRenewService) RunOnce(ctx context.Context) {
	if s == nil || s.entClient == nil || s.subscriptionService == nil {
		return
	}
	now := s.now()
	dueCutoff := now.Add(autoRenewLeadWindow)

	subs, err := s.entClient.UserSubscription.Query().
		Where(
			usersubscription.StatusEQ(SubscriptionStatusActive),
			usersubscription.AutoRenewEQ(true),
			usersubscription.AutoRenewProviderNEQ(AutoRenewProviderWaffo),
			usersubscription.AutoRenewFailedCountLT(autoRenewMaxFailures),
			usersubscription.ExpiresAtGT(now),
			usersubscription.ExpiresAtLTE(dueCutoff),
		).
		Order(dbent.Asc(usersubscription.FieldExpiresAt)).
		Limit(200).
		All(ctx)
	if err != nil {
		slog.Warn("subscription auto-renew: query due subscriptions failed", "error", err)
		return
	}

	for _, sub := range subs {
		if ctx.Err() != nil {
			return
		}
		if sub.AutoRenewLastAttemptAt != nil && now.Sub(*sub.AutoRenewLastAttemptAt) < autoRenewRetryCooldown {
			continue
		}
		if err := s.processOne(ctx, sub.ID); err != nil {
			slog.Warn("subscription auto-renew attempt failed",
				"subscription_id", sub.ID,
				"user_id", sub.UserID,
				"group_id", sub.GroupID,
				"error", err,
			)
		}
	}
}

func (s *SubscriptionAutoRenewService) processOne(ctx context.Context, subscriptionID int64) error {
	unlock, acquired := s.acquireSubLock(ctx, subscriptionID)
	if !acquired {
		return nil
	}
	defer unlock()

	now := s.now()
	subEnt, err := s.entClient.UserSubscription.Get(ctx, subscriptionID)
	if err != nil {
		if dbent.IsNotFound(err) {
			return nil
		}
		return err
	}
	if !subEnt.AutoRenew || subEnt.Status != SubscriptionStatusActive ||
		strings.EqualFold(subEnt.AutoRenewProvider, AutoRenewProviderWaffo) ||
		subEnt.AutoRenewFailedCount >= autoRenewMaxFailures ||
		!subEnt.ExpiresAt.After(now) || subEnt.ExpiresAt.After(now.Add(autoRenewLeadWindow)) {
		return nil
	}
	if subEnt.AutoRenewLastAttemptAt != nil && now.Sub(*subEnt.AutoRenewLastAttemptAt) < autoRenewRetryCooldown {
		return nil
	}

	if subEnt.AutoRenewPlanID == nil || *subEnt.AutoRenewPlanID <= 0 {
		s.pauseAutoRenew(ctx, subEnt, "No renewal plan selected")
		return nil
	}

	plan, err := s.entClient.SubscriptionPlan.Get(ctx, *subEnt.AutoRenewPlanID)
	if err != nil || plan == nil || !plan.ForSale || plan.GroupID != subEnt.GroupID || plan.Price <= 0 {
		s.pauseAutoRenew(ctx, subEnt, "Selected renewal plan is no longer available")
		return nil
	}
	if err := checkPaymentPlanAccess(ctx, s.entClient, plan, subEnt.UserID); err != nil {
		s.pauseAutoRenew(ctx, subEnt, "Selected renewal plan is no longer accessible")
		return nil
	}

	g, err := s.groupRepo.GetByID(ctx, subEnt.GroupID)
	if err != nil || g == nil || g.Status != payment.EntityStatusActive || !g.IsSubscriptionType() {
		s.pauseAutoRenew(ctx, subEnt, "Subscription group is inactive")
		return nil
	}

	u, err := s.userRepo.GetByID(ctx, subEnt.UserID)
	if err != nil || u == nil || u.Status != payment.EntityStatusActive {
		return nil
	}

	// Stage 1: Try wallet balance (supports top-ups from Waffo, Alipay, WeChat, USDT, Stripe, Redeem).
	walletOK, walletErr := s.tryRenewFromWallet(ctx, u, g, plan, subEnt)
	if walletErr != nil {
		s.recordAutoRenewFailure(ctx, subEnt, sanitizeAutoTopUpError(walletErr.Error()))
		return walletErr
	}
	if walletOK {
		return nil
	}

	// Stage 2: Wallet balance insufficient -> fall back to saved Stripe card off-session charge.
	if s.autoTopUpService != nil {
		subModel := &UserSubscription{
			ID:      subEnt.ID,
			UserID:  subEnt.UserID,
			GroupID: subEnt.GroupID,
		}
		attempted, cardErr := s.autoTopUpService.ChargeSubscriptionRenewal(ctx, u, plan, subModel)
		if attempted {
			if cardErr != nil {
				s.recordAutoRenewFailure(ctx, subEnt, sanitizeAutoTopUpError(cardErr.Error()))
				return cardErr
			}
			_, _ = s.entClient.UserSubscription.UpdateOneID(subEnt.ID).
				SetAutoRenewFailedCount(0).
				SetAutoRenewLastError("").
				SetAutoRenewLastAttemptAt(s.now()).
				Save(ctx)
			_ = s.subscriptionService.invalidateSubscriptionCaches(subEnt.UserID, subEnt.GroupID)
			return nil
		}
	}

	s.recordAutoRenewFailure(ctx, subEnt, "Insufficient wallet balance and no saved payment card on file")
	return nil
}

func (s *SubscriptionAutoRenewService) tryRenewFromWallet(ctx context.Context, u *User, g *Group, plan *dbent.SubscriptionPlan, subEnt *dbent.UserSubscription) (bool, error) {
	price := math.Round(plan.Price*100) / 100
	if price <= 0 {
		return false, nil
	}

	// Check trial credit group restriction so restricted free trial credit cannot buy a non-allowed subscription.
	if s.billingCacheService != nil {
		spendable, _, err := s.billingCacheService.effectiveSpendableBalance(ctx, u.ID, u.Balance, g)
		if err == nil && spendable+1e-9 < price {
			return false, nil
		}
	}

	tx, err := s.entClient.Tx(ctx)
	if err != nil {
		return false, fmt.Errorf("begin wallet auto-renew tx: %w", err)
	}
	defer func() { _ = tx.Rollback() }()
	txCtx := dbent.NewTxContext(ctx, tx)
	txClient := tx.Client()

	userQuery := txClient.User.Query().Where(user.IDEQ(u.ID))
	if paymentAuditDialect(txClient) == dialect.Postgres {
		userQuery = userQuery.ForUpdate()
	}
	lockedUser, err := userQuery.Only(txCtx)
	if err != nil {
		return false, fmt.Errorf("lock user for wallet auto-renew: %w", err)
	}
	if lockedUser.Balance+1e-9 < price {
		return false, nil
	}

	if _, err := txClient.User.UpdateOneID(u.ID).
		SetBalance(math.Round((lockedUser.Balance-price)*1e8) / 1e8).
		Save(txCtx); err != nil {
		return false, fmt.Errorf("deduct wallet balance for auto-renew: %w", err)
	}

	now := s.now()
	validityDays := psComputeValidityDays(plan.ValidityDays, plan.ValidityUnit)
	outTradeNo := generateOutTradeNo()
	snapshot := map[string]any{
		"schema_version":  2,
		"provider_key":    AutoRenewProviderWallet,
		"currency":        firstNonEmptyStr(plan.Currency, "USD"),
		"auto_renew":      true,
		"source":          "wallet",
		"subscription_id": subEnt.ID,
	}

	order, err := txClient.PaymentOrder.Create().
		SetUserID(u.ID).
		SetUserEmail(u.Email).
		SetUserName(u.Username).
		SetAmount(price).
		SetPayAmount(price).
		SetFeeRate(0).
		SetBonusAmount(0).
		SetRechargeCode("").
		SetOutTradeNo(outTradeNo).
		SetPaymentType(AutoRenewProviderWallet).
		SetPaymentTradeNo(outTradeNo).
		SetOrderType(payment.OrderTypeSubscription).
		SetPlanID(plan.ID).
		SetSubscriptionGroupID(plan.GroupID).
		SetSubscriptionDays(validityDays).
		SetStatus(OrderStatusCompleted).
		SetExpiresAt(now.Add(30 * time.Minute)).
		SetPaidAt(now).
		SetCompletedAt(now).
		SetClientIP("auto-renew").
		SetSrcHost("auto-renew").
		SetProviderKey(AutoRenewProviderWallet).
		SetProviderSnapshot(snapshot).
		Save(txCtx)
	if err != nil {
		return false, fmt.Errorf("create wallet auto-renew order: %w", err)
	}
	code := fmt.Sprintf("WALLET-REN-%d-%d", order.ID, now.UnixNano()%100000)
	order, err = txClient.PaymentOrder.UpdateOneID(order.ID).SetRechargeCode(code).Save(txCtx)
	if err != nil {
		return false, fmt.Errorf("update wallet auto-renew code: %w", err)
	}

	if _, _, err := s.subscriptionService.assignOrExtendSubscription(txCtx, &AssignSubscriptionInput{
		UserID:       u.ID,
		GroupID:      plan.GroupID,
		ValidityDays: validityDays,
		AssignedBy:   0,
		Notes:        fmt.Sprintf("wallet auto-renew order %d", order.ID),
	}, true); err != nil {
		return false, fmt.Errorf("extend subscription for wallet auto-renew: %w", err)
	}

	if _, err := txClient.UserSubscription.UpdateOneID(subEnt.ID).
		SetAutoRenewFailedCount(0).
		SetAutoRenewLastError("").
		SetAutoRenewLastAttemptAt(now).
		Save(txCtx); err != nil {
		return false, fmt.Errorf("update subscription auto-renew timestamp: %w", err)
	}

	if err := tx.Commit(); err != nil {
		return false, fmt.Errorf("commit wallet auto-renew tx: %w", err)
	}

	// Post-commit cache invalidations & confirmation notification.
	if s.billingCacheService != nil {
		_ = s.billingCacheService.InvalidateUserBalance(ctx, u.ID)
	}
	if s.authCacheInvalidator != nil {
		s.authCacheInvalidator.InvalidateAuthCacheByUserID(ctx, u.ID)
	}
	_ = s.subscriptionService.invalidateSubscriptionCaches(u.ID, plan.GroupID)
	if s.paymentService != nil {
		s.paymentService.writeAuditLog(ctx, order.ID, "SUBSCRIPTION_SUCCESS", "wallet-auto-renew", map[string]any{
			"source":          "wallet",
			"subscription_id": subEnt.ID,
			"amount":          price,
		})
		s.paymentService.dispatchPaymentFulfillmentNotification(order, "SUBSCRIPTION_SUCCESS")
	}
	return true, nil
}

func (s *SubscriptionAutoRenewService) recordAutoRenewFailure(ctx context.Context, subEnt *dbent.UserSubscription, errMsg string) {
	if s == nil || s.entClient == nil || subEnt == nil {
		return
	}
	nextFailures := subEnt.AutoRenewFailedCount + 1
	upd := s.entClient.UserSubscription.UpdateOneID(subEnt.ID).
		SetAutoRenewFailedCount(nextFailures).
		SetAutoRenewLastError(sanitizeAutoTopUpError(errMsg)).
		SetAutoRenewLastAttemptAt(s.now())
	if nextFailures >= autoRenewMaxFailures {
		upd = upd.SetAutoRenew(false)
		slog.Warn("subscription auto-renew paused after consecutive failures",
			"subscription_id", subEnt.ID,
			"user_id", subEnt.UserID,
			"failures", nextFailures,
			"error", errMsg,
		)
	}
	if _, err := upd.Save(ctx); err != nil {
		slog.Warn("subscription auto-renew: persist failure failed", "subscription_id", subEnt.ID, "error", err)
	}
	if s.subscriptionService != nil {
		_ = s.subscriptionService.invalidateSubscriptionCaches(subEnt.UserID, subEnt.GroupID)
	}
}

func (s *SubscriptionAutoRenewService) pauseAutoRenew(ctx context.Context, subEnt *dbent.UserSubscription, reason string) {
	if s == nil || s.entClient == nil || subEnt == nil {
		return
	}
	_, _ = s.entClient.UserSubscription.UpdateOneID(subEnt.ID).
		SetAutoRenew(false).
		SetAutoRenewLastError(sanitizeAutoTopUpError(reason)).
		SetAutoRenewLastAttemptAt(s.now()).
		Save(ctx)
	if s.subscriptionService != nil {
		_ = s.subscriptionService.invalidateSubscriptionCaches(subEnt.UserID, subEnt.GroupID)
	}
}

func (s *SubscriptionAutoRenewService) acquireSubLock(ctx context.Context, subscriptionID int64) (func(), bool) {
	if s.redisClient != nil {
		key := fmt.Sprintf("subscription:auto_renew:lock:%d", subscriptionID)
		tokenBytes := make([]byte, 16)
		_, _ = rand.Read(tokenBytes)
		token := hex.EncodeToString(tokenBytes)
		ok, err := s.redisClient.SetNX(ctx, key, token, autoRenewLockTTL).Result()
		if err != nil || !ok {
			return func() {}, false
		}
		return func() {
			unlockCtx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
			defer cancel()
			_ = autoTopUpUnlockScript.Run(unlockCtx, s.redisClient, []string{key}, token).Err()
		}, true
	}

	val, _ := s.localLocks.LoadOrStore(subscriptionID, &sync.Mutex{})
	mu := val.(*sync.Mutex)
	if !mu.TryLock() {
		return func() {}, false
	}
	return mu.Unlock, true
}

// ListWaffoProviderInstances returns enabled Waffo provider instances (used by health/admin helpers).
func (s *PaymentService) HasEnabledWaffoProvider(ctx context.Context) bool {
	if s == nil || s.entClient == nil {
		return false
	}
	count, err := s.entClient.PaymentProviderInstance.Query().
		Where(
			paymentproviderinstance.ProviderKeyEQ(payment.TypeWaffo),
			paymentproviderinstance.EnabledEQ(true),
		).
		Count(ctx)
	return err == nil && count > 0
}
