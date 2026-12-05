//go:build unit

package admin

import (
	"net/http"
	"testing"

	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/stretchr/testify/require"
)

func TestUpdateSettingsOverseasReceiptAndSupportFields(t *testing.T) {
	h, repo := newStepUpSwitchTestHandler(t, map[string]string{
		service.SettingKeySiteName: "Sub2API US",
	})

	rec := doUpdateSettings(t, h, map[string]any{
		"support_email":            " support@example.com ",
		"support_discord_url":      " https://discord.gg/example ",
		"receipt_merchant_name":    " Example AI LLC ",
		"receipt_merchant_address": " 100 Pine St, San Francisco, CA ",
		"receipt_merchant_email":   " billing@example.com ",
		"receipt_merchant_tax_id":  " EIN-99-1234567 ",
		"receipt_footer_note":      " Questions? Contact billing@example.com ",
	}, nil)
	require.Equal(t, http.StatusOK, rec.Code)

	require.Equal(t, "support@example.com", repo.values[service.SettingKeySupportEmail])
	require.Equal(t, "https://discord.gg/example", repo.values[service.SettingKeySupportDiscordURL])
	require.Equal(t, "Example AI LLC", repo.values[service.SettingKeyReceiptMerchantName])
	require.Equal(t, "100 Pine St, San Francisco, CA", repo.values[service.SettingKeyReceiptMerchantAddress])
	require.Equal(t, "billing@example.com", repo.values[service.SettingKeyReceiptMerchantEmail])
	require.Equal(t, "EIN-99-1234567", repo.values[service.SettingKeyReceiptMerchantTaxID])
	require.Equal(t, "Questions? Contact billing@example.com", repo.values[service.SettingKeyReceiptFooterNote])

	// Partial update omitting the new fields must preserve them
	rec = doUpdateSettings(t, h, map[string]any{
		"site_name": "Updated Brand",
	}, nil)
	require.Equal(t, http.StatusOK, rec.Code)
	require.Equal(t, "support@example.com", repo.values[service.SettingKeySupportEmail])
	require.Equal(t, "https://discord.gg/example", repo.values[service.SettingKeySupportDiscordURL])
	require.Equal(t, "Example AI LLC", repo.values[service.SettingKeyReceiptMerchantName])
}

func TestUpdateSettingsRejectsInvalidDiscordURLAndEmails(t *testing.T) {
	h, _ := newStepUpSwitchTestHandler(t, map[string]string{})

	rec := doUpdateSettings(t, h, map[string]any{
		"support_discord_url": "javascript:alert(1)",
	}, nil)
	require.Equal(t, http.StatusBadRequest, rec.Code)
	require.Contains(t, rec.Body.String(), "Support Discord URL")

	rec = doUpdateSettings(t, h, map[string]any{
		"support_email": "not-an-email",
	}, nil)
	require.Equal(t, http.StatusBadRequest, rec.Code)
	require.Contains(t, rec.Body.String(), "Support email")

	rec = doUpdateSettings(t, h, map[string]any{
		"receipt_merchant_email": "bad@@example",
	}, nil)
	require.Equal(t, http.StatusBadRequest, rec.Code)
	require.Contains(t, rec.Body.String(), "Receipt merchant email")
}
