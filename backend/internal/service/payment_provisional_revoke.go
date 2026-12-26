package service

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"strconv"
	"strings"
	"time"

	dbent "github.com/Wei-Shaw/sub2api/ent"
)

// ProvisionalDepositRevocation identifies one instant (0-confirmation) crypto
// deposit credit that the chain invalidated and that must be clawed back.
type ProvisionalDepositRevocation struct {
	Chain        string
	TxHash       string
	LogIndex     int
	RevokeReason string
}

// ProvisionalRevocationResult reports what a revocation attempt did.
type ProvisionalRevocationResult struct {
	Revoked           bool
	UserID            int64
	Amount            float64
	BalanceAfter      float64
	BalanceAfterKnown bool
	Negative          bool
	LedgerID          int64
}

const (
	auditDepositProvisionalRevoked = "DEPOSIT_PROVISIONAL_REVOKED"
	provisionalRevokeLedgerNotes   = "链上充值未最终确认已回滚"
)

func provisionalRevokeSourceRef(depositID int64, chain, txHash string, logIndex int) string {
	return fmt.Sprintf("crypto_deposit:%d:%s:%s:%d", depositID, chain, txHash, logIndex)
}

func provisionalRevokeSyntheticCode(sourceRef string) string {
	sum := sha256.Sum256([]byte(sourceRef))
	return "crvk-" + hex.EncodeToString(sum[:12])
}

// RevokeProvisionalDepositCredit atomically marks a provisional deposit revoked,
// deducts the frozen credited amount from the user's balance (allowing negative
// balance if already spent), writes a synthetic negative redeem_codes ledger
// entry and payment audit log, and invalidates balance/auth caches.
func (s *PaymentService) RevokeProvisionalDepositCredit(ctx context.Context, in ProvisionalDepositRevocation) (*ProvisionalRevocationResult, error) {
	if s == nil || s.entClient == nil {
		return nil, errors.New("provisional revocation: payment service is unavailable")
	}
	txHash := strings.ToLower(strings.TrimSpace(in.TxHash))
	chain := strings.TrimSpace(in.Chain)
	if chain == "" || txHash == "" || in.LogIndex < 0 {
		return nil, errors.New("provisional revocation: invalid deposit identity")
	}
	reason := strings.TrimSpace(in.RevokeReason)
	if reason == "" {
		reason = "reorg"
	}

	tx, err := s.entClient.Tx(ctx)
	if err != nil {
		return nil, fmt.Errorf("provisional revocation: begin transaction: %w", err)
	}
	committed := false
	defer func() {
		if committed {
			return
		}
		if rollbackErr := tx.Rollback(); rollbackErr != nil && !errors.Is(rollbackErr, sql.ErrTxDone) {
			slog.Warn("[cryptopay] provisional revocation rollback failed", "error", rollbackErr)
		}
	}()
	txCtx := dbent.NewTxContext(ctx, tx)
	client := tx.Client()

	claim, err := client.ExecContext(txCtx, `UPDATE deposit_transactions
		    SET status = 'reverted', revoked_at = CURRENT_TIMESTAMP, revoke_reason = $4
		  WHERE chain = $1 AND tx_hash = $2 AND log_index = $3
		    AND revoked_at IS NULL AND provisional AND status IN ('credited', 'reverted')`,
		chain, txHash, in.LogIndex, reason)
	if err != nil {
		return nil, fmt.Errorf("provisional revocation: claim deposit: %w", err)
	}
	claimed, err := claim.RowsAffected()
	if err != nil {
		return nil, fmt.Errorf("provisional revocation: claim result: %w", err)
	}
	if claimed == 0 {
		if err := tx.Rollback(); err != nil && !errors.Is(err, sql.ErrTxDone) {
			return nil, fmt.Errorf("provisional revocation: rollback no-op: %w", err)
		}
		committed = true
		return &ProvisionalRevocationResult{Revoked: false}, nil
	}

	var depositID, orderID, userID sql.NullInt64
	var amount sql.NullFloat64
	infoRows, err := client.QueryContext(txCtx, `SELECT d.id, d.order_id, o.user_id, o.amount
		  FROM deposit_transactions d
		  LEFT JOIN payment_orders o ON o.id = d.order_id
		 WHERE d.chain = $1 AND d.tx_hash = $2 AND d.log_index = $3`,
		chain, txHash, in.LogIndex)
	if err != nil {
		return nil, fmt.Errorf("provisional revocation: read credited order: %w", err)
	}
	if infoRows.Next() {
		err = infoRows.Scan(&depositID, &orderID, &userID, &amount)
	}
	if scanErr := infoRows.Err(); err == nil {
		err = scanErr
	}
	if closeErr := infoRows.Close(); err == nil {
		err = closeErr
	}
	if err != nil {
		return nil, fmt.Errorf("provisional revocation: read credited order: %w", err)
	}
	if !orderID.Valid || !userID.Valid || !amount.Valid || amount.Float64 <= 0 {
		if err := tx.Rollback(); err != nil && !errors.Is(err, sql.ErrTxDone) {
			return nil, fmt.Errorf("provisional revocation: rollback unlinked: %w", err)
		}
		committed = true
		slog.Error("[cryptopay] provisional credit has no frozen order; manual reconciliation required",
			"chain", chain, "tx", txHash, "log_index", in.LogIndex)
		return &ProvisionalRevocationResult{Revoked: false}, nil
	}

	deduct, err := client.ExecContext(txCtx, `UPDATE users
		    SET balance = balance - $1, updated_at = CURRENT_TIMESTAMP
		  WHERE id = $2 AND deleted_at IS NULL`, amount.Float64, userID.Int64)
	if err != nil {
		return nil, fmt.Errorf("provisional revocation: deduct balance: %w", err)
	}
	deducted, err := deduct.RowsAffected()
	if err != nil {
		return nil, fmt.Errorf("provisional revocation: deduct result: %w", err)
	}

	result := &ProvisionalRevocationResult{Revoked: true, UserID: userID.Int64, Amount: amount.Float64}
	if deducted > 0 {
		var balance float64
		balanceRows, err := client.QueryContext(txCtx, `SELECT balance FROM users WHERE id = $1`, userID.Int64)
		if err != nil {
			return nil, fmt.Errorf("provisional revocation: read balance: %w", err)
		}
		if balanceRows.Next() {
			err = balanceRows.Scan(&balance)
		}
		if scanErr := balanceRows.Err(); err == nil {
			err = scanErr
		}
		if closeErr := balanceRows.Close(); err == nil {
			err = closeErr
		}
		if err != nil {
			return nil, fmt.Errorf("provisional revocation: read balance: %w", err)
		}
		result.BalanceAfter, result.BalanceAfterKnown, result.Negative = balance, true, balance < 0

		now := time.Now().UTC()
		sourceRef := provisionalRevokeSourceRef(depositID.Int64, chain, txHash, in.LogIndex)
		ledgerRows, err := client.QueryContext(
			txCtx,
			`INSERT INTO redeem_codes (code, type, value, status, used_by, used_at, notes, source_ref, validity_days, created_at)
			 VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)
			 RETURNING id`,
			provisionalRevokeSyntheticCode(sourceRef),
			RedeemTypeCryptoRevoke,
			-amount.Float64,
			StatusUsed,
			userID.Int64,
			now,
			provisionalRevokeLedgerNotes,
			sourceRef,
			30,
			now,
		)
		if err != nil {
			return nil, fmt.Errorf("provisional revocation: write balance ledger: %w", err)
		}
		var ledgerID int64
		if ledgerRows.Next() {
			err = ledgerRows.Scan(&ledgerID)
		} else if err = ledgerRows.Err(); err == nil {
			err = sql.ErrNoRows
		}
		if closeErr := ledgerRows.Close(); err == nil {
			err = closeErr
		}
		if err != nil {
			return nil, fmt.Errorf("provisional revocation: write balance ledger: %w", err)
		}
		result.LedgerID = ledgerID
	}

	detail, err := json.Marshal(map[string]any{
		"chain":            chain,
		"tx_hash":          txHash,
		"log_index":        in.LogIndex,
		"user_id":          userID.Int64,
		"amount":           amount.Float64,
		"balance_after":    result.BalanceAfter,
		"balance_known":    result.BalanceAfterKnown,
		"negative_balance": result.Negative,
		"reason":           reason,
	})
	if err != nil {
		return nil, fmt.Errorf("provisional revocation: encode audit detail: %w", err)
	}
	if _, err := client.PaymentAuditLog.Create().
		SetOrderID(strconv.FormatInt(orderID.Int64, 10)).
		SetAction(auditDepositProvisionalRevoked).
		SetOperator("system").
		SetDetail(string(detail)).
		Save(txCtx); err != nil {
		return nil, fmt.Errorf("provisional revocation: write audit log: %w", err)
	}

	if err := tx.Commit(); err != nil {
		return nil, fmt.Errorf("provisional revocation: commit: %w", err)
	}
	committed = true

	// Best-effort cache invalidation so deducted/negative balances take effect immediately.
	if deducted > 0 {
		cacheCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)
		defer cancel()
		if s.redeemService != nil {
			if s.redeemService.billingCacheService != nil {
				_ = s.redeemService.billingCacheService.InvalidateUserBalance(cacheCtx, userID.Int64)
			}
			if s.redeemService.authCacheInvalidator != nil {
				s.redeemService.authCacheInvalidator.InvalidateAuthCacheByUserID(cacheCtx, userID.Int64)
			}
		}
	}

	return result, nil
}
