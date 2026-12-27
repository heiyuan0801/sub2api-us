package service

import (
	"context"
	"crypto/rand"
	"fmt"
	"math"
	"math/big"
	"strconv"
	"time"

	dbent "github.com/Wei-Shaw/sub2api/ent"
	"github.com/Wei-Shaw/sub2api/internal/payment"
	infra "github.com/Wei-Shaw/sub2api/internal/pkg/errors"
)

// Public, immutable payment instructions. Never include node configuration.
type LocalUSDTInvoice struct {
	Chain   string `json:"chain"`
	Address string `json:"address"`
	Amount  string `json:"amount"`
}

func OrderUSDTInvoice(o *dbent.PaymentOrder) *LocalUSDTInvoice {
	if o == nil || o.PaymentType != payment.TypeBEpusdtLocal {
		return nil
	}
	inv := &LocalUSDTInvoice{
		Chain:   psSnapshotStringValue(o.ProviderSnapshot["usdt_chain"]),
		Address: psSnapshotStringValue(o.ProviderSnapshot["usdt_address"]),
		Amount:  psSnapshotStringValue(o.ProviderSnapshot["usdt_amount"]),
	}
	if inv.Chain == "" || inv.Address == "" || inv.Amount == "" {
		return nil
	}
	return inv
}

func formatMicroUSDT(micros int64) string {
	return fmt.Sprintf("%d.%06d", micros/1_000_000, micros%1_000_000)
}

// Each payable amount is a whole USD-cent quote plus a nonzero identifying
// fraction of one cent. A quoted amount, even with fees, never rounds into
// another invoice's range. Match integer micro-USDT only.
func reserveLocalInvoice(ctx context.Context, c *dbent.Client, o *dbent.PaymentOrder, chain string) (*dbent.PaymentOrder, error) {
	cents, err := payment.AmountToMinorUnit(strconv.FormatFloat(o.PayAmount, 'f', 2, 64), "USD")
	if err != nil || cents <= 0 || cents > math.MaxInt64/10000-1 {
		return nil, infra.BadRequest("INVALID_AMOUNT", "Invalid USDT payment amount")
	}
	if _, err = c.ExecContext(ctx, localUSDTLock, chain); err != nil {
		return nil, err
	}
	// The per-chain lock serializes the read and write across nodes. A cancelled
	// invoice cannot be reassigned to another user during the cooldown.
	offset, err := rand.Int(rand.Reader, big.NewInt(9999))
	if err != nil {
		return nil, err
	}
	rows, err := c.QueryContext(ctx, `WITH network AS (
 SELECT address,last_height FROM bepusdt_local_networks WHERE chain=$1 AND enabled AND healthy
 AND last_height>0 AND checked_at>now()-interval '3 minutes'
 ), slots AS (
 SELECT $2::bigint+1+((i+$3::bigint)%9999) AS micros FROM generate_series(0,9998) i
 )
 INSERT INTO bepusdt_local_invoices(order_id,chain,address,micros,next_block,hold_until)
 SELECT $4,$1,n.address,s.micros,n.last_height+1,$5::timestamptz+interval '24 hours'
 FROM network n CROSS JOIN slots s
 WHERE NOT EXISTS (SELECT 1 FROM bepusdt_local_invoices i WHERE i.chain=$1 AND i.address=n.address
 AND i.micros=s.micros AND (i.watching OR i.hold_until>now()))
 LIMIT 1 RETURNING address,micros`, chain, cents*10000, offset.Int64(), o.ID, o.ExpiresAt)
	if err != nil {
		return nil, err
	}
	var address string
	var micros int64
	if !rows.Next() {
		_ = rows.Close()
		if err := rows.Err(); err != nil {
			return nil, err
		}
		return nil, infra.ServiceUnavailable("USDT_UNAVAILABLE", "This USDT network has no available payment slots")
	}
	err = rows.Scan(&address, &micros)
	closeErr := rows.Close()
	if err != nil {
		return nil, err
	}
	if closeErr != nil {
		return nil, closeErr
	}
	if o.ProviderSnapshot == nil {
		o.ProviderSnapshot = map[string]any{}
	}
	o.ProviderSnapshot["usdt_chain"] = chain
	o.ProviderSnapshot["usdt_address"] = address
	o.ProviderSnapshot["usdt_amount"] = formatMicroUSDT(micros)
	return c.PaymentOrder.UpdateOneID(o.ID).SetProviderSnapshot(o.ProviderSnapshot).SetQrCode(address).Save(ctx)
}

func localOrderResponse(o *dbent.PaymentOrder, req CreateOrderRequest, sel *payment.InstanceSelection) *CreateOrderResponse {
	invoice := OrderUSDTInvoice(o)
	result := buildCreateOrderResponse(o, req, o.PayAmount, sel, &payment.CreatePaymentResponse{QRCode: invoice.Address, Currency: "USD"}, payment.CreatePaymentResultOrderCreated)
	result.USDTInvoice = invoice
	return result
}

const localScanInterval = 15 * time.Second
