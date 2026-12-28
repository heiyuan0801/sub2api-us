package handler

import (
	"context"
	"encoding/json"
	"net/http"
	"strings"

	dbent "github.com/Wei-Shaw/sub2api/ent"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/gin-gonic/gin"
)

const (
	oauthRegistrationAttributionCookie  = "oauth_registration_attribution"
	oauthRegistrationAttributionKey     = "registration_attribution"
	oauthRegistrationAttributionFormKey = "oauth_registration_attribution_form"
)

func extractRegistrationCountryCode(c *gin.Context) string {
	if c == nil || c.Request == nil {
		return ""
	}
	for _, header := range []string{"CF-IPCountry", "X-Vercel-IP-Country", "X-Country-Code"} {
		if val := strings.TrimSpace(c.GetHeader(header)); val != "" {
			return val
		}
	}
	return ""
}

func extractRegistrationRequestMeta(c *gin.Context, hasInvite, hasPromo bool) service.RegistrationRequestMeta {
	if c == nil || c.Request == nil {
		return service.RegistrationRequestMeta{
			HasInvite: hasInvite,
			HasPromo:  hasPromo,
		}
	}
	return service.RegistrationRequestMeta{
		ClientIP:       resolveRegistrationClientIP(c),
		CountryCode:    extractRegistrationCountryCode(c),
		AcceptLanguage: c.GetHeader("Accept-Language"),
		HasInvite:      hasInvite,
		HasPromo:       hasPromo,
	}
}

func captureOAuthRegistrationAttribution(c *gin.Context, secure bool) {
	attribution := service.ParseRegistrationAttribution([]byte(c.Query(oauthRegistrationAttributionKey)))
	// Free text can contain personal details. Only accept it in request bodies
	// so OAuth start URLs and referrers never become a second source of it.
	attribution.SourceNote = ""
	if value, found := c.Get(oauthRegistrationAttributionFormKey); found {
		if form, ok := value.(service.RegistrationAttribution); ok {
			attribution = mergeOAuthRegistrationAttribution(attribution, form)
		}
	}
	if attribution == (service.RegistrationAttribution{}) {
		clearOAuthRegistrationAttribution(c, secure)
		return
	}
	body, err := json.Marshal(attribution)
	if err != nil || len(body) > service.MaxRegistrationAttributionBytes {
		clearOAuthRegistrationAttribution(c, secure)
		return
	}
	http.SetCookie(c.Writer, &http.Cookie{
		Name: oauthRegistrationAttributionCookie, Value: encodeCookieValue(string(body)),
		Path: oauthPendingBrowserCookiePath, MaxAge: oauthPendingCookieMaxAgeSec,
		HttpOnly: true, Secure: secure, SameSite: http.SameSiteLaxMode,
	})
}

func clearOAuthRegistrationAttribution(c *gin.Context, secure bool) {
	http.SetCookie(c.Writer, &http.Cookie{
		Name: oauthRegistrationAttributionCookie, Path: oauthPendingBrowserCookiePath,
		MaxAge: -1, HttpOnly: true, Secure: secure, SameSite: http.SameSiteLaxMode,
	})
}

func readOAuthRegistrationAttribution(c *gin.Context) string {
	raw, err := readCookieDecoded(c, oauthRegistrationAttributionCookie)
	if err != nil {
		return ""
	}
	return raw
}

func hasOAuthSignupInviteSignal(c *gin.Context) bool {
	if c == nil || c.Request == nil {
		return false
	}
	if strings.TrimSpace(c.Query("aff_code")) != "" || strings.TrimSpace(c.Query("aff")) != "" {
		return true
	}
	for _, cookieName := range []string{emailOAuthAffiliateCookie, "linuxdo_oauth_aff_code", "oidc_oauth_aff_code", "wechat_oauth_aff_code", "dingtalk_oauth_aff_code"} {
		if val, err := readCookieDecoded(c, cookieName); err == nil && strings.TrimSpace(val) != "" {
			return true
		}
	}
	return false
}

func oauthRegistrationContext(c *gin.Context, pending *dbent.PendingAuthSession, submitted json.RawMessage) context.Context {
	raw := ""
	if pending == nil {
		raw = readOAuthRegistrationAttribution(c)
	} else {
		raw = pendingSessionStringValue(pending.LocalFlowState, oauthRegistrationAttributionKey)
	}
	attribution := mergeOAuthRegistrationAttribution(service.ParseRegistrationAttribution([]byte(raw)), service.ParseRegistrationAttribution(submitted))
	hasInvite := hasOAuthSignupInviteSignal(c)
	hasPromo := strings.TrimSpace(readOAuthPromoCode(c)) != ""
	attribution = service.EnrichRegistrationAttribution(attribution, extractRegistrationRequestMeta(c, hasInvite, hasPromo))
	clientIP := resolveRegistrationClientIP(c)
	festivalDevice, devSig := resolveRegistrationDeviceSignals(c, true, isRequestHTTPS(c))
	ctx := service.WithFestivalContext(c.Request.Context(), service.FestivalSignal{IP: clientIP, Device: festivalDevice})
	ctx = service.WithRegistrationAttribution(ctx, attribution)
	ctx = service.WithTrialCreditClientIP(ctx, clientIP)
	if clientIP != "" {
		ctx = service.WithRegistrationClientIP(ctx, clientIP)
	}
	if devSig.HasAny() {
		ctx = service.WithRegistrationDeviceSignals(ctx, devSig)
	}
	return ctx
}

func mergeOAuthRegistrationAttribution(attribution, selected service.RegistrationAttribution) service.RegistrationAttribution {
	if selected.SelectedSource != "" {
		attribution.SelectedSource = selected.SelectedSource
		attribution.SourceNote = selected.SourceNote
	}
	// Campaign fields captured when the OAuth flow started take precedence
	// over form metadata sent by a callback on the same browser.
	if attribution.UTMSource == "" && attribution.UTMMedium == "" && attribution.UTMCampaign == "" && attribution.UTMContent == "" && attribution.UTMTerm == "" {
		attribution.UTMSource = selected.UTMSource
		attribution.UTMMedium = selected.UTMMedium
		attribution.UTMCampaign = selected.UTMCampaign
		attribution.UTMContent = selected.UTMContent
		attribution.UTMTerm = selected.UTMTerm
	}
	if attribution.ReferrerHost == "" && selected.ReferrerHost != "" {
		attribution.ReferrerHost = selected.ReferrerHost
		attribution.ReferrerURL = selected.ReferrerURL
	}
	if attribution.LandingPath == "" && selected.LandingPath != "" {
		attribution.LandingPath = selected.LandingPath
	}
	if attribution.ClickIDType == "" && selected.ClickIDType != "" {
		attribution.ClickIDType = selected.ClickIDType
	}
	return attribution
}
