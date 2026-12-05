package service

import (
	"context"
	"fmt"
	"strings"
	"time"

	dbent "github.com/Wei-Shaw/sub2api/ent"
	"github.com/Wei-Shaw/sub2api/internal/payment"
	infraerrors "github.com/Wei-Shaw/sub2api/internal/pkg/errors"
)

const orderReceiptDocumentTitle = "Payment Receipt"

// ReceiptSeller represents the merchant/seller details shown on a payment receipt.
type ReceiptSeller struct {
	Name       string `json:"name"`
	Address    string `json:"address"`
	Email      string `json:"email"`
	TaxID      string `json:"tax_id"`
	FooterNote string `json:"footer_note"`
}

// ReceiptBuyer represents the customer/buyer details shown on a payment receipt.
type ReceiptBuyer struct {
	Name    string `json:"name"`
	Email   string `json:"email"`
	Address string `json:"address"`
	Country string `json:"country"`
	TaxID   string `json:"tax_id"`
}

// OrderReceipt is the structured JSON receipt returned for a paid payment order.
type OrderReceipt struct {
	DocumentTitle   string        `json:"document_title"`
	ReceiptNumber   string        `json:"receipt_number"`
	IssuedAt        time.Time     `json:"issued_at"`
	PaidAt          *time.Time    `json:"paid_at,omitempty"`
	OrderID         int64         `json:"order_id"`
	OutTradeNo      string        `json:"out_trade_no"`
	OrderType       string        `json:"order_type"`
	ItemDescription string        `json:"item_description"`
	PaymentMethod   string        `json:"payment_method"`
	Status          string        `json:"status"`
	Currency        string        `json:"currency"`
	PayAmount       float64       `json:"pay_amount"`
	CreditAmount    float64       `json:"credit_amount"`
	BonusAmount     float64       `json:"bonus_amount"`
	RefundAmount    float64       `json:"refund_amount"`
	Seller          ReceiptSeller `json:"seller"`
	Buyer           ReceiptBuyer  `json:"buyer"`
}

// isOrderReceiptEligible reports whether an order's payment succeeded and a
// payment receipt can be issued for it.
func isOrderReceiptEligible(status string) bool {
	switch status {
	case OrderStatusPaid,
		OrderStatusRecharging,
		OrderStatusCompleted,
		OrderStatusRefundRequested,
		OrderStatusRefunding,
		OrderStatusRefundPending,
		OrderStatusPartiallyRefunded,
		OrderStatusRefunded,
		OrderStatusRefundFailed:
		return true
	default:
		return false
	}
}

// GetOrderReceipt builds a structured payment receipt for an order owned by userID.
func (s *PaymentService) GetOrderReceipt(ctx context.Context, orderID, userID int64) (*OrderReceipt, error) {
	order, err := s.GetOrder(ctx, orderID, userID)
	if err != nil {
		return nil, err
	}
	if !isOrderReceiptEligible(order.Status) {
		return nil, infraerrors.BadRequest("RECEIPT_NOT_AVAILABLE", "receipt is only available for paid orders")
	}

	seller := s.loadReceiptSeller(ctx)
	buyer := s.loadReceiptBuyer(ctx, order, userID)
	itemDesc := s.buildReceiptItemDescription(ctx, order)

	paidAt := order.PaidAt
	if paidAt == nil && order.CompletedAt != nil {
		paidAt = order.CompletedAt
	}
	if paidAt == nil {
		createdAt := order.CreatedAt
		paidAt = &createdAt
	}
	paidAtUTC := paidAt.UTC()

	return &OrderReceipt{
		DocumentTitle:   orderReceiptDocumentTitle,
		ReceiptNumber:   fmt.Sprintf("REC-%d-%s", order.ID, paidAtUTC.Format("20060102")),
		IssuedAt:        time.Now().UTC(),
		PaidAt:          &paidAtUTC,
		OrderID:         order.ID,
		OutTradeNo:      order.OutTradeNo,
		OrderType:       order.OrderType,
		ItemDescription: itemDesc,
		PaymentMethod:   order.PaymentType,
		Status:          order.Status,
		Currency:        PaymentOrderCurrency(order),
		PayAmount:       order.PayAmount,
		CreditAmount:    order.Amount,
		BonusAmount:     order.BonusAmount,
		RefundAmount:    order.RefundAmount,
		Seller:          seller,
		Buyer:           buyer,
	}, nil
}

func (s *PaymentService) loadReceiptSeller(ctx context.Context) ReceiptSeller {
	seller := ReceiptSeller{Name: "Sub2API"}
	if s == nil || s.configService == nil || s.configService.settingRepo == nil {
		return seller
	}
	values, err := s.configService.settingRepo.GetMultiple(ctx, []string{
		SettingKeySiteName,
		SettingKeySupportEmail,
		SettingKeyReceiptMerchantName,
		SettingKeyReceiptMerchantAddress,
		SettingKeyReceiptMerchantEmail,
		SettingKeyReceiptMerchantTaxID,
		SettingKeyReceiptFooterNote,
	})
	if err != nil {
		return seller
	}

	name := strings.TrimSpace(values[SettingKeyReceiptMerchantName])
	if name == "" {
		name = strings.TrimSpace(values[SettingKeySiteName])
	}
	if name == "" {
		name = "Sub2API"
	}
	email := strings.TrimSpace(values[SettingKeyReceiptMerchantEmail])
	if email == "" {
		email = strings.TrimSpace(values[SettingKeySupportEmail])
	}
	return ReceiptSeller{
		Name:       name,
		Address:    strings.TrimSpace(values[SettingKeyReceiptMerchantAddress]),
		Email:      email,
		TaxID:      strings.TrimSpace(values[SettingKeyReceiptMerchantTaxID]),
		FooterNote: strings.TrimSpace(values[SettingKeyReceiptFooterNote]),
	}
}

func (s *PaymentService) loadReceiptBuyer(ctx context.Context, order *dbent.PaymentOrder, userID int64) ReceiptBuyer {
	var (
		billingName    string
		billingAddress string
		billingCountry string
		billingTaxID   string
		rawEmail       = order.UserEmail
		fallbackName   = order.UserName
	)

	if s != nil && s.userRepo != nil {
		if user, err := s.userRepo.GetByID(ctx, userID); err == nil && user != nil {
			billingName = strings.TrimSpace(user.BillingName)
			billingAddress = strings.TrimSpace(user.BillingAddress)
			billingCountry = strings.TrimSpace(user.BillingCountry)
			billingTaxID = strings.TrimSpace(user.BillingTaxID)
			if strings.TrimSpace(user.Email) != "" {
				rawEmail = user.Email
			}
			if strings.TrimSpace(user.Username) != "" {
				fallbackName = user.Username
			}
		}
	}

	buyerEmail := resolvePaymentReceiptEmail(rawEmail)
	buyerName := billingName
	if buyerName == "" {
		buyerName = strings.TrimSpace(fallbackName)
	}
	if buyerName == "" {
		buyerName = buyerEmail
	}

	return ReceiptBuyer{
		Name:    buyerName,
		Email:   buyerEmail,
		Address: billingAddress,
		Country: billingCountry,
		TaxID:   billingTaxID,
	}
}

func (s *PaymentService) buildReceiptItemDescription(ctx context.Context, order *dbent.PaymentOrder) string {
	if order.OrderType == payment.OrderTypeSubscription {
		if order.PlanID != nil && *order.PlanID > 0 && s != nil && s.entClient != nil {
			if plan, err := s.entClient.SubscriptionPlan.Get(ctx, *order.PlanID); err == nil && plan != nil {
				if productName := strings.TrimSpace(plan.ProductName); productName != "" {
					return productName
				}
				if planName := strings.TrimSpace(plan.Name); planName != "" {
					return "API Subscription - " + planName
				}
			}
		}
		if order.SubscriptionDays != nil && *order.SubscriptionDays > 0 {
			return fmt.Sprintf("API Subscription (%d days)", *order.SubscriptionDays)
		}
		return "API Subscription"
	}
	return fmt.Sprintf("API Credit Top-up ($%.2f USD)", order.Amount)
}
