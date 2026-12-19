package service

import (
	"context"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestParseRegistrationAttributionKeepsMarketingFieldsSeparate(t *testing.T) {
	got := ParseRegistrationAttribution([]byte(`{
		"selected_source":" OTHER ","source_note":" 社区\r\n推荐 ",
		"utm_source":" GitHub ","utm_medium":"newsletter","utm_campaign":"launch",
		"signup_source":"google","user_id":7
	}`))
	require.Equal(t, RegistrationAttribution{
		SelectedSource: "other", SourceNote: "社区推荐", UTMSource: "github",
		UTMMedium: "newsletter", UTMCampaign: "launch",
	}, got)
	normalized := ParseRegistrationAttribution([]byte(`{"selected_source":"google","source_note":"ignored","utm_source":"unknown"}`))
	require.Equal(t, RegistrationAttribution{SelectedSource: "google"}, normalized)
	require.Empty(t, ParseRegistrationAttribution([]byte(`{"selected_source":["github"]}`)))
	require.Empty(t, ParseRegistrationAttribution([]byte(strings.Repeat("a", MaxRegistrationAttributionBytes+1))))
	ctx := WithRegistrationAttribution(context.Background(), got)
	fromContext, ok := RegistrationAttributionFromContext(ctx)
	require.True(t, ok)
	require.Equal(t, got, fromContext)
}

func TestParseRegistrationAttributionSanitizesAutoFieldsAndIgnoresServerFields(t *testing.T) {
	got := ParseRegistrationAttribution([]byte(`{
		"referrer_host":"WWW.Google.de",
		"referrer_url":"https://www.google.de/search?q=secret+query#frag",
		"landing_path":"/blog/deepseek-api-pricing/?foo=bar",
		"click_id_type":"GCLID",
		"detected_channel":"spoofed",
		"detected_source":"spoofed",
		"country_code":"US",
		"registration_ip":"1.2.3.4",
		"accept_language":"en-US"
	}`))
	require.Equal(t, RegistrationAttribution{
		ReferrerHost: "google.de",
		ReferrerURL:  "https://www.google.de/search",
		LandingPath:  "/blog/deepseek-api-pricing",
		ClickIDType:  "gclid",
	}, got)
}

func TestClassifyAndEnrichRegistrationAttribution(t *testing.T) {
	tests := []struct {
		name        string
		attr        RegistrationAttribution
		hasInvite   bool
		hasPromo    bool
		wantChannel string
		wantSource  string
	}{
		{
			name:        "paid click id wins over everything",
			attr:        RegistrationAttribution{ClickIDType: "gclid", ReferrerHost: "google.com"},
			wantChannel: RegistrationChannelPaidAds,
			wantSource:  "google_ads",
		},
		{
			name:        "yandex click id",
			attr:        RegistrationAttribution{ClickIDType: "yclid"},
			wantChannel: RegistrationChannelPaidAds,
			wantSource:  "yandex_ads",
		},
		{
			name:        "chatgpt utm source",
			attr:        RegistrationAttribution{UTMSource: "chatgpt.com"},
			wantChannel: RegistrationChannelAISearch,
			wantSource:  "chatgpt",
		},
		{
			name:        "festival utm campaign",
			attr:        RegistrationAttribution{UTMSource: "festival", UTMCampaign: "christmas-2026"},
			wantChannel: RegistrationChannelEmailCampaign,
			wantSource:  "festival_campaign",
		},
		{
			name:        "perplexity referrer",
			attr:        RegistrationAttribution{ReferrerHost: "perplexity.ai"},
			wantChannel: RegistrationChannelAISearch,
			wantSource:  "perplexity",
		},
		{
			name:        "gemini referrer beats google search",
			attr:        RegistrationAttribution{ReferrerHost: "gemini.google.com"},
			wantChannel: RegistrationChannelAISearch,
			wantSource:  "gemini",
		},
		{
			name:        "google regional search referrer",
			attr:        RegistrationAttribution{ReferrerHost: "google.com.br"},
			wantChannel: RegistrationChannelOrganicSearch,
			wantSource:  "google_search",
		},
		{
			name:        "yandex russia search referrer",
			attr:        RegistrationAttribution{ReferrerHost: "yandex.ru"},
			wantChannel: RegistrationChannelOrganicSearch,
			wantSource:  "yandex_search",
		},
		{
			name:        "habr developer community referrer",
			attr:        RegistrationAttribution{ReferrerHost: "habr.com"},
			wantChannel: RegistrationChannelDevCommunity,
			wantSource:  "habr",
		},
		{
			name:        "telegram social referrer",
			attr:        RegistrationAttribution{ReferrerHost: "t.me"},
			wantChannel: RegistrationChannelSocial,
			wantSource:  "telegram",
		},
		{
			name:        "gmail webmail referrer",
			attr:        RegistrationAttribution{ReferrerHost: "mail.google.com"},
			wantChannel: RegistrationChannelEmailCampaign,
			wantSource:  "email",
		},
		{
			name:        "unknown external domain keeps host",
			attr:        RegistrationAttribution{ReferrerHost: "myblog.example.org"},
			wantChannel: RegistrationChannelExternalReferral,
			wantSource:  "myblog.example.org",
		},
		{
			name:        "friend invite without external referrer",
			attr:        RegistrationAttribution{},
			hasInvite:   true,
			wantChannel: RegistrationChannelReferralInvite,
			wantSource:  "friend_invite",
		},
		{
			name:        "stripped referrer blog landing page",
			attr:        RegistrationAttribution{LandingPath: "/blog/deepseek-api-pricing"},
			wantChannel: RegistrationChannelContentLanding,
			wantSource:  "seo_landing",
		},
		{
			name:        "stripped referrer christmas landing page",
			attr:        RegistrationAttribution{LandingPath: "/christmas"},
			wantChannel: RegistrationChannelEmailCampaign,
			wantSource:  "festival_campaign",
		},
		{
			name:        "direct fallback",
			attr:        RegistrationAttribution{LandingPath: "/"},
			wantChannel: RegistrationChannelDirect,
			wantSource:  "direct",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			ch, src := ClassifyRegistrationAttribution(tc.attr, tc.hasInvite, tc.hasPromo)
			require.Equal(t, tc.wantChannel, ch)
			require.Equal(t, tc.wantSource, src)
		})
	}

	enriched := EnrichRegistrationAttribution(
		RegistrationAttribution{ReferrerHost: "yandex.ru", LandingPath: "/pricing/deepseek"},
		RegistrationRequestMeta{
			ClientIP:       "79.184.61.108",
			CountryCode:    "pl",
			AcceptLanguage: "pl-PL,pl;q=0.9,en-US;q=0.8",
		},
	)
	require.Equal(t, RegistrationChannelOrganicSearch, enriched.DetectedChannel)
	require.Equal(t, "yandex_search", enriched.DetectedSource)
	require.Equal(t, "PL", enriched.CountryCode)
	require.Equal(t, "79.184.61.108", enriched.RegistrationIP)
	require.Equal(t, "pl-PL", enriched.AcceptLanguage)

	// Cloudflare unknown/Tor country codes are cleared.
	unknownGeo := EnrichRegistrationAttribution(RegistrationAttribution{}, RegistrationRequestMeta{CountryCode: "XX"})
	require.Empty(t, unknownGeo.CountryCode)
	require.Equal(t, RegistrationChannelDirect, unknownGeo.DetectedChannel)
}
