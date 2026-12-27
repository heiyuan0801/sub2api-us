//go:build unit

package service

import (
	"context"
	"database/sql"
	"encoding/base64"
	"encoding/json"
	"errors"
	"strings"
	"testing"
	"time"

	"entgo.io/ent/dialect"
	entsql "entgo.io/ent/dialect/sql"
	"github.com/DATA-DOG/go-sqlmock"
	dbent "github.com/Wei-Shaw/sub2api/ent"
	cp "github.com/Wei-Shaw/sub2api/internal/cryptopay"
	"github.com/Wei-Shaw/sub2api/internal/payment"
	infraerrors "github.com/Wei-Shaw/sub2api/internal/pkg/errors"
	"github.com/stretchr/testify/require"
)

type stubSecretEncryptor struct{}

func (stubSecretEncryptor) Encrypt(plaintext string) (string, error) {
	return "enc:" + base64.StdEncoding.EncodeToString([]byte(plaintext)), nil
}

func (stubSecretEncryptor) Decrypt(ciphertext string) (string, error) {
	trimmed, ok := strings.CutPrefix(ciphertext, "enc:")
	if !ok {
		return "", errors.New("invalid ciphertext")
	}
	raw, err := base64.StdEncoding.DecodeString(trimmed)
	if err != nil {
		return "", err
	}
	return string(raw), nil
}

type stubUSDTReader func(context.Context, int64, time.Time, map[int64]bool) (cp.CheckoutBatch, error)

func (f stubUSDTReader) Scan(ctx context.Context, from int64, since time.Time, wanted map[int64]bool) (cp.CheckoutBatch, error) {
	return f(ctx, from, since, wanted)
}

func TestNormalizeChainTx(t *testing.T) {
	hex64 := strings.Repeat("aB", 32)
	require.Equal(t, strings.ToLower(hex64), normalizeChainTx("  0x"+hex64+"  "))
	require.Equal(t, strings.ToLower(hex64), normalizeChainTx("0X"+hex64))
	require.Equal(t, strings.ToLower(hex64), normalizeChainTx(hex64))
	require.Empty(t, normalizeChainTx(""))
	require.Empty(t, normalizeChainTx("0x1234"))
	require.Empty(t, normalizeChainTx(strings.Repeat("z", 64)))
}

func TestOrderUSDTInvoiceAndMicroFormat(t *testing.T) {
	require.Equal(t, "2.250001", formatMicroUSDT(2_250_001))
	require.Equal(t, "0.010099", formatMicroUSDT(10_099))
	require.Equal(t, "100.009999", formatMicroUSDT(100_009_999))

	require.Nil(t, OrderUSDTInvoice(nil))
	require.Nil(t, OrderUSDTInvoice(&dbent.PaymentOrder{PaymentType: payment.TypeBEpusdt}))
	require.Nil(t, OrderUSDTInvoice(&dbent.PaymentOrder{
		PaymentType:      payment.TypeBEpusdtLocal,
		ProviderSnapshot: map[string]any{"usdt_chain": "polygon"},
	}))

	order := &dbent.PaymentOrder{
		ID:          42,
		OutTradeNo:  "sub2_test_local",
		Amount:      2.25,
		PayAmount:   2.25,
		PaymentType: payment.TypeBEpusdtLocal,
		Status:      OrderStatusPending,
		ExpiresAt:   time.Now().Add(30 * time.Minute),
		ProviderSnapshot: map[string]any{
			"usdt_chain":   "polygon",
			"usdt_address": "0x1111111111111111111111111111111111111111",
			"usdt_amount":  "2.251234",
		},
	}
	inv := OrderUSDTInvoice(order)
	require.NotNil(t, inv)
	require.Equal(t, "polygon", inv.Chain)
	require.Equal(t, "0x1111111111111111111111111111111111111111", inv.Address)
	require.Equal(t, "2.251234", inv.Amount)

	resp := localOrderResponse(order, CreateOrderRequest{PaymentType: payment.TypeBEpusdtLocal}, &payment.InstanceSelection{
		ProviderKey: payment.TypeBEpusdtLocal,
		PaymentMode: "qrcode",
	})
	require.Equal(t, "USD", resp.Currency)
	require.Equal(t, "qrcode", resp.PaymentMode)
	require.Equal(t, inv.Address, resp.QRCode)
	require.Empty(t, resp.PayURL)
	require.Equal(t, inv, resp.USDTInvoice)
}

func TestLocalUSDTReportAndAddMethod(t *testing.T) {
	db, mock, err := sqlmock.New()
	require.NoError(t, err)
	defer func() { _ = db.Close() }()

	now := time.Now().UTC()
	mock.ExpectQuery(`SELECT chain,enabled,address,revision,last_height,checked_at`).
		WillReturnRows(sqlmock.NewRows([]string{"chain", "enabled", "address", "revision", "last_height", "checked_at", "healthy", "watching"}).
			AddRow("polygon", true, "0x1111111111111111111111111111111111111111", int64(2), int64(500), now, true, 3))

	svc := &PaymentService{localUSDT: newLocalUSDTStore(db, stubSecretEncryptor{})}
	report, err := svc.LocalUSDTReport(t.Context())
	require.NoError(t, err)
	require.True(t, report.Ready)
	require.Len(t, report.Networks, 7)

	var poly LocalUSDTStatus
	for _, n := range report.Networks {
		if n.Chain == "polygon" {
			poly = n
		}
	}
	require.True(t, poly.Enabled)
	require.True(t, poly.Healthy)
	require.Equal(t, int64(500), poly.LastHeight)
	require.Equal(t, 3, poly.Watching)
	require.Equal(t, 5, poly.Confirmations)

	// AddLocalUSDTMethod strips any impersonating method and injects healthy networks.
	mock.ExpectQuery(`SELECT chain FROM bepusdt_local_networks WHERE enabled AND healthy`).
		WillReturnRows(sqlmock.NewRows([]string{"chain"}).AddRow("polygon").AddRow("tron"))
	limits := &MethodLimitsResponse{
		Methods: map[string]MethodLimits{
			payment.TypeBEpusdtLocal: {PaymentType: payment.TypeBEpusdtLocal, Currency: "CNY", SingleMin: 999},
		},
	}
	svc.AddLocalUSDTMethod(t.Context(), limits)
	got, ok := limits.Methods[payment.TypeBEpusdtLocal]
	require.True(t, ok)
	require.Equal(t, "USD", got.Currency)
	require.Equal(t, 0.01, got.SingleMin)
	require.Equal(t, []string{"polygon", "tron"}, got.Networks)
	require.NoError(t, mock.ExpectationsWereMet())
}

func TestSaveLocalUSDTValidationEncryptionAndInFlightGuard(t *testing.T) {
	db, mock, err := sqlmock.New()
	require.NoError(t, err)
	defer func() { _ = db.Close() }()

	// Missing encryption key -> USDT_KEY_REQUIRED
	noKeySvc := &PaymentService{localUSDT: newLocalUSDTStore(db, nil)}
	err = noKeySvc.SaveLocalUSDT(t.Context(), 1, LocalUSDTSettings{Chain: "polygon", Address: "0x1111111111111111111111111111111111111111"})
	var appErr *infraerrors.ApplicationError
	require.ErrorAs(t, err, &appErr)
	require.Equal(t, "USDT_KEY_REQUIRED", appErr.Reason)

	store := newLocalUSDTStore(db, stubSecretEncryptor{})
	var probeErr error
	store.reader = func(chain, address, endpoint, apiKey string) (usdtReader, error) {
		if _, err := cp.NewCheckoutNode(chain, address, endpoint, apiKey); err != nil {
			return nil, err
		}
		return stubUSDTReader(func(context.Context, int64, time.Time, map[int64]bool) (cp.CheckoutBatch, error) {
			if probeErr != nil {
				return cp.CheckoutBatch{}, probeErr
			}
			return cp.CheckoutBatch{Head: 12345}, nil
		}), nil
	}
	svc := &PaymentService{localUSDT: store}

	// Bad address -> USDT_BAD_ADDRESS
	err = svc.SaveLocalUSDT(t.Context(), 1, LocalUSDTSettings{Chain: "polygon", Address: "not-an-address"})
	require.ErrorAs(t, err, &appErr)
	require.Equal(t, "USDT_BAD_ADDRESS", appErr.Reason)

	// Revision mismatch -> USDT_CONFIG_CHANGED
	mock.ExpectQuery(`SELECT revision,address,node_secret,last_height FROM bepusdt_local_networks`).
		WithArgs("polygon").
		WillReturnRows(sqlmock.NewRows([]string{"revision", "address", "node_secret", "last_height"}).
			AddRow(int64(2), "0x1111111111111111111111111111111111111111", "enc:abc", int64(100)))
	err = svc.SaveLocalUSDT(t.Context(), 1, LocalUSDTSettings{Chain: "polygon", Address: "0x1111111111111111111111111111111111111111", Revision: 1})
	require.ErrorAs(t, err, &appErr)
	require.Equal(t, "USDT_CONFIG_CHANGED", appErr.Reason)

	// Probe fails -> USDT_PROBE_FAILED, never writes DB
	probeErr = errors.New("rpc down")
	mock.ExpectQuery(`SELECT revision,address,node_secret,last_height FROM bepusdt_local_networks`).
		WithArgs("polygon").
		WillReturnError(sql.ErrNoRows)
	err = svc.SaveLocalUSDT(t.Context(), 1, LocalUSDTSettings{
		Chain: "polygon", Address: "0x1111111111111111111111111111111111111111",
		Endpoint: "https://rpc.example.org/secret-token", Enabled: true, Revision: 0,
	})
	require.ErrorAs(t, err, &appErr)
	require.Equal(t, "USDT_PROBE_FAILED", appErr.Reason)
	require.NotContains(t, err.Error(), "secret-token")

	// In-flight address swap blocked -> USDT_IN_FLIGHT
	probeErr = nil
	mock.ExpectQuery(`SELECT revision,address,node_secret,last_height FROM bepusdt_local_networks`).
		WithArgs("polygon").
		WillReturnError(sql.ErrNoRows)
	mock.ExpectBegin()
	mock.ExpectExec(`SELECT pg_advisory_xact_lock`).WithArgs("polygon").WillReturnResult(sqlmock.NewResult(0, 0))
	mock.ExpectQuery(`SELECT EXISTS\(SELECT 1 FROM bepusdt_local_invoices`).
		WithArgs("polygon", "0x1111111111111111111111111111111111111111").
		WillReturnRows(sqlmock.NewRows([]string{"exists"}).AddRow(true))
	mock.ExpectRollback()
	err = svc.SaveLocalUSDT(t.Context(), 1, LocalUSDTSettings{
		Chain: "polygon", Address: "0x1111111111111111111111111111111111111111",
		Endpoint: "https://rpc.example.org/secret-token", Enabled: true, Revision: 0,
	})
	require.ErrorAs(t, err, &appErr)
	require.Equal(t, "USDT_IN_FLIGHT", appErr.Reason)

	// Happy path save encrypts secret, skips absent direct-deposit tables, commits config + audit log.
	mock.ExpectQuery(`SELECT revision,address,node_secret,last_height FROM bepusdt_local_networks`).
		WithArgs("polygon").
		WillReturnError(sql.ErrNoRows)
	mock.ExpectBegin()
	mock.ExpectExec(`SELECT pg_advisory_xact_lock`).WithArgs("polygon").WillReturnResult(sqlmock.NewResult(0, 0))
	mock.ExpectQuery(`SELECT EXISTS\(SELECT 1 FROM bepusdt_local_invoices`).
		WithArgs("polygon", "0x1111111111111111111111111111111111111111").
		WillReturnRows(sqlmock.NewRows([]string{"exists"}).AddRow(false))
	for _, tbl := range []string{"deposit_addresses", "crypto_address_pool", "crypto_shared_orders"} {
		mock.ExpectQuery(`SELECT to_regclass`).WithArgs(tbl).WillReturnRows(sqlmock.NewRows([]string{"reg"}).AddRow(nil))
	}
	expectedPlain, _ := json.Marshal(localNodeSecret{Chain: "polygon", Endpoint: "https://rpc.example.org/secret-token", APIKey: ""})
	expectedEnc, _ := (stubSecretEncryptor{}).Encrypt(string(expectedPlain))
	mock.ExpectExec(`INSERT INTO bepusdt_local_networks`).
		WithArgs("polygon", "0x1111111111111111111111111111111111111111", true, expectedEnc, int64(7), int64(0), int64(12345), true).
		WillReturnResult(sqlmock.NewResult(1, 1))
	mock.ExpectExec(`INSERT INTO bepusdt_local_config_log`).
		WithArgs("polygon", int64(1), "0x1111111111111111111111111111111111111111", true, true, int64(7)).
		WillReturnResult(sqlmock.NewResult(1, 1))
	mock.ExpectCommit()

	require.NoError(t, svc.SaveLocalUSDT(t.Context(), 7, LocalUSDTSettings{
		Chain: "polygon", Address: "0x1111111111111111111111111111111111111111",
		Endpoint: "https://rpc.example.org/secret-token", Enabled: true, Revision: 0,
	}))
	require.NotContains(t, expectedEnc, "secret-token")
	require.NoError(t, mock.ExpectationsWereMet())
}

func TestReserveLocalInvoiceUniqueAmountAndNoSlot(t *testing.T) {
	db, mock, err := sqlmock.New()
	require.NoError(t, err)
	defer func() { _ = db.Close() }()

	client := dbent.NewClient(dbent.Driver(entsql.OpenDB(dialect.Postgres, db)))
	expires := time.Now().Add(30 * time.Minute).UTC()

	// Invalid amount rejected before touching DB.
	_, err = reserveLocalInvoice(t.Context(), client, &dbent.PaymentOrder{ID: 1, PayAmount: 0}, "polygon")
	var appErr *infraerrors.ApplicationError
	require.ErrorAs(t, err, &appErr)
	require.Equal(t, "INVALID_AMOUNT", appErr.Reason)

	// No available slot -> USDT_UNAVAILABLE.
	mock.ExpectExec(`SELECT pg_advisory_xact_lock`).WithArgs("polygon").WillReturnResult(sqlmock.NewResult(0, 0))
	mock.ExpectQuery(`WITH network AS`).
		WithArgs("polygon", int64(2250000), sqlmock.AnyArg(), int64(9), expires).
		WillReturnRows(sqlmock.NewRows([]string{"address", "micros"}))
	_, err = reserveLocalInvoice(t.Context(), client, &dbent.PaymentOrder{
		ID: 9, PayAmount: 2.25, ExpiresAt: expires, ProviderSnapshot: map[string]any{},
	}, "polygon")
	require.ErrorAs(t, err, &appErr)
	require.Equal(t, "USDT_UNAVAILABLE", appErr.Reason)

	// Slot reserved -> updates snapshot and qr_code.
	mock.ExpectExec(`SELECT pg_advisory_xact_lock`).WithArgs("polygon").WillReturnResult(sqlmock.NewResult(0, 0))
	mock.ExpectQuery(`WITH network AS`).
		WithArgs("polygon", int64(2250000), sqlmock.AnyArg(), int64(10), expires).
		WillReturnRows(sqlmock.NewRows([]string{"address", "micros"}).
			AddRow("0x1111111111111111111111111111111111111111", int64(2251234)))
	mock.ExpectBegin()
	mock.ExpectExec(`UPDATE "payment_orders"`).WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectQuery(`SELECT .* FROM "payment_orders"`).WillReturnRows(
		sqlmock.NewRows([]string{"id", "payment_type", "provider_snapshot", "qr_code"}).
			AddRow(int64(10), payment.TypeBEpusdtLocal, `{"usdt_address":"0x1111111111111111111111111111111111111111","usdt_amount":"2.251234","usdt_chain":"polygon"}`, "0x1111111111111111111111111111111111111111"),
	)
	mock.ExpectCommit()

	updated, err := reserveLocalInvoice(t.Context(), client, &dbent.PaymentOrder{
		ID: 10, PayAmount: 2.25, ExpiresAt: expires, ProviderSnapshot: map[string]any{},
	}, "polygon")
	require.NoError(t, err)
	inv := OrderUSDTInvoice(updated)
	require.NotNil(t, inv)
	require.Equal(t, "polygon", inv.Chain)
	require.Equal(t, "2.251234", inv.Amount)
	require.Equal(t, "0x1111111111111111111111111111111111111111", inv.Address)
	require.NoError(t, mock.ExpectationsWereMet())
}

func TestPersistScanAndBindLocalTransferDedupesTxID(t *testing.T) {
	db, mock, err := sqlmock.New()
	require.NoError(t, err)
	defer func() { _ = db.Close() }()

	store := newLocalUSDTStore(db, stubSecretEncryptor{})
	scan := localNetworkScan{
		chain:    "polygon",
		address:  "0x1111111111111111111111111111111111111111",
		revision: 3,
	}
	now := time.Now().UTC()
	txHash := strings.Repeat("ab", 32)
	batch := cp.CheckoutBatch{
		Head:        200,
		Through:     195,
		ThroughTime: now,
		Transfers: []cp.CheckoutTransfer{
			// First time: binds receipt & marks order PAID.
			{TxID: "0x" + strings.ToUpper(txHash), Micros: 2250001, Block: 190, Time: now},
			// Duplicate TxID: INSERT ON CONFLICT DO NOTHING returns 0 rows affected -> ignored cleanly.
			{TxID: txHash, Micros: 2250002, Block: 191, Time: now},
		},
	}

	mock.ExpectBegin()
	mock.ExpectExec(`UPDATE bepusdt_local_networks SET checked_at=now\(\),healthy=true,last_height=\$3`).
		WithArgs("polygon", int64(3), int64(200), scan.address).
		WillReturnResult(sqlmock.NewResult(0, 1))

	// First transfer matches order 101 and binds receipt.
	mock.ExpectQuery(`SELECT o\.id FROM payment_orders o JOIN bepusdt_local_invoices i`).
		WithArgs(sqlmock.AnyArg(), "polygon", scan.address, int64(2250001), int64(190), payment.TypeBEpusdtLocal, now).
		WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow(int64(101)))
	mock.ExpectExec(`INSERT INTO bepusdt_receipts`).
		WithArgs(int64(101), txHash).
		WillReturnResult(sqlmock.NewResult(1, 1))
	mock.ExpectExec(`UPDATE payment_orders SET status='PAID'`).
		WithArgs(int64(101), txHash).
		WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectExec(`UPDATE bepusdt_local_invoices SET watching=false`).
		WithArgs(int64(101), int64(190), now).
		WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectExec(`INSERT INTO payment_audit_logs`).
		WithArgs("101", payment.TypeBEpusdtLocal, sqlmock.AnyArg()).
		WillReturnResult(sqlmock.NewResult(1, 1))

	// Second transfer with duplicate TxID hits ON CONFLICT DO NOTHING -> 0 rows affected, no order update.
	mock.ExpectQuery(`SELECT o\.id FROM payment_orders o JOIN bepusdt_local_invoices i`).
		WithArgs(sqlmock.AnyArg(), "polygon", scan.address, int64(2250002), int64(191), payment.TypeBEpusdtLocal, now).
		WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow(int64(102)))
	mock.ExpectExec(`INSERT INTO bepusdt_receipts`).
		WithArgs(int64(102), txHash).
		WillReturnResult(sqlmock.NewResult(0, 0))

	// Advance cursor for scanned batch.
	mock.ExpectExec(`UPDATE bepusdt_local_invoices i SET`).
		WithArgs(sqlmock.AnyArg(), int64(195), now, "polygon", scan.address).
		WillReturnResult(sqlmock.NewResult(0, 2))
	mock.ExpectCommit()

	require.NoError(t, store.persistScan(t.Context(), scan, []int64{101, 102}, batch))
	require.NoError(t, mock.ExpectationsWereMet())
}

func TestLocalUSDTBlocksWebhooksPublicVerifyAndUpstreamPoll(t *testing.T) {
	ctx := t.Context()
	client := newPaymentOrderLifecycleTestClient(t)
	svc := &PaymentService{entClient: client}
	user, err := client.User.Create().SetEmail("local@example.test").SetPasswordHash("hash").SetUsername("local").Save(ctx)
	require.NoError(t, err)
	order, err := client.PaymentOrder.Create().
		SetUserID(user.ID).SetUserEmail(user.Email).SetUserName(user.Username).
		SetAmount(5).SetPayAmount(5).SetRechargeCode("RC-LOCAL").
		SetOutTradeNo("sub2_local_guard").SetPaymentType(payment.TypeBEpusdtLocal).SetPaymentTradeNo("").
		SetOrderType(payment.OrderTypeBalance).SetStatus(OrderStatusPending).
		SetExpiresAt(time.Now().Add(time.Hour)).SetClientIP("127.0.0.1").SetSrcHost("shop.example.test").
		SetProviderKey(payment.TypeBEpusdtLocal).Save(ctx)
	require.NoError(t, err)

	// Webhooks must be rejected.
	err = svc.HandlePaymentNotification(ctx, &payment.PaymentNotification{
		OrderID: order.OutTradeNo,
		Amount:  order.PayAmount,
		Status:  payment.NotificationStatusSuccess,
	}, payment.TypeBEpusdtLocal)
	require.Error(t, err)
	require.Contains(t, err.Error(), "does not accept webhooks")

	// checkPaidWithOptions must be a no-op (never queries external gateway).
	require.Empty(t, svc.checkPaidWithOptions(ctx, order, checkPaidOptions{cancelIfUnpaid: true}))

	// VerifyOrderPublic must hide local USDT orders as NOT_FOUND.
	_, err = svc.VerifyOrderPublic(ctx, order.OutTradeNo)
	require.Error(t, err)
}
