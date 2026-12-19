package service

import (
	"context"
	"encoding/json"
	"net/url"
	"strings"
	"time"
	"unicode"

	"github.com/Wei-Shaw/sub2api/internal/pkg/pagination"
)

const (
	MaxRegistrationAttributionBytes = 2048
	RegistrationSourceUnknown       = "unknown"

	RegistrationDimensionSelected    = "selected"
	RegistrationDimensionUTM         = "utm"
	RegistrationDimensionAutoSource  = "auto_source"
	RegistrationDimensionAutoChannel = "auto_channel"
	RegistrationDimensionCountry     = "country"
	RegistrationDimensionLandingPage = "landing_page"

	RegistrationChannelAISearch         = "ai_search"
	RegistrationChannelOrganicSearch    = "organic_search"
	RegistrationChannelPaidAds          = "paid_ads"
	RegistrationChannelReferralInvite   = "referral_invite"
	RegistrationChannelSocial           = "social"
	RegistrationChannelDevCommunity     = "developer_community"
	RegistrationChannelEmailCampaign    = "email_campaign"
	RegistrationChannelContentLanding   = "content_landing"
	RegistrationChannelExternalReferral = "external_referral"
	RegistrationChannelDirect           = "direct"
)

// RegistrationAttribution describes how a user reached the registration page.
// User.SignupSource remains the authentication provider used for signup grants.
type RegistrationAttribution struct {
	SelectedSource  string `json:"selected_source,omitempty"`
	SourceNote      string `json:"source_note,omitempty"`
	UTMSource       string `json:"utm_source,omitempty"`
	UTMMedium       string `json:"utm_medium,omitempty"`
	UTMCampaign     string `json:"utm_campaign,omitempty"`
	UTMContent      string `json:"utm_content,omitempty"`
	UTMTerm         string `json:"utm_term,omitempty"`
	ReferrerHost    string `json:"referrer_host,omitempty"`
	ReferrerURL     string `json:"referrer_url,omitempty"`
	LandingPath     string `json:"landing_path,omitempty"`
	ClickIDType     string `json:"click_id_type,omitempty"`
	DetectedChannel string `json:"detected_channel,omitempty"`
	DetectedSource  string `json:"detected_source,omitempty"`
	CountryCode     string `json:"country_code,omitempty"`
	RegistrationIP  string `json:"registration_ip,omitempty"`
	AcceptLanguage  string `json:"accept_language,omitempty"`
}

// RegistrationRequestMeta carries server-observed signals added during registration.
type RegistrationRequestMeta struct {
	ClientIP       string
	CountryCode    string
	AcceptLanguage string
	HasInvite      bool
	HasPromo       bool
}

func IsSelectedRegistrationSource(source string) bool {
	switch source {
	case "google", "bing", "friend", "telegram", "discord", "github", "youtube", "reddit", "x", "blog_forum", "other":
		return true
	default:
		return false
	}
}

func IsRegistrationDimension(dim string) bool {
	switch dim {
	case RegistrationDimensionSelected,
		RegistrationDimensionUTM,
		RegistrationDimensionAutoSource,
		RegistrationDimensionAutoChannel,
		RegistrationDimensionCountry,
		RegistrationDimensionLandingPage:
		return true
	default:
		return false
	}
}

func IsAllowedClickIDType(clickType string) bool {
	switch clickType {
	case "gclid", "gbraid", "wbraid", "msclkid", "fbclid", "ttclid", "yclid", "twclid", "rdt_cid", "li_fat_id", "ref":
		return true
	default:
		return false
	}
}

// ParseRegistrationAttribution ignores absent or malformed optional metadata so
// that customers using an older client or a malformed campaign URL can sign up.
// Server-derived fields (detected_channel, detected_source, country_code,
// registration_ip, accept_language) are intentionally ignored from client payloads.
func ParseRegistrationAttribution(raw []byte) RegistrationAttribution {
	var parsed RegistrationAttribution
	if len(raw) == 0 || len(raw) > MaxRegistrationAttributionBytes || json.Unmarshal(raw, &parsed) != nil {
		return RegistrationAttribution{}
	}
	var attribution RegistrationAttribution
	attribution.SelectedSource = strings.ToLower(strings.TrimSpace(parsed.SelectedSource))
	if !IsSelectedRegistrationSource(attribution.SelectedSource) {
		attribution.SelectedSource = ""
	}
	if attribution.SelectedSource == "other" {
		attribution.SourceNote = cleanRegistrationAttributionValue(parsed.SourceNote, 240)
	}
	attribution.UTMSource = strings.ToLower(cleanRegistrationAttributionValue(parsed.UTMSource, 120))
	if attribution.UTMSource == RegistrationSourceUnknown {
		attribution.UTMSource = ""
	}
	attribution.UTMMedium = cleanRegistrationAttributionValue(parsed.UTMMedium, 120)
	attribution.UTMCampaign = cleanRegistrationAttributionValue(parsed.UTMCampaign, 120)
	attribution.UTMContent = cleanRegistrationAttributionValue(parsed.UTMContent, 120)
	attribution.UTMTerm = cleanRegistrationAttributionValue(parsed.UTMTerm, 120)

	attribution.ReferrerHost, attribution.ReferrerURL = sanitizeReferrer(parsed.ReferrerHost, parsed.ReferrerURL)
	attribution.LandingPath = sanitizeLandingPath(parsed.LandingPath)
	clickType := strings.ToLower(cleanRegistrationAttributionValue(parsed.ClickIDType, 32))
	if IsAllowedClickIDType(clickType) {
		attribution.ClickIDType = clickType
	}
	return attribution
}

// EnrichRegistrationAttribution attaches server-observed request signals (IP, country,
// Accept-Language) and runs the automatic channel/source classifier.
func EnrichRegistrationAttribution(attribution RegistrationAttribution, meta RegistrationRequestMeta) RegistrationAttribution {
	if ip := cleanRegistrationAttributionValue(meta.ClientIP, 64); ip != "" {
		attribution.RegistrationIP = ip
	}
	if country := normalizeCountryCode(meta.CountryCode); country != "" {
		attribution.CountryCode = country
	}
	if lang := parsePrimaryAcceptLanguage(meta.AcceptLanguage); lang != "" {
		attribution.AcceptLanguage = lang
	}
	channel, source := ClassifyRegistrationAttribution(attribution, meta.HasInvite, meta.HasPromo)
	attribution.DetectedChannel = channel
	attribution.DetectedSource = source
	return attribution
}

// ClassifyRegistrationAttribution automatically classifies a registration into a
// macro acquisition channel and a canonical source using priority rules:
// 1. Paid ad click IDs or paid UTM medium
// 2. Explicit UTM source
// 3. External referrer hostname (AI search, search engines, social, dev communities, webmail, other domains)
// 4. Friend invite / promo code
// 5. Stripped-referrer content / festival landing page
// 6. Self-reported selected_source
// 7. Direct visit
func ClassifyRegistrationAttribution(attr RegistrationAttribution, hasInvite, hasPromo bool) (channel, source string) {
	// 1. Paid Ads click IDs
	switch strings.ToLower(strings.TrimSpace(attr.ClickIDType)) {
	case "gclid", "gbraid", "wbraid":
		return RegistrationChannelPaidAds, "google_ads"
	case "msclkid":
		return RegistrationChannelPaidAds, "bing_ads"
	case "fbclid":
		return RegistrationChannelPaidAds, "meta_ads"
	case "ttclid":
		return RegistrationChannelPaidAds, "tiktok_ads"
	case "yclid":
		return RegistrationChannelPaidAds, "yandex_ads"
	case "twclid":
		return RegistrationChannelPaidAds, "x_ads"
	case "rdt_cid":
		return RegistrationChannelPaidAds, "reddit_ads"
	case "li_fat_id":
		return RegistrationChannelPaidAds, "linkedin_ads"
	}

	utmSource := strings.ToLower(strings.TrimSpace(attr.UTMSource))
	utmMedium := strings.ToLower(strings.TrimSpace(attr.UTMMedium))

	// Paid UTM medium
	if isPaidMedium(utmMedium) {
		if ch, src, ok := classifyKnownSourceToken(utmSource); ok {
			_ = ch
			return RegistrationChannelPaidAds, src
		}
		if utmSource != "" {
			return RegistrationChannelPaidAds, utmSource
		}
		return RegistrationChannelPaidAds, "paid_ads"
	}

	// 2. Explicit UTM source / medium
	if utmSource != "" {
		if ch, src, ok := classifyKnownSourceToken(utmSource); ok {
			return ch, src
		}
		if utmMedium == "email" || utmMedium == "newsletter" {
			return RegistrationChannelEmailCampaign, utmSource
		}
		if utmMedium == "social" || utmMedium == "social-media" {
			return RegistrationChannelSocial, utmSource
		}
		if utmMedium == "referral" || utmMedium == "invite" || utmMedium == "affiliate" {
			return RegistrationChannelReferralInvite, utmSource
		}
		return RegistrationChannelExternalReferral, utmSource
	}
	if utmMedium == "email" || utmMedium == "newsletter" {
		return RegistrationChannelEmailCampaign, "email"
	}

	// 3. External referrer host (auto-captured from document.referrer)
	refHost := normalizeReferrerHost(attr.ReferrerHost)
	if refHost != "" {
		if ch, src, ok := classifyReferrerHost(refHost); ok {
			return ch, src
		}
		return RegistrationChannelExternalReferral, refHost
	}

	// 4. Invite / promo code
	if hasInvite {
		return RegistrationChannelReferralInvite, "friend_invite"
	}
	if hasPromo {
		return RegistrationChannelReferralInvite, "promo_code"
	}

	// 5. Stripped-referrer landing page hints (e.g. privacy browsers, Telegram, WeChat, iOS apps)
	if ch, src, ok := classifyLandingPathHint(attr.LandingPath); ok {
		return ch, src
	}

	// 6. Self-reported fallback
	if attr.SelectedSource != "" {
		return classifySelectedSource(attr.SelectedSource)
	}

	// 7. Direct
	return RegistrationChannelDirect, "direct"
}

func isPaidMedium(medium string) bool {
	switch medium {
	case "cpc", "ppc", "paid", "paid_search", "paid-search", "paid_social", "paid-social", "display", "ads", "ad", "sponsored", "sem":
		return true
	default:
		return false
	}
}

func classifyKnownSourceToken(token string) (string, string, bool) {
	t := strings.ToLower(strings.TrimSpace(token))
	if t == "" {
		return "", "", false
	}
	if ch, src, ok := classifyReferrerHost(t); ok {
		return ch, src, true
	}
	switch t {
	// AI Search & Assistants
	case "chatgpt", "openai", "gpt":
		return RegistrationChannelAISearch, "chatgpt", true
	case "perplexity":
		return RegistrationChannelAISearch, "perplexity", true
	case "claude", "anthropic":
		return RegistrationChannelAISearch, "claude", true
	case "gemini", "bard":
		return RegistrationChannelAISearch, "gemini", true
	case "grok", "xai":
		return RegistrationChannelAISearch, "grok", true
	case "deepseek":
		return RegistrationChannelAISearch, "deepseek", true
	case "kimi", "moonshot":
		return RegistrationChannelAISearch, "kimi", true
	case "copilot":
		return RegistrationChannelAISearch, "copilot", true
	case "poe":
		return RegistrationChannelAISearch, "poe", true
	case "phind":
		return RegistrationChannelAISearch, "phind", true
	case "kagi":
		return RegistrationChannelAISearch, "kagi", true

	// Search Engines
	case "google":
		return RegistrationChannelOrganicSearch, "google_search", true
	case "bing":
		return RegistrationChannelOrganicSearch, "bing_search", true
	case "yandex":
		return RegistrationChannelOrganicSearch, "yandex_search", true
	case "duckduckgo", "ddg":
		return RegistrationChannelOrganicSearch, "duckduckgo", true
	case "baidu":
		return RegistrationChannelOrganicSearch, "baidu", true
	case "yahoo":
		return RegistrationChannelOrganicSearch, "yahoo_search", true
	case "brave":
		return RegistrationChannelOrganicSearch, "brave_search", true
	case "naver":
		return RegistrationChannelOrganicSearch, "naver", true

	// Email & Festival Campaigns
	case "festival", "christmas", "holiday", "newyear":
		return RegistrationChannelEmailCampaign, "festival_campaign", true
	case "email", "newsletter", "resend", "broadcast", "edm":
		return RegistrationChannelEmailCampaign, "email", true

	// Invites & Referrals
	case "friend", "invite", "referral", "aff", "affiliate", "share", "poster":
		return RegistrationChannelReferralInvite, "friend_invite", true

	// Social
	case "x", "twitter":
		return RegistrationChannelSocial, "x", true
	case "reddit":
		return RegistrationChannelSocial, "reddit", true
	case "youtube", "yt":
		return RegistrationChannelSocial, "youtube", true
	case "telegram", "tg":
		return RegistrationChannelSocial, "telegram", true
	case "discord":
		return RegistrationChannelSocial, "discord", true
	case "facebook", "fb", "meta":
		return RegistrationChannelSocial, "facebook", true
	case "instagram", "ig":
		return RegistrationChannelSocial, "instagram", true
	case "linkedin":
		return RegistrationChannelSocial, "linkedin", true
	case "tiktok":
		return RegistrationChannelSocial, "tiktok", true
	case "threads":
		return RegistrationChannelSocial, "threads", true
	case "vk", "vkontakte":
		return RegistrationChannelSocial, "vk", true
	case "bilibili", "b站":
		return RegistrationChannelSocial, "bilibili", true
	case "xiaohongshu", "xhs", "rednote":
		return RegistrationChannelSocial, "xiaohongshu", true
	case "weibo":
		return RegistrationChannelSocial, "weibo", true
	case "zhihu":
		return RegistrationChannelSocial, "zhihu", true
	case "wechat", "weixin":
		return RegistrationChannelSocial, "wechat", true
	case "bluesky", "bsky":
		return RegistrationChannelSocial, "bluesky", true

	// Developer Communities & Directories
	case "github":
		return RegistrationChannelDevCommunity, "github", true
	case "hackernews", "hn", "ycombinator":
		return RegistrationChannelDevCommunity, "hackernews", true
	case "linuxdo", "linux_do":
		return RegistrationChannelDevCommunity, "linuxdo", true
	case "v2ex":
		return RegistrationChannelDevCommunity, "v2ex", true
	case "producthunt", "ph":
		return RegistrationChannelDevCommunity, "producthunt", true
	case "devto", "dev_to":
		return RegistrationChannelDevCommunity, "devto", true
	case "medium":
		return RegistrationChannelDevCommunity, "medium", true
	case "substack":
		return RegistrationChannelDevCommunity, "substack", true
	case "stackoverflow":
		return RegistrationChannelDevCommunity, "stackoverflow", true
	case "huggingface", "hf":
		return RegistrationChannelDevCommunity, "huggingface", true
	case "alternativeto":
		return RegistrationChannelDevCommunity, "alternativeto", true
	case "saashub":
		return RegistrationChannelDevCommunity, "saashub", true
	case "futuretools":
		return RegistrationChannelDevCommunity, "futuretools", true
	case "taaft", "theresanaiforthat":
		return RegistrationChannelDevCommunity, "theresanaiforthat", true
	case "toolify":
		return RegistrationChannelDevCommunity, "toolify", true
	case "habr":
		return RegistrationChannelDevCommunity, "habr", true
	case "blog", "blog_forum", "forum", "docs":
		return RegistrationChannelDevCommunity, "blog_forum", true
	}
	return "", "", false
}

func hostMatches(host, domain string) bool {
	return host == domain || strings.HasSuffix(host, "."+domain)
}

func classifyReferrerHost(rawHost string) (string, string, bool) {
	host := normalizeReferrerHost(rawHost)
	if host == "" {
		return "", "", false
	}

	// AI Search & Assistants (check before google.* so gemini.google.com matches AI search first!)
	switch {
	case hostMatches(host, "chatgpt.com") || host == "chat.openai.com" || hostMatches(host, "openai.com"):
		return RegistrationChannelAISearch, "chatgpt", true
	case hostMatches(host, "perplexity.ai"):
		return RegistrationChannelAISearch, "perplexity", true
	case hostMatches(host, "claude.ai"):
		return RegistrationChannelAISearch, "claude", true
	case hostMatches(host, "gemini.google.com") || hostMatches(host, "notebooklm.google.com") || hostMatches(host, "aistudio.google.com"):
		return RegistrationChannelAISearch, "gemini", true
	case hostMatches(host, "grok.com") || hostMatches(host, "x.ai"):
		return RegistrationChannelAISearch, "grok", true
	case hostMatches(host, "deepseek.com"):
		return RegistrationChannelAISearch, "deepseek", true
	case hostMatches(host, "kimi.moonshot.cn") || hostMatches(host, "kimi.com"):
		return RegistrationChannelAISearch, "kimi", true
	case hostMatches(host, "copilot.microsoft.com"):
		return RegistrationChannelAISearch, "copilot", true
	case hostMatches(host, "poe.com"):
		return RegistrationChannelAISearch, "poe", true
	case hostMatches(host, "phind.com"):
		return RegistrationChannelAISearch, "phind", true
	case hostMatches(host, "you.com"):
		return RegistrationChannelAISearch, "you_ai", true
	case hostMatches(host, "meta.ai"):
		return RegistrationChannelAISearch, "meta_ai", true
	case hostMatches(host, "kagi.com"):
		return RegistrationChannelAISearch, "kagi", true
	}

	// Webmail (check before google.*/yandex.*/yahoo.*)
	switch {
	case host == "mail.google.com" ||
		hostMatches(host, "outlook.live.com") ||
		hostMatches(host, "outlook.office.com") ||
		hostMatches(host, "outlook.office365.com") ||
		host == "mail.yahoo.com" ||
		host == "mail.qq.com" ||
		host == "mail.163.com" ||
		host == "mail.126.com" ||
		host == "mail.yandex.ru" ||
		host == "mail.yandex.com" ||
		hostMatches(host, "mail.ru") ||
		hostMatches(host, "proton.me") ||
		hostMatches(host, "protonmail.com"):
		return RegistrationChannelEmailCampaign, "email", true
	}

	// Organic Search Engines (including regional TLDs like google.co.jp, google.com.br, yandex.ru)
	switch {
	case isGoogleSearchHost(host):
		return RegistrationChannelOrganicSearch, "google_search", true
	case hostMatches(host, "bing.com"):
		return RegistrationChannelOrganicSearch, "bing_search", true
	case isYandexSearchHost(host):
		return RegistrationChannelOrganicSearch, "yandex_search", true
	case hostMatches(host, "duckduckgo.com"):
		return RegistrationChannelOrganicSearch, "duckduckgo", true
	case hostMatches(host, "baidu.com"):
		return RegistrationChannelOrganicSearch, "baidu", true
	case hostMatches(host, "search.yahoo.com") || host == "yahoo.com" || host == "search.yahoo.co.jp":
		return RegistrationChannelOrganicSearch, "yahoo_search", true
	case hostMatches(host, "search.brave.com"):
		return RegistrationChannelOrganicSearch, "brave_search", true
	case hostMatches(host, "ecosia.org"):
		return RegistrationChannelOrganicSearch, "ecosia", true
	case hostMatches(host, "naver.com"):
		return RegistrationChannelOrganicSearch, "naver", true
	case hostMatches(host, "sogou.com"):
		return RegistrationChannelOrganicSearch, "sogou", true
	case host == "so.com" || strings.HasSuffix(host, ".so.com"):
		return RegistrationChannelOrganicSearch, "360_search", true
	case hostMatches(host, "qwant.com"):
		return RegistrationChannelOrganicSearch, "qwant", true
	case hostMatches(host, "startpage.com"):
		return RegistrationChannelOrganicSearch, "startpage", true
	case hostMatches(host, "seznam.cz"):
		return RegistrationChannelOrganicSearch, "seznam", true
	}

	// Social Media & Messengers
	switch {
	case host == "t.co" || hostMatches(host, "x.com") || hostMatches(host, "twitter.com"):
		return RegistrationChannelSocial, "x", true
	case hostMatches(host, "reddit.com") || host == "redd.it":
		return RegistrationChannelSocial, "reddit", true
	case hostMatches(host, "youtube.com") || host == "youtu.be":
		return RegistrationChannelSocial, "youtube", true
	case host == "t.me" || hostMatches(host, "telegram.org") || hostMatches(host, "telegram.me"):
		return RegistrationChannelSocial, "telegram", true
	case hostMatches(host, "discord.com") || hostMatches(host, "discord.gg") || hostMatches(host, "discordapp.com"):
		return RegistrationChannelSocial, "discord", true
	case hostMatches(host, "facebook.com") || host == "fb.com" || host == "fb.me":
		return RegistrationChannelSocial, "facebook", true
	case hostMatches(host, "instagram.com"):
		return RegistrationChannelSocial, "instagram", true
	case hostMatches(host, "linkedin.com") || host == "lnkd.in":
		return RegistrationChannelSocial, "linkedin", true
	case hostMatches(host, "tiktok.com"):
		return RegistrationChannelSocial, "tiktok", true
	case hostMatches(host, "threads.net"):
		return RegistrationChannelSocial, "threads", true
	case hostMatches(host, "vk.com") || hostMatches(host, "vk.ru"):
		return RegistrationChannelSocial, "vk", true
	case hostMatches(host, "bilibili.com") || host == "b23.tv":
		return RegistrationChannelSocial, "bilibili", true
	case hostMatches(host, "xiaohongshu.com") || host == "xhslink.com":
		return RegistrationChannelSocial, "xiaohongshu", true
	case hostMatches(host, "weibo.com") || hostMatches(host, "weibo.cn"):
		return RegistrationChannelSocial, "weibo", true
	case hostMatches(host, "zhihu.com"):
		return RegistrationChannelSocial, "zhihu", true
	case hostMatches(host, "bsky.app"):
		return RegistrationChannelSocial, "bluesky", true
	}

	// Developer Communities, Tech Forums & AI Directories
	switch {
	case hostMatches(host, "github.com") || hostMatches(host, "github.io"):
		return RegistrationChannelDevCommunity, "github", true
	case host == "news.ycombinator.com":
		return RegistrationChannelDevCommunity, "hackernews", true
	case hostMatches(host, "linux.do"):
		return RegistrationChannelDevCommunity, "linuxdo", true
	case hostMatches(host, "v2ex.com"):
		return RegistrationChannelDevCommunity, "v2ex", true
	case hostMatches(host, "producthunt.com"):
		return RegistrationChannelDevCommunity, "producthunt", true
	case hostMatches(host, "dev.to"):
		return RegistrationChannelDevCommunity, "devto", true
	case hostMatches(host, "medium.com"):
		return RegistrationChannelDevCommunity, "medium", true
	case hostMatches(host, "substack.com"):
		return RegistrationChannelDevCommunity, "substack", true
	case hostMatches(host, "stackoverflow.com"):
		return RegistrationChannelDevCommunity, "stackoverflow", true
	case hostMatches(host, "huggingface.co"):
		return RegistrationChannelDevCommunity, "huggingface", true
	case hostMatches(host, "alternativeto.net"):
		return RegistrationChannelDevCommunity, "alternativeto", true
	case hostMatches(host, "saashub.com"):
		return RegistrationChannelDevCommunity, "saashub", true
	case hostMatches(host, "futuretools.io"):
		return RegistrationChannelDevCommunity, "futuretools", true
	case hostMatches(host, "theresanaiforthat.com"):
		return RegistrationChannelDevCommunity, "theresanaiforthat", true
	case hostMatches(host, "toolify.ai"):
		return RegistrationChannelDevCommunity, "toolify", true
	case hostMatches(host, "futurepedia.io"):
		return RegistrationChannelDevCommunity, "futurepedia", true
	case hostMatches(host, "habr.com"):
		return RegistrationChannelDevCommunity, "habr", true
	case hostMatches(host, "vc.ru"):
		return RegistrationChannelDevCommunity, "vc_ru", true
	case hostMatches(host, "dtf.ru"):
		return RegistrationChannelDevCommunity, "dtf_ru", true
	case hostMatches(host, "pikabu.ru"):
		return RegistrationChannelDevCommunity, "pikabu", true
	case hostMatches(host, "4pda.to"):
		return RegistrationChannelDevCommunity, "4pda", true
	case hostMatches(host, "juejin.cn"):
		return RegistrationChannelDevCommunity, "juejin", true
	case hostMatches(host, "csdn.net"):
		return RegistrationChannelDevCommunity, "csdn", true
	case hostMatches(host, "qiita.com"):
		return RegistrationChannelDevCommunity, "qiita", true
	case hostMatches(host, "zenn.dev"):
		return RegistrationChannelDevCommunity, "zenn", true
	case hostMatches(host, "velog.io"):
		return RegistrationChannelDevCommunity, "velog", true
	}

	return "", "", false
}

func isGoogleSearchHost(host string) bool {
	if host == "google.com" || host == "encrypted.google.com" {
		return true
	}
	if strings.HasPrefix(host, "google.") {
		// e.g. google.de, google.co.jp, google.com.br, google.pl, google.ru
		rest := host[len("google."):]
		return rest != "" && !strings.Contains(rest, "usercontent")
	}
	return false
}

func isYandexSearchHost(host string) bool {
	if host == "ya.ru" || host == "yandex.ru" || host == "yandex.com" {
		return true
	}
	return strings.HasPrefix(host, "yandex.") && !strings.HasPrefix(host, "yandex.net")
}

func classifyLandingPathHint(landingPath string) (string, string, bool) {
	p := strings.ToLower(strings.TrimSpace(landingPath))
	if p == "" || p == "/" {
		return "", "", false
	}
	switch {
	case strings.HasPrefix(p, "/christmas") || strings.HasPrefix(p, "/festival"):
		return RegistrationChannelEmailCampaign, "festival_campaign", true
	case strings.HasPrefix(p, "/blog/") ||
		strings.HasPrefix(p, "/compare/") ||
		strings.HasPrefix(p, "/pricing/") ||
		strings.HasPrefix(p, "/guides/") ||
		strings.HasPrefix(p, "/docs/") ||
		strings.HasPrefix(p, "/models/") ||
		p == "/blog" || p == "/model-plaza" || p == "/quickstart":
		return RegistrationChannelContentLanding, "seo_landing", true
	default:
		return "", "", false
	}
}

func classifySelectedSource(selected string) (string, string) {
	switch selected {
	case "google":
		return RegistrationChannelOrganicSearch, "google_search"
	case "bing":
		return RegistrationChannelOrganicSearch, "bing_search"
	case "friend":
		return RegistrationChannelReferralInvite, "friend_invite"
	case "telegram", "discord", "youtube", "reddit", "x":
		return RegistrationChannelSocial, selected
	case "github", "blog_forum":
		return RegistrationChannelDevCommunity, selected
	default:
		return RegistrationChannelExternalReferral, selected
	}
}

func normalizeReferrerHost(raw string) string {
	h := strings.ToLower(cleanRegistrationAttributionValue(raw, 160))
	h = strings.TrimPrefix(h, "https://")
	h = strings.TrimPrefix(h, "http://")
	if idx := strings.IndexAny(h, "/?#"); idx >= 0 {
		h = h[:idx]
	}
	if idx := strings.IndexByte(h, ':'); idx >= 0 {
		h = h[:idx]
	}
	h = strings.TrimSuffix(h, ".")
	h = strings.TrimPrefix(h, "www.")
	h = strings.TrimPrefix(h, "m.")
	h = strings.TrimPrefix(h, "mobile.")
	h = strings.TrimPrefix(h, "l.")
	h = strings.TrimPrefix(h, "lm.")
	h = strings.TrimPrefix(h, "old.")
	h = strings.TrimPrefix(h, "away.")
	if h == "" || !strings.Contains(h, ".") || strings.ContainsAny(h, " \t@") {
		return ""
	}
	return h
}

func sanitizeReferrer(rawHost, rawURL string) (host, cleanURL string) {
	if trimmedURL := cleanRegistrationAttributionValue(rawURL, 320); trimmedURL != "" {
		if parsed, err := url.Parse(trimmedURL); err == nil && (parsed.Scheme == "http" || parsed.Scheme == "https") && parsed.Host != "" {
			host = normalizeReferrerHost(parsed.Hostname())
			// Strip query & fragment so third-party tokens or search queries are never persisted.
			parsed.User = nil
			parsed.RawQuery = ""
			parsed.Fragment = ""
			cleanURL = cleanRegistrationAttributionValue(parsed.String(), 320)
		}
	}
	if host == "" {
		host = normalizeReferrerHost(rawHost)
	}
	return host, cleanURL
}

func sanitizeLandingPath(raw string) string {
	p := cleanRegistrationAttributionValue(raw, 240)
	if p == "" {
		return ""
	}
	if idx := strings.IndexAny(p, "?#"); idx >= 0 {
		p = p[:idx]
	}
	p = strings.TrimSpace(p)
	if p == "" || !strings.HasPrefix(p, "/") {
		return ""
	}
	if len(p) > 1 {
		p = strings.TrimRight(p, "/")
	}
	return p
}

func normalizeCountryCode(raw string) string {
	code := strings.ToUpper(strings.TrimSpace(raw))
	if len(code) != 2 {
		return ""
	}
	if code == "XX" || code == "T1" {
		return ""
	}
	for i := 0; i < 2; i++ {
		if code[i] < 'A' || code[i] > 'Z' {
			return ""
		}
	}
	return code
}

func parsePrimaryAcceptLanguage(header string) string {
	cleaned := cleanRegistrationAttributionValue(header, 128)
	if cleaned == "" {
		return ""
	}
	first := cleaned
	if idx := strings.IndexByte(first, ','); idx >= 0 {
		first = first[:idx]
	}
	if idx := strings.IndexByte(first, ';'); idx >= 0 {
		first = first[:idx]
	}
	first = strings.TrimSpace(first)
	if first == "" || first == "*" {
		return ""
	}
	if len(first) > 32 {
		first = first[:32]
	}
	return first
}

func cleanRegistrationAttributionValue(value string, maxRunes int) string {
	value = strings.Map(func(r rune) rune {
		if unicode.IsControl(r) {
			return -1
		}
		return r
	}, value)
	runes := []rune(strings.TrimSpace(value))
	if len(runes) > maxRunes {
		runes = runes[:maxRunes]
	}
	return strings.TrimSpace(string(runes))
}

type registrationAttributionKey struct{}

// WithRegistrationAttribution is applied only by registration entry points.
func WithRegistrationAttribution(ctx context.Context, attribution RegistrationAttribution) context.Context {
	if (attribution == RegistrationAttribution{}) {
		return ctx
	}
	return context.WithValue(ctx, registrationAttributionKey{}, attribution)
}

func RegistrationAttributionFromContext(ctx context.Context) (RegistrationAttribution, bool) {
	attribution, ok := ctx.Value(registrationAttributionKey{}).(RegistrationAttribution)
	return attribution, ok
}

type RegistrationSourceFilter struct {
	Start      time.Time
	End        time.Time // Exclusive
	TodayStart time.Time
	TodayEnd   time.Time // Exclusive
	Timezone   string
	Dimension  string
	Source     string
}

type RegistrationSourceChannel struct {
	Source     string  `json:"source"`
	Count      int64   `json:"count"`
	Percentage float64 `json:"percentage"`
}

type RegistrationSourceDaily struct {
	Date   string `json:"date"`
	Source string `json:"source"`
	Count  int64  `json:"count"`
}

type RegistrationSourceSummary struct {
	TotalRegistrations int64                       `json:"total_registrations"`
	TodayRegistrations int64                       `json:"today_registrations"`
	RangeRegistrations int64                       `json:"range_registrations"`
	UnreportedCount    int64                       `json:"unreported_count"`
	IdentifiedCount    int64                       `json:"identified_count"`
	Channels           []RegistrationSourceChannel `json:"channels"`
	Daily              []RegistrationSourceDaily   `json:"daily"`
}

type RegistrationSourceUser struct {
	ID           int64     `json:"id"`
	Email        string    `json:"email"`
	Username     string    `json:"username"`
	CreatedAt    time.Time `json:"created_at"`
	SignupSource string    `json:"signup_source"`
	RegistrationAttribution
	ResolvedChannel string `json:"resolved_channel,omitempty"`
	ResolvedSource  string `json:"resolved_source,omitempty"`
	InviterID       *int64 `json:"inviter_id,omitempty"`
	PromoCode       string `json:"promo_code,omitempty"`
}

type registrationAttributionRepository interface {
	RegistrationSourceSummary(context.Context, RegistrationSourceFilter) (*RegistrationSourceSummary, error)
	ListRegistrationSourceUsers(context.Context, RegistrationSourceFilter, pagination.PaginationParams) ([]RegistrationSourceUser, *pagination.PaginationResult, error)
	ExportRegistrationSourceUsers(context.Context, RegistrationSourceFilter, func(RegistrationSourceUser) error) error
}

func (s *UserService) RegistrationSourceSummary(ctx context.Context, filter RegistrationSourceFilter) (*RegistrationSourceSummary, error) {
	repo, ok := s.userRepo.(registrationAttributionRepository)
	if !ok {
		return nil, ErrServiceUnavailable
	}
	return repo.RegistrationSourceSummary(ctx, filter)
}

func (s *UserService) ListRegistrationSourceUsers(ctx context.Context, filter RegistrationSourceFilter, params pagination.PaginationParams) ([]RegistrationSourceUser, *pagination.PaginationResult, error) {
	repo, ok := s.userRepo.(registrationAttributionRepository)
	if !ok {
		return nil, nil, ErrServiceUnavailable
	}
	return repo.ListRegistrationSourceUsers(ctx, filter, params)
}

func (s *UserService) ExportRegistrationSourceUsers(ctx context.Context, filter RegistrationSourceFilter, write func(RegistrationSourceUser) error) error {
	repo, ok := s.userRepo.(registrationAttributionRepository)
	if !ok {
		return ErrServiceUnavailable
	}
	return repo.ExportRegistrationSourceUsers(ctx, filter, write)
}
