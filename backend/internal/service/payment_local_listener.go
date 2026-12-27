package service

import (
	"context"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"errors"
	"log/slog"
	"strconv"
	"strings"
	"sync"
	"time"

	cp "github.com/Wei-Shaw/sub2api/internal/cryptopay"
	"github.com/Wei-Shaw/sub2api/internal/payment"
	"github.com/lib/pq"
)

func normalizeChainTx(raw string) string {
	trimmed := strings.TrimSpace(raw)
	if strings.HasPrefix(trimmed, "0x") || strings.HasPrefix(trimmed, "0X") {
		trimmed = trimmed[2:]
	}
	if len(trimmed) != 64 {
		return ""
	}
	if _, err := hex.DecodeString(trimmed); err != nil {
		return ""
	}
	return strings.ToLower(trimmed)
}

// The payment job owns this goroutine but a slow chain cannot delay normal
// gateway reconciliation. Database constraints remain authoritative if two
// workers overlap during failover.
func (s *PaymentOrderExpiryService) runLocalUSDT() {
	defer s.wg.Done()
	timer := time.NewTicker(localScanInterval)
	defer timer.Stop()
	for {
		ctx, cancel := context.WithTimeout(context.Background(), 35*time.Second)
		release, ok := tryAcquireSingletonLeaderLock(ctx, s.lockCache, s.db, "payment:local-usdt", s.instanceID, time.Minute)
		if ok {
			s.paymentSvc.pollLocalUSDT(ctx)
			release()
		}
		cancel()
		select {
		case <-timer.C:
		case <-s.stopCh:
			return
		}
	}
}

type localNetworkScan struct {
	chain, address, secret string
	revision               int64
}

func (s *PaymentService) pollLocalUSDT(ctx context.Context) {
	store := s.localUSDT
	if store == nil || store.db == nil {
		return
	}
	rows, err := store.db.QueryContext(ctx, `SELECT chain,address,node_secret,revision FROM bepusdt_local_networks n
 WHERE (enabled AND (checked_at IS NULL OR checked_at<now()-interval '55 seconds'))
 OR EXISTS(SELECT 1 FROM bepusdt_local_invoices i WHERE i.chain=n.chain AND watching)`)
	if err != nil {
		slog.Warn("USDT listener configuration unavailable")
		return
	}
	var networks []localNetworkScan
	for rows.Next() {
		var n localNetworkScan
		if err = rows.Scan(&n.chain, &n.address, &n.secret, &n.revision); err != nil {
			break
		}
		networks = append(networks, n)
	}
	_ = rows.Close()
	if err != nil || rows.Err() != nil {
		return
	}
	var group sync.WaitGroup
	for _, n := range networks {
		group.Add(1)
		go func() {
			defer group.Done()
			scanCtx, cancel := context.WithTimeout(ctx, 20*time.Second)
			defer cancel()
			if err := store.scanNetwork(scanCtx, n); err != nil {
				// Transport errors may contain node credentials. Only log the chain.
				slog.Warn("USDT listener will retry without advancing the cursor", "chain", n.chain)
				_, _ = store.db.ExecContext(ctx, `UPDATE bepusdt_local_networks SET healthy=false,checked_at=now() WHERE chain=$1 AND revision=$2`, n.chain, n.revision)
			}
		}()
	}
	group.Wait()
	// A crash after the proof transaction or during fulfillment must be
	// recoverable even when there are no further orders on that network.
	pending, err := store.db.QueryContext(ctx, `SELECT o.id FROM payment_orders o JOIN bepusdt_receipts r ON r.order_id=o.id
 WHERE o.payment_type=$1 AND (o.status='PAID' OR (o.status='RECHARGING' AND o.updated_at<$2))
 ORDER BY o.id LIMIT 50`, payment.TypeBEpusdtLocal, time.Now().Add(-paymentFulfillmentLeaseDuration))
	if err != nil {
		return
	}
	var ids []int64
	for pending.Next() {
		var id int64
		if pending.Scan(&id) == nil {
			ids = append(ids, id)
		}
	}
	_ = pending.Close()
	for _, id := range ids {
		if ctx.Err() != nil {
			return
		}
		if err := s.executeFulfillment(ctx, id); err != nil {
			slog.Warn("USDT order requires fulfillment review", "order_id", id)
		}
	}
}

func (store *localUSDTStore) scanNetwork(ctx context.Context, n localNetworkScan) error {
	node, err := store.node(n.chain, n.address, n.secret)
	if err != nil {
		return err
	}
	rows, err := store.db.QueryContext(ctx, `SELECT i.order_id,i.micros,i.next_block,o.created_at
 FROM bepusdt_local_invoices i JOIN payment_orders o ON o.id=i.order_id
 WHERE i.chain=$1 AND i.address=$2 AND i.watching`, n.chain, n.address)
	if err != nil {
		return err
	}
	var from int64
	var since time.Time
	var ids []int64
	wanted := map[int64]bool{}
	for rows.Next() {
		var id, amount, next int64
		var start time.Time
		if err = rows.Scan(&id, &amount, &next, &start); err != nil {
			break
		}
		if from == 0 || next < from {
			from = next
		}
		if since.IsZero() || start.Before(since) {
			since = start
		}
		ids = append(ids, id)
		wanted[amount] = true
	}
	_ = rows.Close()
	if err != nil {
		return err
	}
	if err = rows.Err(); err != nil {
		return err
	}
	batch, err := node.Scan(ctx, from, since, wanted)
	if err != nil {
		return err
	}
	return store.persistScan(ctx, n, ids, batch)
}

func (store *localUSDTStore) persistScan(ctx context.Context, n localNetworkScan, ids []int64, b cp.CheckoutBatch) error {
	tx, err := store.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()
	// A replaced endpoint must not settle anything after its revision is revoked.
	result, err := tx.ExecContext(ctx, `UPDATE bepusdt_local_networks SET checked_at=now(),healthy=true,last_height=$3
 WHERE chain=$1 AND revision=$2 AND address=$4`, n.chain, n.revision, b.Head, n.address)
	if err != nil {
		return err
	}
	if count, err := result.RowsAffected(); err != nil || count != 1 {
		return errors.New("USDT configuration changed during scan")
	}
	if len(ids) > 0 && b.Through > 0 {
		for _, transfer := range b.Transfers {
			if err = bindLocalTransfer(ctx, tx, n, ids, transfer); err != nil {
				return err
			}
		}
		// Only advance invoices that were present when this query began. TRON
		// uses a time-based index and repeats the open interval to tolerate lag.
		_, err = tx.ExecContext(ctx, `UPDATE bepusdt_local_invoices i SET
   next_block=CASE WHEN i.chain='tron' THEN i.next_block ELSE greatest(i.next_block,$2::bigint+1) END,
   watching=(CASE WHEN o.status='CANCELLED' THEN least(o.updated_at,o.expires_at) ELSE o.expires_at END)>$3
   FROM payment_orders o WHERE o.id=i.order_id AND i.order_id=ANY($1) AND i.watching AND i.chain=$4 AND i.address=$5`,
			pq.Array(ids), b.Through, b.ThroughTime, n.chain, n.address)
		if err != nil {
			return err
		}
	}
	return tx.Commit()
}

func bindLocalTransfer(ctx context.Context, tx *sql.Tx, n localNetworkScan, ids []int64, t cp.CheckoutTransfer) error {
	hash := normalizeChainTx(t.TxID)
	if len(hash) != 64 || t.Micros <= 0 || t.Block <= 0 || t.Time.IsZero() {
		return errors.New("invalid USDT receipt")
	}
	var id int64
	// Never bind an event predating issuance or mined after cancellation/expiry.
	// Lock the order while checking cancellation, with a second predicate on
	// amount so an altered fiat quote cannot receive the original invoice.
	err := tx.QueryRowContext(ctx, `SELECT o.id FROM payment_orders o JOIN bepusdt_local_invoices i ON i.order_id=o.id
 WHERE o.id=ANY($1) AND i.chain=$2 AND i.address=$3 AND i.micros=$4 AND i.watching AND i.next_block<=$5
 AND o.payment_type=$6 AND o.provider_key=$6 AND o.status IN ('PENDING','EXPIRED','CANCELLED')
 AND o.created_at<=$7 AND o.expires_at>$7 AND (o.status<>'CANCELLED' OR o.updated_at>$7)
 AND o.pay_amount*100 = i.micros/10000 AND $7<=now()+interval '30 seconds'
 FOR UPDATE OF o,i`, pq.Array(ids), n.chain, n.address, t.Micros, t.Block, payment.TypeBEpusdtLocal, t.Time).Scan(&id)
	if errors.Is(err, sql.ErrNoRows) {
		return nil
	}
	if err != nil {
		return err
	}
	res, err := tx.ExecContext(ctx, `INSERT INTO bepusdt_receipts(order_id,tx_id) VALUES($1,$2) ON CONFLICT DO NOTHING`, id, hash)
	if err != nil {
		return err
	}
	count, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if count == 0 {
		slog.Warn("USDT transaction already bound, review required", "order_id", id, "chain", n.chain)
		return nil
	}
	if _, err = tx.ExecContext(ctx, `UPDATE payment_orders SET status='PAID',paid_at=now(),payment_trade_no=$2,updated_at=now() WHERE id=$1`, id, hash); err != nil {
		return err
	}
	if _, err = tx.ExecContext(ctx, `UPDATE bepusdt_local_invoices SET watching=false,block_number=$2,block_time=$3 WHERE order_id=$1`, id, t.Block, t.Time); err != nil {
		return err
	}
	detail, _ := json.Marshal(map[string]any{"chain": n.chain, "micros": t.Micros, "tradeNo": hash, "block": t.Block, "block_time": t.Time})
	_, err = tx.ExecContext(ctx, `INSERT INTO payment_audit_logs(order_id,action,operator,detail,created_at) VALUES($1,'ORDER_PAID',$2,$3,now())`, strconv.FormatInt(id, 10), payment.TypeBEpusdtLocal, string(detail))
	return err
}
