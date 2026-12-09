//go:build unit

package service

import (
	"context"
	"encoding/json"
	"fmt"
	"testing"

	"github.com/Wei-Shaw/sub2api/internal/config"
	"github.com/stretchr/testify/require"
)

type settingPublicRepoStub struct {
	values map[string]string
	err    error
}

func (s *settingPublicRepoStub) Get(ctx context.Context, key string) (*Setting, error) {
	panic("unexpected Get call")
}

func (s *settingPublicRepoStub) GetValue(ctx context.Context, key string) (string, error) {
	panic("unexpected GetValue call")
}

func (s *settingPublicRepoStub) Set(ctx context.Context, key, value string) error {
	panic("unexpected Set call")
}

func (s *settingPublicRepoStub) GetMultiple(ctx context.Context, keys []string) (map[string]string, error) {
	if s.err != nil {
		return nil, s.err
	}
	out := make(map[string]string, len(keys))
	for _, key := range keys {
		if value, ok := s.values[key]; ok {
			out[key] = value
		}
	}
	return out, nil
}

func (s *settingPublicRepoStub) SetMultiple(ctx context.Context, settings map[string]string) error {
	panic("unexpected SetMultiple call")
}

func (s *settingPublicRepoStub) GetAll(ctx context.Context) (map[string]string, error) {
	panic("unexpected GetAll call")
}

func (s *settingPublicRepoStub) Delete(ctx context.Context, key string) error {
	panic("unexpected Delete call")
}

func TestSettingService_GetPublicSettings_ExposesRegistrationEmailSuffixWhitelist(t *testing.T) {
	repo := &settingPublicRepoStub{
		values: map[string]string{
			SettingKeyRegistrationEnabled:              "true",
			SettingKeyEmailVerifyEnabled:               "true",
			SettingKeyRegistrationEmailSuffixWhitelist: `["@EXAMPLE.com"," @foo.bar ","*.EDU.CN","@invalid_domain",""]`,
		},
	}
	svc := NewSettingService(repo, &config.Config{})

	settings, err := svc.GetPublicSettings(context.Background())
	require.NoError(t, err)
	require.Equal(t, []string{"@example.com", "@foo.bar", "*.edu.cn"}, settings.RegistrationEmailSuffixWhitelist)
}

func TestSettingService_GetPublicSettings_ExposesTablePreferences(t *testing.T) {
	repo := &settingPublicRepoStub{
		values: map[string]string{
			SettingKeyTableDefaultPageSize: "50",
			SettingKeyTablePageSizeOptions: "[20,50,100]",
		},
	}
	svc := NewSettingService(repo, &config.Config{})

	settings, err := svc.GetPublicSettings(context.Background())
	require.NoError(t, err)
	require.Equal(t, 50, settings.TableDefaultPageSize)
	require.Equal(t, []int{20, 50, 100}, settings.TablePageSizeOptions)
}

func TestSettingService_GetPublicSettings_ExposesCompactHomeEnabled(t *testing.T) {
	repo := &settingPublicRepoStub{
		values: map[string]string{
			SettingKeyCompactHomeEnabled: "true",
		},
	}
	svc := NewSettingService(repo, &config.Config{})

	settings, err := svc.GetPublicSettings(context.Background())

	require.NoError(t, err)
	require.True(t, settings.CompactHomeEnabled)

	missingSettings, err := NewSettingService(&settingPublicRepoStub{values: map[string]string{}}, &config.Config{}).
		GetPublicSettings(context.Background())
	require.NoError(t, err)
	require.False(t, missingSettings.CompactHomeEnabled)
}

func TestSettingService_GetPublicSettings_ExposesOAuthOnlyRegistration(t *testing.T) {
	repo := &settingPublicRepoStub{
		values: map[string]string{
			SettingKeyRegistrationEnabled:   "true",
			SettingKeyOAuthOnlyRegistration: "true",
		},
	}
	svc := NewSettingService(repo, &config.Config{})

	settings, err := svc.GetPublicSettings(context.Background())
	require.NoError(t, err)
	require.True(t, settings.OAuthOnlyRegistration)

	injected, err := svc.GetPublicSettingsForInjection(context.Background())
	require.NoError(t, err)
	payload, ok := injected.(*PublicSettingsInjectionPayload)
	require.True(t, ok)
	require.True(t, payload.OAuthOnlyRegistration)

	defaultSvc := NewSettingService(&settingPublicRepoStub{values: map[string]string{}}, &config.Config{})
	defaultSettings, err := defaultSvc.GetPublicSettings(context.Background())
	require.NoError(t, err)
	require.False(t, defaultSettings.OAuthOnlyRegistration)

	enabledFeatureSvc := NewSettingService(&settingRepoStub{values: map[string]string{
		SettingKeyOAuthOnlyRegistration: "true",
	}}, &config.Config{})
	require.True(t, enabledFeatureSvc.IsOAuthOnlyRegistrationEnabled(context.Background()))

	disabledFeatureSvc := NewSettingService(&settingRepoStub{values: map[string]string{}}, &config.Config{})
	require.False(t, disabledFeatureSvc.IsOAuthOnlyRegistrationEnabled(context.Background()))
}

func TestSettingService_GetPublicSettings_ExposesSupportContacts(t *testing.T) {
	repo := &settingPublicRepoStub{
		values: map[string]string{
			SettingKeySupportEmail:      " help@example.com ",
			SettingKeySupportDiscordURL: " https://discord.gg/sub2api ",
		},
	}
	svc := NewSettingService(repo, &config.Config{})

	settings, err := svc.GetPublicSettings(context.Background())
	require.NoError(t, err)
	require.Equal(t, "help@example.com", settings.SupportEmail)
	require.Equal(t, "https://discord.gg/sub2api", settings.SupportDiscordURL)
	require.Equal(t, DefaultStatusPageURL, settings.StatusPageURL)

	injected, err := svc.GetPublicSettingsForInjection(context.Background())
	require.NoError(t, err)
	payload, ok := injected.(*PublicSettingsInjectionPayload)
	require.True(t, ok)
	require.Equal(t, "help@example.com", payload.SupportEmail)
	require.Equal(t, "https://discord.gg/sub2api", payload.SupportDiscordURL)
	require.Equal(t, DefaultStatusPageURL, payload.StatusPageURL)

	// Explicitly cleared status_page_url overrides default to empty string
	clearedSvc := NewSettingService(&settingPublicRepoStub{
		values: map[string]string{SettingKeyStatusPageURL: ""},
	}, &config.Config{})
	cleared, err := clearedSvc.GetPublicSettings(context.Background())
	require.NoError(t, err)
	require.Equal(t, "", cleared.StatusPageURL)
}

func TestSettingService_ChannelMonitorHideThroughputDefaultsToPrivate(t *testing.T) {
	missing := NewSettingService(&settingPublicRepoStub{values: map[string]string{}}, &config.Config{}).GetChannelMonitorRuntime(context.Background())
	require.True(t, missing.HideThroughput)
	public, err := NewSettingService(&settingPublicRepoStub{values: map[string]string{}}, &config.Config{}).GetPublicSettings(context.Background())
	require.NoError(t, err)
	require.True(t, public.ChannelMonitorHideThroughput)

	for _, value := range []string{"false", "0", "off", "disabled"} {
		runtime := NewSettingService(&settingPublicRepoStub{values: map[string]string{
			SettingKeyChannelMonitorHideThroughput: value,
		}}, &config.Config{}).GetChannelMonitorRuntime(context.Background())
		require.False(t, runtime.HideThroughput, "value=%q", value)
	}
}

func TestSettingService_ChannelMonitorShowQuotaFailsClosed(t *testing.T) {
	// 缺省（迁移插入 'false' / 老库无行）一律不展示。
	missingRuntime := NewSettingService(&settingPublicRepoStub{values: map[string]string{}}, &config.Config{}).GetChannelMonitorRuntime(context.Background())
	require.False(t, missingRuntime.ShowQuota)
	missingPublic, err := NewSettingService(&settingPublicRepoStub{values: map[string]string{}}, &config.Config{}).
		GetPublicSettings(context.Background())
	require.NoError(t, err)
	require.False(t, missingPublic.ChannelMonitorShowQuota)

	// 仅字面 "true" 视为开启；其余值（含异常值）fail-closed。
	runtime := NewSettingService(&settingPublicRepoStub{values: map[string]string{
		SettingKeyChannelMonitorShowQuota: "true",
	}}, &config.Config{}).GetChannelMonitorRuntime(context.Background())
	require.True(t, runtime.ShowQuota)

	for _, value := range []string{"false", "TRUE", "1", "yes", "on", "garbage"} {
		rt := NewSettingService(&settingPublicRepoStub{values: map[string]string{
			SettingKeyChannelMonitorShowQuota: value,
		}}, &config.Config{}).GetChannelMonitorRuntime(context.Background())
		require.False(t, rt.ShowQuota, "value=%q", value)
	}
}

func TestSettingService_ChannelMonitorHideUserRankingDefaultsToVisible(t *testing.T) {
	missing := NewSettingService(&settingPublicRepoStub{values: map[string]string{}}, &config.Config{}).GetChannelMonitorRuntime(context.Background())
	require.False(t, missing.HideUserRanking)
	public, err := NewSettingService(&settingPublicRepoStub{values: map[string]string{}}, &config.Config{}).GetPublicSettings(context.Background())
	require.NoError(t, err)
	require.False(t, public.ChannelMonitorHideUserRanking)

	for _, value := range []string{"true", "1", "on", "enabled"} {
		runtime := NewSettingService(&settingPublicRepoStub{values: map[string]string{
			SettingKeyChannelMonitorHideUserRanking: value,
		}}, &config.Config{}).GetChannelMonitorRuntime(context.Background())
		require.True(t, runtime.HideUserRanking, "value=%q", value)
	}
}

func TestSettingService_GetPublicSettings_ExposesForceEmailOnThirdPartySignup(t *testing.T) {
	repo := &settingPublicRepoStub{
		values: map[string]string{
			SettingKeyForceEmailOnThirdPartySignup: "true",
		},
	}
	svc := NewSettingService(repo, &config.Config{})

	settings, err := svc.GetPublicSettings(context.Background())
	require.NoError(t, err)
	require.True(t, settings.ForceEmailOnThirdPartySignup)
}

func TestSettingService_GetPublicSettings_ExposesAllowUserViewErrorRequests(t *testing.T) {
	repo := &settingPublicRepoStub{
		values: map[string]string{
			SettingKeyAllowUserViewErrorRequests: "true",
		},
	}
	svc := NewSettingService(repo, &config.Config{})

	settings, err := svc.GetPublicSettings(context.Background())
	require.NoError(t, err)
	require.True(t, settings.AllowUserViewErrorRequests)
}

func TestSettingService_GetPublicSettings_ExposesWeChatOAuthModeCapabilities(t *testing.T) {
	svc := NewSettingService(&settingPublicRepoStub{
		values: map[string]string{
			SettingKeyWeChatConnectEnabled:             "true",
			SettingKeyWeChatConnectAppID:               "wx-mp-app",
			SettingKeyWeChatConnectAppSecret:           "wx-mp-secret",
			SettingKeyWeChatConnectMode:                "mp",
			SettingKeyWeChatConnectScopes:              "snsapi_base",
			SettingKeyWeChatConnectOpenEnabled:         "true",
			SettingKeyWeChatConnectMPEnabled:           "true",
			SettingKeyWeChatConnectRedirectURL:         "https://api.example.com/api/v1/auth/oauth/wechat/callback",
			SettingKeyWeChatConnectFrontendRedirectURL: "/auth/wechat/callback",
		},
	}, &config.Config{})

	settings, err := svc.GetPublicSettings(context.Background())
	require.NoError(t, err)
	require.True(t, settings.WeChatOAuthEnabled)
	require.True(t, settings.WeChatOAuthOpenEnabled)
	require.True(t, settings.WeChatOAuthMPEnabled)
}

func TestSettingService_GetPublicSettings_DoesNotExposeMobileOnlyWeChatAsWebOAuthAvailable(t *testing.T) {
	svc := NewSettingService(&settingPublicRepoStub{
		values: map[string]string{
			SettingKeyWeChatConnectEnabled:             "true",
			SettingKeyWeChatConnectMobileEnabled:       "true",
			SettingKeyWeChatConnectMode:                "mobile",
			SettingKeyWeChatConnectMobileAppID:         "wx-mobile-app",
			SettingKeyWeChatConnectMobileAppSecret:     "wx-mobile-secret",
			SettingKeyWeChatConnectFrontendRedirectURL: "/auth/wechat/callback",
		},
	}, &config.Config{})

	settings, err := svc.GetPublicSettings(context.Background())
	require.NoError(t, err)
	require.False(t, settings.WeChatOAuthEnabled)
	require.False(t, settings.WeChatOAuthOpenEnabled)
	require.False(t, settings.WeChatOAuthMPEnabled)
	require.True(t, settings.WeChatOAuthMobileEnabled)
}

func TestSettingService_GetPublicSettings_FallsBackToConfigForWeChatOAuthCapabilities(t *testing.T) {
	svc := NewSettingService(&settingPublicRepoStub{values: map[string]string{}}, &config.Config{
		WeChat: config.WeChatConnectConfig{
			Enabled:             true,
			OpenEnabled:         true,
			OpenAppID:           "wx-open-config",
			OpenAppSecret:       "wx-open-secret",
			FrontendRedirectURL: "/auth/wechat/config-callback",
		},
	})

	settings, err := svc.GetPublicSettings(context.Background())
	require.NoError(t, err)
	require.True(t, settings.WeChatOAuthEnabled)
	require.True(t, settings.WeChatOAuthOpenEnabled)
	require.False(t, settings.WeChatOAuthMPEnabled)
	require.False(t, settings.WeChatOAuthMobileEnabled)
}

// subscription_enabled gates the user-facing "My Subscriptions" sidebar entry and
// is opt-out: only an explicit "false" hides it.
func TestSettingService_GetPublicSettings_SubscriptionEnabledOnlyExplicitFalseDisables(t *testing.T) {
	cases := []struct {
		name   string
		values map[string]string
		want   bool
	}{
		{name: "missing key defaults to enabled", values: map[string]string{}, want: true},
		{name: "empty value stays enabled", values: map[string]string{SettingKeySubscriptionEnabled: ""}, want: true},
		{name: "explicit true", values: map[string]string{SettingKeySubscriptionEnabled: "true"}, want: true},
		{name: "explicit false disables", values: map[string]string{SettingKeySubscriptionEnabled: "false"}, want: false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			svc := NewSettingService(&settingPublicRepoStub{values: tc.values}, &config.Config{})

			settings, err := svc.GetPublicSettings(context.Background())
			require.NoError(t, err)
			require.Equal(t, tc.want, settings.SubscriptionEnabled)
		})
	}
}

// The SSR injection payload must mirror the switch so the opt-out flag does not
// flicker off on first render before the async public-settings fetch resolves.
func TestSettingService_GetPublicSettingsForInjection_MirrorsSubscriptionEnabled(t *testing.T) {
	for _, value := range []string{"false", "true"} {
		repo := &settingPublicRepoStub{values: map[string]string{SettingKeySubscriptionEnabled: value}}
		svc := NewSettingService(repo, &config.Config{})

		raw, err := svc.GetPublicSettingsForInjection(context.Background())
		require.NoError(t, err)
		payload, ok := raw.(*PublicSettingsInjectionPayload)
		require.True(t, ok)
		require.Equal(t, value == "true", payload.SubscriptionEnabled, "value=%q", value)
	}
}

// payment_balance_disabled is exposed publicly so the user shell can derive the site
// billing mode (recharge & subscription / recharge only / subscription only) before any
// authenticated checkout call. Strict true, mirroring the payment-config parser.
func TestSettingService_GetPublicSettings_PaymentBalanceDisabledStrictTrue(t *testing.T) {
	cases := []struct {
		name  string
		value map[string]string
		want  bool
	}{
		{name: "missing key stays enabled", value: map[string]string{}, want: false},
		{name: "explicit false", value: map[string]string{SettingBalancePayDisabled: "false"}, want: false},
		{name: "explicit true disables balance recharge", value: map[string]string{SettingBalancePayDisabled: "true"}, want: true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			svc := NewSettingService(&settingPublicRepoStub{values: tc.value}, &config.Config{})

			settings, err := svc.GetPublicSettings(context.Background())
			require.NoError(t, err)
			require.Equal(t, tc.want, settings.PaymentBalanceDisabled)

			raw, err := svc.GetPublicSettingsForInjection(context.Background())
			require.NoError(t, err)
			payload, ok := raw.(*PublicSettingsInjectionPayload)
			require.True(t, ok)
			require.Equal(t, tc.want, payload.PaymentBalanceDisabled)
		})
	}
}

func TestSettingService_GetPublicSettings_MCPEnabledFollowsExplicitPublicURL(t *testing.T) {
	for _, tc := range []struct {
		publicURL, frontendURL string
		want                   bool
	}{
		{"https://api.example.com/api/v1/mcp", "", true},
		// A frontend URL alone never enables MCP.
		{"", "https://platform.example.com", false},
		{"  ", "", false},
	} {
		cfg := &config.Config{MCP: config.MCPConfig{PublicURL: tc.publicURL}}
		cfg.Server.FrontendURL = tc.frontendURL
		settings, err := NewSettingService(&settingPublicRepoStub{values: map[string]string{}}, cfg).GetPublicSettings(context.Background())
		require.NoError(t, err)
		require.Equal(t, tc.want, settings.MCPEnabled, tc)
		payload, err := NewSettingService(&settingPublicRepoStub{values: map[string]string{}}, cfg).GetPublicSettingsForInjection(context.Background())
		require.NoError(t, err)
		encoded, err := json.Marshal(payload)
		require.NoError(t, err)
		require.Contains(t, string(encoded), fmt.Sprintf(`"mcp_enabled":%t`, tc.want))
	}
}

func TestDefaultLoginAgreementDocuments_PopulatesAllBuiltInKYBDocuments(t *testing.T) {
	docs := defaultLoginAgreementDocuments()
	require.Len(t, docs, 4)

	byID := make(map[string]LoginAgreementDocument, len(docs))
	for _, doc := range docs {
		require.NotEmpty(t, doc.ID)
		require.NotEmpty(t, doc.Title)
		require.NotEmpty(t, doc.ContentMD, "built-in document %q must have non-empty Markdown content", doc.ID)
		byID[doc.ID] = doc
	}

	terms := byID["terms"].ContentMD
	require.Contains(t, terms, "Product Usage Rules")
	require.Contains(t, terms, "Zero Data Retention")
	require.Contains(t, terms, "AS IS")
	require.Contains(t, terms, "Limitation of Liability")
	require.Contains(t, terms, "User Breach")
	require.Contains(t, terms, "Indemnification")
	require.Contains(t, terms, "产品使用规则")
	require.Contains(t, terms, "免责声明")
	require.Contains(t, terms, "用户违约责任")

	usagePolicy := byID["usage-policy"].ContentMD
	require.Contains(t, usagePolicy, "Acceptable Use Policy")
	require.Contains(t, usagePolicy, "使用政策")

	supportedRegions := byID["supported-regions"].ContentMD
	require.Contains(t, supportedRegions, "Sanctioned")
	require.Contains(t, supportedRegions, "支持的国家和地区")

	serviceTerms := byID["service-specific-terms"].ContentMD
	require.Contains(t, serviceTerms, "Chargeback")
	require.Contains(t, serviceTerms, "服务特定条款")
}

func TestParseLoginAgreementDocuments_BackfillsEmptyLegacyBuiltInsAndPreservesCustomContent(t *testing.T) {
	legacyRaw := `[
		{"id":"terms","title":"服务条款","content_md":""},
		{"id":"usage-policy","title":"Custom Usage Policy","content_md":"   "},
		{"id":"supported-regions","title":"支持的国家和地区","content_md":"# Custom Regions Override"},
		{"id":"service-specific-terms","title":"服务特定条款","content_md":""},
		{"id":"custom-addendum","title":"Enterprise Addendum","content_md":""}
	]`

	parsed := parseLoginAgreementDocuments(legacyRaw)
	require.Len(t, parsed, 5)

	defaults := defaultLoginAgreementDocumentsByID()

	// Empty legacy built-in docs get backfilled while preserving existing title
	require.Equal(t, "terms", parsed[0].ID)
	require.Equal(t, "服务条款", parsed[0].Title)
	require.Equal(t, defaults["terms"].ContentMD, parsed[0].ContentMD)

	require.Equal(t, "usage-policy", parsed[1].ID)
	require.Equal(t, "Custom Usage Policy", parsed[1].Title)
	require.Equal(t, defaults["usage-policy"].ContentMD, parsed[1].ContentMD)

	// Non-empty admin-authored content is never overwritten
	require.Equal(t, "supported-regions", parsed[2].ID)
	require.Equal(t, "支持的国家和地区", parsed[2].Title)
	require.Equal(t, "# Custom Regions Override", parsed[2].ContentMD)

	// Empty service-specific-terms gets backfilled
	require.Equal(t, "service-specific-terms", parsed[3].ID)
	require.Equal(t, defaults["service-specific-terms"].ContentMD, parsed[3].ContentMD)

	// Non-built-in custom doc with empty content stays untouched
	require.Equal(t, "custom-addendum", parsed[4].ID)
	require.Equal(t, "Enterprise Addendum", parsed[4].Title)
	require.Equal(t, "", parsed[4].ContentMD)
}

func TestSettingService_GetPublicSettings_BackfillsLegacyEmptyLoginAgreementDocuments(t *testing.T) {
	repo := &settingPublicRepoStub{
		values: map[string]string{
			SettingKeyLoginAgreementDocuments: `[{"id":"terms","title":"服务条款","content_md":""}]`,
		},
	}
	svc := NewSettingService(repo, &config.Config{})

	settings, err := svc.GetPublicSettings(context.Background())
	require.NoError(t, err)
	require.Len(t, settings.LoginAgreementDocuments, 1)
	require.Equal(t, "terms", settings.LoginAgreementDocuments[0].ID)
	require.Equal(t, "服务条款", settings.LoginAgreementDocuments[0].Title)
	require.NotEmpty(t, settings.LoginAgreementDocuments[0].ContentMD)
	require.Contains(t, settings.LoginAgreementDocuments[0].ContentMD, "Limitation of Liability")
}
