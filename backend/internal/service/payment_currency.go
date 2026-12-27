package service

import (
	"strings"

	dbent "github.com/Wei-Shaw/sub2api/ent"
	"github.com/Wei-Shaw/sub2api/internal/payment"
)

func paymentProviderConfigCurrency(providerKey string, cfg map[string]string) string {
	switch strings.TrimSpace(providerKey) {
	case payment.TypeBEpusdtLocal:
		return "USD"
	case payment.TypeWaffo:
		raw := strings.TrimSpace(cfg["currency"])
		if raw == "" {
			return "USD"
		}
		if currency, err := payment.NormalizePaymentCurrency(raw); err == nil {
			return currency
		}
		return "USD"
	case payment.TypeStripe, payment.TypeAirwallex, payment.TypeBEpusdt:
		currency, err := payment.NormalizePaymentCurrency(cfg["currency"])
		if err == nil {
			return currency
		}
	}
	return payment.DefaultPaymentCurrency
}

func PaymentOrderCurrency(order *dbent.PaymentOrder) string {
	if snapshot := psOrderProviderSnapshot(order); snapshot != nil {
		if currency, err := payment.NormalizePaymentCurrency(snapshot.Currency); err == nil {
			return currency
		}
	}
	return payment.DefaultPaymentCurrency
}
