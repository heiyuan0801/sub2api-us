package service

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"log/slog"
	"math"
	"strconv"
	"strings"
	"sync"
	"time"

	dbent "github.com/Wei-Shaw/sub2api/ent"
	"github.com/Wei-Shaw/sub2api/ent/paymentorder"
	"github.com/Wei-Shaw/sub2api/ent/paymentproviderinstance"
	"github.com/Wei-Shaw/sub2api/ent/userautotopupconfig"
	"github.com/Wei-Shaw/sub2api/internal/payment"
	"github.com/Wei-Shaw/sub2api/internal/payment/provider"
	infraerrors "github.com/Wei-Shaw/sub2api/internal/pkg/errors"
	"github.com/redis/go-redis/v9"
)

const (
	autoTopUpMinThreshold  = 1.0
	autoTopUpMinAmount     = 5.0
	autoTopUpDefaultThresh = 10.0
	autoTopUpDefaultAmount = 50.0
	autoTopUpDefaultCap    = 250.0
	autoTopUpCooldown      = 5 * time.Minute
	autoTopUpLockTTL       = 60 * time.Second
	autoTopUpMaxFailures   = 3
)

// AutoTopUpStatus is the API response returned for GET/PUT/DELETE auto-topup endpoints.
type AutoTopUpStatus struct {
	Enabled             bool       `json:"enabled"`
	Paused              bool       `json:"paused"`
	StripeAvailable     bool       `json:"stripe_available"`
	PublishableKey      string     `json:"publishable_key"`
	HasPaymentMethod    bool       `json:"has_payment_method"`
	CardBrand           string     `json:"card_brand"`
	CardLast4           string     `json:"card_last4"`
	CardExpMonth        int        `json:"card_exp_month"`
	CardExpYear         int        `json:"card_exp_year"`
	ThresholdAmount     float64    `json:"threshold_amount"`
	TopupAmount         float64    `json:"topup_amount"`
	MonthlyCap          float64    `json:"monthly_cap"`
	MonthlySpent        float64    `json:"monthly_spent"`
	ConsecutiveFailures int        `json:"consecutive_failures"`
	LastError           string     `json:"last_error"`
	LastTriggeredAt     *time.Time `json:"last_triggered_at"`
}

// AutoTopUpSetupIntentResponse is returned by POST /api/v1/payment/auto-topup/setup-intent.
type AutoTopUpSetupIntentResponse struct {
	ClientSecret   string `json:"client_secret"`
	PublishableKey string `json:"publishable_key"`
	CustomerID     string `json:"customer_id"`
}

// UpdateAutoTopUpRequest is the payload for PUT /api/v1/payment/auto-topup.
type UpdateAutoTopUpRequest struct {
	Enabled         bool    `json:"enabled"`
	ThresholdAmount float64 `json:"threshold_amount"`
	TopupAmount     float64 `json:"topup_amount"`
	MonthlyCap      float64 `json:"monthly_cap"`
	PaymentMethodID string  `json:"payment_method_id"`
}

type stripeAutoTopUpClient interface {
	StripeInstanceID() string
	GetPublishableKey() string
	CreateCustomerAndSetupIntent(ctx context.Context, existingCustomerID, email, name string, userID int64) (*provider.StripeSetupIntentResult, error)
	RetrievePaymentMethod(ctx context.Context, paymentMethodID string) (*provider.StripePaymentMethodSummary, error)
	DetachPaymentMethod(ctx context.Context, paymentMethodID string) error
	ChargeOffSession(ctx context.Context, req provider.StripeOffSessionChargeRequest) (*provider.StripeOffSessionChargeResult, error)
}

type stripeAutoTopUpProviderFactory func(ctx context.Context, preferredInstanceID string) (stripeAutoTopUpClient, string, string, error)

// AutoTopUpService manages per-user Stripe off-session auto top-up configuration and charging.
type AutoTopUpService struct {
	entClient      *dbent.Client
	paymentService *PaymentService
	loadBalancer   payment.LoadBalancer
	userRepo       UserRepository
	redisClient    *redis.Client
	workers        *usageNotificationWorker
	localLocks     sync.Map // map[int64]*sync.Mutex fallback when Redis is unavailable

	// Overridable in unit tests.
	nowFn           func() time.Time
	providerFactory stripeAutoTopUpProviderFactory
}

// NewAutoTopUpService constructs an AutoTopUpService.
func NewAutoTopUpService(
	entClient *dbent.Client,
	paymentService *PaymentService,
	loadBalancer payment.LoadBalancer,
	userRepo UserRepository,
	redisClient *redis.Client,
) *AutoTopUpService {
	s := &AutoTopUpService{
		entClient:      entClient,
		paymentService: paymentService,
		loadBalancer:   loadBalancer,
		userRepo:       userRepo,
		redisClient:    redisClient,
		workers:        newUsageNotificationWorker(),
		nowFn:          time.Now,
	}
	s.providerFactory = s.defaultResolveStripeProvider
	return s
}

func (s *AutoTopUpService) now() time.Time {
	if s != nil && s.nowFn != nil {
		return s.nowFn().UTC()
	}
	return time.Now().UTC()
}

// defaultResolveStripeProvider locates an enabled Stripe PaymentProviderInstance.
// If preferredInstanceID is non-empty, only that exact instance is accepted.
func (s *AutoTopUpService) defaultResolveStripeProvider(ctx context.Context, preferredInstanceID string) (stripeAutoTopUpClient, string, string, error) {
	if s == nil || s.entClient == nil || s.loadBalancer == nil {
		return nil, "", "", infraerrors.ServiceUnavailable("STRIPE_NOT_CONFIGURED", "Stripe payment provider is not configured")
	}

	preferred := strings.TrimSpace(preferredInstanceID)
	var inst *dbent.PaymentProviderInstance
	if preferred != "" {
		instID, err := strconv.ParseInt(preferred, 10, 64)
		if err != nil {
			return nil, "", "", infraerrors.BadRequest("INVALID_STRIPE_INSTANCE", "invalid stripe provider instance")
		}
		found, err := s.entClient.PaymentProviderInstance.Query().
			Where(
				paymentproviderinstance.IDEQ(instID),
				paymentproviderinstance.ProviderKeyEQ(payment.TypeStripe),
				paymentproviderinstance.EnabledEQ(true),
			).Only(ctx)
		if err != nil {
			return nil, "", "", infraerrors.ServiceUnavailable("STRIPE_INSTANCE_UNAVAILABLE", "saved Stripe provider instance is no longer available")
		}
		inst = found
	} else {
		found, err := s.entClient.PaymentProviderInstance.Query().
			Where(
				paymentproviderinstance.ProviderKeyEQ(payment.TypeStripe),
				paymentproviderinstance.EnabledEQ(true),
			).
			Order(dbent.Asc(paymentproviderinstance.FieldID)).
			First(ctx)
		if err != nil {
			return nil, "", "", infraerrors.ServiceUnavailable("STRIPE_NOT_CONFIGURED", "Stripe payment provider is not enabled")
		}
		inst = found
	}

	cfg, err := s.loadBalancer.GetInstanceConfig(ctx, int64(inst.ID))
	if err != nil {
		return nil, "", "", fmt.Errorf("load stripe provider config: %w", err)
	}
	instanceIDStr := strconv.FormatInt(int64(inst.ID), 10)
	prov, err := provider.NewStripe(instanceIDStr, cfg)
	if err != nil {
		return nil, "", "", fmt.Errorf("init stripe provider: %w", err)
	}
	currency := paymentProviderConfigCurrency(payment.TypeStripe, cfg)
	return prov, instanceIDStr, currency, nil
}

// GetConfig returns the user's current auto top-up configuration, monthly usage, and Stripe availability.
func (s *AutoTopUpService) GetConfig(ctx context.Context, userID int64) (*AutoTopUpStatus, error) {
	cfg, err := s.entClient.UserAutoTopUpConfig.Query().
		Where(userautotopupconfig.UserIDEQ(userID)).
		Only(ctx)
	if err != nil && !dbent.IsNotFound(err) {
		return nil, fmt.Errorf("query auto top-up config: %w", err)
	}

	preferredInstance := ""
	if cfg != nil {
		preferredInstance = cfg.ProviderInstanceID
	}
	stripeAvailable := false
	publishableKey := ""
	if prov, _, _, pErr := s.providerFactory(ctx, preferredInstance); pErr == nil && prov != nil {
		stripeAvailable = true
		publishableKey = prov.GetPublishableKey()
	} else if preferredInstance != "" {
		// Fall back to checking if any enabled Stripe instance exists for re-binding.
		if provAny, _, _, anyErr := s.providerFactory(ctx, ""); anyErr == nil && provAny != nil {
			stripeAvailable = true
			publishableKey = provAny.GetPublishableKey()
		}
	}

	monthlySpent, err := s.getMonthlyAutoTopUpSpent(ctx, userID)
	if err != nil {
		return nil, err
	}

	return buildAutoTopUpStatus(cfg, monthlySpent, stripeAvailable, publishableKey), nil
}

// CreateSetupIntent creates or reuses a Stripe Customer and returns a card SetupIntent client_secret.
func (s *AutoTopUpService) CreateSetupIntent(ctx context.Context, userID int64) (*AutoTopUpSetupIntentResponse, error) {
	user, err := s.userRepo.GetByID(ctx, userID)
	if err != nil {
		return nil, fmt.Errorf("get user: %w", err)
	}

	existing, err := s.entClient.UserAutoTopUpConfig.Query().
		Where(userautotopupconfig.UserIDEQ(userID)).
		Only(ctx)
	if err != nil && !dbent.IsNotFound(err) {
		return nil, fmt.Errorf("query auto top-up config: %w", err)
	}

	preferredInstance := ""
	existingCustomerID := ""
	if existing != nil && existing.ProviderInstanceID != "" {
		preferredInstance = existing.ProviderInstanceID
		existingCustomerID = existing.StripeCustomerID
	}

	prov, instanceID, _, err := s.providerFactory(ctx, preferredInstance)
	if err != nil && preferredInstance != "" {
		// Previous Stripe instance was disabled/removed; fall back to active instance and create a new customer on it.
		prov, instanceID, _, err = s.providerFactory(ctx, "")
		existingCustomerID = ""
	}
	if err != nil {
		return nil, err
	}

	res, err := prov.CreateCustomerAndSetupIntent(ctx, existingCustomerID, resolvePaymentReceiptEmail(user.Email), user.Username, userID)
	if err != nil {
		return nil, infraerrors.ServiceUnavailable("STRIPE_SETUP_INTENT_FAILED", err.Error())
	}

	if existing == nil {
		_, err = s.entClient.UserAutoTopUpConfig.Create().
			SetUserID(userID).
			SetEnabled(false).
			SetProviderInstanceID(instanceID).
			SetStripeCustomerID(res.CustomerID).
			SetThresholdAmount(autoTopUpDefaultThresh).
			SetTopupAmount(autoTopUpDefaultAmount).
			SetMonthlyCap(autoTopUpDefaultCap).
			Save(ctx)
		if dbent.IsConstraintError(err) {
			if concurrent, qErr := s.entClient.UserAutoTopUpConfig.Query().
				Where(userautotopupconfig.UserIDEQ(userID)).
				Only(ctx); qErr == nil && concurrent != nil {
				_, err = s.entClient.UserAutoTopUpConfig.UpdateOneID(concurrent.ID).
					SetProviderInstanceID(instanceID).
					SetStripeCustomerID(res.CustomerID).
					Save(ctx)
			}
		}
	} else {
		upd := s.entClient.UserAutoTopUpConfig.UpdateOneID(existing.ID).
			SetProviderInstanceID(instanceID).
			SetStripeCustomerID(res.CustomerID)
		if existing.ProviderInstanceID != "" && existing.ProviderInstanceID != instanceID {
			// Clear stale card metadata from a different Stripe instance.
			upd = upd.
				SetEnabled(false).
				SetStripePaymentMethodID("").
				SetCardBrand("").
				SetCardLast4("").
				SetCardExpMonth(0).
				SetCardExpYear(0)
		}
		_, err = upd.Save(ctx)
	}
	if err != nil {
		return nil, fmt.Errorf("persist stripe customer for auto top-up: %w", err)
	}

	return &AutoTopUpSetupIntentResponse{
		ClientSecret:   res.ClientSecret,
		PublishableKey: res.PublishableKey,
		CustomerID:     res.CustomerID,
	}, nil
}

// UpdateConfig validates thresholds/caps, optionally verifies & attaches a Stripe payment method, and persists settings.
func (s *AutoTopUpService) UpdateConfig(ctx context.Context, userID int64, req UpdateAutoTopUpRequest) (*AutoTopUpStatus, error) {
	if err := validateAutoTopUpAmounts(req.ThresholdAmount, req.TopupAmount, req.MonthlyCap); err != nil {
		return nil, err
	}

	existing, err := s.entClient.UserAutoTopUpConfig.Query().
		Where(userautotopupconfig.UserIDEQ(userID)).
		Only(ctx)
	if err != nil && !dbent.IsNotFound(err) {
		return nil, fmt.Errorf("query auto top-up config: %w", err)
	}

	pmID := strings.TrimSpace(req.PaymentMethodID)
	var (
		providerInstanceID string
		customerID         string
		savedPMID          string
		cardBrand          string
		cardLast4          string
		cardExpMonth       int
		cardExpYear        int
		failures           int
		lastError          string
	)
	if existing != nil {
		providerInstanceID = existing.ProviderInstanceID
		customerID = existing.StripeCustomerID
		savedPMID = existing.StripePaymentMethodID
		cardBrand = existing.CardBrand
		cardLast4 = existing.CardLast4
		cardExpMonth = existing.CardExpMonth
		cardExpYear = existing.CardExpYear
		failures = existing.ConsecutiveFailures
		lastError = existing.LastError
	}

	cardUpdated := false
	if pmID != "" {
		if existing == nil || strings.TrimSpace(existing.StripeCustomerID) == "" || strings.TrimSpace(existing.ProviderInstanceID) == "" {
			return nil, infraerrors.BadRequest("AUTO_TOPUP_SETUP_REQUIRED", "please initialize card setup before attaching a payment method")
		}
		prov, resolvedInstID, _, err := s.providerFactory(ctx, existing.ProviderInstanceID)
		if err != nil {
			return nil, err
		}
		if resolvedInstID != existing.ProviderInstanceID {
			return nil, infraerrors.BadRequest("STRIPE_INSTANCE_MISMATCH", "Stripe provider instance mismatch")
		}
		pm, err := prov.RetrievePaymentMethod(ctx, pmID)
		if err != nil {
			return nil, infraerrors.BadRequest("INVALID_PAYMENT_METHOD", "failed to verify Stripe payment method")
		}
		if pm.CustomerID == "" || pm.CustomerID != existing.StripeCustomerID {
			return nil, infraerrors.Forbidden("PAYMENT_METHOD_OWNERSHIP_MISMATCH", "payment method does not belong to this customer")
		}
		// Detach previous PM if replacing with a different card (best effort).
		if savedPMID != "" && savedPMID != pm.ID {
			_ = prov.DetachPaymentMethod(ctx, savedPMID)
		}
		savedPMID = pm.ID
		cardBrand = pm.Brand
		cardLast4 = pm.Last4
		cardExpMonth = pm.ExpMonth
		cardExpYear = pm.ExpYear
		cardUpdated = true
	}

	if req.Enabled && savedPMID == "" {
		return nil, infraerrors.BadRequest("PAYMENT_METHOD_REQUIRED", "a saved payment card is required before enabling auto top-up")
	}

	// Reset failure counter when card is updated or user explicitly enables auto top-up.
	if cardUpdated || req.Enabled {
		failures = 0
		lastError = ""
	}

	if existing == nil {
		_, err = s.entClient.UserAutoTopUpConfig.Create().
			SetUserID(userID).
			SetEnabled(req.Enabled).
			SetProviderInstanceID(providerInstanceID).
			SetStripeCustomerID(customerID).
			SetStripePaymentMethodID(savedPMID).
			SetCardBrand(cardBrand).
			SetCardLast4(cardLast4).
			SetCardExpMonth(cardExpMonth).
			SetCardExpYear(cardExpYear).
			SetThresholdAmount(req.ThresholdAmount).
			SetTopupAmount(req.TopupAmount).
			SetMonthlyCap(req.MonthlyCap).
			SetConsecutiveFailures(failures).
			SetLastError(lastError).
			Save(ctx)
	} else {
		_, err = s.entClient.UserAutoTopUpConfig.UpdateOneID(existing.ID).
			SetEnabled(req.Enabled).
			SetStripePaymentMethodID(savedPMID).
			SetCardBrand(cardBrand).
			SetCardLast4(cardLast4).
			SetCardExpMonth(cardExpMonth).
			SetCardExpYear(cardExpYear).
			SetThresholdAmount(req.ThresholdAmount).
			SetTopupAmount(req.TopupAmount).
			SetMonthlyCap(req.MonthlyCap).
			SetConsecutiveFailures(failures).
			SetLastError(lastError).
			Save(ctx)
	}
	if err != nil {
		return nil, fmt.Errorf("save auto top-up config: %w", err)
	}
	return s.GetConfig(ctx, userID)
}

// RemovePaymentMethod detaches the user's saved card on Stripe and disables auto top-up.
func (s *AutoTopUpService) RemovePaymentMethod(ctx context.Context, userID int64) (*AutoTopUpStatus, error) {
	existing, err := s.entClient.UserAutoTopUpConfig.Query().
		Where(userautotopupconfig.UserIDEQ(userID)).
		Only(ctx)
	if err != nil {
		if dbent.IsNotFound(err) {
			return s.GetConfig(ctx, userID)
		}
		return nil, fmt.Errorf("query auto top-up config: %w", err)
	}

	if existing.StripePaymentMethodID != "" && existing.ProviderInstanceID != "" {
		if prov, resolvedInstID, _, pErr := s.providerFactory(ctx, existing.ProviderInstanceID); pErr == nil && prov != nil && resolvedInstID == existing.ProviderInstanceID {
			if detachErr := prov.DetachPaymentMethod(ctx, existing.StripePaymentMethodID); detachErr != nil {
				slog.Warn("auto top-up: detach stripe payment method failed", "user_id", userID, "error", detachErr)
			}
		}
	}

	_, err = s.entClient.UserAutoTopUpConfig.UpdateOneID(existing.ID).
		SetEnabled(false).
		SetStripePaymentMethodID("").
		SetCardBrand("").
		SetCardLast4("").
		SetCardExpMonth(0).
		SetCardExpYear(0).
		SetConsecutiveFailures(0).
		SetLastError("").
		Save(ctx)
	if err != nil {
		return nil, fmt.Errorf("clear auto top-up payment method: %w", err)
	}
	return s.GetConfig(ctx, userID)
}

// MaybeTriggerAfterDeduction queues a non-blocking async check after a balance deduction.
func (s *AutoTopUpService) MaybeTriggerAfterDeduction(_ context.Context, user *User, newBalance float64) {
	if s == nil || user == nil || user.ID <= 0 || math.IsNaN(newBalance) || math.IsInf(newBalance, 0) {
		return
	}
	userID := user.ID
	run := func(taskCtx context.Context) {
		ctx, cancel := context.WithTimeout(taskCtx, 45*time.Second)
		defer cancel()
		if err := s.tryExecuteAutoTopUp(ctx, userID, newBalance); err != nil {
			slog.Warn("auto top-up attempt finished with error", "user_id", userID, "error", err)
		}
	}
	if s.workers != nil {
		if !s.workers.submit(run) {
			slog.Warn("auto top-up check dropped: worker queue full", "user_id", userID)
		}
		return
	}
	go run(context.Background())
}

// tryExecuteAutoTopUp enforces every safety rail and executes a single off-session Stripe auto top-up.
func (s *AutoTopUpService) tryExecuteAutoTopUp(ctx context.Context, userID int64, observedBalance float64) error {
	if s == nil || s.entClient == nil || s.paymentService == nil || s.userRepo == nil {
		return nil
	}

	cfg, err := s.entClient.UserAutoTopUpConfig.Query().
		Where(userautotopupconfig.UserIDEQ(userID)).
		Only(ctx)
	if err != nil {
		if dbent.IsNotFound(err) {
			return nil
		}
		return fmt.Errorf("query auto top-up config: %w", err)
	}
	if !cfg.Enabled || cfg.ConsecutiveFailures >= autoTopUpMaxFailures {
		return nil
	}
	if cfg.StripeCustomerID == "" || cfg.StripePaymentMethodID == "" || cfg.ProviderInstanceID == "" {
		return nil
	}
	if observedBalance >= cfg.ThresholdAmount {
		return nil
	}

	// Acquire distributed Redis lock (or local per-user mutex fallback) to prevent concurrent double charges.
	unlock, acquired := s.acquireUserLock(ctx, userID)
	if !acquired {
		return nil
	}
	defer unlock()

	// Re-read config & user balance inside the lock to eliminate TOCTOU races.
	cfg, err = s.entClient.UserAutoTopUpConfig.Query().
		Where(userautotopupconfig.UserIDEQ(userID)).
		Only(ctx)
	if err != nil || !cfg.Enabled || cfg.ConsecutiveFailures >= autoTopUpMaxFailures {
		return nil
	}
	if cfg.StripeCustomerID == "" || cfg.StripePaymentMethodID == "" || cfg.ProviderInstanceID == "" {
		return nil
	}

	now := s.now()
	if cfg.LastTriggeredAt != nil && now.Sub(*cfg.LastTriggeredAt) < autoTopUpCooldown {
		return nil
	}

	user, err := s.userRepo.GetByID(ctx, userID)
	if err != nil || user == nil || user.Status != payment.EntityStatusActive {
		return nil
	}
	if user.Balance >= cfg.ThresholdAmount {
		return nil
	}

	// Monthly safety cap check.
	monthlySpent, err := s.getMonthlyAutoTopUpSpent(ctx, userID)
	if err != nil {
		return err
	}
	if monthlySpent+cfg.TopupAmount > cfg.MonthlyCap+1e-6 {
		slog.Info("auto top-up skipped: monthly cap reached",
			"user_id", userID,
			"monthly_spent", monthlySpent,
			"topup_amount", cfg.TopupAmount,
			"monthly_cap", cfg.MonthlyCap,
		)
		return nil
	}

	prov, resolvedInstID, currency, err := s.providerFactory(ctx, cfg.ProviderInstanceID)
	if err != nil {
		s.recordAutoTopUpFailure(ctx, cfg, fmt.Sprintf("Stripe provider unavailable: %v", err))
		return err
	}
	if resolvedInstID != cfg.ProviderInstanceID {
		s.recordAutoTopUpFailure(ctx, cfg, "Stripe provider instance mismatch")
		return fmt.Errorf("stripe provider instance mismatch")
	}

	// Verify payment method still belongs to this customer on this Stripe instance.
	pm, err := prov.RetrievePaymentMethod(ctx, cfg.StripePaymentMethodID)
	if err != nil || pm == nil || pm.CustomerID != cfg.StripeCustomerID {
		s.recordAutoTopUpFailure(ctx, cfg, "Saved payment method is invalid or detached")
		return fmt.Errorf("saved payment method ownership verification failed")
	}

	// Create a real PaymentOrder tagged with auto_topup=true in provider_snapshot.
	outTradeNo := generateOutTradeNo()
	snapshot := map[string]any{
		"schema_version":       2,
		"provider_instance_id": cfg.ProviderInstanceID,
		"provider_key":         payment.TypeStripe,
		"currency":             currency,
		"auto_topup":           true,
	}
	order, err := s.entClient.PaymentOrder.Create().
		SetUserID(user.ID).
		SetUserEmail(user.Email).
		SetUserName(user.Username).
		SetAmount(cfg.TopupAmount).
		SetPayAmount(cfg.TopupAmount).
		SetFeeRate(0).
		SetBonusAmount(0).
		SetRechargeCode("").
		SetOutTradeNo(outTradeNo).
		SetPaymentType(payment.TypeStripe).
		SetPaymentTradeNo("").
		SetOrderType(payment.OrderTypeBalance).
		SetStatus(OrderStatusPending).
		SetExpiresAt(now.Add(30 * time.Minute)).
		SetClientIP("auto-topup").
		SetSrcHost("auto-topup").
		SetProviderInstanceID(cfg.ProviderInstanceID).
		SetProviderKey(payment.TypeStripe).
		SetProviderSnapshot(snapshot).
		Save(ctx)
	if err != nil {
		return fmt.Errorf("create auto top-up order: %w", err)
	}
	code := fmt.Sprintf("AUTOPAY-%d-%d", order.ID, now.UnixNano()%100000)
	order, err = s.entClient.PaymentOrder.UpdateOneID(order.ID).SetRechargeCode(code).Save(ctx)
	if err != nil {
		return fmt.Errorf("update auto top-up recharge code: %w", err)
	}

	amountStr := payment.FormatAmountForCurrency(cfg.TopupAmount, currency)
	subject := fmt.Sprintf("Auto Top-Up ($%s %s)", amountStr, currency)

	chargeRes, chargeErr := prov.ChargeOffSession(ctx, provider.StripeOffSessionChargeRequest{
		OrderID:         outTradeNo,
		CustomerID:      cfg.StripeCustomerID,
		PaymentMethodID: cfg.StripePaymentMethodID,
		Amount:          amountStr,
		Subject:         subject,
		ReceiptEmail:    resolvePaymentReceiptEmail(user.Email),
	})
	if chargeErr != nil || chargeRes == nil || chargeRes.Status == payment.ProviderStatusFailed {
		errMsg := "Card charge failed"
		if chargeErr != nil {
			if provider.IsStripeAuthenticationRequired(chargeErr) {
				errMsg = provider.ErrStripeAuthenticationRequired.Error()
			} else {
				errMsg = sanitizeAutoTopUpError(chargeErr.Error())
			}
		}
		failedAt := s.now()
		_, _ = s.entClient.PaymentOrder.UpdateOneID(order.ID).
			SetStatus(OrderStatusFailed).
			SetFailedAt(failedAt).
			SetFailedReason(errMsg).
			Save(ctx)
		s.recordAutoTopUpFailure(ctx, cfg, errMsg)
		return fmt.Errorf("auto top-up charge failed: %s", errMsg)
	}

	if chargeRes.TradeNo != "" {
		_, _ = s.entClient.PaymentOrder.UpdateOneID(order.ID).
			SetPaymentTradeNo(chargeRes.TradeNo).
			Save(ctx)
	}

	if chargeRes.Status == payment.ProviderStatusPaid {
		if err := s.paymentService.ConfirmAutoTopUpOrder(ctx, order.ID, chargeRes.TradeNo, chargeRes.Amount, chargeRes.Currency); err != nil {
			slog.Error("auto top-up order confirmation failed after Stripe charge succeeded",
				"user_id", userID,
				"order_id", order.ID,
				"trade_no", chargeRes.TradeNo,
				"error", err,
			)
			return err
		}
	}

	_, err = s.entClient.UserAutoTopUpConfig.UpdateOneID(cfg.ID).
		SetLastTriggeredAt(s.now()).
		SetConsecutiveFailures(0).
		SetLastError("").
		Save(ctx)
	if err != nil {
		slog.Warn("auto top-up: failed to update last_triggered_at", "user_id", userID, "error", err)
	}
	return nil
}

// ChargeSubscriptionRenewal attempts a single off-session Stripe card charge using the
// user's saved payment method (from UserAutoTopUpConfig) to renew a subscription plan.
// Returns (false, nil) if the user has no saved Stripe payment method on file.
// Returns (true, nil) if the charge succeeded and the renewal order was confirmed/fulfilled.
func (s *AutoTopUpService) ChargeSubscriptionRenewal(ctx context.Context, user *User, plan *dbent.SubscriptionPlan, sub *UserSubscription) (bool, error) {
	if s == nil || s.entClient == nil || s.paymentService == nil || user == nil || plan == nil || sub == nil {
		return false, nil
	}

	cfg, err := s.entClient.UserAutoTopUpConfig.Query().
		Where(userautotopupconfig.UserIDEQ(user.ID)).
		Only(ctx)
	if err != nil {
		if dbent.IsNotFound(err) {
			return false, nil
		}
		return false, fmt.Errorf("query saved payment method: %w", err)
	}
	if strings.TrimSpace(cfg.StripeCustomerID) == "" ||
		strings.TrimSpace(cfg.StripePaymentMethodID) == "" ||
		strings.TrimSpace(cfg.ProviderInstanceID) == "" {
		return false, nil
	}

	prov, resolvedInstID, currency, err := s.providerFactory(ctx, cfg.ProviderInstanceID)
	if err != nil {
		return true, fmt.Errorf("Stripe provider unavailable: %w", err)
	}
	if resolvedInstID != cfg.ProviderInstanceID {
		return true, fmt.Errorf("Stripe provider instance mismatch")
	}

	pm, err := prov.RetrievePaymentMethod(ctx, cfg.StripePaymentMethodID)
	if err != nil || pm == nil || pm.CustomerID != cfg.StripeCustomerID {
		return true, fmt.Errorf("Saved payment method is invalid or detached")
	}

	now := s.now()
	validityDays := psComputeValidityDays(plan.ValidityDays, plan.ValidityUnit)
	outTradeNo := generateOutTradeNo()
	snapshot := map[string]any{
		"schema_version":       2,
		"provider_instance_id": cfg.ProviderInstanceID,
		"provider_key":         payment.TypeStripe,
		"currency":             currency,
		"auto_renew":           true,
		"source":               "stripe_off_session",
		"subscription_id":      sub.ID,
	}

	order, err := s.entClient.PaymentOrder.Create().
		SetUserID(user.ID).
		SetUserEmail(user.Email).
		SetUserName(user.Username).
		SetAmount(plan.Price).
		SetPayAmount(plan.Price).
		SetFeeRate(0).
		SetBonusAmount(0).
		SetRechargeCode("").
		SetOutTradeNo(outTradeNo).
		SetPaymentType(payment.TypeStripe).
		SetPaymentTradeNo("").
		SetOrderType(payment.OrderTypeSubscription).
		SetPlanID(plan.ID).
		SetSubscriptionGroupID(plan.GroupID).
		SetSubscriptionDays(validityDays).
		SetStatus(OrderStatusPending).
		SetExpiresAt(now.Add(30 * time.Minute)).
		SetClientIP("auto-renew").
		SetSrcHost("auto-renew").
		SetProviderInstanceID(cfg.ProviderInstanceID).
		SetProviderKey(payment.TypeStripe).
		SetProviderSnapshot(snapshot).
		Save(ctx)
	if err != nil {
		return true, fmt.Errorf("create subscription auto-renew order: %w", err)
	}
	code := fmt.Sprintf("AUTOREN-%d-%d", order.ID, now.UnixNano()%100000)
	order, err = s.entClient.PaymentOrder.UpdateOneID(order.ID).SetRechargeCode(code).Save(ctx)
	if err != nil {
		return true, fmt.Errorf("update subscription auto-renew recharge code: %w", err)
	}

	amountStr := payment.FormatAmountForCurrency(plan.Price, currency)
	subject := fmt.Sprintf("Subscription Auto-Renewal: %s ($%s %s)", plan.Name, amountStr, currency)

	chargeRes, chargeErr := prov.ChargeOffSession(ctx, provider.StripeOffSessionChargeRequest{
		OrderID:         outTradeNo,
		CustomerID:      cfg.StripeCustomerID,
		PaymentMethodID: cfg.StripePaymentMethodID,
		Amount:          amountStr,
		Subject:         subject,
		ReceiptEmail:    resolvePaymentReceiptEmail(user.Email),
	})
	if chargeErr != nil || chargeRes == nil || chargeRes.Status == payment.ProviderStatusFailed {
		errMsg := "Card charge failed"
		if chargeErr != nil {
			if provider.IsStripeAuthenticationRequired(chargeErr) {
				errMsg = provider.ErrStripeAuthenticationRequired.Error()
			} else {
				errMsg = sanitizeAutoTopUpError(chargeErr.Error())
			}
		}
		failedAt := s.now()
		_, _ = s.entClient.PaymentOrder.UpdateOneID(order.ID).
			SetStatus(OrderStatusFailed).
			SetFailedAt(failedAt).
			SetFailedReason(errMsg).
			Save(ctx)
		return true, fmt.Errorf("%s", errMsg)
	}

	if chargeRes.TradeNo != "" {
		_, _ = s.entClient.PaymentOrder.UpdateOneID(order.ID).
			SetPaymentTradeNo(chargeRes.TradeNo).
			Save(ctx)
	}
	if chargeRes.Status == payment.ProviderStatusPaid {
		if err := s.paymentService.ConfirmAutoTopUpOrder(ctx, order.ID, chargeRes.TradeNo, chargeRes.Amount, chargeRes.Currency); err != nil {
			return true, fmt.Errorf("confirm subscription auto-renew order: %w", err)
		}
	}
	return true, nil
}

func (s *AutoTopUpService) recordAutoTopUpFailure(ctx context.Context, cfg *dbent.UserAutoTopUpConfig, errMsg string) {
	if s == nil || s.entClient == nil || cfg == nil {
		return
	}
	nextFailures := cfg.ConsecutiveFailures + 1
	upd := s.entClient.UserAutoTopUpConfig.UpdateOneID(cfg.ID).
		SetConsecutiveFailures(nextFailures).
		SetLastError(sanitizeAutoTopUpError(errMsg)).
		SetLastTriggeredAt(s.now())
	if nextFailures >= autoTopUpMaxFailures {
		upd = upd.SetEnabled(false)
		slog.Warn("auto top-up paused after consecutive failures",
			"user_id", cfg.UserID,
			"consecutive_failures", nextFailures,
			"last_error", errMsg,
		)
	}
	if _, err := upd.Save(ctx); err != nil {
		slog.Warn("auto top-up: failed to persist failure state", "user_id", cfg.UserID, "error", err)
	}
}

func (s *AutoTopUpService) getMonthlyAutoTopUpSpent(ctx context.Context, userID int64) (float64, error) {
	now := s.now()
	monthStart := time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, time.UTC)
	orders, err := s.entClient.PaymentOrder.Query().
		Where(
			paymentorder.UserIDEQ(userID),
			paymentorder.CreatedAtGTE(monthStart),
		).
		All(ctx)
	if err != nil {
		return 0, fmt.Errorf("query monthly auto top-up orders: %w", err)
	}
	var total float64
	for _, o := range orders {
		if !isAutoTopUpOrder(o) {
			continue
		}
		switch o.Status {
		case OrderStatusPaid, OrderStatusRecharging, OrderStatusCompleted,
			OrderStatusRefundRequested, OrderStatusRefunding, OrderStatusRefundPending,
			OrderStatusPartiallyRefunded, OrderStatusRefundFailed:
			total += o.Amount
		}
	}
	return math.Round(total*100) / 100, nil
}

func isAutoTopUpOrder(o *dbent.PaymentOrder) bool {
	if o == nil || o.ProviderSnapshot == nil {
		return false
	}
	raw, ok := o.ProviderSnapshot["auto_topup"]
	if !ok {
		return false
	}
	switch v := raw.(type) {
	case bool:
		return v
	case string:
		return strings.EqualFold(strings.TrimSpace(v), "true")
	default:
		return false
	}
}

var autoTopUpUnlockScript = redis.NewScript(`
if redis.call("GET", KEYS[1]) == ARGV[1] then
	return redis.call("DEL", KEYS[1])
end
return 0
`)

func (s *AutoTopUpService) acquireUserLock(ctx context.Context, userID int64) (func(), bool) {
	if s.redisClient != nil {
		key := fmt.Sprintf("autotopup:lock:user:%d", userID)
		tokenBytes := make([]byte, 16)
		_, _ = rand.Read(tokenBytes)
		token := hex.EncodeToString(tokenBytes)
		ok, err := s.redisClient.SetNX(ctx, key, token, autoTopUpLockTTL).Result()
		if err != nil {
			slog.Warn("auto top-up redis lock error; skipping trigger to stay safe", "user_id", userID, "error", err)
			return func() {}, false
		}
		if !ok {
			return func() {}, false
		}
		return func() {
			unlockCtx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
			defer cancel()
			_ = autoTopUpUnlockScript.Run(unlockCtx, s.redisClient, []string{key}, token).Err()
		}, true
	}

	val, _ := s.localLocks.LoadOrStore(userID, &sync.Mutex{})
	mu := val.(*sync.Mutex)
	if !mu.TryLock() {
		return func() {}, false
	}
	return mu.Unlock, true
}

func validateAutoTopUpAmounts(threshold, topup, monthlyCap float64) error {
	if math.IsNaN(threshold) || math.IsInf(threshold, 0) || threshold < autoTopUpMinThreshold {
		return infraerrors.BadRequest("INVALID_THRESHOLD", fmt.Sprintf("threshold_amount must be at least $%.0f", autoTopUpMinThreshold))
	}
	if math.IsNaN(topup) || math.IsInf(topup, 0) || topup < autoTopUpMinAmount {
		return infraerrors.BadRequest("INVALID_TOPUP_AMOUNT", fmt.Sprintf("topup_amount must be at least $%.0f", autoTopUpMinAmount))
	}
	if math.IsNaN(monthlyCap) || math.IsInf(monthlyCap, 0) || monthlyCap < topup {
		return infraerrors.BadRequest("INVALID_MONTHLY_CAP", "monthly_cap must be greater than or equal to topup_amount")
	}
	return nil
}

func buildAutoTopUpStatus(cfg *dbent.UserAutoTopUpConfig, monthlySpent float64, stripeAvailable bool, publishableKey string) *AutoTopUpStatus {
	status := &AutoTopUpStatus{
		StripeAvailable: stripeAvailable,
		PublishableKey:  publishableKey,
		ThresholdAmount: autoTopUpDefaultThresh,
		TopupAmount:     autoTopUpDefaultAmount,
		MonthlyCap:      autoTopUpDefaultCap,
		MonthlySpent:    monthlySpent,
	}
	if cfg == nil {
		return status
	}
	status.Enabled = cfg.Enabled
	status.Paused = cfg.ConsecutiveFailures >= autoTopUpMaxFailures
	status.HasPaymentMethod = strings.TrimSpace(cfg.StripePaymentMethodID) != ""
	status.CardBrand = cfg.CardBrand
	status.CardLast4 = cfg.CardLast4
	status.CardExpMonth = cfg.CardExpMonth
	status.CardExpYear = cfg.CardExpYear
	status.ThresholdAmount = cfg.ThresholdAmount
	status.TopupAmount = cfg.TopupAmount
	status.MonthlyCap = cfg.MonthlyCap
	status.ConsecutiveFailures = cfg.ConsecutiveFailures
	status.LastError = cfg.LastError
	status.LastTriggeredAt = cfg.LastTriggeredAt
	return status
}

func sanitizeAutoTopUpError(raw string) string {
	trimmed := strings.TrimSpace(raw)
	if len(trimmed) > 300 {
		trimmed = trimmed[:300]
	}
	return trimmed
}

// ConfirmAutoTopUpOrder fulfills a paid auto top-up order through the standard idempotent payment fulfillment pipeline.
func (s *PaymentService) ConfirmAutoTopUpOrder(ctx context.Context, orderID int64, tradeNo string, paid float64, currency string) error {
	meta := map[string]string{}
	if normalized, err := payment.NormalizePaymentCurrency(currency); err == nil {
		meta["currency"] = normalized
	}
	return s.confirmPayment(ctx, orderID, tradeNo, paid, payment.TypeStripe, meta)
}
