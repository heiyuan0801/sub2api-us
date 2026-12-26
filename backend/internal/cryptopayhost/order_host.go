package cryptopayhost

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	dbent "github.com/Wei-Shaw/sub2api/ent"
	"github.com/Wei-Shaw/sub2api/ent/paymentorder"
	"github.com/Wei-Shaw/sub2api/internal/cryptopay"
	"github.com/Wei-Shaw/sub2api/internal/payment"
	"github.com/Wei-Shaw/sub2api/internal/service"
)

// EntBalanceOrderHost implements cryptopay.BalanceOrderHost using sub2api's
// Ent PaymentOrder/User models and PaymentService fulfillment pipeline.
type EntBalanceOrderHost struct {
	entClient *dbent.Client
	payments  *service.PaymentService
}

var _ cryptopay.BalanceOrderHost = (*EntBalanceOrderHost)(nil)

func NewEntBalanceOrderHost(entClient *dbent.Client, payments *service.PaymentService) *EntBalanceOrderHost {
	return &EntBalanceOrderHost{entClient: entClient, payments: payments}
}

func toBalanceOrder(o *dbent.PaymentOrder) *cryptopay.BalanceOrder {
	if o == nil {
		return nil
	}
	return &cryptopay.BalanceOrder{
		ID:               o.ID,
		UserID:           o.UserID,
		UserEmail:        o.UserEmail,
		UserName:         o.UserName,
		PaymentType:      o.PaymentType,
		OrderType:        o.OrderType,
		RechargeCode:     o.RechargeCode,
		PaymentTradeNo:   o.PaymentTradeNo,
		Amount:           o.Amount,
		PayAmount:        o.PayAmount,
		Status:           o.Status,
		ProviderSnapshot: o.ProviderSnapshot,
	}
}

func (h *EntBalanceOrderHost) FindBalanceOrderByOutTradeNo(ctx context.Context, outTradeNo string) (*cryptopay.BalanceOrder, bool, error) {
	if h == nil || h.entClient == nil {
		return nil, false, fmt.Errorf("ent client unavailable")
	}
	order, err := h.entClient.PaymentOrder.Query().Where(paymentorder.OutTradeNoEQ(outTradeNo)).Only(ctx)
	if err != nil {
		if dbent.IsNotFound(err) {
			return nil, false, nil
		}
		return nil, false, err
	}
	return toBalanceOrder(order), true, nil
}

func (h *EntBalanceOrderHost) LoadBalanceOrderUser(ctx context.Context, userID int64) (*cryptopay.BalanceOrderUser, error) {
	if h == nil || h.entClient == nil {
		return nil, fmt.Errorf("ent client unavailable")
	}
	u, err := h.entClient.User.Get(ctx, userID)
	if err != nil {
		return nil, err
	}
	return &cryptopay.BalanceOrderUser{
		ID:       u.ID,
		Email:    u.Email,
		Username: u.Username,
	}, nil
}

func (h *EntBalanceOrderHost) CreateBalanceOrder(ctx context.Context, req cryptopay.CreateBalanceOrderRequest) (*cryptopay.BalanceOrder, error) {
	if h == nil || h.entClient == nil {
		return nil, fmt.Errorf("ent client unavailable")
	}
	snapshotBytes, err := json.Marshal(req.ProviderSnapshot)
	if err != nil {
		return nil, fmt.Errorf("marshal provider_snapshot: %w", err)
	}
	if len(req.ProviderSnapshot) == 0 {
		snapshotBytes = []byte("{}")
	}
	now := time.Now().UTC()
	// Insert with explicit random 10-digit ID when requested, matching cryptopay's
	// collision-safe allocation protocol.
	if req.ID > 0 {
		_, err = h.entClient.ExecContext(ctx, `INSERT INTO payment_orders (
			id, user_id, user_email, user_name, amount, pay_amount, fee_rate, bonus_amount,
			recharge_code, out_trade_no, payment_type, payment_trade_no, order_type,
			provider_key, provider_snapshot, status, paid_at, expires_at,
			client_ip, src_host, created_at, updated_at
		) VALUES (
			$1, $2, $3, $4, $5, $6, $7, 0,
			$8, $9, $10, $11, $12,
			$13, $14::jsonb, $15, $16, $17,
			$18, $19, $20, $21
		)`,
			req.ID, req.UserID, req.UserEmail, req.UserName,
			req.Amount, req.PayAmount, req.FeeRate,
			req.RechargeCode, req.OutTradeNo, req.PaymentType, req.PaymentTradeNo, req.OrderType,
			req.ProviderKey, string(snapshotBytes), req.Status, req.PaidAt, req.ExpiresAt,
			req.ClientIP, req.SrcHost, now, now,
		)
		if err != nil {
			if isUniqueOrConstraintErr(err) {
				return nil, fmt.Errorf("%w: %w", cryptopay.ErrBalanceOrderConstraint, err)
			}
			return nil, err
		}
		return h.GetBalanceOrder(ctx, req.ID)
	}

	providerKey := req.ProviderKey
	order, err := h.entClient.PaymentOrder.Create().
		SetUserID(req.UserID).
		SetUserEmail(req.UserEmail).
		SetUserName(req.UserName).
		SetAmount(req.Amount).
		SetPayAmount(req.PayAmount).
		SetFeeRate(req.FeeRate).
		SetRechargeCode(req.RechargeCode).
		SetOutTradeNo(req.OutTradeNo).
		SetPaymentType(req.PaymentType).
		SetPaymentTradeNo(req.PaymentTradeNo).
		SetOrderType(req.OrderType).
		SetProviderKey(providerKey).
		SetProviderSnapshot(req.ProviderSnapshot).
		SetStatus(req.Status).
		SetPaidAt(req.PaidAt).
		SetExpiresAt(req.ExpiresAt).
		SetClientIP(req.ClientIP).
		SetSrcHost(req.SrcHost).
		Save(ctx)
	if err != nil {
		if dbent.IsConstraintError(err) || isUniqueOrConstraintErr(err) {
			return nil, fmt.Errorf("%w: %w", cryptopay.ErrBalanceOrderConstraint, err)
		}
		return nil, err
	}
	return toBalanceOrder(order), nil
}

func isUniqueOrConstraintErr(err error) bool {
	if err == nil {
		return false
	}
	msg := strings.ToLower(err.Error())
	return strings.Contains(msg, "duplicate key") ||
		strings.Contains(msg, "unique constraint") ||
		strings.Contains(msg, "sqlstate 23505") ||
		strings.Contains(msg, "constraint failed")
}

func (h *EntBalanceOrderHost) GetBalanceOrder(ctx context.Context, orderID int64) (*cryptopay.BalanceOrder, error) {
	if h == nil || h.entClient == nil {
		return nil, fmt.Errorf("ent client unavailable")
	}
	order, err := h.entClient.PaymentOrder.Get(ctx, orderID)
	if err != nil {
		return nil, err
	}
	return toBalanceOrder(order), nil
}

func (h *EntBalanceOrderHost) BalanceOrderIDExists(ctx context.Context, orderID int64) (bool, error) {
	if h == nil || h.entClient == nil {
		return false, fmt.Errorf("ent client unavailable")
	}
	return h.entClient.PaymentOrder.Query().Where(paymentorder.IDEQ(orderID)).Exist(ctx)
}

func (h *EntBalanceOrderHost) GenerateBalanceOrderID() (int64, error) {
	return payment.GenerateRandomOrderID()
}

func (h *EntBalanceOrderHost) ExecuteBalanceFulfillment(ctx context.Context, orderID int64) error {
	if h == nil || h.payments == nil {
		return fmt.Errorf("fulfillment unavailable")
	}
	return h.payments.ExecuteBalanceFulfillment(ctx, orderID)
}

func (h *EntBalanceOrderHost) RevokeProvisionalDepositCredit(ctx context.Context, in cryptopay.ProvisionalDepositRevocation) (*cryptopay.ProvisionalRevocationResult, error) {
	if h == nil || h.payments == nil {
		return nil, nil
	}
	res, err := h.payments.RevokeProvisionalDepositCredit(ctx, service.ProvisionalDepositRevocation{
		Chain:        in.Chain,
		TxHash:       in.TxHash,
		LogIndex:     in.LogIndex,
		RevokeReason: in.RevokeReason,
	})
	if err != nil || res == nil {
		return nil, err
	}
	return &cryptopay.ProvisionalRevocationResult{
		Revoked: res.Revoked,
		UserID:  res.UserID,
		Amount:  res.Amount,
	}, nil
}
