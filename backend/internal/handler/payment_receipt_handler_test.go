//go:build unit

package handler

import (
	"context"
	"database/sql"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strconv"
	"testing"
	"time"

	dbent "github.com/Wei-Shaw/sub2api/ent"
	"github.com/Wei-Shaw/sub2api/ent/enttest"
	"github.com/Wei-Shaw/sub2api/internal/payment"
	middleware2 "github.com/Wei-Shaw/sub2api/internal/server/middleware"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"

	"entgo.io/ent/dialect"
	entsql "entgo.io/ent/dialect/sql"
	_ "modernc.org/sqlite"
)

func TestPaymentHandlerGetOrderReceipt(t *testing.T) {
	t.Parallel()
	gin.SetMode(gin.TestMode)

	db, err := sql.Open("sqlite", "file:payment_handler_receipt_test?mode=memory&cache=shared")
	require.NoError(t, err)
	t.Cleanup(func() { _ = db.Close() })
	_, err = db.Exec("PRAGMA foreign_keys = ON")
	require.NoError(t, err)

	drv := entsql.OpenDB(dialect.SQLite, db)
	client := enttest.NewClient(t, enttest.WithOptions(dbent.Driver(drv)))
	t.Cleanup(func() { _ = client.Close() })

	ctx := context.Background()
	user, err := client.User.Create().
		SetEmail("receipt-handler@example.com").
		SetPasswordHash("hash").
		SetUsername("receipt_user").
		Save(ctx)
	require.NoError(t, err)

	paidAt := time.Date(2026, 6, 1, 10, 0, 0, 0, time.UTC)
	order, err := client.PaymentOrder.Create().
		SetUserID(user.ID).
		SetUserEmail(user.Email).
		SetUserName(user.Username).
		SetAmount(25).
		SetPayAmount(25).
		SetFeeRate(0).
		SetRechargeCode("REC-HANDLER-1").
		SetOutTradeNo("sub2_20260601RECEIPT1").
		SetPaymentType(payment.TypeStripe).
		SetPaymentTradeNo("pi_handler_1").
		SetOrderType(payment.OrderTypeBalance).
		SetStatus(service.OrderStatusCompleted).
		SetPaidAt(paidAt).
		SetExpiresAt(paidAt.Add(time.Hour)).
		SetClientIP("127.0.0.1").
		SetSrcHost("api.example.com").
		SetProviderSnapshot(map[string]any{"currency": "USD"}).
		Save(ctx)
	require.NoError(t, err)

	paymentSvc := service.NewPaymentService(client, payment.NewRegistry(), nil, nil, nil, nil, nil, nil, nil)
	h := NewPaymentHandler(paymentSvc, nil)

	t.Run("returns 401 when unauthenticated", func(t *testing.T) {
		rec := httptest.NewRecorder()
		c, _ := gin.CreateTestContext(rec)
		c.Params = gin.Params{{Key: "id", Value: strconv.FormatInt(order.ID, 10)}}
		c.Request = httptest.NewRequest(http.MethodGet, "/api/v1/payment/orders/1/receipt", nil)
		h.GetOrderReceipt(c)
		require.Equal(t, http.StatusUnauthorized, rec.Code)
	})

	t.Run("returns 403 for another user", func(t *testing.T) {
		rec := httptest.NewRecorder()
		c, _ := gin.CreateTestContext(rec)
		c.Set(string(middleware2.ContextKeyUser), middleware2.AuthSubject{UserID: user.ID + 999})
		c.Params = gin.Params{{Key: "id", Value: strconv.FormatInt(order.ID, 10)}}
		c.Request = httptest.NewRequest(http.MethodGet, "/api/v1/payment/orders/1/receipt", nil)
		h.GetOrderReceipt(c)
		require.Equal(t, http.StatusForbidden, rec.Code)
	})

	t.Run("returns 200 with structured receipt and no-store header", func(t *testing.T) {
		rec := httptest.NewRecorder()
		c, _ := gin.CreateTestContext(rec)
		c.Set(string(middleware2.ContextKeyUser), middleware2.AuthSubject{UserID: user.ID})
		c.Params = gin.Params{{Key: "id", Value: strconv.FormatInt(order.ID, 10)}}
		c.Request = httptest.NewRequest(http.MethodGet, "/api/v1/payment/orders/1/receipt", nil)
		h.GetOrderReceipt(c)
		require.Equal(t, http.StatusOK, rec.Code)
		require.Equal(t, "no-store", rec.Header().Get("Cache-Control"))

		var payload struct {
			Code int                  `json:"code"`
			Data service.OrderReceipt `json:"data"`
		}
		require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &payload))
		require.Equal(t, 0, payload.Code)
		require.Equal(t, "Payment Receipt", payload.Data.DocumentTitle)
		require.Equal(t, order.ID, payload.Data.OrderID)
		require.Equal(t, "USD", payload.Data.Currency)
		require.Equal(t, 25.0, payload.Data.PayAmount)
		require.Equal(t, 25.0, payload.Data.CreditAmount)
		require.Equal(t, "receipt_user", payload.Data.Buyer.Name)
		require.Equal(t, "receipt-handler@example.com", payload.Data.Buyer.Email)
	})
}
