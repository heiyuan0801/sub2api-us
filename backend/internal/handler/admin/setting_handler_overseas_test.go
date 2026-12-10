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
		"status_page_url":          " https://status.example.com/uptime ",
		"receipt_merchant_name":    " Example AI LLC ",
		"receipt_merchant_address": " 100 Pine St, San Francisco, CA ",
		"receipt_merchant_email":   " billing@example.com ",
		"receipt_merchant_tax_id":  " EIN-99-1234567 ",
		"receipt_footer_note":      " Questions? Contact billing@example.com ",
	}, nil)
	require.Equal(t, http.StatusOK, rec.Code)

	require.Equal(t, "support@example.com", repo.values[service.SettingKeySupportEmail])
	require.Equal(t, "https://discord.gg/example", repo.values[service.SettingKeySupportDiscordURL])
	require.Equal(t, "https://status.example.com/uptime", repo.values[service.SettingKeyStatusPageURL])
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
	require.Equal(t, "https://status.example.com/uptime", repo.values[service.SettingKeyStatusPageURL])
	require.Equal(t, "Example AI LLC", repo.values[service.SettingKeyReceiptMerchantName])

	// Explicit empty string clears status_page_url so frontend falls back to built-in /status
	rec = doUpdateSettings(t, h, map[string]any{
		"status_page_url": "",
	}, nil)
	require.Equal(t, http.StatusOK, rec.Code)
	require.Equal(t, "", repo.values[service.SettingKeyStatusPageURL])
}

func TestUpdateSettingsRejectsInvalidDiscordURLAndEmails(t *testing.T) {
	h, _ := newStepUpSwitchTestHandler(t, map[string]string{})

	rec := doUpdateSettings(t, h, map[string]any{
		"support_discord_url": "javascript:alert(1)",
	}, nil)
	require.Equal(t, http.StatusBadRequest, rec.Code)
	require.Contains(t, rec.Body.String(), "Support Discord URL")

	rec = doUpdateSettings(t, h, map[string]any{
		"status_page_url": "javascript:alert(1)",
	}, nil)
	require.Equal(t, http.StatusBadRequest, rec.Code)
	require.Contains(t, rec.Body.String(), "Status page URL")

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

func TestUpdateSettingsWave4TrialCreditsAndTokushoho(t *testing.T) {
	h, repo := newStepUpSwitchTestHandler(t, map[string]string{
		service.SettingKeySiteName: "Sub2API US",
	})

	rec := doUpdateSettings(t, h, map[string]any{
		"trial_credit_enabled":                true,
		"trial_credit_signup_amount":          0.5,
		"trial_credit_require_email_verified": false,
		"trial_credit_oauth_bind_amount":      0.25,
		"trial_credit_oauth_providers":        "Google, github, google",
		"trial_credit_max_per_user":           1.5,
		"trial_credit_allowed_group_ids":      []int64{9, 3, 9},
		"jp_tokushoho_content_md":             " # 特定商取引法に基づく表記 ",
	}, nil)
	require.Equal(t, http.StatusOK, rec.Code)

	require.Equal(t, "true", repo.values[service.SettingKeyTrialCreditEnabled])
	require.Equal(t, "0.5", repo.values[service.SettingKeyTrialCreditSignupAmount])
	require.Equal(t, "false", repo.values[service.SettingKeyTrialCreditRequireEmailVerified])
	require.Equal(t, "0.25", repo.values[service.SettingKeyTrialCreditOAuthBindAmount])
	require.Equal(t, "google,github", repo.values[service.SettingKeyTrialCreditOAuthProviders])
	require.Equal(t, "1.5", repo.values[service.SettingKeyTrialCreditMaxPerUser])
	require.Equal(t, "[3,9]", repo.values[service.SettingKeyTrialCreditAllowedGroupIDs])
	require.Equal(t, "# 特定商取引法に基づく表記", repo.values[service.SettingKeyJpTokushohoContentMD])

	// Partial update omitting the Wave 4 fields must preserve them
	rec = doUpdateSettings(t, h, map[string]any{
		"site_name": "Sub2API Global",
	}, nil)
	require.Equal(t, http.StatusOK, rec.Code)
	require.Equal(t, "true", repo.values[service.SettingKeyTrialCreditEnabled])
	require.Equal(t, "0.5", repo.values[service.SettingKeyTrialCreditSignupAmount])
	require.Equal(t, "google,github", repo.values[service.SettingKeyTrialCreditOAuthProviders])
	require.Equal(t, "[3,9]", repo.values[service.SettingKeyTrialCreditAllowedGroupIDs])
	require.Equal(t, "# 特定商取引法に基づく表記", repo.values[service.SettingKeyJpTokushohoContentMD])

	// Clearing allowed group IDs resets to []
	rec = doUpdateSettings(t, h, map[string]any{
		"trial_credit_allowed_group_ids": []int64{},
	}, nil)
	require.Equal(t, http.StatusOK, rec.Code)
	require.Equal(t, "[]", repo.values[service.SettingKeyTrialCreditAllowedGroupIDs])

	// Validation rejections
	rec = doUpdateSettings(t, h, map[string]any{
		"trial_credit_signup_amount": -1,
	}, nil)
	require.Equal(t, http.StatusBadRequest, rec.Code)

	rec = doUpdateSettings(t, h, map[string]any{
		"trial_credit_max_per_user": 150,
	}, nil)
	require.Equal(t, http.StatusBadRequest, rec.Code)

	rec = doUpdateSettings(t, h, map[string]any{
		"trial_credit_oauth_providers": "google,facebook",
	}, nil)
	require.Equal(t, http.StatusBadRequest, rec.Code)

	rec = doUpdateSettings(t, h, map[string]any{
		"trial_credit_allowed_group_ids": []int64{0, -1},
	}, nil)
	require.Equal(t, http.StatusBadRequest, rec.Code)
}
