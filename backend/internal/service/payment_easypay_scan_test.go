//go:build unit

package service

import (
	"net/url"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/payment"
	"github.com/stretchr/testify/require"
)

func TestEasyPayScanHostedOrder(t *testing.T) {
	ctx := t.Context()
	client := newPaymentOrderLifecycleTestClient(t)
	svc := &PaymentService{entClient: client, resumeService: NewPaymentResumeService([]byte("local-checkout-test"))}
	user, err := client.User.Create().SetEmail("scan@example.test").SetPasswordHash("hash").SetUsername("scan").Save(ctx)
	require.NoError(t, err)
	sel := &payment.InstanceSelection{
		InstanceID: "12", ProviderKey: payment.TypeEasyPay, PaymentMode: "popup",
		Config: map[string]string{
			"apiBase": "https://gateway.example.test/pay/", "pid": " 1000 ", "pkey": " test-only-key\n",
			"paymentMode": "popup", "notifyUrl": "https://api.example.test/sub/api/v1/payment/webhook/easypay",
			"returnUrl": "https://shop.example.test/payment/result",
		},
	}
	for _, method := range []string{payment.TypeAlipay, payment.TypeWxpay} {
		t.Run(method, func(t *testing.T) {
			req := CreateOrderRequest{
				PaymentType: method, SrcHost: "shop.example.test", ReturnURL: sel.Config["returnUrl"],
				UserID: user.ID, Amount: 10, OrderType: payment.OrderTypeBalance,
			}
			order, err := client.PaymentOrder.Create().
				SetUserID(user.ID).SetUserEmail(user.Email).SetUserName(user.Username).
				SetAmount(10).SetPayAmount(10).SetRechargeCode("RC-" + method).
				SetOutTradeNo("scan-" + method).SetPaymentType(method).SetPaymentTradeNo("").
				SetOrderType(payment.OrderTypeBalance).SetStatus(OrderStatusPending).
				SetExpiresAt(time.Now().Add(time.Hour)).SetClientIP("127.0.0.1").SetSrcHost(req.SrcHost).
				SetProviderSnapshot(buildPaymentOrderProviderSnapshot(sel, req)).Save(ctx)
			require.NoError(t, err)
			res, err := svc.invokeProvider(ctx, order, req, &PaymentConfig{ProductNamePrefix: "充值 A+B & 50%"}, 10, "10.00", 10, nil, sel)
			require.NoError(t, err)
			require.Equal(t, "qrcode", res.PaymentMode)
			require.NotEmpty(t, res.ResumeToken)
			require.Less(t, len(res.QRCode), 112)
			require.NotContains(t, res.QRCode, "sign")
			require.NotContains(t, res.QRCode, res.ResumeToken)
			qr, err := url.Parse(res.QRCode)
			require.NoError(t, err)
			require.Equal(t, "api.example.test", qr.Host)
			require.Equal(t, "/sub"+easyPayScanPath, qr.Path)
			ticket := qr.Query().Get("q")
			require.NotEmpty(t, ticket)
			original, err := url.Parse(res.PayURL)
			require.NoError(t, err)
			for range 2 {
				form, err := svc.ResolveEasyPayScan(ctx, ticket)
				require.NoError(t, err)
				require.NotNil(t, form)
				require.Equal(t, "https://gateway.example.test/pay/submit.php", form.Action)
				require.Equal(t, original.Query(), form.Fields)
				require.Contains(t, form.Fields.Get("name"), "充值 A+B & 50%")
				require.Contains(t, form.Fields.Get("return_url"), res.ResumeToken)
				require.Equal(t, "1000", form.Fields.Get("pid"))
				require.Equal(t, method, form.Fields.Get("type"))
				require.NotContains(t, form.Fields.Encode(), "test-only-key")
			}

			reject := func(q string) {
				t.Helper()
				form, err := svc.ResolveEasyPayScan(ctx, q)
				require.NoError(t, err)
				require.Nil(t, form)
			}
			reject("")
			reject(strconv.FormatInt(order.ID, 10) + "." + strings.Repeat("0", 26))
			reject("9999." + strings.SplitN(ticket, ".", 2)[1])
			for _, state := range []string{OrderStatusCancelled, OrderStatusPaid, OrderStatusCompleted} {
				require.NoError(t, client.PaymentOrder.UpdateOneID(order.ID).SetStatus(state).Exec(ctx))
				reject(ticket)
			}
			require.NoError(t, client.PaymentOrder.UpdateOneID(order.ID).SetStatus(OrderStatusPending).
				SetExpiresAt(time.Now().Add(-time.Minute)).Exec(ctx))
			reject(ticket)
		})
	}
}
