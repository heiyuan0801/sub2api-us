package provider

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/payment"
	stripe "github.com/stripe/stripe-go/v85"
	"github.com/stripe/stripe-go/v85/webhook"
)

// Stripe constants.
const (
	stripeEventPaymentSuccess    = "payment_intent.succeeded"
	stripeEventPaymentProcessing = "payment_intent.processing"
	stripeEventPaymentFailed     = "payment_intent.payment_failed"
	stripeEventEarlyFraudWarning = "radar.early_fraud_warning.created"
)

// ErrStripeAuthenticationRequired is returned when an off-session charge requires 3D Secure (SCA) verification.
var ErrStripeAuthenticationRequired = errors.New("authentication_required: Bank requires 3D Secure verification to authorize this charge")

// IsStripeAuthenticationRequired reports whether err indicates a Stripe 3DS2 / SCA authentication_required failure.
func IsStripeAuthenticationRequired(err error) bool {
	if err == nil {
		return false
	}
	if errors.Is(err, ErrStripeAuthenticationRequired) {
		return true
	}
	var stripeErr *stripe.Error
	if errors.As(err, &stripeErr) {
		return stripeErr.Code == stripe.ErrorCodeAuthenticationRequired ||
			stripeErr.DeclineCode == stripe.DeclineCodeAuthenticationRequired
	}
	return false
}

// Stripe implements the payment.CancelableProvider interface for Stripe payments.
type Stripe struct {
	instanceID string
	config     map[string]string

	mu          sync.Mutex
	initialized bool
	sc          *stripe.Client
}

// NewStripe creates a new Stripe provider instance.
func NewStripe(instanceID string, config map[string]string) (*Stripe, error) {
	if config["secretKey"] == "" {
		return nil, fmt.Errorf("stripe config missing required key: secretKey")
	}
	cfg := cloneStringMap(config)
	currency, err := payment.NormalizePaymentCurrency(cfg["currency"])
	if err != nil {
		return nil, fmt.Errorf("stripe config currency: %w", err)
	}
	cfg["currency"] = currency
	return &Stripe{
		instanceID: instanceID,
		config:     cfg,
	}, nil
}

func (s *Stripe) ensureInit() {
	s.mu.Lock()
	defer s.mu.Unlock()
	if !s.initialized {
		s.sc = stripe.NewClient(s.config["secretKey"])
		s.initialized = true
	}
}

// GetPublishableKey returns the publishable key for frontend use.
func (s *Stripe) GetPublishableKey() string {
	return s.config["publishableKey"]
}

func (s *Stripe) Name() string             { return "Stripe" }
func (s *Stripe) ProviderKey() string      { return payment.TypeStripe }
func (s *Stripe) StripeInstanceID() string { return s.instanceID }
func (s *Stripe) SupportedTypes() []payment.PaymentType {
	return []payment.PaymentType{payment.TypeStripe}
}

func (s *Stripe) MerchantIdentityMetadata() map[string]string {
	if s == nil {
		return nil
	}
	return map[string]string{"currency": s.currency()}
}

func (s *Stripe) currency() string {
	if s == nil {
		return payment.DefaultPaymentCurrency
	}
	currency, err := payment.NormalizePaymentCurrency(s.config["currency"])
	if err != nil {
		return payment.DefaultPaymentCurrency
	}
	return currency
}

// stripePaymentMethodTypes maps our PaymentType to Stripe payment_method_types.
var stripePaymentMethodTypes = map[string][]string{
	payment.TypeCard:   {"card"},
	payment.TypeAlipay: {"alipay"},
	payment.TypeWxpay:  {"wechat_pay"},
	payment.TypeLink:   {"link"},
}

// CreatePayment creates a Stripe PaymentIntent.
func (s *Stripe) CreatePayment(ctx context.Context, req payment.CreatePaymentRequest) (*payment.CreatePaymentResponse, error) {
	s.ensureInit()

	currency := s.currency()
	amountInMinorUnit, err := payment.AmountToMinorUnit(req.Amount, currency)
	if err != nil {
		return nil, fmt.Errorf("stripe create payment: %w", err)
	}

	metadata := map[string]string{"orderId": req.OrderID}
	if req.UserID > 0 {
		metadata["user_id"] = strconv.FormatInt(req.UserID, 10)
	}
	params := &stripe.PaymentIntentCreateParams{
		Amount:      stripe.Int64(amountInMinorUnit),
		Currency:    stripe.String(strings.ToLower(currency)),
		Description: stripe.String(req.Subject),
		Metadata:    metadata,
	}
	if customerID := strings.TrimSpace(req.CustomerID); customerID != "" {
		params.Customer = stripe.String(customerID)
	}
	if strings.EqualFold(strings.TrimSpace(s.config["automaticPaymentMethods"]), "true") {
		params.AutomaticPaymentMethods = &stripe.PaymentIntentCreateAutomaticPaymentMethodsParams{
			Enabled: stripe.Bool(true),
		}
	} else {
		// Collect all Stripe payment_method_types from the instance's configured sub-methods
		methods := resolveStripeMethodTypes(req.InstanceSubMethods)

		pmTypes := make([]*string, len(methods))
		for i, m := range methods {
			pmTypes[i] = stripe.String(m)
		}
		params.PaymentMethodTypes = pmTypes

		// WeChat Pay requires payment_method_options with client type
		if hasStripeMethod(methods, "wechat_pay") {
			params.PaymentMethodOptions = &stripe.PaymentIntentCreatePaymentMethodOptionsParams{
				WeChatPay: &stripe.PaymentIntentCreatePaymentMethodOptionsWeChatPayParams{
					Client: stripe.String("web"),
				},
			}
		}
	}
	if receiptEmail := strings.TrimSpace(req.ReceiptEmail); receiptEmail != "" {
		params.ReceiptEmail = stripe.String(receiptEmail)
	}

	params.SetIdempotencyKey(fmt.Sprintf("pi-%s", req.OrderID))
	params.Context = ctx

	pi, err := s.sc.V1PaymentIntents.Create(ctx, params)
	if err != nil {
		return nil, fmt.Errorf("stripe create payment: %w", err)
	}

	return &payment.CreatePaymentResponse{
		TradeNo:      pi.ID,
		ClientSecret: pi.ClientSecret,
		Currency:     currency,
	}, nil
}

// QueryOrder retrieves a PaymentIntent by ID.
func (s *Stripe) QueryOrder(ctx context.Context, tradeNo string) (*payment.QueryOrderResponse, error) {
	s.ensureInit()

	pi, err := s.sc.V1PaymentIntents.Retrieve(ctx, tradeNo, nil)
	if err != nil {
		return nil, fmt.Errorf("stripe query order: %w", err)
	}

	status := payment.ProviderStatusPending
	switch pi.Status {
	case stripe.PaymentIntentStatusSucceeded:
		status = payment.ProviderStatusPaid
	case stripe.PaymentIntentStatusCanceled:
		status = payment.ProviderStatusFailed
	}

	currency := stripeIntentCurrency(pi.Currency, s.currency())
	return &payment.QueryOrderResponse{
		TradeNo: pi.ID,
		Status:  status,
		Amount:  payment.MinorUnitToAmount(pi.Amount, currency),
		Metadata: map[string]string{
			"currency": currency,
		},
	}, nil
}

// VerifyNotification verifies a Stripe webhook event.
func (s *Stripe) VerifyNotification(_ context.Context, rawBody string, headers map[string]string) (*payment.PaymentNotification, error) {
	webhookSecret := s.config["webhookSecret"]
	if webhookSecret == "" {
		return nil, fmt.Errorf("stripe webhookSecret not configured")
	}

	sig := headers["stripe-signature"]
	if sig == "" {
		return nil, fmt.Errorf("stripe notification missing stripe-signature header")
	}

	// We decode only stable snapshot fields and accept historical Event API versions.
	event, err := webhook.ConstructEventWithOptions([]byte(rawBody), sig, webhookSecret, webhook.ConstructEventOptions{IgnoreAPIVersionMismatch: true})
	if err != nil {
		return nil, fmt.Errorf("stripe verify notification: %w", err)
	}
	if event.Data == nil {
		return nil, fmt.Errorf("stripe event is missing its snapshot")
	}

	if (strings.HasPrefix(s.config["secretKey"], "sk_live_") || strings.HasPrefix(s.config["secretKey"], "rk_live_")) && !event.Livemode ||
		(strings.HasPrefix(s.config["secretKey"], "sk_test_") || strings.HasPrefix(s.config["secretKey"], "rk_test_")) && event.Livemode {
		return nil, fmt.Errorf("stripe event mode does not match provider credentials")
	}
	snapshot := &payment.StripeNotification{ProviderInstanceID: s.instanceID, EventID: event.ID, EventType: string(event.Type), Created: event.Created, Account: event.Account, Livemode: event.Livemode}
	switch event.Type {
	case stripeEventPaymentSuccess:
		return parseStripePaymentIntent(&event, payment.ProviderStatusSuccess, rawBody, snapshot)
	case stripeEventPaymentProcessing:
		return parseStripePaymentIntent(&event, payment.ProviderStatusPending, rawBody, snapshot)
	case stripeEventPaymentFailed:
		return parseStripePaymentIntent(&event, payment.ProviderStatusFailed, rawBody, snapshot)
	case stripeEventEarlyFraudWarning:
		return parseStripeEarlyFraudWarning(&event, rawBody, snapshot)
	case "charge.dispute.created", "charge.dispute.updated", "charge.dispute.closed", "charge.dispute.funds_withdrawn", "charge.dispute.funds_reinstated":
		return parseStripeDispute(&event, snapshot)
	}

	return nil, nil
}

func parseStripePaymentIntent(event *stripe.Event, status string, rawBody string, snapshot *payment.StripeNotification) (*payment.PaymentNotification, error) {
	var pi stripe.PaymentIntent
	if err := json.Unmarshal(event.Data.Raw, &pi); err != nil {
		return nil, fmt.Errorf("stripe parse payment_intent: %w", err)
	}
	if pi.ID == "" || event.ID == "" || event.Created <= 0 {
		return nil, fmt.Errorf("stripe payment snapshot is missing required fields")
	}
	currency := stripeIntentCurrency(pi.Currency, payment.DefaultPaymentCurrency)
	amount := pi.Amount
	if status == payment.ProviderStatusSuccess {
		amount = pi.AmountReceived
	}
	snapshot.PaymentIntentID = pi.ID
	if pi.LatestCharge != nil {
		snapshot.ChargeID = pi.LatestCharge.ID
	}
	return &payment.PaymentNotification{
		TradeNo: pi.ID,
		OrderID: pi.Metadata["orderId"],
		Amount:  payment.MinorUnitToAmount(amount, currency),
		Status:  status,
		RawData: rawBody,
		Stripe:  snapshot,
		Metadata: map[string]string{
			"currency": currency,
		},
	}, nil
}

func parseStripeDispute(event *stripe.Event, snapshot *payment.StripeNotification) (*payment.PaymentNotification, error) {
	var dispute stripe.Dispute
	if err := json.Unmarshal(event.Data.Raw, &dispute); err != nil {
		return nil, fmt.Errorf("stripe parse dispute: %w", err)
	}
	if dispute.ID == "" || dispute.Status == "" || dispute.Charge == nil || dispute.Charge.ID == "" || event.ID == "" || event.Created <= 0 {
		return nil, fmt.Errorf("stripe dispute snapshot is missing required fields")
	}
	snapshot.ChargeID = dispute.Charge.ID
	if dispute.PaymentIntent != nil {
		snapshot.PaymentIntentID = dispute.PaymentIntent.ID
	}
	if snapshot.PaymentIntentID == "" && dispute.Charge.PaymentIntent != nil {
		snapshot.PaymentIntentID = dispute.Charge.PaymentIntent.ID
	}
	snapshot.Dispute = &payment.StripeDispute{ID: dispute.ID, Status: string(dispute.Status), Reason: string(dispute.Reason), Amount: dispute.Amount, Currency: string(dispute.Currency)}
	return &payment.PaymentNotification{Stripe: snapshot}, nil
}

func parseStripeEarlyFraudWarning(event *stripe.Event, rawBody string, snapshot *payment.StripeNotification) (*payment.PaymentNotification, error) {
	var efw stripe.RadarEarlyFraudWarning
	if err := json.Unmarshal(event.Data.Raw, &efw); err != nil {
		return nil, fmt.Errorf("stripe parse early_fraud_warning: %w", err)
	}
	if efw.ID == "" || event.ID == "" || event.Created <= 0 {
		return nil, fmt.Errorf("stripe early_fraud_warning snapshot is missing required fields")
	}
	chargeID := ""
	if efw.Charge != nil {
		chargeID = efw.Charge.ID
	}
	paymentIntentID := ""
	if efw.PaymentIntent != nil {
		paymentIntentID = efw.PaymentIntent.ID
	}
	if paymentIntentID == "" && efw.Charge != nil && efw.Charge.PaymentIntent != nil {
		paymentIntentID = efw.Charge.PaymentIntent.ID
	}
	snapshot.ChargeID = chargeID
	snapshot.PaymentIntentID = paymentIntentID
	snapshot.EarlyFraudWarning = &payment.StripeEarlyFraudWarning{
		ID:              efw.ID,
		ChargeID:        chargeID,
		PaymentIntentID: paymentIntentID,
		FraudType:       string(efw.FraudType),
		Actionable:      efw.Actionable,
	}
	return &payment.PaymentNotification{
		TradeNo: paymentIntentID,
		Status:  payment.ProviderStatusPending,
		RawData: rawBody,
		Stripe:  snapshot,
	}, nil
}

func (s *Stripe) StripeChargePaymentIntent(ctx context.Context, chargeID string) (string, error) {
	s.ensureInit()
	charge, err := s.sc.V1Charges.Retrieve(ctx, chargeID, nil)
	if err != nil {
		return "", err
	}
	if charge.PaymentIntent == nil {
		return "", nil
	}
	return charge.PaymentIntent.ID, nil
}

// Refund creates a Stripe refund.
func (s *Stripe) Refund(ctx context.Context, req payment.RefundRequest) (*payment.RefundResponse, error) {
	s.ensureInit()

	amountInMinorUnit, err := payment.AmountToMinorUnit(req.Amount, s.currency())
	if err != nil {
		return nil, fmt.Errorf("stripe refund: %w", err)
	}

	params := &stripe.RefundCreateParams{
		PaymentIntent: stripe.String(req.TradeNo),
		Amount:        stripe.Int64(amountInMinorUnit),
		Reason:        stripe.String(string(stripe.RefundReasonRequestedByCustomer)),
	}
	key := fmt.Sprintf("re-%s-%d", req.OrderID, amountInMinorUnit)
	if req.AttemptID != "" {
		key = "sub2api-refund-" + req.AttemptID
		params.Metadata = map[string]string{"sub2api_refund_attempt": req.AttemptID}
	}
	params.SetIdempotencyKey(key)
	params.Context = ctx

	r, err := s.sc.V1Refunds.Create(ctx, params)
	if err != nil {
		var stripeErr *stripe.Error
		// A timeout, connection failure, or in-flight idempotency conflict does
		// not establish whether Stripe accepted the refund.
		if req.AttemptID != "" && (!errors.As(err, &stripeErr) ||
			stripeErr.HTTPStatusCode < 400 || stripeErr.HTTPStatusCode >= 500 ||
			stripeErr.HTTPStatusCode == 408 || stripeErr.HTTPStatusCode == 409 || stripeErr.HTTPStatusCode == 429 ||
			stripeErr.Type == stripe.ErrorTypeIdempotency) {
			return &payment.RefundResponse{Status: payment.ProviderStatusPending}, nil
		}
		if req.AttemptID != "" {
			return &payment.RefundResponse{Status: payment.ProviderStatusFailed}, nil
		}
		return nil, fmt.Errorf("stripe refund: %w", err)
	}

	return &payment.RefundResponse{
		RefundID: r.ID,
		Status:   stripeRefundProviderStatus(r.Status),
	}, nil
}

// QueryRefund retrieves a Stripe refund by refund ID when available, otherwise
// falls back to the latest refund for the PaymentIntent.
func (s *Stripe) QueryRefund(ctx context.Context, req payment.RefundQueryRequest) (*payment.RefundResponse, error) {
	s.ensureInit()

	var r *stripe.Refund
	var err error
	if refundID := strings.TrimSpace(req.RefundID); refundID != "" {
		r, err = s.sc.V1Refunds.Retrieve(ctx, refundID, nil)
		if err != nil {
			return nil, fmt.Errorf("stripe query refund: %w", err)
		}
	} else {
		tradeNo := strings.TrimSpace(req.TradeNo)
		if tradeNo == "" {
			return nil, fmt.Errorf("stripe query refund: missing payment intent id")
		}
		if req.AttemptID == "" {
			return nil, fmt.Errorf("Stripe refund ID is required to identify a historical refund")
		}
		params := &stripe.RefundListParams{PaymentIntent: stripe.String(tradeNo)}
		list := s.sc.V1Refunds.List(ctx, params)
		if list.Err() != nil {
			return nil, fmt.Errorf("stripe query refund: %w", list.Err())
		}
		for refund, err := range list.All(ctx) {
			if err != nil {
				return nil, fmt.Errorf("stripe query refund: %w", err)
			}
			if refund.Metadata["sub2api_refund_attempt"] == req.AttemptID {
				r = refund
				break
			}
		}
		if r == nil {
			// Stripe can discard idempotency keys after 24 hours. A late lookup
			// remains read-only to avoid sending a second refund.
			age := time.Since(req.RequestedAt)
			if req.RequestedAt.IsZero() || age < 2*time.Minute || age >= 23*time.Hour {
				return &payment.RefundResponse{Status: payment.ProviderStatusPending}, nil
			}
			return s.Refund(ctx, payment.RefundRequest{TradeNo: req.TradeNo, OrderID: req.OrderID, Amount: req.Amount, AttemptID: req.AttemptID})
		}
	}

	if r.PaymentIntent == nil || r.PaymentIntent.ID != req.TradeNo {
		return nil, fmt.Errorf("Stripe refund belongs to another PaymentIntent")
	}
	if req.Amount != "" {
		expected, err := payment.AmountToMinorUnit(req.Amount, s.currency())
		if err != nil {
			return nil, err
		}
		if r.Amount != expected || stripeIntentCurrency(r.Currency, s.currency()) != s.currency() {
			return nil, fmt.Errorf("Stripe refund amount or currency does not match the order")
		}
	}
	if req.AttemptID != "" && r.Metadata["sub2api_refund_attempt"] != req.AttemptID {
		return nil, fmt.Errorf("Stripe refund belongs to a different refund attempt")
	}
	return &payment.RefundResponse{RefundID: r.ID, Status: stripeRefundProviderStatus(r.Status)}, nil
}

func stripeRefundProviderStatus(status stripe.RefundStatus) string {
	switch status {
	case stripe.RefundStatusSucceeded:
		return payment.ProviderStatusSuccess
	case stripe.RefundStatusFailed, stripe.RefundStatusCanceled:
		return payment.ProviderStatusFailed
	default:
		return payment.ProviderStatusPending
	}
}

func stripeIntentCurrency(raw stripe.Currency, fallback string) string {
	currency, err := payment.NormalizePaymentCurrency(string(raw))
	if err != nil || currency == payment.DefaultPaymentCurrency && strings.TrimSpace(string(raw)) == "" {
		normalizedFallback, fallbackErr := payment.NormalizePaymentCurrency(fallback)
		if fallbackErr == nil {
			return normalizedFallback
		}
		return payment.DefaultPaymentCurrency
	}
	return currency
}

// resolveStripeMethodTypes converts instance supported_types (comma-separated)
// into Stripe API payment_method_types. Falls back to ["card"] if empty.
func resolveStripeMethodTypes(instanceSubMethods string) []string {
	if instanceSubMethods == "" {
		return []string{"card"}
	}
	var methods []string
	for _, t := range strings.Split(instanceSubMethods, ",") {
		t = strings.TrimSpace(t)
		if mapped, ok := stripePaymentMethodTypes[t]; ok {
			methods = append(methods, mapped...)
		}
	}
	if len(methods) == 0 {
		return []string{"card"}
	}
	return methods
}

// hasStripeMethod checks if the given Stripe method list contains the target method.
func hasStripeMethod(methods []string, target string) bool {
	for _, m := range methods {
		if m == target {
			return true
		}
	}
	return false
}

// CancelPayment cancels a pending PaymentIntent.
func (s *Stripe) CancelPayment(ctx context.Context, tradeNo string) error {
	s.ensureInit()

	_, err := s.sc.V1PaymentIntents.Cancel(ctx, tradeNo, nil)
	if err != nil {
		return fmt.Errorf("stripe cancel payment: %w", err)
	}
	return nil
}

// StripeSetupIntentResult holds the SetupIntent client secret and customer ID for saving a card.
type StripeSetupIntentResult struct {
	CustomerID     string
	SetupIntentID  string
	ClientSecret   string
	PublishableKey string
}

// StripePaymentMethodSummary holds non-sensitive saved card metadata and customer ownership.
type StripePaymentMethodSummary struct {
	ID         string
	CustomerID string
	Type       string
	Brand      string
	Last4      string
	ExpMonth   int
	ExpYear    int
}

// StripeOffSessionChargeRequest holds parameters for an automatic off-session PaymentIntent charge.
type StripeOffSessionChargeRequest struct {
	OrderID         string
	CustomerID      string
	PaymentMethodID string
	Amount          string
	Subject         string
	ReceiptEmail    string
}

// StripeOffSessionChargeResult holds the result of an off-session PaymentIntent charge.
type StripeOffSessionChargeResult struct {
	TradeNo  string
	Status   string
	Currency string
	Amount   float64
}

// CreateCustomerAndSetupIntent ensures a Stripe Customer exists and creates an off-session card SetupIntent.
func (s *Stripe) CreateCustomerAndSetupIntent(ctx context.Context, existingCustomerID, email, name string, userID int64) (*StripeSetupIntentResult, error) {
	s.ensureInit()

	customerID := strings.TrimSpace(existingCustomerID)
	if customerID == "" {
		custParams := &stripe.CustomerCreateParams{
			Metadata: map[string]string{
				"sub2api_user_id": fmt.Sprintf("%d", userID),
			},
		}
		if e := strings.TrimSpace(email); e != "" {
			custParams.Email = stripe.String(e)
		}
		if n := strings.TrimSpace(name); n != "" {
			custParams.Name = stripe.String(n)
		}
		if userID > 0 {
			custParams.SetIdempotencyKey(fmt.Sprintf("cus-u%d-%s", userID, s.instanceID))
		}
		custParams.Context = ctx
		cust, err := s.sc.V1Customers.Create(ctx, custParams)
		if err != nil {
			return nil, fmt.Errorf("stripe create customer: %w", err)
		}
		customerID = cust.ID
	}

	siParams := &stripe.SetupIntentCreateParams{
		Customer:           stripe.String(customerID),
		Usage:              stripe.String(string(stripe.SetupIntentUsageOffSession)),
		PaymentMethodTypes: []*string{stripe.String("card")},
		Metadata: map[string]string{
			"sub2api_user_id": fmt.Sprintf("%d", userID),
			"purpose":         "auto_topup",
		},
	}
	siParams.Context = ctx
	si, err := s.sc.V1SetupIntents.Create(ctx, siParams)
	if err != nil {
		return nil, fmt.Errorf("stripe create setup intent: %w", err)
	}

	return &StripeSetupIntentResult{
		CustomerID:     customerID,
		SetupIntentID:  si.ID,
		ClientSecret:   si.ClientSecret,
		PublishableKey: s.GetPublishableKey(),
	}, nil
}

// RetrievePaymentMethod retrieves a saved Stripe PaymentMethod and its customer ownership + card details.
func (s *Stripe) RetrievePaymentMethod(ctx context.Context, paymentMethodID string) (*StripePaymentMethodSummary, error) {
	s.ensureInit()

	pmID := strings.TrimSpace(paymentMethodID)
	if pmID == "" {
		return nil, fmt.Errorf("stripe retrieve payment method: paymentMethodID is required")
	}
	pm, err := s.sc.V1PaymentMethods.Retrieve(ctx, pmID, nil)
	if err != nil {
		return nil, fmt.Errorf("stripe retrieve payment method: %w", err)
	}
	summary := &StripePaymentMethodSummary{
		ID:   pm.ID,
		Type: string(pm.Type),
	}
	if pm.Customer != nil {
		summary.CustomerID = pm.Customer.ID
	}
	if pm.Card != nil {
		summary.Brand = string(pm.Card.Brand)
		if summary.Brand == "" {
			summary.Brand = pm.Card.DisplayBrand
		}
		summary.Last4 = pm.Card.Last4
		summary.ExpMonth = int(pm.Card.ExpMonth)
		summary.ExpYear = int(pm.Card.ExpYear)
	}
	return summary, nil
}

// DetachPaymentMethod detaches a saved PaymentMethod from its Customer on Stripe.
func (s *Stripe) DetachPaymentMethod(ctx context.Context, paymentMethodID string) error {
	s.ensureInit()

	pmID := strings.TrimSpace(paymentMethodID)
	if pmID == "" {
		return nil
	}
	_, err := s.sc.V1PaymentMethods.Detach(ctx, pmID, nil)
	if err != nil {
		return fmt.Errorf("stripe detach payment method: %w", err)
	}
	return nil
}

// ChargeOffSession creates and confirms an off-session Stripe PaymentIntent for auto top-up.
func (s *Stripe) ChargeOffSession(ctx context.Context, req StripeOffSessionChargeRequest) (*StripeOffSessionChargeResult, error) {
	s.ensureInit()

	orderID := strings.TrimSpace(req.OrderID)
	customerID := strings.TrimSpace(req.CustomerID)
	pmID := strings.TrimSpace(req.PaymentMethodID)
	if orderID == "" || customerID == "" || pmID == "" {
		return nil, fmt.Errorf("stripe off-session charge: orderID, customerID, and paymentMethodID are required")
	}

	currency := s.currency()
	amountInMinorUnit, err := payment.AmountToMinorUnit(req.Amount, currency)
	if err != nil {
		return nil, fmt.Errorf("stripe off-session charge: %w", err)
	}

	params := &stripe.PaymentIntentCreateParams{
		Amount:             stripe.Int64(amountInMinorUnit),
		Currency:           stripe.String(strings.ToLower(currency)),
		Customer:           stripe.String(customerID),
		PaymentMethod:      stripe.String(pmID),
		PaymentMethodTypes: []*string{stripe.String("card")},
		Confirm:            stripe.Bool(true),
		OffSession:         stripe.Bool(true),
		Description:        stripe.String(req.Subject),
		Metadata: map[string]string{
			"orderId":   orderID,
			"autoTopUp": "true",
		},
	}
	if receiptEmail := strings.TrimSpace(req.ReceiptEmail); receiptEmail != "" {
		params.ReceiptEmail = stripe.String(receiptEmail)
	}
	params.SetIdempotencyKey(fmt.Sprintf("autotopup-%s", orderID))
	params.Context = ctx

	pi, err := s.sc.V1PaymentIntents.Create(ctx, params)
	if err != nil {
		if IsStripeAuthenticationRequired(err) {
			return nil, ErrStripeAuthenticationRequired
		}
		return nil, fmt.Errorf("stripe off-session charge: %w", err)
	}
	if pi.Status == stripe.PaymentIntentStatusRequiresAction {
		return nil, ErrStripeAuthenticationRequired
	}

	status := payment.ProviderStatusFailed
	switch pi.Status {
	case stripe.PaymentIntentStatusSucceeded:
		status = payment.ProviderStatusPaid
	case stripe.PaymentIntentStatusProcessing:
		status = payment.ProviderStatusPending
	}
	intentCurrency := stripeIntentCurrency(pi.Currency, currency)
	return &StripeOffSessionChargeResult{
		TradeNo:  pi.ID,
		Status:   status,
		Currency: intentCurrency,
		Amount:   payment.MinorUnitToAmount(pi.Amount, intentCurrency),
	}, nil
}

// Ensure interface compliance.
var (
	_ payment.Provider                 = (*Stripe)(nil)
	_ payment.CancelableProvider       = (*Stripe)(nil)
	_ payment.MerchantIdentityProvider = (*Stripe)(nil)
)
