package service

import (
	"context"
	"crypto/hmac"
	"crypto/rand"
	"net/url"
	"strconv"
	"strings"
	"time"

	dbent "github.com/Wei-Shaw/sub2api/ent"
	"github.com/Wei-Shaw/sub2api/ent/paymentorder"
	"github.com/Wei-Shaw/sub2api/internal/payment"
	infraerrors "github.com/Wei-Shaw/sub2api/internal/pkg/errors"
)

const easyPayScanPath = "/api/v1/payment/public/easypay-scan"

// Derive the public API origin from the operator's callback configuration,
// never the request Host or the browser's return_url. Keep reverse proxy prefixes.
func easyPayScanURL(notifyURL string, orderID int64) (string, error) {
	u, err := url.Parse(strings.TrimSpace(notifyURL))
	if err != nil || u.Hostname() == "" || u.User != nil || (u.Scheme != "https" && u.Scheme != "http") {
		return "", infraerrors.ServiceUnavailable("PAYMENT_PROVIDER_MISCONFIGURED", "invalid EasyPay callback URL")
	}
	prefix, ok := strings.CutSuffix(strings.TrimRight(u.Path, "/"), "/api/v1/payment/webhook/easypay")
	if !ok {
		prefix = ""
	}
	// The QR and its signed PayURL are saved atomically on the same order.
	return (&url.URL{
		Scheme: u.Scheme, Host: u.Host, Path: prefix + easyPayScanPath,
		RawQuery: "q=" + strconv.FormatInt(orderID, 10) + "." + rand.Text(),
	}).String(), nil
}

// EasyPayScanForm contains only the original payment request, never merchant keys.
type EasyPayScanForm struct {
	Action string
	Fields url.Values
}

// ResolveEasyPayScan is read-only. A scan must not create a second order, call
// fulfillment, or forward any scanner-added query parameters to EasyPay.
func (s *PaymentService) ResolveEasyPayScan(ctx context.Context, ticket string) (*EasyPayScanForm, error) {
	if s == nil || s.entClient == nil || len(ticket) > 128 {
		return nil, nil
	}
	id, token, ok := strings.Cut(ticket, ".")
	orderID, err := strconv.ParseInt(id, 10, 64)
	if !ok || err != nil || orderID <= 0 || len(token) < 26 {
		return nil, nil
	}
	order, err := s.entClient.PaymentOrder.Query().Where(
		paymentorder.IDEQ(orderID), paymentorder.ProviderKeyEQ(payment.TypeEasyPay),
		paymentorder.StatusEQ(OrderStatusPending), paymentorder.ExpiresAtGT(time.Now()),
	).Only(ctx)
	if dbent.IsNotFound(err) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	if order.ProviderSnapshot["payment_mode"] != "popup" || order.QrCode == nil || order.PayURL == nil {
		return nil, nil
	}
	qr, err := url.Parse(*order.QrCode)
	if err != nil || !strings.HasSuffix(qr.Path, easyPayScanPath) || !hmac.Equal([]byte(qr.Query().Get("q")), []byte(ticket)) {
		return nil, nil
	}
	target, err := url.Parse(*order.PayURL)
	if err != nil || (target.Scheme != "https" && target.Scheme != "http") || target.Hostname() == "" ||
		target.User != nil || target.Fragment != "" || !strings.HasSuffix(target.Path, "/submit.php") {
		return nil, nil
	}
	fields, err := url.ParseQuery(target.RawQuery)
	if err != nil || fields.Get("out_trade_no") != order.OutTradeNo || fields.Get("sign_type") != "MD5" ||
		fields.Get("sign") == "" || fields.Get("pid") != order.ProviderSnapshot["merchant_id"] {
		return nil, nil
	}
	target.RawQuery = ""
	return &EasyPayScanForm{Action: target.String(), Fields: fields}, nil
}
