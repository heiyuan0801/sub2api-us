package service

import (
	"strings"

	dbent "github.com/Wei-Shaw/sub2api/ent"
	"github.com/Wei-Shaw/sub2api/internal/payment"
	"github.com/Wei-Shaw/sub2api/internal/payment/provider"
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

// paymentProviderConfigExchangeRate returns the configured USD->CNY conversion rate
// for CNY-settled gateways that support per-instance currency conversion (e.g. EasyPay).
// Returns 0 when conversion is disabled.
func paymentProviderConfigExchangeRate(providerKey string, cfg map[string]string) float64 {
	if strings.TrimSpace(providerKey) != payment.TypeEasyPay {
		return 0
	}
	if paymentProviderConfigCurrency(providerKey, cfg) != payment.DefaultPaymentCurrency {
		return 0
	}
	rate, err := provider.ParseEasyPayUSDToCNYRate(cfg["usdToCnyRate"])
	if err != nil || rate <= 0 {
		return 0
	}
	return rate
}

func PaymentOrderCurrency(order *dbent.PaymentOrder) string {
	if snapshot := psOrderProviderSnapshot(order); snapshot != nil {
		if currency, err := payment.NormalizePaymentCurrency(snapshot.Currency); err == nil {
			return currency
		}
	}
	return payment.DefaultPaymentCurrency
}
