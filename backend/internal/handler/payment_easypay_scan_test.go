//go:build unit

package handler

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"

	"github.com/Wei-Shaw/sub2api/internal/payment"
	"github.com/Wei-Shaw/sub2api/internal/payment/provider"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
	"golang.org/x/net/html"
)

func TestEasyPayScanFormPreservesSignedFields(t *testing.T) {
	p, err := provider.NewEasyPay("12", map[string]string{
		"pid": " 1000 ", "pkey": "test-merchant-key\n", "cidAlipay": " 12 ",
		"paymentMode": "popup", "apiBase": "https://gateway.example.test/pay/",
		"notifyUrl": "https://shop.example.test/api/v1/payment/webhook/easypay",
		"returnUrl": "https://shop.example.test/payment/result",
	})
	require.NoError(t, err)
	result, err := p.CreatePayment(t.Context(), payment.CreatePaymentRequest{
		OrderID: "TEST-42", Amount: "12.50", PaymentType: payment.TypeAlipay,
		Subject:   "充值\r\nA+B & 50% \"套餐\" <VIP>",
		ReturnURL: "https://shop.example.test/payment/result?order_id=42&resume_token=ab-c_d&status=success",
	})
	require.NoError(t, err)
	u, err := url.Parse(result.PayURL)
	require.NoError(t, err)
	fields := u.Query()
	// Fixed V1 interoperability vector using the raw UTF-8 values.
	require.Equal(t, "83823179889373aac29e40cc50552fa8", fields.Get("sign"))
	u.RawQuery = ""
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = httptest.NewRequest(http.MethodGet, "/?from=alipay&money=0.01&sign=extra", nil)
	renderEasyPayScan(c, &service.EasyPayScanForm{Action: u.String(), Fields: fields})
	require.Equal(t, http.StatusOK, w.Code)
	require.NotContains(t, w.Body.String(), "test-merchant-key")
	require.NotContains(t, w.Body.String(), "<VIP>")
	require.Contains(t, w.Body.String(), `method="post" action="https://gateway.example.test/pay/submit.php"`)
	got := url.Values{}
	z := html.NewTokenizer(bytes.NewReader(w.Body.Bytes()))
	for {
		kind := z.Next()
		if kind == html.ErrorToken {
			break
		}
		if kind != html.StartTagToken {
			continue
		}
		tag := z.Token()
		attrs := map[string]string{}
		for _, a := range tag.Attr {
			attrs[a.Key] = a.Val
		}
		switch tag.Data {
		case "input":
			got.Add(attrs["name"], attrs["value"])
		case "script":
			require.NotEmpty(t, attrs["nonce"])
			require.Contains(t, w.Header().Get("Content-Security-Policy"), "'nonce-"+attrs["nonce"]+"'")
		}
	}
	require.Equal(t, fields, got)
}
