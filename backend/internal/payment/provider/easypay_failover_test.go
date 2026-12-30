package provider

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"

	"github.com/Wei-Shaw/sub2api/internal/payment"
	"github.com/stretchr/testify/require"
)

func TestEasyPayConfigOptionalValidation(t *testing.T) {
	baseCfg := func(extra map[string]string) map[string]string {
		cfg := map[string]string{
			"pid":       "1130",
			"pkey":      "secret-key",
			"apiBase":   "https://api.keyingpay.org/",
			"notifyUrl": "https://openmo.dev/api/v1/payment/webhook/easypay",
			"returnUrl": "https://openmo.dev/payment/result",
		}
		for k, v := range extra {
			cfg[k] = v
		}
		return cfg
	}

	t.Run("accepts valid backupApiBase and usdToCnyRate", func(t *testing.T) {
		ep, err := NewEasyPay("inst-1", baseCfg(map[string]string{
			"backupApiBase": "https://api.keyingpay.vip/mapi.php",
			"usdToCnyRate":  "7.25",
		}))
		require.NoError(t, err)
		require.Equal(t, []string{"https://api.keyingpay.org", "https://api.keyingpay.vip"}, ep.apiBases())
	})

	t.Run("deduplicates identical backupApiBase", func(t *testing.T) {
		ep, err := NewEasyPay("inst-1", baseCfg(map[string]string{
			"backupApiBase": "https://api.keyingpay.org/",
		}))
		require.NoError(t, err)
		require.Equal(t, []string{"https://api.keyingpay.org"}, ep.apiBases())
	})

	t.Run("rejects invalid backupApiBase", func(t *testing.T) {
		_, err := NewEasyPay("inst-1", baseCfg(map[string]string{
			"backupApiBase": "not-a-url",
		}))
		require.Error(t, err)
	})

	t.Run("validates usdToCnyRate bounds and precision", func(t *testing.T) {
		rate, err := ParseEasyPayUSDToCNYRate("")
		require.NoError(t, err)
		require.Equal(t, 0.0, rate)

		rate, err = ParseEasyPayUSDToCNYRate("0")
		require.NoError(t, err)
		require.Equal(t, 0.0, rate)

		rate, err = ParseEasyPayUSDToCNYRate("7.251234")
		require.NoError(t, err)
		require.Equal(t, 7.251234, rate)

		for _, bad := range []string{"-1", "abc", "1001", "7.1234567", "NaN", "Inf"} {
			_, err := ParseEasyPayUSDToCNYRate(bad)
			require.Error(t, err, "rate %q should fail", bad)
		}
	})
}

func TestEasyPayCreatePaymentFailoverToBackup(t *testing.T) {
	var primaryHits atomic.Int32
	primary := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		primaryHits.Add(1)
		w.WriteHeader(http.StatusBadGateway)
		_, _ = w.Write([]byte("<html>502 Bad Gateway</html>"))
	}))
	defer primary.Close()

	var backupHits atomic.Int32
	backup := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		backupHits.Add(1)
		require.Equal(t, "/mapi.php", r.URL.Path)
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{
			"code":     1,
			"trade_no": "KP20261230001",
			"qrcode":   "/qr/KP20261230001",
		})
	}))
	defer backup.Close()

	ep, err := NewEasyPay("inst-1", map[string]string{
		"pid":           "1130",
		"pkey":          "secret-key",
		"apiBase":       primary.URL,
		"backupApiBase": backup.URL,
		"notifyUrl":     "https://openmo.dev/api/v1/payment/webhook/easypay",
		"returnUrl":     "https://openmo.dev/payment/result",
		"paymentMode":   "qrcode",
	})
	require.NoError(t, err)

	resp, err := ep.CreatePayment(context.Background(), payment.CreatePaymentRequest{
		OrderID:     "ORD-1001",
		Amount:      "72.00",
		PaymentType: payment.TypeAlipay,
		Subject:     "OpenMo 10.00 USD",
		ClientIP:    "1.2.3.4",
	})
	require.NoError(t, err)
	require.Equal(t, int32(1), primaryHits.Load())
	require.Equal(t, int32(1), backupHits.Load())
	require.Equal(t, "KP20261230001", resp.TradeNo)
	require.Equal(t, backup.URL+"/qr/KP20261230001", resp.QRCode)
}

func TestEasyPayCreatePaymentDoesNotFailoverOnBusinessError(t *testing.T) {
	var backupHits atomic.Int32
	primary := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{
			"code": -1,
			"msg":  "签名校验失败",
		})
	}))
	defer primary.Close()

	backup := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		backupHits.Add(1)
		w.WriteHeader(http.StatusOK)
	}))
	defer backup.Close()

	ep, err := NewEasyPay("inst-1", map[string]string{
		"pid":           "1130",
		"pkey":          "secret-key",
		"apiBase":       primary.URL,
		"backupApiBase": backup.URL,
		"notifyUrl":     "https://openmo.dev/api/v1/payment/webhook/easypay",
		"returnUrl":     "https://openmo.dev/payment/result",
	})
	require.NoError(t, err)

	_, err = ep.CreatePayment(context.Background(), payment.CreatePaymentRequest{
		OrderID:     "ORD-1002",
		Amount:      "72.00",
		PaymentType: payment.TypeAlipay,
		Subject:     "OpenMo 10.00 USD",
	})
	require.Error(t, err)
	require.Contains(t, err.Error(), "签名校验失败")
	require.Equal(t, int32(0), backupHits.Load())
}

func TestEasyPayQueryAndRefundFailoverToBackup(t *testing.T) {
	primary := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusServiceUnavailable)
		_, _ = w.Write([]byte("<html>503 Unavailable</html>"))
	}))
	defer primary.Close()

	backup := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch r.URL.Query().Get("act") {
		case "order":
			_ = json.NewEncoder(w).Encode(map[string]any{
				"code":         1,
				"out_trade_no": "ORD-2001",
				"trade_no":     "KP20261230002",
				"status":       1,
				"money":        "72.00",
			})
		case "refund":
			_ = json.NewEncoder(w).Encode(map[string]any{
				"code": 1,
				"msg":  "退款成功",
			})
		default:
			w.WriteHeader(http.StatusBadRequest)
		}
	}))
	defer backup.Close()

	ep, err := NewEasyPay("inst-1", map[string]string{
		"pid":               "1130",
		"pkey":              "secret-key",
		"apiBase":           primary.URL,
		"backupApiBase":     backup.URL,
		"notifyUrl":         "https://openmo.dev/api/v1/payment/webhook/easypay",
		"returnUrl":         "https://openmo.dev/payment/result",
		"refundSuccessCode": "1",
	})
	require.NoError(t, err)

	qResp, err := ep.QueryOrder(context.Background(), "ORD-2001")
	require.NoError(t, err)
	require.Equal(t, payment.ProviderStatusPaid, qResp.Status)
	require.Equal(t, 72.0, qResp.Amount)
	require.Equal(t, "KP20261230002", qResp.TradeNo)

	rResp, err := ep.Refund(context.Background(), payment.RefundRequest{
		OrderID: "ORD-2001",
		TradeNo: "KP20261230002",
		Amount:  "36.00",
	})
	require.NoError(t, err)
	require.Equal(t, payment.ProviderStatusSuccess, rResp.Status)
}
