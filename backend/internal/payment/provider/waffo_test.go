//go:build unit

package provider

import (
	"context"
	"crypto"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"crypto/x509"
	"encoding/base64"
	"encoding/json"
	"encoding/pem"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/payment"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type waffoTestKeyPair struct {
	priv     *rsa.PrivateKey
	pkcs8PEM string
	pkcs1PEM string
	pkcs8Raw string
	spkiPEM  string
	pkcs1Pub string
	spkiRaw  string
}

func generateWaffoTestKeyPair(t *testing.T) waffoTestKeyPair {
	t.Helper()
	priv, err := rsa.GenerateKey(rand.Reader, 2048)
	require.NoError(t, err)

	pkcs8DER, err := x509.MarshalPKCS8PrivateKey(priv)
	require.NoError(t, err)
	pkcs8PEM := string(pem.EncodeToMemory(&pem.Block{Type: "PRIVATE KEY", Bytes: pkcs8DER}))

	pkcs1DER := x509.MarshalPKCS1PrivateKey(priv)
	pkcs1PEM := string(pem.EncodeToMemory(&pem.Block{Type: "RSA PRIVATE KEY", Bytes: pkcs1DER}))

	spkiDER, err := x509.MarshalPKIXPublicKey(&priv.PublicKey)
	require.NoError(t, err)
	spkiPEM := string(pem.EncodeToMemory(&pem.Block{Type: "PUBLIC KEY", Bytes: spkiDER}))

	pkcs1PubDER := x509.MarshalPKCS1PublicKey(&priv.PublicKey)
	pkcs1Pub := string(pem.EncodeToMemory(&pem.Block{Type: "RSA PUBLIC KEY", Bytes: pkcs1PubDER}))

	return waffoTestKeyPair{
		priv:     priv,
		pkcs8PEM: pkcs8PEM,
		pkcs1PEM: pkcs1PEM,
		pkcs8Raw: base64.StdEncoding.EncodeToString(pkcs8DER),
		spkiPEM:  spkiPEM,
		pkcs1Pub: pkcs1Pub,
		spkiRaw:  base64.StdEncoding.EncodeToString(spkiDER),
	}
}

func signWaffoWebhookPayload(t *testing.T, priv *rsa.PrivateKey, tsMs int64, rawBody string) string {
	t.Helper()
	tsStr := strconv.FormatInt(tsMs, 10)
	digest := sha256.Sum256([]byte(tsStr + "." + rawBody))
	sig, err := rsa.SignPKCS1v15(rand.Reader, priv, crypto.SHA256, digest[:])
	require.NoError(t, err)
	return fmt.Sprintf("t=%s,v1=%s", tsStr, base64.StdEncoding.EncodeToString(sig))
}

func verifyWaffoIncomingRequestSignature(t *testing.T, pub *rsa.PublicKey, r *http.Request, body []byte, expectedMerchantID string) {
	t.Helper()
	assert.Equal(t, "application/json", r.Header.Get("Content-Type"))
	assert.Equal(t, expectedMerchantID, r.Header.Get("X-Merchant-Id"))
	ts := r.Header.Get("X-Timestamp")
	require.NotEmpty(t, ts)
	sigB64 := r.Header.Get("X-Signature")
	require.NotEmpty(t, sigB64)

	sigBytes, err := base64.StdEncoding.DecodeString(sigB64)
	require.NoError(t, err)

	bodySum := sha256.Sum256(body)
	bodyHash := base64.StdEncoding.EncodeToString(bodySum[:])
	canonical := fmt.Sprintf("POST\n%s\n%s\n%s", r.URL.Path, ts, bodyHash)
	canonicalSum := sha256.Sum256([]byte(canonical))
	require.NoError(t, rsa.VerifyPKCS1v15(pub, crypto.SHA256, canonicalSum[:], sigBytes))
}

func TestWaffoKeyNormalizationAndBuiltinKeys(t *testing.T) {
	t.Parallel()
	kp := generateWaffoTestKeyPair(t)

	for _, tc := range []struct {
		name string
		raw  string
	}{
		{name: "PKCS8 PEM", raw: kp.pkcs8PEM},
		{name: "PKCS1 PEM", raw: kp.pkcs1PEM},
		{name: "literal backslash-n", raw: strings.ReplaceAll(kp.pkcs8PEM, "\n", `\n`)},
		{name: "CRLF", raw: strings.ReplaceAll(kp.pkcs8PEM, "\n", "\r\n")},
		{name: "raw PKCS8 base64", raw: kp.pkcs8Raw},
	} {
		t.Run("private_"+tc.name, func(t *testing.T) {
			parsed, err := parseWaffoPrivateKey(tc.raw)
			require.NoError(t, err)
			assert.Equal(t, 0, parsed.N.Cmp(kp.priv.N))
		})
	}

	_, err := parseWaffoPrivateKey("not-a-valid-key!!!")
	require.Error(t, err)

	for _, tc := range []struct {
		name string
		raw  string
	}{
		{name: "SPKI PEM", raw: kp.spkiPEM},
		{name: "PKCS1 PUB PEM", raw: kp.pkcs1Pub},
		{name: "raw SPKI base64", raw: kp.spkiRaw},
		{name: "builtin test key", raw: waffoTestPublicKey},
		{name: "builtin prod key", raw: waffoProdPublicKey},
	} {
		t.Run("public_"+tc.name, func(t *testing.T) {
			parsed, err := parseWaffoPublicKey(tc.raw)
			require.NoError(t, err)
			require.NotNil(t, parsed)
		})
	}
}

func TestNewWaffoConfigValidationAndFactory(t *testing.T) {
	t.Parallel()
	kp := generateWaffoTestKeyPair(t)

	baseCfg := func() map[string]string {
		return map[string]string{
			"merchantId": "MER_testmerchant0000000001",
			"storeId":    "STO_teststore0000000000001",
			"privateKey": kp.pkcs8PEM,
		}
	}

	p, err := CreateProvider(payment.TypeWaffo, "inst-1", baseCfg())
	require.NoError(t, err)
	assert.Equal(t, "Waffo Pancake", p.Name())
	assert.Equal(t, payment.TypeWaffo, p.ProviderKey())
	assert.Equal(t, []payment.PaymentType{payment.TypeWaffo}, p.SupportedTypes())

	w := p.(*Waffo)
	assert.Equal(t, "https://api.waffo.ai", w.apiBase)
	assert.Equal(t, "USD", w.currency())
	assert.Equal(t, "saas", w.taxCategory())
	assert.Equal(t, "auto", w.environment())
	assert.Equal(t, map[string]string{
		"merchant_id": "MER_testmerchant0000000001",
		"store_id":    "STO_teststore0000000000001",
		"currency":    "USD",
	}, w.MerchantIdentityMetadata())

	// Missing required key
	for _, reqKey := range []string{"merchantId", "storeId", "privateKey"} {
		cfg := baseCfg()
		delete(cfg, reqKey)
		_, err := NewWaffo("inst-1", cfg)
		require.Error(t, err, "expected error for missing %s", reqKey)
	}

	// Localhost / non-HTTPS apiBase rejected by public constructor
	for _, badBase := range []string{
		"http://api.waffo.ai",
		"https://127.0.0.1:8080",
		"https://localhost:8080",
		"https://user:pass@api.waffo.ai",
		"https://api.waffo.ai?foo=bar",
		"https://api.waffo.ai#frag",
	} {
		cfg := baseCfg()
		cfg["apiBase"] = badBase
		_, err := NewWaffo("inst-1", cfg)
		require.Error(t, err, "expected error for apiBase=%s", badBase)
	}

	// Invalid environment / taxCategory / currency / webhookPublicKey
	cfg := baseCfg()
	cfg["environment"] = "staging"
	_, err = NewWaffo("inst-1", cfg)
	require.Error(t, err)

	cfg = baseCfg()
	cfg["taxCategory"] = "invalid_cat"
	_, err = NewWaffo("inst-1", cfg)
	require.Error(t, err)

	cfg = baseCfg()
	cfg["currency"] = "INVALID"
	_, err = NewWaffo("inst-1", cfg)
	require.Error(t, err)

	cfg = baseCfg()
	cfg["webhookPublicKey"] = "bad-public-key"
	_, err = NewWaffo("inst-1", cfg)
	require.Error(t, err)
}

func TestWaffoCreatePayment_SignedWithPriceSnapshotPreservesCheckoutURL(t *testing.T) {
	t.Parallel()
	kp := generateWaffoTestKeyPair(t)
	merchantID := "MER_testmerchant0000000001"
	storeID := "STO_teststore0000000000001"
	productID := "PROD_configured00000000001"
	const upstreamCheckoutURL = "https://checkout.waffo.ai/s/cs_session_12345#cs_live_secret_abc&lang=en"

	var gotSessionBody map[string]any
	var gotIdempotencyKey string

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, err := io.ReadAll(r.Body)
		require.NoError(t, err)
		verifyWaffoIncomingRequestSignature(t, &kp.priv.PublicKey, r, body, merchantID)

		w.Header().Set("Content-Type", "application/json")
		switch r.URL.Path {
		case "/v1/actions/checkout/create-session":
			gotIdempotencyKey = r.Header.Get("X-Idempotency-Key")
			require.NoError(t, json.Unmarshal(body, &gotSessionBody))
			_ = json.NewEncoder(w).Encode(map[string]any{
				"data": map[string]any{
					"sessionId":   "cs_session_12345",
					"checkoutUrl": upstreamCheckoutURL,
					"expiresAt":   "2026-12-10T00:00:00Z",
				},
			})
		default:
			t.Fatalf("unexpected endpoint: %s", r.URL.Path)
		}
	}))
	defer srv.Close()

	prov, err := newWaffoWithHTTPClient("inst-1", map[string]string{
		"merchantId":          merchantID,
		"storeId":             storeID,
		"privateKey":          kp.pkcs8PEM,
		"apiBase":             srv.URL,
		"productId":           productID,
		"currency":            "usd",
		"taxCategory":         "saas",
		"allowPromotionCodes": "true",
	}, srv.Client())
	require.NoError(t, err)

	resp, err := prov.CreatePayment(context.Background(), payment.CreatePaymentRequest{
		OrderID:        "sub2_order_1001",
		Amount:         "19.99",
		PaymentType:    payment.TypeWaffo,
		ReceiptEmail:   "buyer@example.com",
		ReturnURL:      "https://app.example.com/payment/result?order=sub2_order_1001",
		TimeoutSeconds: 1800,
		UserID:         42,
	})
	require.NoError(t, err)
	assert.Equal(t, "cs_session_12345", resp.TradeNo)
	assert.Equal(t, upstreamCheckoutURL, resp.PayURL)
	assert.Equal(t, "USD", resp.Currency)

	assert.Equal(t, "sub2_order_1001", gotIdempotencyKey)
	assert.Equal(t, productID, gotSessionBody["productId"])
	assert.Equal(t, "USD", gotSessionBody["currency"])
	assert.Equal(t, "sub2_order_1001", gotSessionBody["orderMerchantExternalId"])
	assert.Equal(t, "buyer@example.com", gotSessionBody["buyerEmail"])
	assert.Equal(t, "https://app.example.com/payment/result?order=sub2_order_1001", gotSessionBody["successUrl"])
	assert.Equal(t, float64(1800), gotSessionBody["expiresInSeconds"])
	assert.Equal(t, true, gotSessionBody["allowPromotionCodes"])
	priceSnap := gotSessionBody["priceSnapshot"].(map[string]any)
	assert.Equal(t, "19.99", priceSnap["amount"])
	assert.Equal(t, "saas", priceSnap["taxCategory"])
	meta := gotSessionBody["metadata"].(map[string]any)
	assert.Equal(t, "sub2_order_1001", meta["sub2api_order_id"])
}

func TestWaffoCreatePayment_ClampsExpiresInSecondsAndPreservesSandboxFragment(t *testing.T) {
	t.Parallel()
	kp := generateWaffoTestKeyPair(t)
	var gotExpires []float64

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, err := io.ReadAll(r.Body)
		require.NoError(t, err)
		require.Equal(t, "/v1/actions/checkout/create-session", r.URL.Path)
		var reqBody map[string]any
		require.NoError(t, json.Unmarshal(body, &reqBody))
		gotExpires = append(gotExpires, reqBody["expiresInSeconds"].(float64))

		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{
			"data": map[string]any{
				"sessionId":   "cs_sandbox_1",
				"checkoutUrl": "https://checkout-sandbox.waffo.ai/s/cs_sandbox_1#sid=abc",
			},
		})
	}))
	defer srv.Close()

	prov, err := newWaffoWithHTTPClient("inst-1", map[string]string{
		"merchantId": "MER_testmerchant0000000001",
		"storeId":    "STO_teststore0000000000001",
		"privateKey": kp.pkcs8PEM,
		"apiBase":    srv.URL,
		"productId":  "PROD_configured00000000001",
	}, srv.Client())
	require.NoError(t, err)

	respLow, err := prov.CreatePayment(context.Background(), payment.CreatePaymentRequest{
		OrderID:        "sub2_order_1002",
		Amount:         "5.00",
		PaymentType:    payment.TypeWaffo,
		UserID:         7,
		TimeoutSeconds: 30, // below min 60 -> clamped to 60
	})
	require.NoError(t, err)
	assert.Equal(t, "https://checkout-sandbox.waffo.ai/s/cs_sandbox_1#sid=abc", respLow.PayURL)

	respHigh, err := prov.CreatePayment(context.Background(), payment.CreatePaymentRequest{
		OrderID:        "sub2_order_1003",
		Amount:         "5.00",
		PaymentType:    payment.TypeWaffo,
		UserID:         7,
		TimeoutSeconds: 999999, // above max 604800 -> clamped to 604800
	})
	require.NoError(t, err)
	assert.Equal(t, "https://checkout-sandbox.waffo.ai/s/cs_sandbox_1#sid=abc", respHigh.PayURL)
	assert.Equal(t, []float64{60, 604800}, gotExpires)
}

func TestValidateWaffoCheckoutURL_HostAllowlist(t *testing.T) {
	t.Parallel()

	for _, valid := range []string{
		"https://pancake.waffo.ai/checkout/cs_1",
		"https://checkout.waffo.ai/s/cs_1#secret=abc",
		"https://checkout-sandbox.waffo.ai/s/cs_1#secret=abc",
		"https://portal.waffo.ai/s/STO_1",
		"https://waffo.ai/checkout/cs_1",
		"https://pay.waffo.com/c/123",
		"https://waffo.com/c/123",
	} {
		require.NoError(t, validateWaffoCheckoutURL(valid, false), "expected valid URL: %s", valid)
	}

	for _, invalid := range []string{
		"http://checkout.waffo.ai/s/cs_1",
		"https://waffo.ai.evil.com/s/cs_1",
		"https://evilwaffo.ai/s/cs_1",
		"https://waffo.com.attacker.test/c/1",
		"https://evil-waffo.com/c/1",
		"https://example.com/checkout?next=waffo.ai",
		"javascript:alert(1)",
	} {
		require.Error(t, validateWaffoCheckoutURL(invalid, false), "expected invalid URL: %s", invalid)
	}
}

func TestWaffoCreatePayment_AutoDiscoverAndCacheProduct(t *testing.T) {
	t.Parallel()
	kp := generateWaffoTestKeyPair(t)
	var graphqlCalls atomic.Int32

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		w.Header().Set("Content-Type", "application/json")
		switch r.URL.Path {
		case "/v1/graphql":
			graphqlCalls.Add(1)
			_ = json.NewEncoder(w).Encode(map[string]any{
				"data": map[string]any{
					"onetimeProducts": []map[string]any{
						{
							"id":             "PROD_discovered00000000001",
							"status":         "active",
							"hasProdVersion": true,
							"prices":         []map[string]any{{"currency": "USD"}},
						},
					},
				},
			})
		case "/v1/actions/checkout/create-session":
			var req map[string]any
			require.NoError(t, json.Unmarshal(body, &req))
			assert.Equal(t, "PROD_discovered00000000001", req["productId"])
			_ = json.NewEncoder(w).Encode(map[string]any{
				"data": map[string]any{
					"sessionId":   "cs_auto_1",
					"checkoutUrl": "https://pancake.waffo.ai/checkout/cs_auto_1",
				},
			})
		default:
			t.Fatalf("unexpected path: %s", r.URL.Path)
		}
	}))
	defer srv.Close()

	prov, err := newWaffoWithHTTPClient("inst-1", map[string]string{
		"merchantId": "MER_testmerchant0000000001",
		"storeId":    "STO_teststore0000000000001",
		"privateKey": kp.pkcs8PEM,
		"apiBase":    srv.URL,
	}, srv.Client())
	require.NoError(t, err)

	_, err = prov.CreatePayment(context.Background(), payment.CreatePaymentRequest{
		OrderID: "sub2_auto_1", Amount: "12.00", PaymentType: payment.TypeWaffo,
	})
	require.NoError(t, err)
	_, err = prov.CreatePayment(context.Background(), payment.CreatePaymentRequest{
		OrderID: "sub2_auto_2", Amount: "15.00", PaymentType: payment.TypeWaffo,
	})
	require.NoError(t, err)
	assert.Equal(t, int32(1), graphqlCalls.Load(), "product discovery should be cached in memory")
}

func TestWaffoCreatePayment_AutoCreateAndPublishProductInProd(t *testing.T) {
	t.Parallel()
	kp := generateWaffoTestKeyPair(t)
	var created, published bool

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		w.Header().Set("Content-Type", "application/json")
		switch r.URL.Path {
		case "/v1/graphql":
			_ = json.NewEncoder(w).Encode(map[string]any{
				"data": map[string]any{"onetimeProducts": []any{}},
			})
		case "/v1/actions/onetime-product/create-product":
			created = true
			var req map[string]any
			require.NoError(t, json.Unmarshal(body, &req))
			assert.Equal(t, "Balance & Plans", req["name"])
			_ = json.NewEncoder(w).Encode(map[string]any{
				"data": map[string]any{"product": map[string]any{"id": "PROD_created00000000000001"}},
			})
		case "/v1/actions/onetime-product/publish-product":
			published = true
			var req map[string]any
			require.NoError(t, json.Unmarshal(body, &req))
			assert.Equal(t, "PROD_created00000000000001", req["id"])
			_ = json.NewEncoder(w).Encode(map[string]any{
				"data": map[string]any{"product": map[string]any{"id": "PROD_created00000000000001"}},
			})
		case "/v1/actions/checkout/create-session":
			var req map[string]any
			require.NoError(t, json.Unmarshal(body, &req))
			assert.Equal(t, "PROD_created00000000000001", req["productId"])
			_ = json.NewEncoder(w).Encode(map[string]any{
				"data": map[string]any{
					"sessionId":   "cs_prod_1",
					"checkoutUrl": "https://pancake.waffo.ai/checkout/cs_prod_1",
				},
			})
		default:
			t.Fatalf("unexpected path: %s", r.URL.Path)
		}
	}))
	defer srv.Close()

	prov, err := newWaffoWithHTTPClient("inst-1", map[string]string{
		"merchantId":  "MER_testmerchant0000000001",
		"storeId":     "STO_teststore0000000000001",
		"privateKey":  kp.pkcs8PEM,
		"apiBase":     srv.URL,
		"environment": "prod",
	}, srv.Client())
	require.NoError(t, err)

	_, err = prov.CreatePayment(context.Background(), payment.CreatePaymentRequest{
		OrderID: "sub2_prod_1", Amount: "20.00", PaymentType: payment.TypeWaffo,
	})
	require.NoError(t, err)
	assert.True(t, created)
	assert.True(t, published)
}

func TestWaffoQueryOrder_MerchantRefAndWaffoOrderID(t *testing.T) {
	t.Parallel()
	kp := generateWaffoTestKeyPair(t)

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		var gql struct {
			Query     string         `json:"query"`
			Variables map[string]any `json:"variables"`
		}
		require.NoError(t, json.Unmarshal(body, &gql))
		w.Header().Set("Content-Type", "application/json")

		if strings.Contains(gql.Query, "onetimeOrder(id:") {
			id := gql.Variables["id"].(string)
			switch id {
			case "ORD_paid_001":
				_ = json.NewEncoder(w).Encode(map[string]any{
					"data": map[string]any{
						"onetimeOrder": map[string]any{
							"id":       "ORD_paid_001",
							"status":   "completed",
							"currency": "USD",
							"priceSnapshot": map[string]any{
								"currency":  "USD",
								"subtotal":  "25.00",
								"taxAmount": "2.50",
								"total":     "27.50",
							},
							"payments": []map[string]any{
								{
									"id":     "PAY_001",
									"status": "succeeded",
									"snapshotAmountDetails": map[string]any{
										"currency": "USD",
										"subtotal": "25.00",
										"total":    "27.50",
									},
									"createdAt": "2026-12-09T05:00:00Z",
								},
							},
							"createdAt": "2026-12-09T04:59:00Z",
						},
					},
				})
			case "ORD_missing":
				_ = json.NewEncoder(w).Encode(map[string]any{
					"data": map[string]any{"onetimeOrder": nil},
				})
			}
			return
		}

		ref := gql.Variables["ref"].(string)
		switch ref {
		case "sub2_paid":
			_ = json.NewEncoder(w).Encode(map[string]any{
				"data": map[string]any{
					"payments": []map[string]any{
						{
							"id":                      "PAY_100",
							"orderId":                 "ORD_100",
							"status":                  "succeeded",
							"orderMerchantExternalId": "sub2_paid",
							"snapshotAmountDetails": map[string]any{
								"currency":  "USD",
								"subtotal":  "10.00",
								"taxAmount": "1.00",
								"total":     "11.00",
							},
							"onetimeOrder": map[string]any{
								"id":       "ORD_100",
								"status":   "completed",
								"currency": "USD",
							},
							"createdAt": "2026-12-09T06:00:00Z",
						},
					},
				},
			})
		case "sub2_pending":
			_ = json.NewEncoder(w).Encode(map[string]any{
				"data": map[string]any{"payments": []any{}},
			})
		case "sub2_failed":
			_ = json.NewEncoder(w).Encode(map[string]any{
				"data": map[string]any{
					"payments": []map[string]any{
						{
							"id":                      "PAY_fail",
							"orderId":                 "ORD_fail",
							"status":                  "failed",
							"orderMerchantExternalId": "sub2_failed",
						},
					},
				},
			})
		case "sub2_refunded":
			_ = json.NewEncoder(w).Encode(map[string]any{
				"data": map[string]any{
					"payments": []map[string]any{
						{
							"id":                      "PAY_ref",
							"orderId":                 "ORD_ref",
							"status":                  "refunded",
							"orderMerchantExternalId": "sub2_refunded",
						},
					},
				},
			})
		}
	}))
	defer srv.Close()

	prov, err := newWaffoWithHTTPClient("inst-1", map[string]string{
		"merchantId": "MER_testmerchant0000000001",
		"storeId":    "STO_teststore0000000000001",
		"privateKey": kp.pkcs8PEM,
		"apiBase":    srv.URL,
	}, srv.Client())
	require.NoError(t, err)

	// Paid via orderMerchantExternalId (verifies subtotal preferred over taxed total)
	res, err := prov.QueryOrder(context.Background(), "sub2_paid")
	require.NoError(t, err)
	assert.Equal(t, payment.ProviderStatusPaid, res.Status)
	assert.Equal(t, "ORD_100", res.TradeNo)
	assert.InDelta(t, 10.00, res.Amount, 0.0001)
	assert.Equal(t, "2026-12-09T06:00:00Z", res.PaidAt)
	assert.Equal(t, "STO_teststore0000000000001", res.Metadata["store_id"])
	assert.Equal(t, "USD", res.Metadata["currency"])
	assert.Equal(t, "ORD_100", res.Metadata["waffo_order_id"])
	assert.Equal(t, "PAY_100", res.Metadata["payment_id"])
	assert.Equal(t, "sub2_paid", res.Metadata["order_id"])

	// Paid via ORD_...
	res, err = prov.QueryOrder(context.Background(), "ORD_paid_001")
	require.NoError(t, err)
	assert.Equal(t, payment.ProviderStatusPaid, res.Status)
	assert.Equal(t, "ORD_paid_001", res.TradeNo)
	assert.InDelta(t, 25.00, res.Amount, 0.0001)

	// Missing ORD_ -> pending
	res, err = prov.QueryOrder(context.Background(), "ORD_missing")
	require.NoError(t, err)
	assert.Equal(t, payment.ProviderStatusPending, res.Status)

	// Empty payments -> pending
	res, err = prov.QueryOrder(context.Background(), "sub2_pending")
	require.NoError(t, err)
	assert.Equal(t, payment.ProviderStatusPending, res.Status)

	// Failed
	res, err = prov.QueryOrder(context.Background(), "sub2_failed")
	require.NoError(t, err)
	assert.Equal(t, payment.ProviderStatusFailed, res.Status)

	// Refunded
	res, err = prov.QueryOrder(context.Background(), "sub2_refunded")
	require.NoError(t, err)
	assert.Equal(t, payment.ProviderStatusRefunded, res.Status)
}

func TestWaffoVerifyNotification_SignatureReplayTaxSubtotalAndEnvironments(t *testing.T) {
	clientKP := generateWaffoTestKeyPair(t)
	webhookProdKP := generateWaffoTestKeyPair(t)
	webhookTestKP := generateWaffoTestKeyPair(t)

	fixedNow := time.Date(2026, 12, 9, 10, 0, 0, 0, time.UTC)

	newProv := func(extra map[string]string) *Waffo {
		cfg := map[string]string{
			"merchantId": "MER_testmerchant0000000001",
			"storeId":    "STO_teststore0000000000001",
			"privateKey": clientKP.pkcs8PEM,
		}
		for k, v := range extra {
			cfg[k] = v
		}
		p, err := NewWaffo("inst-1", cfg)
		require.NoError(t, err)
		p.now = func() time.Time { return fixedNow }
		return p
	}

	t.Run("custom key + taxed listPrice.subtotal preferred", func(t *testing.T) {
		p := newProv(map[string]string{"webhookPublicKey": webhookProdKP.spkiPEM})
		rawBody := `{
			"id":"evt_1","timestamp":"2026-12-09T09:59:50.000Z","eventType":"order.completed",
			"eventId":"PAY_xyz","storeId":"STO_teststore0000000000001","mode":"prod",
			"data":{
				"orderId":"ORD_abc123",
				"orderMerchantExternalId":"sub2_taxed_1",
				"currency":"USD",
				"chargedAmount":"21.80",
				"amount":"21.80",
				"listPrice":{"subtotal":"20.00","taxAmount":"1.80","total":"21.80"},
				"paymentId":"PAY_xyz"
			}
		}`
		sig := signWaffoWebhookPayload(t, webhookProdKP.priv, fixedNow.Add(-10*time.Second).UnixMilli(), rawBody)

		n, err := p.VerifyNotification(context.Background(), rawBody, map[string]string{"X-Waffo-Signature": sig})
		require.NoError(t, err)
		require.NotNil(t, n)
		assert.Equal(t, "sub2_taxed_1", n.OrderID)
		assert.Equal(t, "ORD_abc123", n.TradeNo)
		assert.InDelta(t, 20.00, n.Amount, 0.0001)
		assert.Equal(t, payment.NotificationStatusSuccess, n.Status)
		assert.Equal(t, "STO_teststore0000000000001", n.Metadata["store_id"])
		assert.Equal(t, "USD", n.Metadata["currency"])
	})

	t.Run("fallback to orderMetadata sub2api_order_id and chargedAmount", func(t *testing.T) {
		p := newProv(map[string]string{"webhookPublicKey": webhookProdKP.spkiRaw})
		rawBody := `{
			"id":"evt_2","timestamp":"2026-12-09T09:59:50.000Z","eventType":"order.completed",
			"eventId":"PAY_2","storeId":"STO_teststore0000000000001","mode":"prod",
			"data":{
				"orderId":"ORD_meta_2",
				"currency":"USD",
				"orderMetadata":{"sub2api_order_id":"sub2_from_meta"},
				"chargedAmount":"15.50"
			}
		}`
		sig := signWaffoWebhookPayload(t, webhookProdKP.priv, fixedNow.UnixMilli(), rawBody)

		n, err := p.VerifyNotification(context.Background(), rawBody, map[string]string{"x-waffo-signature": sig})
		require.NoError(t, err)
		require.NotNil(t, n)
		assert.Equal(t, "sub2_from_meta", n.OrderID)
		assert.InDelta(t, 15.50, n.Amount, 0.0001)
	})

	t.Run("non-order.completed event returns nil, nil", func(t *testing.T) {
		p := newProv(map[string]string{"webhookPublicKey": webhookProdKP.spkiPEM})
		rawBody := `{"id":"evt_3","eventType":"checkout.expired","eventId":"cs_1","storeId":"STO_teststore0000000000001","mode":"prod","data":{}}`
		sig := signWaffoWebhookPayload(t, webhookProdKP.priv, fixedNow.UnixMilli(), rawBody)

		n, err := p.VerifyNotification(context.Background(), rawBody, map[string]string{"x-waffo-signature": sig})
		require.NoError(t, err)
		assert.Nil(t, n)
	})

	t.Run("replay window rejects too old and too far future", func(t *testing.T) {
		p := newProv(map[string]string{"webhookPublicKey": webhookProdKP.spkiPEM})
		rawBody := `{"id":"evt_4","eventType":"order.completed","eventId":"PAY_4","storeId":"STO_teststore0000000000001","mode":"prod","data":{"orderId":"ORD_4","orderMerchantExternalId":"sub2_4","currency":"USD","amount":"10.00"}}`

		oldSig := signWaffoWebhookPayload(t, webhookProdKP.priv, fixedNow.Add(-46*time.Minute).UnixMilli(), rawBody)
		_, err := p.VerifyNotification(context.Background(), rawBody, map[string]string{"x-waffo-signature": oldSig})
		require.Error(t, err)
		assert.Contains(t, err.Error(), "tolerance")

		futureSig := signWaffoWebhookPayload(t, webhookProdKP.priv, fixedNow.Add(65*time.Second).UnixMilli(), rawBody)
		_, err = p.VerifyNotification(context.Background(), rawBody, map[string]string{"x-waffo-signature": futureSig})
		require.Error(t, err)
		assert.Contains(t, err.Error(), "tolerance")
	})

	t.Run("rejects storeId mismatch, mode mismatch, tampered body", func(t *testing.T) {
		p := newProv(map[string]string{"webhookPublicKey": webhookProdKP.spkiPEM, "environment": "prod"})

		wrongStore := `{"id":"evt_5","eventType":"order.completed","eventId":"PAY_5","storeId":"STO_other000000000000000000","mode":"prod","data":{"orderId":"ORD_5","orderMerchantExternalId":"sub2_5","currency":"USD","amount":"10.00"}}`
		sig := signWaffoWebhookPayload(t, webhookProdKP.priv, fixedNow.UnixMilli(), wrongStore)
		_, err := p.VerifyNotification(context.Background(), wrongStore, map[string]string{"x-waffo-signature": sig})
		require.Error(t, err)
		assert.Contains(t, err.Error(), "storeId mismatch")

		wrongMode := `{"id":"evt_6","eventType":"order.completed","eventId":"PAY_6","storeId":"STO_teststore0000000000001","mode":"test","data":{"orderId":"ORD_6","orderMerchantExternalId":"sub2_6","currency":"USD","amount":"10.00"}}`
		sig = signWaffoWebhookPayload(t, webhookProdKP.priv, fixedNow.UnixMilli(), wrongMode)
		_, err = p.VerifyNotification(context.Background(), wrongMode, map[string]string{"x-waffo-signature": sig})
		require.Error(t, err)
		assert.Contains(t, err.Error(), "mode mismatch")

		// Tampered body
		_, err = p.VerifyNotification(context.Background(), wrongMode+" ", map[string]string{"x-waffo-signature": sig})
		require.Error(t, err)
	})

	t.Run("env var prod/test/auto key resolution", func(t *testing.T) {
		t.Setenv(waffoEnvWebhookProdPublicKey, webhookProdKP.spkiPEM)
		t.Setenv(waffoEnvWebhookTestPublicKey, webhookTestKP.spkiPEM)

		rawBody := `{"id":"evt_7","eventType":"order.completed","eventId":"PAY_7","storeId":"STO_teststore0000000000001","mode":"test","data":{"orderId":"ORD_7","orderMerchantExternalId":"sub2_7","currency":"USD","amount":"9.99"}}`
		testSig := signWaffoWebhookPayload(t, webhookTestKP.priv, fixedNow.UnixMilli(), rawBody)

		// prod-only rejects test signature
		prodProv := newProv(map[string]string{"environment": "prod"})
		_, err := prodProv.VerifyNotification(context.Background(), rawBody, map[string]string{"x-waffo-signature": testSig})
		require.Error(t, err)

		// test-only accepts test signature
		testProv := newProv(map[string]string{"environment": "test"})
		n, err := testProv.VerifyNotification(context.Background(), rawBody, map[string]string{"x-waffo-signature": testSig})
		require.NoError(t, err)
		require.NotNil(t, n)
		assert.Equal(t, "sub2_7", n.OrderID)

		// auto tries prod then test and succeeds
		autoProv := newProv(map[string]string{"environment": "auto"})
		n, err = autoProv.VerifyNotification(context.Background(), rawBody, map[string]string{"x-waffo-signature": testSig})
		require.NoError(t, err)
		require.NotNil(t, n)
		assert.Equal(t, "sub2_7", n.OrderID)
	})
}

func TestWaffoConfirmNotification(t *testing.T) {
	t.Parallel()
	kp := generateWaffoTestKeyPair(t)

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		var gql struct {
			Variables map[string]any `json:"variables"`
		}
		require.NoError(t, json.Unmarshal(body, &gql))
		w.Header().Set("Content-Type", "application/json")
		switch gql.Variables["ref"] {
		case "sub2_ok":
			_ = json.NewEncoder(w).Encode(map[string]any{
				"data": map[string]any{
					"payments": []map[string]any{
						{
							"id":                      "PAY_ok",
							"orderId":                 "ORD_ok",
							"status":                  "succeeded",
							"orderMerchantExternalId": "sub2_ok",
							"snapshotAmountDetails":   map[string]any{"currency": "USD", "subtotal": "20.00", "total": "21.60"},
						},
					},
				},
			})
		case "sub2_unpaid":
			_ = json.NewEncoder(w).Encode(map[string]any{
				"data": map[string]any{"payments": []any{}},
			})
		}
	}))
	defer srv.Close()

	prov, err := newWaffoWithHTTPClient("inst-1", map[string]string{
		"merchantId": "MER_testmerchant0000000001",
		"storeId":    "STO_teststore0000000000001",
		"privateKey": kp.pkcs8PEM,
		"apiBase":    srv.URL,
	}, srv.Client())
	require.NoError(t, err)

	// Matching notification confirms cleanly
	n := &payment.PaymentNotification{
		OrderID: "sub2_ok", TradeNo: "ORD_ok", Amount: 20.00,
		Status: payment.NotificationStatusSuccess, Metadata: map[string]string{"currency": "USD"},
	}
	require.NoError(t, prov.ConfirmNotification(context.Background(), n))

	// Amount mismatch rejected
	badAmt := &payment.PaymentNotification{
		OrderID: "sub2_ok", TradeNo: "ORD_ok", Amount: 19.00,
		Status: payment.NotificationStatusSuccess, Metadata: map[string]string{"currency": "USD"},
	}
	require.Error(t, prov.ConfirmNotification(context.Background(), badAmt))

	// Unpaid rejected
	unpaid := &payment.PaymentNotification{
		OrderID: "sub2_unpaid", TradeNo: "ORD_unpaid", Amount: 20.00,
		Status: payment.NotificationStatusSuccess, Metadata: map[string]string{"currency": "USD"},
	}
	require.Error(t, prov.ConfirmNotification(context.Background(), unpaid))
}

func TestWaffoCancelPaymentAndRefund(t *testing.T) {
	t.Parallel()
	kp := generateWaffoTestKeyPair(t)
	var expireCalls atomic.Int32

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		require.Equal(t, "/v1/actions/checkout/session/expire", r.URL.Path)
		expireCalls.Add(1)
		body, _ := io.ReadAll(r.Body)
		var req map[string]any
		require.NoError(t, json.Unmarshal(body, &req))
		w.Header().Set("Content-Type", "application/json")
		switch req["checkoutSessionId"] {
		case "cs_active":
			_ = json.NewEncoder(w).Encode(map[string]any{
				"data": map[string]any{"sessionId": "cs_active", "status": "expired"},
			})
		case "cs_not_found":
			w.WriteHeader(http.StatusNotFound)
			_ = json.NewEncoder(w).Encode(map[string]any{
				"errors": []map[string]any{{"message": "SESSION_NOT_FOUND", "layer": "order"}},
			})
		case "cs_completed":
			w.WriteHeader(http.StatusConflict)
			_ = json.NewEncoder(w).Encode(map[string]any{
				"errors": []map[string]any{{"message": "SESSION_COMPLETED", "layer": "order"}},
			})
		}
	}))
	defer srv.Close()

	prov, err := newWaffoWithHTTPClient("inst-1", map[string]string{
		"merchantId": "MER_testmerchant0000000001",
		"storeId":    "STO_teststore0000000000001",
		"privateKey": kp.pkcs8PEM,
		"apiBase":    srv.URL,
	}, srv.Client())
	require.NoError(t, err)

	// Non-cs_ tradeNo is a no-op
	require.NoError(t, prov.CancelPayment(context.Background(), "ORD_already_order"))
	assert.Equal(t, int32(0), expireCalls.Load())

	// Active session expires cleanly
	require.NoError(t, prov.CancelPayment(context.Background(), "cs_active"))
	// Already expired / not found ignored gracefully
	require.NoError(t, prov.CancelPayment(context.Background(), "cs_not_found"))
	// Completed conflict surfaces error
	require.Error(t, prov.CancelPayment(context.Background(), "cs_completed"))

	// Refund returns clear manual-dashboard error
	_, err = prov.Refund(context.Background(), payment.RefundRequest{OrderID: "sub2_1", TradeNo: "ORD_1", Amount: "10.00"})
	require.Error(t, err)
	assert.Equal(t, "waffo pancake does not support automatic API refunds; process refunds in the Waffo Pancake dashboard", err.Error())
}

func TestWaffoCreatePaymentWithExternalProductID(t *testing.T) {
	t.Parallel()
	kp := generateWaffoTestKeyPair(t)
	var capturedBody map[string]any

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		require.Equal(t, "/v1/actions/checkout/create-session", r.URL.Path)
		body, err := io.ReadAll(r.Body)
		require.NoError(t, err)
		verifyWaffoIncomingRequestSignature(t, &kp.priv.PublicKey, r, body, "MER_testmerchant0000000001")
		require.NoError(t, json.Unmarshal(body, &capturedBody))

		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{
			"data": map[string]any{
				"sessionId":   "cs_sub_001",
				"checkoutUrl": "https://checkout.waffo.ai/s/cs_sub_001",
			},
		})
	}))
	defer srv.Close()

	prov, err := newWaffoWithHTTPClient("42", map[string]string{
		"merchantId": "MER_testmerchant0000000001",
		"storeId":    "STO_teststore0000000000001",
		"privateKey": kp.pkcs8PEM,
		"apiBase":    srv.URL,
	}, srv.Client())
	require.NoError(t, err)
	assert.Equal(t, "42", prov.WaffoInstanceID())
	assert.Equal(t, "STO_teststore0000000000001", prov.StoreID())

	resp, err := prov.CreatePayment(context.Background(), payment.CreatePaymentRequest{
		OrderID:           "sub2_waffo_sub_1",
		PaymentType:       payment.TypeWaffo,
		Amount:            "19.90",
		Subject:           "Pro Monthly",
		NotifyURL:         "https://openmo.dev/api/v1/payment/webhook/waffo",
		ReturnURL:         "https://openmo.dev/payment/result",
		ExternalProductID: "PRD_waffo_monthly_pro",
		Metadata: map[string]string{
			"sub2api_user_id":  "7",
			"sub2api_plan_id":  "11",
			"sub2api_group_id": "3",
		},
	})
	require.NoError(t, err)
	assert.Equal(t, "cs_sub_001", resp.TradeNo)
	assert.Equal(t, "https://checkout.waffo.ai/s/cs_sub_001", resp.PayURL)

	// Recurring product checkout uses ExternalProductID directly and omits one-time priceSnapshot
	assert.Equal(t, "PRD_waffo_monthly_pro", capturedBody["productId"])
	_, hasPriceSnapshot := capturedBody["priceSnapshot"]
	assert.False(t, hasPriceSnapshot, "priceSnapshot must be omitted when using a recurring subscription productId")
	assert.Equal(t, "sub2_waffo_sub_1", capturedBody["orderMerchantExternalId"])
	meta, ok := capturedBody["metadata"].(map[string]any)
	require.True(t, ok)
	assert.Equal(t, "sub2_waffo_sub_1", meta["sub2api_order_id"])
	assert.Equal(t, "7", meta["sub2api_user_id"])
	assert.Equal(t, "11", meta["sub2api_plan_id"])
	assert.Equal(t, "3", meta["sub2api_group_id"])
}

func TestWaffoIssueCustomerPortalURL(t *testing.T) {
	t.Parallel()
	kp := generateWaffoTestKeyPair(t)
	var capturedBody map[string]any
	returnPortalURL := "https://portal.waffo.ai/s/STO_teststore0000000000001"

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		require.Equal(t, "/v1/actions/auth/issue-session-token", r.URL.Path)
		body, err := io.ReadAll(r.Body)
		require.NoError(t, err)
		verifyWaffoIncomingRequestSignature(t, &kp.priv.PublicKey, r, body, "MER_testmerchant0000000001")
		require.NoError(t, json.Unmarshal(body, &capturedBody))
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{
			"data": map[string]any{
				"token":     "tok_abc+123/xyz",
				"expiresAt": time.Now().Add(15 * time.Minute).UTC().Format(time.RFC3339),
				"portalUrl": returnPortalURL,
			},
		})
	}))
	defer srv.Close()

	prov, err := newWaffoWithHTTPClient("42", map[string]string{
		"merchantId": "MER_testmerchant0000000001",
		"storeId":    "STO_teststore0000000000001",
		"privateKey": kp.pkcs8PEM,
		"apiBase":    srv.URL,
	}, srv.Client())
	require.NoError(t, err)

	portalURL, err := prov.IssueCustomerPortalURL(context.Background(), 99)
	require.NoError(t, err)
	assert.Equal(t, "STO_teststore0000000000001", capturedBody["storeId"])
	assert.Equal(t, "user_99", capturedBody["buyerIdentity"])
	assert.Equal(t, "portal", capturedBody["purpose"])
	_, hasProductID := capturedBody["productId"]
	assert.False(t, hasProductID, "portal token request must not include productId")
	assert.Equal(t, "https://portal.waffo.ai/s/STO_teststore0000000000001#token=tok_abc+123/xyz", portalURL)

	// Invalid userID rejected
	_, err = prov.IssueCustomerPortalURL(context.Background(), 0)
	require.Error(t, err)

	// Non-https portalUrl rejected
	returnPortalURL = "javascript:alert(1)"
	_, err = prov.IssueCustomerPortalURL(context.Background(), 99)
	require.Error(t, err)
}

func TestWaffoParseSubscriptionWebhook(t *testing.T) {
	t.Parallel()
	merchantKP := generateWaffoTestKeyPair(t)
	waffoKP := generateWaffoTestKeyPair(t)

	prov, err := newWaffoWithHTTPClient("77", map[string]string{
		"merchantId":       "MER_testmerchant0000000001",
		"storeId":          "STO_teststore0000000000001",
		"privateKey":       merchantKP.pkcs8PEM,
		"webhookPublicKey": waffoKP.spkiPEM,
		"environment":      "prod",
	}, http.DefaultClient)
	require.NoError(t, err)

	periodEnd := time.Date(2027, 2, 1, 0, 0, 0, 0, time.UTC)
	payload := map[string]any{
		"eventId":   "EVT_sub_1",
		"eventType": "subscription.payment_succeeded",
		"storeId":   "STO_teststore0000000000001",
		"mode":      "prod",
		"data": map[string]any{
			"subscriptionId":          "SUB_waffo_999",
			"orderId":                 "ORD_waffo_2",
			"paymentId":               "PAY_waffo_2",
			"productId":               "PRD_pro_monthly",
			"status":                  "active",
			"orderMerchantExternalId": "sub2_orig_1",
			"currentPeriodEnd":        periodEnd.Format(time.RFC3339),
			"planPrice": map[string]any{
				"amount":   "19.90",
				"currency": "USD",
			},
			"metadata": map[string]string{
				"sub2api_user_id":  "10",
				"sub2api_group_id": "20",
			},
		},
	}
	rawBytes, err := json.Marshal(payload)
	require.NoError(t, err)
	rawBody := string(rawBytes)
	sig := signWaffoWebhookPayload(t, waffoKP.priv, time.Now().UnixMilli(), rawBody)

	ev, err := prov.ParseSubscriptionWebhook(rawBody, map[string]string{"x-waffo-signature": sig})
	require.NoError(t, err)
	require.NotNil(t, ev)
	assert.Equal(t, "subscription.payment_succeeded", ev.EventType)
	assert.Equal(t, "SUB_waffo_999", ev.SubscriptionID)
	assert.Equal(t, "ORD_waffo_2", ev.OrderID)
	assert.Equal(t, "PAY_waffo_2", ev.PaymentID)
	assert.Equal(t, "PRD_pro_monthly", ev.ProductID)
	assert.Equal(t, "77", ev.InstanceID)
	assert.InDelta(t, 19.90, ev.Amount, 1e-6)
	assert.Equal(t, "USD", ev.Currency)
	require.NotNil(t, ev.CurrentPeriodEnd)
	assert.True(t, periodEnd.Equal(*ev.CurrentPeriodEnd))
	assert.Equal(t, "10", ev.Metadata["sub2api_user_id"])

	// Bad signature rejected
	_, err = prov.ParseSubscriptionWebhook(rawBody, map[string]string{"x-waffo-signature": "t=1,v1=bad"})
	require.Error(t, err)

	// Replayed timestamp (>45 min old) rejected
	oldSig := signWaffoWebhookPayload(t, waffoKP.priv, time.Now().Add(-60*time.Minute).UnixMilli(), rawBody)
	_, err = prov.ParseSubscriptionWebhook(rawBody, map[string]string{"x-waffo-signature": oldSig})
	require.Error(t, err)

	// Wrong storeId rejected
	payload["storeId"] = "STO_other_store"
	wrongStoreRaw, _ := json.Marshal(payload)
	wrongStoreSig := signWaffoWebhookPayload(t, waffoKP.priv, time.Now().UnixMilli(), string(wrongStoreRaw))
	_, err = prov.ParseSubscriptionWebhook(string(wrongStoreRaw), map[string]string{"x-waffo-signature": wrongStoreSig})
	require.Error(t, err)

	// Non-subscription event returns nil, nil
	payload["storeId"] = "STO_teststore0000000000001"
	payload["eventType"] = "order.completed"
	orderRaw, _ := json.Marshal(payload)
	orderSig := signWaffoWebhookPayload(t, waffoKP.priv, time.Now().UnixMilli(), string(orderRaw))
	ev, err = prov.ParseSubscriptionWebhook(string(orderRaw), map[string]string{"x-waffo-signature": orderSig})
	require.NoError(t, err)
	assert.Nil(t, ev)
}
