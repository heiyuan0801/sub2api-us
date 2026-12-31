package provider

import (
	"bytes"
	"context"
	"crypto"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"crypto/x509"
	"encoding/base64"
	"encoding/json"
	"encoding/pem"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"math"
	"net"
	"net/http"
	"net/url"
	"os"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/payment"
	"github.com/Wei-Shaw/sub2api/internal/util/urlvalidator"
	"github.com/shopspring/decimal"
)

const (
	waffoDefaultAPIBase             = "https://api.waffo.ai"
	waffoDefaultCurrency            = "USD"
	waffoDefaultTaxCategory         = "saas"
	waffoDefaultEnvironment         = "auto"
	waffoHTTPTimeout                = 15 * time.Second
	waffoMaxResponseSize            = 1 << 20 // 1 MB
	waffoMinSessionExpireSeconds    = 60
	waffoMaxSessionExpireSeconds    = 604800 // 7 days
	waffoWebhookToleranceMs         = 45 * 60 * 1000
	waffoWebhookFutureToleranceMs   = 60 * 1000
	waffoEventOrderCompleted        = "order.completed"
	waffoAutoProductName            = "Balance & Plans"
	waffoEnvWebhookProdPublicKey    = "WAFFO_WEBHOOK_PROD_PUBLIC_KEY"
	waffoEnvWebhookTestPublicKey    = "WAFFO_WEBHOOK_TEST_PUBLIC_KEY"
	waffoEnvWebhookGenericPublicKey = "WAFFO_WEBHOOK_PUBLIC_KEY"
)

// Built-in official Waffo Pancake webhook verification public keys (SPKI PEM).
const (
	waffoTestPublicKey = `-----BEGIN PUBLIC KEY-----
MIIBIjANBgkqhkiG9w0BAQEFAAOCAQ8AMIIBCgKCAQEAxnmRY6yMMA3lVqmAU6ZG
b1sjL/+r/z6E+ZjkXaDAKiqOhk9rpazni0bNsGXwmftTPk9jy2wn+j6JHODD/WH/
SCnSfvKkLIjy4Hk7BuCgB174C0ydan7J+KgXLkOwgCAxxB68t2tezldwo74ZpXgn
F49opzMvQ9prEwIAWOE+kV9iK6gx/AckSMtHIHpUesoPDkldpmFHlB2qpf1vsFTZ
5kD6DmGl+2GIVK01aChy2lk8pLv0yUMu18v44sLkO5M44TkGPJD9qG09wrvVG2wp
OTVCn1n5pP8P+HRLcgzbUB3OlZVfdFurn6EZwtyL4ZD9kdkQ4EZE/9inKcp3c1h4
xwIDAQAB
-----END PUBLIC KEY-----`

	waffoProdPublicKey = `-----BEGIN PUBLIC KEY-----
MIIBIjANBgkqhkiG9w0BAQEFAAOCAQ8AMIIBCgKCAQEAz+xApdTIb4ua+DgZKQ54
iBsD82ybyhGCLRETONW4Jgbb3A8DUM1LqBk6r/CmTOCHqLalTQHNigvP3R5zkDNX
iRJz6gA4MJ/+8K0+mnEE2RISQzN+Qu65TNd6svb+INm/kMaftY4uIXr6y6kchtTJ
dwnQhcKdAL2v7h7IFnkVelQsKxDdb2PqX8xX/qwd01iXvMcpCCaXovUwZsxH2QN5
ZKBTseJivbhUeyJCco4fdUyxOMHe2ybCVhyvim2uxAl1nkvL5L8RCWMCAV55LLo0
9OhmLahz/DYNu13YLVP6dvIT09ZFBYU6Owj1NxdinTynlJCFS9VYwBgmftosSE1U
dwIDAQAB
-----END PUBLIC KEY-----`
)

var waffoValidTaxCategories = map[string]struct{}{
	"saas":                 {},
	"digital_goods":        {},
	"software":             {},
	"ebook":                {},
	"online_course":        {},
	"consulting":           {},
	"professional_service": {},
}

var waffoClient = func() *http.Client {
	transport := &http.Transport{}
	if defaultTransport, ok := http.DefaultTransport.(*http.Transport); ok {
		transport = defaultTransport.Clone()
	}
	transport.Proxy = nil
	transport.DialContext = waffoDialContext
	return &http.Client{
		Transport: transport,
		Timeout:   waffoHTTPTimeout,
		CheckRedirect: func(_ *http.Request, _ []*http.Request) error {
			return http.ErrUseLastResponse
		},
	}
}()

var waffoProductCache sync.Map

// Waffo implements payment.Provider, payment.NotificationConfirmer,
// payment.CancelableProvider, and payment.MerchantIdentityProvider
// for Waffo Pancake Merchant of Record checkout.
type Waffo struct {
	instanceID    string
	config        map[string]string
	merchantID    string
	storeID       string
	apiBase       string
	privateKey    *rsa.PrivateKey
	webhookPubKey *rsa.PublicKey
	httpClient    *http.Client
	now           func() time.Time

	productMu         sync.Mutex
	resolvedProductID string
}

// NewWaffo creates a new Waffo Pancake provider from decrypted instance config.
func NewWaffo(instanceID string, config map[string]string) (*Waffo, error) {
	return newWaffo(instanceID, config, nil)
}

// NewWaffoWithHTTPClient constructs a Waffo provider with an injected HTTP client
// (used in tests; allows localhost/127.0.0.1 API bases).
func NewWaffoWithHTTPClient(instanceID string, config map[string]string, client *http.Client) (*Waffo, error) {
	return newWaffoWithHTTPClient(instanceID, config, client)
}

// newWaffoWithHTTPClient constructs a Waffo provider with an injected HTTP client
// (used in tests; allows localhost/127.0.0.1 API bases).
func newWaffoWithHTTPClient(instanceID string, config map[string]string, client *http.Client) (*Waffo, error) {
	if client == nil {
		return nil, errors.New("waffo test constructor requires a non-nil http client")
	}
	return newWaffo(instanceID, config, client)
}

func newWaffo(instanceID string, config map[string]string, injectedClient *http.Client) (*Waffo, error) {
	cfg := cloneStringMap(config)
	for _, key := range []string{"merchantId", "storeId", "privateKey"} {
		cfg[key] = strings.TrimSpace(cfg[key])
		if cfg[key] == "" {
			return nil, fmt.Errorf("waffo config missing required key: %s", key)
		}
	}

	privateKey, err := parseWaffoPrivateKey(cfg["privateKey"])
	if err != nil {
		return nil, fmt.Errorf("waffo config privateKey: %w", err)
	}

	apiBase, err := normalizeWaffoAPIBase(cfg["apiBase"], injectedClient != nil)
	if err != nil {
		return nil, err
	}
	cfg["apiBase"] = apiBase

	currency, err := normalizeWaffoCurrency(cfg["currency"])
	if err != nil {
		return nil, err
	}
	cfg["currency"] = currency

	taxCategory := strings.ToLower(strings.TrimSpace(cfg["taxCategory"]))
	if taxCategory == "" {
		taxCategory = waffoDefaultTaxCategory
	}
	if _, ok := waffoValidTaxCategories[taxCategory]; !ok {
		return nil, fmt.Errorf("waffo config invalid taxCategory: %s", taxCategory)
	}
	cfg["taxCategory"] = taxCategory

	env := strings.ToLower(strings.TrimSpace(cfg["environment"]))
	if env == "" {
		env = waffoDefaultEnvironment
	}
	switch env {
	case "auto", "prod", "test":
	default:
		return nil, fmt.Errorf("waffo config environment must be auto, prod, or test")
	}
	cfg["environment"] = env

	var webhookPubKey *rsa.PublicKey
	if rawPub := strings.TrimSpace(cfg["webhookPublicKey"]); rawPub != "" {
		webhookPubKey, err = parseWaffoPublicKey(rawPub)
		if err != nil {
			return nil, fmt.Errorf("waffo config webhookPublicKey: %w", err)
		}
	}

	cfg["productId"] = strings.TrimSpace(cfg["productId"])
	cfg["allowPromotionCodes"] = strings.TrimSpace(cfg["allowPromotionCodes"])

	client := waffoClient
	if injectedClient != nil {
		client = injectedClient
	}

	return &Waffo{
		instanceID:        instanceID,
		config:            cfg,
		merchantID:        cfg["merchantId"],
		storeID:           cfg["storeId"],
		apiBase:           apiBase,
		privateKey:        privateKey,
		webhookPubKey:     webhookPubKey,
		httpClient:        client,
		now:               time.Now,
		resolvedProductID: cfg["productId"],
	}, nil
}

func (w *Waffo) Name() string            { return "Waffo Pancake" }
func (w *Waffo) ProviderKey() string     { return payment.TypeWaffo }
func (w *Waffo) WaffoInstanceID() string { return w.instanceID }
func (w *Waffo) StoreID() string         { return w.storeID }
func (w *Waffo) SupportedTypes() []payment.PaymentType {
	return []payment.PaymentType{payment.TypeWaffo}
}

func (w *Waffo) MerchantIdentityMetadata() map[string]string {
	return map[string]string{
		"merchant_id": w.merchantID,
		"store_id":    w.storeID,
		"currency":    w.currency(),
	}
}

func (w *Waffo) currency() string {
	if c := strings.TrimSpace(w.config["currency"]); c != "" {
		return c
	}
	return waffoDefaultCurrency
}

func (w *Waffo) taxCategory() string {
	if tc := strings.TrimSpace(w.config["taxCategory"]); tc != "" {
		return tc
	}
	return waffoDefaultTaxCategory
}

func (w *Waffo) environment() string {
	if env := strings.TrimSpace(w.config["environment"]); env != "" {
		return env
	}
	return waffoDefaultEnvironment
}

func (w *Waffo) isInjectedClient() bool {
	return w.httpClient != nil && w.httpClient != waffoClient
}

// CreatePayment creates a Waffo Pancake checkout session using priceSnapshot
// so any balance recharge or subscription plan amount can be billed dynamically.
func (w *Waffo) CreatePayment(ctx context.Context, req payment.CreatePaymentRequest) (*payment.CreatePaymentResponse, error) {
	if payment.GetBasePaymentType(strings.TrimSpace(req.PaymentType)) != payment.TypeWaffo {
		return nil, errors.New("waffo create payment: unsupported payment method")
	}
	orderID := strings.TrimSpace(req.OrderID)
	if orderID == "" || len(orderID) > 128 {
		return nil, errors.New("waffo create payment: invalid order id")
	}
	amountStr := strings.TrimSpace(req.Amount)
	if _, err := parseWaffoAmount(amountStr); err != nil {
		return nil, fmt.Errorf("waffo create payment: %w", err)
	}
	if _, err := payment.AmountToMinorUnit(amountStr, w.currency()); err != nil {
		return nil, fmt.Errorf("waffo create payment: %w", err)
	}

	isRecurringProduct := strings.TrimSpace(req.ExternalProductID) != ""
	var (
		productID string
		err       error
	)
	if isRecurringProduct {
		productID = strings.TrimSpace(req.ExternalProductID)
	} else {
		productID, err = w.resolveProductID(ctx)
		if err != nil {
			return nil, fmt.Errorf("waffo create payment: resolve product: %w", err)
		}
	}

	metadata := map[string]string{
		"sub2api_order_id": orderID,
	}
	for k, v := range req.Metadata {
		key := strings.TrimSpace(k)
		val := strings.TrimSpace(v)
		if key == "" || val == "" || key == "sub2api_order_id" {
			continue
		}
		metadata[key] = val
	}

	payload := map[string]any{
		"productId":               productID,
		"currency":                w.currency(),
		"orderMerchantExternalId": orderID,
		"metadata":                metadata,
	}
	if !isRecurringProduct {
		payload["priceSnapshot"] = map[string]any{
			"amount":      amountStr,
			"taxCategory": w.taxCategory(),
		}
	}
	if email := strings.TrimSpace(req.ReceiptEmail); email != "" {
		payload["buyerEmail"] = email
	}
	if returnURL := strings.TrimSpace(req.ReturnURL); returnURL != "" {
		payload["successUrl"] = returnURL
	}
	if req.TimeoutSeconds > 0 {
		expires := req.TimeoutSeconds
		if expires < waffoMinSessionExpireSeconds {
			expires = waffoMinSessionExpireSeconds
		} else if expires > waffoMaxSessionExpireSeconds {
			expires = waffoMaxSessionExpireSeconds
		}
		payload["expiresInSeconds"] = expires
	}
	if strings.EqualFold(w.config["allowPromotionCodes"], "true") {
		payload["allowPromotionCodes"] = true
	}

	var session struct {
		SessionID   string `json:"sessionId"`
		CheckoutURL string `json:"checkoutUrl"`
		ExpiresAt   string `json:"expiresAt"`
	}
	if err := w.postSigned(ctx, "/v1/actions/checkout/create-session", payload, orderID, &session); err != nil {
		return nil, fmt.Errorf("waffo create payment: %w", err)
	}
	session.SessionID = strings.TrimSpace(session.SessionID)
	session.CheckoutURL = strings.TrimSpace(session.CheckoutURL)
	if session.SessionID == "" || session.CheckoutURL == "" {
		return nil, errors.New("waffo create payment: missing sessionId or checkoutUrl in upstream response")
	}
	if err := validateWaffoCheckoutURL(session.CheckoutURL, w.isInjectedClient()); err != nil {
		return nil, fmt.Errorf("waffo create payment: %w", err)
	}

	checkoutURL := session.CheckoutURL
	if req.UserID > 0 {
		token, tokenErr := w.issueSessionToken(ctx, productID, fmt.Sprintf("user_%d", req.UserID))
		if tokenErr != nil {
			slog.Warn("waffo issue-session-token failed, continuing with unauthenticated checkout URL",
				"instanceID", w.instanceID,
				"orderID", orderID,
				"userID", req.UserID,
				"error", tokenErr,
			)
		} else if token != "" {
			checkoutURL = appendWaffoTokenFragment(checkoutURL, token)
		}
	}

	return &payment.CreatePaymentResponse{
		TradeNo:  session.SessionID,
		PayURL:   checkoutURL,
		Currency: w.currency(),
	}, nil
}

func (w *Waffo) issueSessionToken(ctx context.Context, productID, buyerIdentity string) (string, error) {
	var resp struct {
		Token     string `json:"token"`
		ExpiresAt string `json:"expiresAt"`
	}
	err := w.postSigned(ctx, "/v1/actions/auth/issue-session-token", map[string]any{
		"productId":     productID,
		"buyerIdentity": buyerIdentity,
	}, "", &resp)
	if err != nil {
		return "", err
	}
	return strings.TrimSpace(resp.Token), nil
}

// IssueCustomerPortalURL mints a short-lived Waffo Pancake customer portal session
// token for userID (purpose="portal") and returns the signed portal URL with #token=...
func (w *Waffo) IssueCustomerPortalURL(ctx context.Context, userID int64) (string, error) {
	if userID <= 0 {
		return "", errors.New("waffo customer portal: invalid user id")
	}
	var resp struct {
		Token     string `json:"token"`
		ExpiresAt string `json:"expiresAt"`
		PortalURL string `json:"portalUrl"`
	}
	err := w.postSigned(ctx, "/v1/actions/auth/issue-session-token", map[string]any{
		"storeId":       w.storeID,
		"buyerIdentity": fmt.Sprintf("user_%d", userID),
		"purpose":       "portal",
	}, "", &resp)
	if err != nil {
		return "", fmt.Errorf("waffo customer portal: %w", err)
	}
	token := strings.TrimSpace(resp.Token)
	portalURL := strings.TrimSpace(resp.PortalURL)
	if token == "" || portalURL == "" {
		return "", errors.New("waffo customer portal: missing token or portalUrl in upstream response")
	}
	if err := validateWaffoCheckoutURL(portalURL, w.isInjectedClient()); err != nil {
		return "", fmt.Errorf("waffo customer portal: %w", err)
	}
	return appendWaffoTokenFragment(portalURL, token), nil
}

func appendWaffoTokenFragment(checkoutURL, token string) string {
	base := checkoutURL
	if idx := strings.IndexByte(base, '#'); idx >= 0 {
		base = base[:idx]
	}
	return base + "#token=" + token
}

func (w *Waffo) resolveProductID(ctx context.Context) (string, error) {
	if configured := strings.TrimSpace(w.config["productId"]); configured != "" {
		return configured, nil
	}

	w.productMu.Lock()
	defer w.productMu.Unlock()

	if w.resolvedProductID != "" {
		return w.resolvedProductID, nil
	}

	cacheKey := w.productCacheKey()
	if !w.isInjectedClient() {
		if cached, ok := waffoProductCache.Load(cacheKey); ok {
			if id, ok := cached.(string); ok && id != "" {
				w.resolvedProductID = id
				return id, nil
			}
		}
	}

	productID, err := w.discoverActiveProduct(ctx)
	if err != nil {
		return "", err
	}
	if productID == "" {
		productID, err = w.createDefaultProduct(ctx)
		if err != nil {
			return "", err
		}
	}

	w.resolvedProductID = productID
	if !w.isInjectedClient() {
		waffoProductCache.Store(cacheKey, productID)
	}
	return productID, nil
}

func (w *Waffo) productCacheKey() string {
	return w.apiBase + "\x00" + w.merchantID + "\x00" + w.storeID + "\x00" + w.environment() + "\x00" + w.currency()
}

type waffoOnetimeProductNode struct {
	ID             string `json:"id"`
	Status         string `json:"status"`
	HasProdVersion bool   `json:"hasProdVersion"`
	Prices         []struct {
		Currency string `json:"currency"`
	} `json:"prices"`
}

func (w *Waffo) discoverActiveProduct(ctx context.Context) (string, error) {
	const query = `query ($storeId: String!) { onetimeProducts(storeId: $storeId, filter: { status: { eq: "active" } }) { id status hasProdVersion prices { currency } } }`
	var data struct {
		OnetimeProducts []waffoOnetimeProductNode `json:"onetimeProducts"`
	}
	if err := w.postSigned(ctx, "/v1/graphql", map[string]any{
		"query":     query,
		"variables": map[string]any{"storeId": w.storeID},
	}, "", &data); err != nil {
		return "", err
	}

	targetCurrency := w.currency()
	requireProd := w.environment() == "prod"

	var fallbackID string
	for _, prod := range data.OnetimeProducts {
		id := strings.TrimSpace(prod.ID)
		if id == "" {
			continue
		}
		if prod.Status != "" && !strings.EqualFold(strings.TrimSpace(prod.Status), "active") {
			continue
		}
		if requireProd && !prod.HasProdVersion {
			continue
		}
		for _, price := range prod.Prices {
			if strings.EqualFold(strings.TrimSpace(price.Currency), targetCurrency) {
				return id, nil
			}
		}
		if fallbackID == "" {
			fallbackID = id
		}
	}
	return fallbackID, nil
}

func (w *Waffo) createDefaultProduct(ctx context.Context) (string, error) {
	currency := w.currency()
	baseAmount := payment.FormatAmountForCurrency(10, currency)
	var resp struct {
		ID      string `json:"id"`
		Product struct {
			ID string `json:"id"`
		} `json:"product"`
	}
	err := w.postSigned(ctx, "/v1/actions/onetime-product/create-product", map[string]any{
		"storeId": w.storeID,
		"name":    waffoAutoProductName,
		"prices": map[string]any{
			currency: map[string]any{
				"amount":      baseAmount,
				"taxCategory": w.taxCategory(),
			},
		},
	}, "", &resp)
	if err != nil {
		return "", err
	}
	productID := strings.TrimSpace(resp.Product.ID)
	if productID == "" {
		productID = strings.TrimSpace(resp.ID)
	}
	if productID == "" {
		return "", errors.New("create-product returned empty product id")
	}

	if w.environment() == "prod" {
		var pubResp json.RawMessage
		if err := w.postSigned(ctx, "/v1/actions/onetime-product/publish-product", map[string]any{
			"id": productID,
		}, "", &pubResp); err != nil {
			return "", fmt.Errorf("publish auto-created product %s: %w", productID, err)
		}
	}
	return productID, nil
}

// QueryOrder queries payment status from Waffo Pancake via GraphQL by either
// a Waffo order ID ("ORD_...") or a merchant external order ID (orderMerchantExternalId).
func (w *Waffo) QueryOrder(ctx context.Context, tradeNo string) (*payment.QueryOrderResponse, error) {
	ref := strings.TrimSpace(tradeNo)
	if ref == "" {
		return nil, errors.New("waffo query order: trade reference is required")
	}
	if strings.HasPrefix(ref, "ORD_") {
		return w.queryOrderByWaffoOrderID(ctx, ref)
	}
	return w.queryOrderByMerchantRef(ctx, ref)
}

type waffoGraphQLAmountDetails struct {
	Currency  string `json:"currency"`
	Subtotal  string `json:"subtotal"`
	TaxAmount string `json:"taxAmount"`
	Total     string `json:"total"`
}

type waffoGraphQLPaymentNode struct {
	ID                      string                     `json:"id"`
	OrderID                 string                     `json:"orderId"`
	Status                  string                     `json:"status"`
	OrderMerchantExternalID string                     `json:"orderMerchantExternalId"`
	SnapshotAmountDetails   *waffoGraphQLAmountDetails `json:"snapshotAmountDetails"`
	OnetimeOrder            *waffoGraphQLOnetimeOrder  `json:"onetimeOrder"`
	CreatedAt               string                     `json:"createdAt"`
}

type waffoGraphQLOnetimeOrder struct {
	ID            string                     `json:"id"`
	Status        string                     `json:"status"`
	Currency      string                     `json:"currency"`
	PriceSnapshot *waffoGraphQLAmountDetails `json:"priceSnapshot"`
	Payments      []waffoGraphQLPaymentNode  `json:"payments"`
	CreatedAt     string                     `json:"createdAt"`
}

func (w *Waffo) queryOrderByWaffoOrderID(ctx context.Context, orderID string) (*payment.QueryOrderResponse, error) {
	const query = `query ($id: String!) { onetimeOrder(id: $id) { id status currency priceSnapshot { currency subtotal taxAmount total } payments { id status snapshotAmountDetails { currency subtotal total } createdAt } createdAt } }`
	var data struct {
		OnetimeOrder *waffoGraphQLOnetimeOrder `json:"onetimeOrder"`
	}
	if err := w.postSigned(ctx, "/v1/graphql", map[string]any{
		"query":     query,
		"variables": map[string]any{"id": orderID},
	}, "", &data); err != nil {
		return nil, fmt.Errorf("waffo query order: %w", err)
	}
	if data.OnetimeOrder == nil {
		return &payment.QueryOrderResponse{
			TradeNo: orderID,
			Status:  payment.ProviderStatusPending,
			Metadata: map[string]string{
				"merchant_id":    w.merchantID,
				"store_id":       w.storeID,
				"currency":       w.currency(),
				"waffo_order_id": orderID,
				"status":         payment.ProviderStatusPending,
			},
		}, nil
	}

	ord := data.OnetimeOrder
	selectedPayment := selectWaffoPayment(ord.Payments)
	providerStatus, rawStatus := mapWaffoOrderStatus(ord.Status, ord.Payments)

	var payAmt *waffoGraphQLAmountDetails
	var paymentID, paidAt string
	if selectedPayment != nil {
		payAmt = selectedPayment.SnapshotAmountDetails
		paymentID = strings.TrimSpace(selectedPayment.ID)
		paidAt = strings.TrimSpace(selectedPayment.CreatedAt)
	}
	if paidAt == "" {
		paidAt = strings.TrimSpace(ord.CreatedAt)
	}

	currency := normalizeWaffoResolvedCurrency(
		waffoFirstNonEmpty(
			waffoAmountCurrency(payAmt),
			waffoAmountCurrency(ord.PriceSnapshot),
			ord.Currency,
		),
		w.currency(),
	)
	amount, err := resolveWaffoQueryAmount(payAmt, ord.PriceSnapshot, providerStatus == payment.ProviderStatusPaid)
	if err != nil {
		return nil, fmt.Errorf("waffo query order: %w", err)
	}

	resolvedOrderID := waffoFirstNonEmpty(ord.ID, orderID)
	resolvedTradeNo := waffoFirstNonEmpty(resolvedOrderID, paymentID)
	if providerStatus != payment.ProviderStatusPaid {
		paidAt = ""
	}

	return &payment.QueryOrderResponse{
		TradeNo: resolvedTradeNo,
		Status:  providerStatus,
		Amount:  amount,
		PaidAt:  paidAt,
		Metadata: map[string]string{
			"merchant_id":    w.merchantID,
			"store_id":       w.storeID,
			"currency":       currency,
			"waffo_order_id": resolvedOrderID,
			"payment_id":     paymentID,
			"status":         rawStatus,
		},
	}, nil
}

func (w *Waffo) queryOrderByMerchantRef(ctx context.Context, ref string) (*payment.QueryOrderResponse, error) {
	const query = `query ($ref: String!) { payments(filter: { orderMerchantExternalId: { eq: $ref } }) { id orderId status orderMerchantExternalId snapshotAmountDetails { currency subtotal taxAmount total } onetimeOrder { id status currency priceSnapshot { currency subtotal taxAmount total } } createdAt } }`
	var data struct {
		Payments []waffoGraphQLPaymentNode `json:"payments"`
	}
	if err := w.postSigned(ctx, "/v1/graphql", map[string]any{
		"query":     query,
		"variables": map[string]any{"ref": ref},
	}, "", &data); err != nil {
		return nil, fmt.Errorf("waffo query order: %w", err)
	}

	if len(data.Payments) == 0 {
		return &payment.QueryOrderResponse{
			TradeNo: ref,
			Status:  payment.ProviderStatusPending,
			Metadata: map[string]string{
				"merchant_id": w.merchantID,
				"store_id":    w.storeID,
				"currency":    w.currency(),
				"order_id":    ref,
				"status":      payment.ProviderStatusPending,
			},
		}, nil
	}

	selected := selectWaffoPayment(data.Payments)
	orderStatus := ""
	var ordSnapshot *waffoGraphQLAmountDetails
	var ordCurrency, ordID string
	if selected.OnetimeOrder != nil {
		orderStatus = selected.OnetimeOrder.Status
		ordSnapshot = selected.OnetimeOrder.PriceSnapshot
		ordCurrency = selected.OnetimeOrder.Currency
		ordID = selected.OnetimeOrder.ID
	}

	providerStatus, rawStatus := mapWaffoOrderStatus(orderStatus, data.Payments)
	resolvedOrderID := waffoFirstNonEmpty(selected.OrderID, ordID)
	paymentID := strings.TrimSpace(selected.ID)
	resolvedTradeNo := waffoFirstNonEmpty(resolvedOrderID, paymentID, ref)
	currency := normalizeWaffoResolvedCurrency(
		waffoFirstNonEmpty(
			waffoAmountCurrency(selected.SnapshotAmountDetails),
			waffoAmountCurrency(ordSnapshot),
			ordCurrency,
		),
		w.currency(),
	)

	amount, err := resolveWaffoQueryAmount(selected.SnapshotAmountDetails, ordSnapshot, providerStatus == payment.ProviderStatusPaid)
	if err != nil {
		return nil, fmt.Errorf("waffo query order: %w", err)
	}

	paidAt := ""
	if providerStatus == payment.ProviderStatusPaid {
		paidAt = strings.TrimSpace(selected.CreatedAt)
	}

	return &payment.QueryOrderResponse{
		TradeNo: resolvedTradeNo,
		Status:  providerStatus,
		Amount:  amount,
		PaidAt:  paidAt,
		Metadata: map[string]string{
			"merchant_id":    w.merchantID,
			"store_id":       w.storeID,
			"currency":       currency,
			"waffo_order_id": resolvedOrderID,
			"payment_id":     paymentID,
			"order_id":       waffoFirstNonEmpty(selected.OrderMerchantExternalID, ref),
			"status":         rawStatus,
		},
	}, nil
}

func selectWaffoPayment(payments []waffoGraphQLPaymentNode) *waffoGraphQLPaymentNode {
	if len(payments) == 0 {
		return nil
	}
	for i := range payments {
		if strings.EqualFold(strings.TrimSpace(payments[i].Status), "succeeded") ||
			(payments[i].OnetimeOrder != nil && strings.EqualFold(strings.TrimSpace(payments[i].OnetimeOrder.Status), "completed")) {
			return &payments[i]
		}
	}
	for i := range payments {
		if strings.EqualFold(strings.TrimSpace(payments[i].Status), "refunded") {
			return &payments[i]
		}
	}
	for i := range payments {
		if strings.EqualFold(strings.TrimSpace(payments[i].Status), "pending") {
			return &payments[i]
		}
	}
	return &payments[0]
}

func mapWaffoOrderStatus(orderStatus string, payments []waffoGraphQLPaymentNode) (string, string) {
	normOrder := strings.ToLower(strings.TrimSpace(orderStatus))
	for _, p := range payments {
		ps := strings.ToLower(strings.TrimSpace(p.Status))
		if ps == "succeeded" {
			return payment.ProviderStatusPaid, ps
		}
		if p.OnetimeOrder != nil && strings.EqualFold(strings.TrimSpace(p.OnetimeOrder.Status), "completed") {
			return payment.ProviderStatusPaid, "completed"
		}
	}
	if normOrder == "completed" {
		return payment.ProviderStatusPaid, normOrder
	}

	for _, p := range payments {
		ps := strings.ToLower(strings.TrimSpace(p.Status))
		if ps == "refunded" {
			return payment.ProviderStatusRefunded, ps
		}
	}
	if normOrder == "refunded" {
		return payment.ProviderStatusRefunded, normOrder
	}

	for _, p := range payments {
		ps := strings.ToLower(strings.TrimSpace(p.Status))
		if ps == "" || ps == "pending" {
			return payment.ProviderStatusPending, "pending"
		}
	}

	switch normOrder {
	case "canceled", "cancelled", "failed", "expired":
		return payment.ProviderStatusFailed, normOrder
	}

	if len(payments) > 0 {
		allFailed := true
		lastStatus := ""
		for _, p := range payments {
			ps := strings.ToLower(strings.TrimSpace(p.Status))
			lastStatus = ps
			switch ps {
			case "canceled", "cancelled", "failed", "expired":
			default:
				allFailed = false
			}
		}
		if allFailed {
			return payment.ProviderStatusFailed, lastStatus
		}
	}

	if normOrder == "" {
		return payment.ProviderStatusPending, payment.ProviderStatusPending
	}
	return payment.ProviderStatusPending, normOrder
}

func resolveWaffoQueryAmount(paymentAmt, orderAmt *waffoGraphQLAmountDetails, requirePositive bool) (float64, error) {
	candidates := make([]string, 0, 4)
	if paymentAmt != nil {
		candidates = append(candidates, paymentAmt.Subtotal)
	}
	if orderAmt != nil {
		candidates = append(candidates, orderAmt.Subtotal)
	}
	if paymentAmt != nil {
		candidates = append(candidates, paymentAmt.Total)
	}
	if orderAmt != nil {
		candidates = append(candidates, orderAmt.Total)
	}
	for _, raw := range candidates {
		if strings.TrimSpace(raw) == "" {
			continue
		}
		val, err := parseWaffoAmount(raw)
		if err != nil {
			return 0, err
		}
		return val, nil
	}
	if requirePositive {
		return 0, errors.New("paid order response missing amount")
	}
	return 0, nil
}

func waffoAmountCurrency(d *waffoGraphQLAmountDetails) string {
	if d == nil {
		return ""
	}
	return strings.TrimSpace(d.Currency)
}

func normalizeWaffoResolvedCurrency(raw, fallback string) string {
	raw = strings.ToUpper(strings.TrimSpace(raw))
	if raw == "" {
		return fallback
	}
	return raw
}

// VerifyNotification verifies the RSA-SHA256 webhook signature (x-waffo-signature),
// checks the timestamp replay window, validates storeId/mode, and parses order.completed events.
func (w *Waffo) VerifyNotification(_ context.Context, rawBody string, headers map[string]string) (*payment.PaymentNotification, error) {
	sigHeader := waffoHeaderValue(headers, "x-waffo-signature")
	if sigHeader == "" {
		return nil, errors.New("waffo webhook: missing x-waffo-signature header")
	}
	tsStr, v1, err := parseWaffoSignatureHeader(sigHeader)
	if err != nil {
		return nil, err
	}

	tsMs, err := strconv.ParseInt(tsStr, 10, 64)
	if err != nil {
		return nil, errors.New("waffo webhook: invalid timestamp in signature header")
	}
	ageMs := w.now().UnixMilli() - tsMs
	if ageMs > waffoWebhookToleranceMs || ageMs < -waffoWebhookFutureToleranceMs {
		return nil, errors.New("waffo webhook: timestamp outside tolerance window")
	}

	sigBytes, err := base64.StdEncoding.DecodeString(v1)
	if err != nil {
		return nil, errors.New("waffo webhook: invalid base64 signature")
	}

	digest := sha256.Sum256([]byte(tsStr + "." + rawBody))
	if err := w.verifyWebhookDigest(digest[:], sigBytes); err != nil {
		return nil, err
	}

	var event waffoWebhookEvent
	if err := json.Unmarshal([]byte(rawBody), &event); err != nil {
		return nil, fmt.Errorf("waffo webhook: parse event JSON: %w", err)
	}

	if storeID := strings.TrimSpace(event.StoreID); storeID != w.storeID {
		return nil, fmt.Errorf("waffo webhook: storeId mismatch: expected %s, got %s", w.storeID, storeID)
	}

	if env := w.environment(); env == "prod" || env == "test" {
		if mode := strings.ToLower(strings.TrimSpace(event.Mode)); mode != env {
			return nil, fmt.Errorf("waffo webhook: mode mismatch: expected %s, got %s", env, mode)
		}
	}

	if strings.TrimSpace(event.EventType) != waffoEventOrderCompleted {
		return nil, nil
	}

	orderID := waffoFirstNonEmpty(
		event.Data.OrderMerchantExternalID,
		event.Data.OrderMetadata["sub2api_order_id"],
	)
	if orderID == "" {
		return nil, errors.New("waffo webhook: order.completed missing merchant order reference")
	}

	currency := strings.ToUpper(strings.TrimSpace(event.Data.Currency))
	if currency == "" {
		currency = w.currency()
	} else if currency != w.currency() {
		return nil, fmt.Errorf("waffo webhook: currency mismatch: expected %s, got %s", w.currency(), currency)
	}

	amount, err := extractWaffoWebhookAmount(&event.Data)
	if err != nil {
		return nil, fmt.Errorf("waffo webhook: %w", err)
	}

	tradeNo := waffoFirstNonEmpty(event.Data.OrderID, event.Data.PaymentID, event.EventID)

	return &payment.PaymentNotification{
		OrderID: orderID,
		TradeNo: tradeNo,
		Amount:  amount,
		Status:  payment.NotificationStatusSuccess,
		RawData: rawBody,
		Metadata: map[string]string{
			"merchant_id":    w.merchantID,
			"store_id":       strings.TrimSpace(event.StoreID),
			"currency":       currency,
			"waffo_order_id": strings.TrimSpace(event.Data.OrderID),
			"payment_id":     strings.TrimSpace(event.Data.PaymentID),
			"order_id":       orderID,
			"event_id":       strings.TrimSpace(event.EventID),
			"event_type":     strings.TrimSpace(event.EventType),
			"mode":           strings.TrimSpace(event.Mode),
		},
	}, nil
}

func (w *Waffo) verifyWebhookDigest(digest, sigBytes []byte) error {
	if w.webhookPubKey != nil {
		if err := rsa.VerifyPKCS1v15(w.webhookPubKey, crypto.SHA256, digest, sigBytes); err != nil {
			return errors.New("waffo webhook: invalid signature (custom key)")
		}
		return nil
	}

	switch env := w.environment(); env {
	case "prod", "test":
		key, err := resolveWaffoWebhookPublicKey(env)
		if err != nil {
			return fmt.Errorf("waffo webhook: load %s public key: %w", env, err)
		}
		if err := rsa.VerifyPKCS1v15(key, crypto.SHA256, digest, sigBytes); err != nil {
			return fmt.Errorf("waffo webhook: invalid signature (%s key)", env)
		}
		return nil
	default:
		prodKey, prodErr := resolveWaffoWebhookPublicKey("prod")
		if prodErr == nil && rsa.VerifyPKCS1v15(prodKey, crypto.SHA256, digest, sigBytes) == nil {
			return nil
		}
		testKey, testErr := resolveWaffoWebhookPublicKey("test")
		if testErr == nil && rsa.VerifyPKCS1v15(testKey, crypto.SHA256, digest, sigBytes) == nil {
			return nil
		}
		return errors.New("waffo webhook: invalid signature (tried both prod and test keys)")
	}
}

func resolveWaffoWebhookPublicKey(env string) (*rsa.PublicKey, error) {
	if env == "test" {
		if raw := strings.TrimSpace(os.Getenv(waffoEnvWebhookTestPublicKey)); raw != "" {
			return parseWaffoPublicKey(raw)
		}
	} else {
		if raw := strings.TrimSpace(os.Getenv(waffoEnvWebhookProdPublicKey)); raw != "" {
			return parseWaffoPublicKey(raw)
		}
	}
	if raw := strings.TrimSpace(os.Getenv(waffoEnvWebhookGenericPublicKey)); raw != "" {
		return parseWaffoPublicKey(raw)
	}
	if env == "test" {
		return parseWaffoPublicKey(waffoTestPublicKey)
	}
	return parseWaffoPublicKey(waffoProdPublicKey)
}

type waffoWebhookEvent struct {
	ID        string                `json:"id"`
	Timestamp string                `json:"timestamp"`
	EventType string                `json:"eventType"`
	EventID   string                `json:"eventId"`
	StoreID   string                `json:"storeId"`
	Mode      string                `json:"mode"`
	Data      waffoWebhookEventData `json:"data"`
}

type waffoWebhookAmountBreakdown struct {
	Total     string `json:"total"`
	Subtotal  string `json:"subtotal"`
	Amount    string `json:"amount"`
	TaxAmount string `json:"taxAmount"`
}

type waffoWebhookEventData struct {
	OrderID                 string                       `json:"orderId"`
	OrderStatus             string                       `json:"orderStatus"`
	SubscriptionID          string                       `json:"subscriptionId"`
	SubscriptionStatus      string                       `json:"subscriptionStatus"`
	ProductID               string                       `json:"productId"`
	BuyerEmail              string                       `json:"buyerEmail"`
	BuyerIdentity           string                       `json:"buyerIdentity"`
	OrderMerchantExternalID string                       `json:"orderMerchantExternalId"`
	Currency                string                       `json:"currency"`
	OrderMetadata           map[string]string            `json:"orderMetadata"`
	Metadata                map[string]string            `json:"metadata"`
	ChargedAmount           string                       `json:"chargedAmount"`
	Amount                  string                       `json:"amount"`
	Subtotal                string                       `json:"subtotal"`
	Total                   string                       `json:"total"`
	ListPrice               *waffoWebhookAmountBreakdown `json:"listPrice"`
	PlanPrice               *waffoWebhookAmountBreakdown `json:"planPrice"`
	PaymentID               string                       `json:"paymentId"`
	PaymentStatus           string                       `json:"paymentStatus"`
	CurrentPeriodStart      string                       `json:"currentPeriodStart"`
	CurrentPeriodEnd        string                       `json:"currentPeriodEnd"`
	CancelAtPeriodEnd       bool                         `json:"cancelAtPeriodEnd"`
}

// WaffoSubscriptionEvent represents a cryptographically verified Waffo Pancake
// subscription.* lifecycle webhook event.
type WaffoSubscriptionEvent struct {
	EventID                 string
	EventType               string
	StoreID                 string
	Mode                    string
	InstanceID              string
	SubscriptionID          string
	SubscriptionStatus      string
	ProductID               string
	OrderID                 string
	PaymentID               string
	OrderMerchantExternalID string
	BuyerEmail              string
	BuyerIdentity           string
	Currency                string
	Amount                  float64
	CurrentPeriodEnd        *time.Time
	CancelAtPeriodEnd       bool
	Metadata                map[string]string
	RawData                 string
}

// ParseSubscriptionWebhook verifies the RSA-SHA256 webhook signature, replay window,
// storeId, and environment mode for a Waffo Pancake subscription.* event.
// Returns (nil, nil) if the verified event is not a subscription.* event.
func (w *Waffo) ParseSubscriptionWebhook(rawBody string, headers map[string]string) (*WaffoSubscriptionEvent, error) {
	sigHeader := waffoHeaderValue(headers, "x-waffo-signature")
	if sigHeader == "" {
		return nil, errors.New("waffo webhook: missing x-waffo-signature header")
	}
	tsStr, v1, err := parseWaffoSignatureHeader(sigHeader)
	if err != nil {
		return nil, err
	}
	tsMs, err := strconv.ParseInt(tsStr, 10, 64)
	if err != nil {
		return nil, errors.New("waffo webhook: invalid timestamp in signature header")
	}
	ageMs := w.now().UnixMilli() - tsMs
	if ageMs > waffoWebhookToleranceMs || ageMs < -waffoWebhookFutureToleranceMs {
		return nil, errors.New("waffo webhook: timestamp outside tolerance window")
	}
	sigBytes, err := base64.StdEncoding.DecodeString(v1)
	if err != nil {
		return nil, errors.New("waffo webhook: invalid base64 signature")
	}
	digest := sha256.Sum256([]byte(tsStr + "." + rawBody))
	if err := w.verifyWebhookDigest(digest[:], sigBytes); err != nil {
		return nil, err
	}

	var event waffoWebhookEvent
	if err := json.Unmarshal([]byte(rawBody), &event); err != nil {
		return nil, fmt.Errorf("waffo webhook: parse event JSON: %w", err)
	}
	if storeID := strings.TrimSpace(event.StoreID); storeID != w.storeID {
		return nil, fmt.Errorf("waffo webhook: storeId mismatch: expected %s, got %s", w.storeID, storeID)
	}
	if env := w.environment(); env == "prod" || env == "test" {
		if mode := strings.ToLower(strings.TrimSpace(event.Mode)); mode != env {
			return nil, fmt.Errorf("waffo webhook: mode mismatch: expected %s, got %s", env, mode)
		}
	}

	eventType := strings.ToLower(strings.TrimSpace(event.EventType))
	if !strings.HasPrefix(eventType, "subscription.") {
		return nil, nil
	}

	mergedMeta := make(map[string]string)
	for k, v := range event.Data.Metadata {
		if tk := strings.TrimSpace(k); tk != "" {
			mergedMeta[tk] = strings.TrimSpace(v)
		}
	}
	for k, v := range event.Data.OrderMetadata {
		if tk := strings.TrimSpace(k); tk != "" {
			mergedMeta[tk] = strings.TrimSpace(v)
		}
	}

	currency := strings.ToUpper(strings.TrimSpace(event.Data.Currency))
	if currency == "" {
		currency = w.currency()
	} else if currency != w.currency() {
		return nil, fmt.Errorf("waffo webhook: currency mismatch: expected %s, got %s", w.currency(), currency)
	}

	amount, _ := extractWaffoWebhookAmount(&event.Data)
	var periodEnd *time.Time
	if rawEnd := strings.TrimSpace(event.Data.CurrentPeriodEnd); rawEnd != "" {
		if parsed, parseErr := time.Parse(time.RFC3339, rawEnd); parseErr == nil {
			t := parsed.UTC()
			periodEnd = &t
		}
	}

	return &WaffoSubscriptionEvent{
		EventID:                 waffoFirstNonEmpty(event.EventID, event.ID),
		EventType:               eventType,
		StoreID:                 strings.TrimSpace(event.StoreID),
		Mode:                    strings.TrimSpace(event.Mode),
		InstanceID:              w.instanceID,
		SubscriptionID:          strings.TrimSpace(event.Data.SubscriptionID),
		SubscriptionStatus:      strings.ToLower(strings.TrimSpace(event.Data.SubscriptionStatus)),
		ProductID:               strings.TrimSpace(event.Data.ProductID),
		OrderID:                 strings.TrimSpace(event.Data.OrderID),
		PaymentID:               strings.TrimSpace(event.Data.PaymentID),
		OrderMerchantExternalID: waffoFirstNonEmpty(event.Data.OrderMerchantExternalID, mergedMeta["sub2api_order_id"]),
		BuyerEmail:              strings.TrimSpace(event.Data.BuyerEmail),
		BuyerIdentity:           strings.TrimSpace(event.Data.BuyerIdentity),
		Currency:                currency,
		Amount:                  amount,
		CurrentPeriodEnd:        periodEnd,
		CancelAtPeriodEnd:       event.Data.CancelAtPeriodEnd,
		Metadata:                mergedMeta,
		RawData:                 rawBody,
	}, nil
}

func extractWaffoWebhookAmount(data *waffoWebhookEventData) (float64, error) {
	if data == nil {
		return 0, errors.New("missing event data")
	}
	candidates := make([]string, 0, 7)
	if data.ListPrice != nil {
		candidates = append(candidates, data.ListPrice.Subtotal)
	}
	if data.PlanPrice != nil {
		candidates = append(candidates, data.PlanPrice.Subtotal, data.PlanPrice.Amount)
	}
	candidates = append(candidates, data.Subtotal)
	if data.ListPrice != nil {
		candidates = append(candidates, data.ListPrice.Total, data.ListPrice.Amount)
	}
	if data.PlanPrice != nil {
		candidates = append(candidates, data.PlanPrice.Total)
	}
	candidates = append(candidates, data.ChargedAmount, data.Amount)

	for _, raw := range candidates {
		if strings.TrimSpace(raw) == "" {
			continue
		}
		return parseWaffoAmount(raw)
	}
	return 0, errors.New("missing payment amount in webhook data")
}

// ConfirmNotification queries Waffo Pancake upstream to verify that the order
// reported by a webhook is genuinely paid with consistent currency and amount.
func (w *Waffo) ConfirmNotification(ctx context.Context, n *payment.PaymentNotification) error {
	if n == nil || n.Status != payment.NotificationStatusSuccess {
		return nil
	}
	queryRef := strings.TrimSpace(n.OrderID)
	if queryRef == "" && strings.HasPrefix(strings.TrimSpace(n.TradeNo), "ORD_") {
		queryRef = strings.TrimSpace(n.TradeNo)
	}
	if queryRef == "" {
		return errors.New("waffo confirm: missing order reference")
	}

	resp, err := w.QueryOrder(ctx, queryRef)
	if err != nil {
		return fmt.Errorf("waffo confirm: %w", err)
	}
	if resp == nil || resp.Status != payment.ProviderStatusPaid {
		return fmt.Errorf("waffo confirm: upstream reports order %s as not paid", queryRef)
	}

	upstreamCurrency := strings.ToUpper(strings.TrimSpace(resp.Metadata["currency"]))
	if upstreamCurrency != "" {
		if upstreamCurrency != w.currency() {
			return fmt.Errorf("waffo confirm: currency mismatch: expected %s, upstream %s", w.currency(), upstreamCurrency)
		}
		if notifiedCurrency := strings.ToUpper(strings.TrimSpace(n.Metadata["currency"])); notifiedCurrency != "" && notifiedCurrency != upstreamCurrency {
			return fmt.Errorf("waffo confirm: currency mismatch: notified %s, upstream %s", notifiedCurrency, upstreamCurrency)
		}
	}

	tolerance := waffoAmountTolerance(w.currency())
	if math.Abs(resp.Amount-n.Amount) > tolerance {
		return fmt.Errorf("waffo confirm: amount mismatch: notified %v, upstream %v", n.Amount, resp.Amount)
	}

	upstreamTradeNo := strings.TrimSpace(resp.TradeNo)
	if upstreamTradeNo != "" {
		notifiedTradeNo := strings.TrimSpace(n.TradeNo)
		if notifiedTradeNo != "" &&
			strings.HasPrefix(notifiedTradeNo, "ORD_") &&
			strings.HasPrefix(upstreamTradeNo, "ORD_") &&
			notifiedTradeNo != upstreamTradeNo {
			return fmt.Errorf("waffo confirm: trade_no mismatch: notified %s, upstream %s", notifiedTradeNo, upstreamTradeNo)
		}
		if notifiedTradeNo == "" || strings.HasPrefix(upstreamTradeNo, "ORD_") {
			n.TradeNo = upstreamTradeNo
		}
	}
	return nil
}

// CancelPayment expires a pending Waffo checkout session ("cs_...").
// Already-expired or not-found sessions are treated as idempotent success.
func (w *Waffo) CancelPayment(ctx context.Context, tradeNo string) error {
	sessionID := strings.TrimSpace(tradeNo)
	if !strings.HasPrefix(sessionID, "cs_") {
		return nil
	}
	var resp struct {
		SessionID string `json:"sessionId"`
		Status    string `json:"status"`
	}
	err := w.postSigned(ctx, "/v1/actions/checkout/session/expire", map[string]any{
		"checkoutSessionId": sessionID,
	}, "", &resp)
	if err != nil {
		if isWaffoBenignExpireError(err) {
			return nil
		}
		return fmt.Errorf("waffo cancel payment: %w", err)
	}
	return nil
}

// Refund is not supported via Waffo Pancake merchant APIs; refunds must be
// processed through the Waffo Pancake dashboard.
func (w *Waffo) Refund(context.Context, payment.RefundRequest) (*payment.RefundResponse, error) {
	return nil, errors.New("waffo pancake does not support automatic API refunds; process refunds in the Waffo Pancake dashboard")
}

type waffoAPIError struct {
	Message string `json:"message"`
	Layer   string `json:"layer"`
	Code    string `json:"code"`
}

type waffoAPIResponseError struct {
	StatusCode int
	Errors     []waffoAPIError
}

func (e *waffoAPIResponseError) Error() string {
	if len(e.Errors) == 0 {
		return fmt.Sprintf("waffo API returned HTTP %d", e.StatusCode)
	}
	first := e.Errors[0]
	msg := strings.TrimSpace(first.Message)
	if msg == "" {
		msg = "unknown error"
	}
	if layer := strings.TrimSpace(first.Layer); layer != "" {
		return fmt.Sprintf("waffo API error (%s, HTTP %d): %s", layer, e.StatusCode, msg)
	}
	return fmt.Sprintf("waffo API error (HTTP %d): %s", e.StatusCode, msg)
}

func isWaffoBenignExpireError(err error) bool {
	var apiErr *waffoAPIResponseError
	if !errors.As(err, &apiErr) {
		return false
	}
	if apiErr.StatusCode == http.StatusNotFound {
		return true
	}
	for _, item := range apiErr.Errors {
		upper := strings.ToUpper(item.Message + " " + item.Code)
		if strings.Contains(upper, "SESSION_NOT_FOUND") ||
			strings.Contains(upper, "SESSION_EXPIRED") ||
			strings.Contains(upper, "ALREADY EXPIRED") {
			return true
		}
	}
	return false
}

func (w *Waffo) postSigned(ctx context.Context, endpoint string, payload any, idempotencyKey string, out any) error {
	body, err := json.Marshal(payload)
	if err != nil {
		return errors.New("cannot encode upstream request")
	}

	timestamp := strconv.FormatInt(w.now().Unix(), 10)
	signature, err := waffoSignRequest(http.MethodPost, endpoint, timestamp, body, w.privateKey)
	if err != nil {
		return fmt.Errorf("sign request: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, w.apiBase+endpoint, bytes.NewReader(body))
	if err != nil {
		return errors.New("cannot create upstream request")
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json")
	req.Header.Set("X-Merchant-Id", w.merchantID)
	req.Header.Set("X-Timestamp", timestamp)
	req.Header.Set("X-Signature", signature)
	if key := strings.TrimSpace(idempotencyKey); key != "" {
		req.Header.Set("X-Idempotency-Key", key)
	}

	resp, err := w.httpClient.Do(req)
	if err != nil {
		return errors.New("upstream request failed")
	}
	defer func() { _ = resp.Body.Close() }()

	raw, err := io.ReadAll(io.LimitReader(resp.Body, waffoMaxResponseSize+1))
	if err != nil || len(raw) > waffoMaxResponseSize {
		return errors.New("upstream response unreadable or too large")
	}

	var envelope struct {
		Data     json.RawMessage   `json:"data"`
		Errors   []waffoAPIError   `json:"errors"`
		Warnings []json.RawMessage `json:"warnings"`
	}
	if err := json.Unmarshal(raw, &envelope); err != nil {
		if resp.StatusCode >= http.StatusBadRequest {
			return &waffoAPIResponseError{StatusCode: resp.StatusCode}
		}
		return errors.New("invalid upstream JSON response")
	}
	if len(envelope.Errors) > 0 {
		return &waffoAPIResponseError{
			StatusCode: resp.StatusCode,
			Errors:     envelope.Errors,
		}
	}
	if resp.StatusCode < http.StatusOK || resp.StatusCode >= http.StatusMultipleChoices {
		return &waffoAPIResponseError{StatusCode: resp.StatusCode}
	}

	if out != nil {
		if len(envelope.Data) == 0 || string(bytes.TrimSpace(envelope.Data)) == "null" {
			return errors.New("upstream response missing data")
		}
		if err := json.Unmarshal(envelope.Data, out); err != nil {
			return fmt.Errorf("parse upstream response data: %w", err)
		}
	}
	return nil
}

func waffoSignRequest(method, reqPath, timestamp string, body []byte, privateKey *rsa.PrivateKey) (string, error) {
	bodySum := sha256.Sum256(body)
	bodyHash := base64.StdEncoding.EncodeToString(bodySum[:])
	canonical := fmt.Sprintf("%s\n%s\n%s\n%s", method, reqPath, timestamp, bodyHash)
	canonicalSum := sha256.Sum256([]byte(canonical))
	sig, err := rsa.SignPKCS1v15(rand.Reader, privateKey, crypto.SHA256, canonicalSum[:])
	if err != nil {
		return "", err
	}
	return base64.StdEncoding.EncodeToString(sig), nil
}

func parseWaffoPrivateKey(raw string) (*rsa.PrivateKey, error) {
	normalized := strings.TrimSpace(strings.ReplaceAll(strings.ReplaceAll(raw, `\n`, "\n"), "\r\n", "\n"))
	if normalized == "" {
		return nil, errors.New("private key is empty")
	}

	var pemBytes []byte
	if strings.Contains(normalized, "-----BEGIN ") {
		pemBytes = []byte(normalized)
	} else {
		compact := stripWhitespace(normalized)
		if compact == "" {
			return nil, errors.New("private key is empty")
		}
		if _, err := base64.StdEncoding.DecodeString(compact); err != nil {
			return nil, errors.New("private key is not valid PEM or base64")
		}
		pemBytes = []byte("-----BEGIN PRIVATE KEY-----\n" + wrapBase64Lines(compact, 64) + "\n-----END PRIVATE KEY-----")
	}

	block, _ := pem.Decode(pemBytes)
	if block == nil || len(block.Bytes) == 0 {
		return nil, errors.New("failed to decode private key PEM")
	}

	if block.Type == "RSA PRIVATE KEY" {
		if key, err := x509.ParsePKCS1PrivateKey(block.Bytes); err == nil {
			return key, nil
		}
	}
	if parsed, err := x509.ParsePKCS8PrivateKey(block.Bytes); err == nil {
		rsaKey, ok := parsed.(*rsa.PrivateKey)
		if !ok {
			return nil, errors.New("private key is not an RSA key")
		}
		return rsaKey, nil
	}
	if key, err := x509.ParsePKCS1PrivateKey(block.Bytes); err == nil {
		return key, nil
	}
	return nil, errors.New("failed to parse RSA private key (expected PKCS#8 or PKCS#1)")
}

func parseWaffoPublicKey(raw string) (*rsa.PublicKey, error) {
	normalized := strings.TrimSpace(strings.ReplaceAll(strings.ReplaceAll(raw, `\n`, "\n"), "\r\n", "\n"))
	if normalized == "" {
		return nil, errors.New("public key is empty")
	}

	var pemBytes []byte
	if strings.Contains(normalized, "-----BEGIN ") {
		pemBytes = []byte(normalized)
	} else {
		compact := stripWhitespace(normalized)
		if compact == "" {
			return nil, errors.New("public key is empty")
		}
		if _, err := base64.StdEncoding.DecodeString(compact); err != nil {
			return nil, errors.New("public key is not valid PEM or base64")
		}
		pemBytes = []byte("-----BEGIN PUBLIC KEY-----\n" + wrapBase64Lines(compact, 64) + "\n-----END PUBLIC KEY-----")
	}

	block, _ := pem.Decode(pemBytes)
	if block == nil || len(block.Bytes) == 0 {
		return nil, errors.New("failed to decode public key PEM")
	}

	if block.Type == "RSA PUBLIC KEY" {
		if key, err := x509.ParsePKCS1PublicKey(block.Bytes); err == nil {
			return key, nil
		}
	}
	if parsed, err := x509.ParsePKIXPublicKey(block.Bytes); err == nil {
		rsaKey, ok := parsed.(*rsa.PublicKey)
		if !ok {
			return nil, errors.New("public key is not an RSA key")
		}
		return rsaKey, nil
	}
	if key, err := x509.ParsePKCS1PublicKey(block.Bytes); err == nil {
		return key, nil
	}
	return nil, errors.New("failed to parse RSA public key (expected SPKI or PKCS#1)")
}

func stripWhitespace(s string) string {
	var b strings.Builder
	b.Grow(len(s))
	for _, r := range s {
		if r == ' ' || r == '\t' || r == '\n' || r == '\r' {
			continue
		}
		_, _ = b.WriteRune(r)
	}
	return b.String()
}

func wrapBase64Lines(s string, width int) string {
	if len(s) <= width {
		return s
	}
	var b strings.Builder
	for i := 0; i < len(s); i += width {
		if i > 0 {
			_ = b.WriteByte('\n')
		}
		end := i + width
		if end > len(s) {
			end = len(s)
		}
		_, _ = b.WriteString(s[i:end])
	}
	return b.String()
}

func normalizeWaffoAPIBase(raw string, allowLocal bool) (string, error) {
	baseStr := strings.TrimSpace(raw)
	if baseStr == "" {
		return waffoDefaultAPIBase, nil
	}
	parsed, err := url.Parse(baseStr)
	if err != nil || parsed.Host == "" || parsed.User != nil || parsed.RawQuery != "" || parsed.ForceQuery || parsed.Fragment != "" {
		return "", errors.New("waffo apiBase must be an HTTPS base URL without credentials, query or fragment")
	}
	host := strings.ToLower(parsed.Hostname())
	isLocal := host == "localhost" || host == "127.0.0.1" || host == "::1"
	if allowLocal && isLocal {
		if parsed.Scheme != "http" && parsed.Scheme != "https" {
			return "", errors.New("waffo apiBase must use http or https")
		}
	} else {
		if parsed.Scheme != "https" {
			return "", errors.New("waffo apiBase must be an HTTPS base URL without credentials, query or fragment")
		}
		if _, err := urlvalidator.ValidateHTTPSURL(baseStr, urlvalidator.ValidationOptions{}); err != nil {
			return "", errors.New("waffo apiBase must use a public HTTPS host")
		}
	}
	parsed.Path = strings.TrimRight(parsed.Path, "/")
	parsed.RawPath = ""
	return parsed.String(), nil
}

func validateWaffoCheckoutURL(raw string, allowLocal bool) error {
	parsed, err := url.Parse(strings.TrimSpace(raw))
	if err != nil || parsed.Host == "" || parsed.User != nil {
		return errors.New("invalid upstream checkout URL")
	}
	host := strings.ToLower(parsed.Hostname())
	isLocal := host == "localhost" || host == "127.0.0.1" || host == "::1"
	if allowLocal && isLocal {
		if parsed.Scheme != "http" && parsed.Scheme != "https" {
			return errors.New("invalid upstream checkout URL scheme")
		}
		return nil
	}
	if parsed.Scheme != "https" {
		return errors.New("checkout URL must use HTTPS")
	}
	if _, err := urlvalidator.ValidateHTTPSURL(parsed.String(), urlvalidator.ValidationOptions{}); err != nil {
		return errors.New("invalid upstream checkout host")
	}
	return nil
}

func normalizeWaffoCurrency(raw string) (string, error) {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return waffoDefaultCurrency, nil
	}
	return payment.NormalizePaymentCurrency(trimmed)
}

func parseWaffoAmount(raw string) (float64, error) {
	value := strings.TrimSpace(raw)
	if value == "" || len(value) > 64 {
		return 0, errors.New("invalid amount")
	}
	d, err := decimal.NewFromString(value)
	if err != nil || !d.IsPositive() || d.Exponent() < -308 || d.Exponent() > 308 {
		return 0, errors.New("invalid positive amount")
	}
	f, err := strconv.ParseFloat(value, 64)
	if err != nil || f <= 0 || math.IsNaN(f) || math.IsInf(f, 0) {
		return 0, errors.New("invalid positive amount")
	}
	return f, nil
}

func waffoAmountTolerance(currency string) float64 {
	minorUnit := payment.CurrencyMinorUnit(currency)
	if minorUnit <= 2 {
		return 0.005
	}
	return math.Pow10(-minorUnit) / 2
}

func parseWaffoSignatureHeader(header string) (string, string, error) {
	var ts, v1 string
	for _, pair := range strings.Split(header, ",") {
		eqIdx := strings.IndexByte(pair, '=')
		if eqIdx == -1 {
			continue
		}
		k := strings.TrimSpace(pair[:eqIdx])
		v := strings.TrimSpace(pair[eqIdx+1:])
		switch k {
		case "t":
			ts = v
		case "v1":
			v1 = v
		}
	}
	if ts == "" || v1 == "" {
		return "", "", errors.New("waffo webhook: malformed x-waffo-signature header: missing t or v1")
	}
	return ts, v1, nil
}

func waffoHeaderValue(headers map[string]string, name string) string {
	for k, v := range headers {
		if strings.EqualFold(strings.TrimSpace(k), name) {
			return strings.TrimSpace(v)
		}
	}
	return ""
}

func waffoFirstNonEmpty(values ...string) string {
	for _, v := range values {
		if trimmed := strings.TrimSpace(v); trimmed != "" {
			return trimmed
		}
	}
	return ""
}

func waffoDialContext(ctx context.Context, network, address string) (net.Conn, error) {
	host, port, err := net.SplitHostPort(address)
	if err != nil {
		return nil, errors.New("invalid payment gateway address")
	}
	addresses, err := net.DefaultResolver.LookupIPAddr(ctx, host)
	if err != nil || len(addresses) == 0 {
		return nil, errors.New("payment gateway DNS resolution failed")
	}
	for _, addr := range addresses {
		if !addr.IP.IsGlobalUnicast() || urlvalidator.IsBlockedHost(addr.IP.String()) || waffoCarrierNAT(addr.IP) {
			return nil, errors.New("payment gateway resolved to a blocked address")
		}
	}
	dialer := &net.Dialer{Timeout: waffoHTTPTimeout, KeepAlive: 30 * time.Second}
	for _, addr := range addresses {
		conn, err := dialer.DialContext(ctx, network, net.JoinHostPort(addr.IP.String(), port))
		if err == nil {
			return conn, nil
		}
	}
	return nil, errors.New("payment gateway connection failed")
}

func waffoCarrierNAT(ip net.IP) bool {
	ipv4 := ip.To4()
	return ipv4 != nil && ipv4[0] == 100 && ipv4[1] >= 64 && ipv4[1] <= 127
}

var (
	_ payment.Provider                 = (*Waffo)(nil)
	_ payment.NotificationConfirmer    = (*Waffo)(nil)
	_ payment.CancelableProvider       = (*Waffo)(nil)
	_ payment.MerchantIdentityProvider = (*Waffo)(nil)
)
