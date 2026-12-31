package service

import (
	"context"
	"fmt"
	"html"
	"net/url"
	"strings"
	"unicode"
)

// EmailBrandMeta carries site branding metadata used across transactional and system emails.
type EmailBrandMeta struct {
	SiteName     string
	SiteSubtitle string
	SiteLogo     string
	SiteURL      string
}

type emailVisualTheme struct {
	Accent     string
	PillBg     string
	PillBorder string
	PillColor  string
}

var (
	emailThemeAuth = emailVisualTheme{
		Accent:     "#18181b",
		PillBg:     "#f4f4f5",
		PillBorder: "#e4e4e7",
		PillColor:  "#3f3f46",
	}
	emailThemeInfo = emailVisualTheme{
		Accent:     "#0284c7",
		PillBg:     "#f0f9ff",
		PillBorder: "#bae6fd",
		PillColor:  "#0369a1",
	}
	emailThemeSuccess = emailVisualTheme{
		Accent:     "#10b981",
		PillBg:     "#ecfdf5",
		PillBorder: "#a7f3d0",
		PillColor:  "#047857",
	}
	emailThemeWarning = emailVisualTheme{
		Accent:     "#d97706",
		PillBg:     "#fffbeb",
		PillBorder: "#fde68a",
		PillColor:  "#b45309",
	}
	emailThemeDanger = emailVisualTheme{
		Accent:     "#dc2626",
		PillBg:     "#fef2f2",
		PillBorder: "#fecaca",
		PillColor:  "#b91c1c",
	}
	emailThemeOps = emailVisualTheme{
		Accent:     "#ea580c",
		PillBg:     "#fff7ed",
		PillBorder: "#fed7aa",
		PillColor:  "#c2410c",
	}
	emailThemeReport = emailVisualTheme{
		Accent:     "#0f766e",
		PillBg:     "#f0fdfa",
		PillBorder: "#99f6e4",
		PillColor:  "#0f766e",
	}
)

const (
	emailFontStack     = `-apple-system,BlinkMacSystemFont,'Segoe UI',Roboto,'Helvetica Neue',Arial,sans-serif`
	emailMonoFontStack = `ui-monospace,SFMono-Regular,Menlo,Monaco,Consolas,'Liberation Mono',monospace`
)

// GetEmailBrandMeta returns sanitized site brand metadata for transactional and test emails.
func (s *SettingService) GetEmailBrandMeta(ctx context.Context) EmailBrandMeta {
	if s == nil {
		return EmailBrandMeta{SiteName: defaultSiteName}
	}
	meta := loadEmailBrandMeta(ctx, s.settingRepo, "")
	if meta.SiteURL == "" && s.cfg != nil {
		meta.SiteURL = sanitizeEmailLinkURL(s.cfg.Server.FrontendURL)
	}
	return meta
}

// loadEmailBrandMeta loads brand metadata from settings.
// When explicitSiteName is non-empty, it overrides SettingKeySiteName; otherwise
// SettingKeySiteName is read from repo with defaultSiteName as the final fallback.
func loadEmailBrandMeta(ctx context.Context, repo SettingRepository, explicitSiteName string) EmailBrandMeta {
	meta := EmailBrandMeta{
		SiteName: strings.TrimSpace(explicitSiteName),
	}
	if repo != nil {
		values, err := repo.GetMultiple(ctx, []string{
			SettingKeySiteName,
			SettingKeySiteLogo,
			SettingKeySiteSubtitle,
			SettingKeyFrontendURL,
			SettingKeyAPIBaseURL,
		})
		if err == nil && len(values) > 0 {
			if meta.SiteName == "" {
				meta.SiteName = strings.TrimSpace(values[SettingKeySiteName])
			}
			meta.SiteSubtitle = strings.TrimSpace(values[SettingKeySiteSubtitle])
			meta.SiteLogo = sanitizeEmailLogoURL(values[SettingKeySiteLogo])
			if u := sanitizeEmailLinkURL(values[SettingKeyFrontendURL]); u != "" {
				meta.SiteURL = u
			} else if u := sanitizeEmailLinkURL(values[SettingKeyAPIBaseURL]); u != "" {
				meta.SiteURL = u
			}
		}
	}
	if meta.SiteName == "" {
		meta.SiteName = defaultSiteName
	}
	return meta
}

func normalizeEmailBrandMeta(meta EmailBrandMeta) EmailBrandMeta {
	name := strings.TrimSpace(meta.SiteName)
	if name == "" {
		name = defaultSiteName
	}
	return EmailBrandMeta{
		SiteName:     name,
		SiteSubtitle: strings.TrimSpace(meta.SiteSubtitle),
		SiteLogo:     sanitizeEmailLogoURL(meta.SiteLogo),
		SiteURL:      sanitizeEmailLinkURL(meta.SiteURL),
	}
}

// sanitizeEmailLogoURL allows only absolute https:// URLs with a non-empty host.
// data:, http:, javascript:, and malformed URLs are rejected so email clients never receive
// unsafe or blocked inline data URIs.
func sanitizeEmailLogoURL(raw string) string {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" || strings.ContainsAny(trimmed, "\r\n\t\x00") {
		return ""
	}
	parsed, err := url.Parse(trimmed)
	if err != nil || !parsed.IsAbs() {
		return ""
	}
	if !strings.EqualFold(parsed.Scheme, "https") || strings.TrimSpace(parsed.Host) == "" {
		return ""
	}
	return trimmed
}

// sanitizeEmailLinkURL allows only absolute http:// or https:// URLs with a non-empty host.
func sanitizeEmailLinkURL(raw string) string {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" || strings.ContainsAny(trimmed, "\r\n\t\x00") {
		return ""
	}
	parsed, err := url.Parse(trimmed)
	if err != nil || !parsed.IsAbs() {
		return ""
	}
	scheme := strings.ToLower(parsed.Scheme)
	if (scheme != "https" && scheme != "http") || strings.TrimSpace(parsed.Host) == "" {
		return ""
	}
	return trimmed
}

func emailBrandMonogram(siteName string) string {
	for _, r := range strings.TrimSpace(siteName) {
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			return string(unicode.ToUpper(r))
		}
	}
	return "S"
}

func emailDisplayHost(rawURL string) string {
	safe := sanitizeEmailLinkURL(rawURL)
	if safe == "" {
		return ""
	}
	parsed, err := url.Parse(safe)
	if err != nil || parsed.Host == "" {
		return safe
	}
	display := parsed.Host + strings.TrimRight(parsed.Path, "/")
	if display == "" {
		return safe
	}
	return display
}

// buildEmailBrandMarkHTML renders either a strict-https logo <img> or a monochrome monogram badge.
func buildEmailBrandMarkHTML(meta EmailBrandMeta) string {
	normalized := normalizeEmailBrandMeta(meta)
	if normalized.SiteLogo != "" {
		return fmt.Sprintf(
			`<img src="%s" alt="%s" width="28" height="28" style="display:block;width:28px;height:28px;border-radius:7px;object-fit:cover;border:1px solid #e4e4e7;" />`,
			html.EscapeString(normalized.SiteLogo),
			html.EscapeString(normalized.SiteName),
		)
	}
	monogram := html.EscapeString(emailBrandMonogram(normalized.SiteName))
	return `<table role="presentation" cellpadding="0" cellspacing="0" border="0" style="border-collapse:separate;">` +
		`<tr><td align="center" valign="middle" width="28" height="28" style="width:28px;height:28px;border-radius:7px;background-color:#09090b;color:#ffffff;font-family:` + emailFontStack + `;font-size:13px;font-weight:700;line-height:28px;text-align:center;">` +
		monogram +
		`</td></tr></table>`
}

// buildEmailBrandFooterHTML renders the branded footer line with site_name, optional subtitle,
// and a clickable http(s) frontend_url when configured.
func buildEmailBrandFooterHTML(meta EmailBrandMeta) string {
	normalized := normalizeEmailBrandMeta(meta)
	parts := []string{
		`<span style="color:#52525b;font-weight:600;">` + html.EscapeString(normalized.SiteName) + `</span>`,
	}
	if normalized.SiteSubtitle != "" {
		parts = append(parts, `<span>`+html.EscapeString(normalized.SiteSubtitle)+`</span>`)
	}
	if normalized.SiteURL != "" {
		parts = append(parts, fmt.Sprintf(
			`<a href="%s" style="color:#18181b;text-decoration:underline;font-weight:500;">%s</a>`,
			html.EscapeString(normalized.SiteURL),
			html.EscapeString(emailDisplayHost(normalized.SiteURL)),
		))
	}
	return `<div style="margin-top:6px;font-size:12px;line-height:1.6;color:#71717a;">` +
		strings.Join(parts, ` <span style="color:#d4d4d8;">&middot;</span> `) +
		`</div>`
}

type brandedEmailFrameOptions struct {
	Theme          emailVisualTheme
	MaxWidthPx     int
	BrandMarkHTML  string
	SiteNameHTML   string
	PillText       string
	Title          string
	BodyHTML       string
	FooterNoteHTML string
	BrandFooter    string
	ExtraHeadCSS   string
}

func renderBrandedEmailFrame(opts brandedEmailFrameOptions) string {
	maxWidth := opts.MaxWidthPx
	if maxWidth <= 0 {
		maxWidth = 600
	}
	extraStyle := ""
	if strings.TrimSpace(opts.ExtraHeadCSS) != "" {
		extraStyle = "\n  <style>\n" + opts.ExtraHeadCSS + "\n  </style>"
	}
	titleBlock := ""
	if strings.TrimSpace(opts.Title) != "" {
		titleBlock = `<h1 style="margin:0 0 14px 0;font-size:21px;line-height:1.3;font-weight:700;letter-spacing:-0.02em;color:#09090b;">` + opts.Title + `</h1>`
	}
	pillCell := ""
	if strings.TrimSpace(opts.PillText) != "" {
		pillCell = fmt.Sprintf(
			`<td align="right" valign="middle" style="padding-left:12px;white-space:nowrap;">`+
				`<span style="display:inline-block;padding:4px 10px;border-radius:9999px;font-size:11px;font-weight:600;line-height:1.2;letter-spacing:0.02em;background-color:%s;border:1px solid %s;color:%s;">%s</span>`+
				`</td>`,
			opts.Theme.PillBg, opts.Theme.PillBorder, opts.Theme.PillColor, opts.PillText,
		)
	}
	footerNoteBlock := ""
	if strings.TrimSpace(opts.FooterNoteHTML) != "" {
		footerNoteBlock = `<div style="font-size:12px;line-height:1.6;color:#71717a;">` + opts.FooterNoteHTML + `</div>`
	}

	return `<!DOCTYPE html>
<html>
<head>
  <meta charset="UTF-8">
  <meta name="viewport" content="width=device-width, initial-scale=1.0">` + extraStyle + `
</head>
<body style="margin:0;padding:0;background-color:#f4f4f5;font-family:` + emailFontStack + `;color:#18181b;-webkit-font-smoothing:antialiased;">
  <table role="presentation" width="100%" cellpadding="0" cellspacing="0" border="0" style="width:100%;background-color:#f4f4f5;border-collapse:collapse;">
    <tr>
      <td align="center" style="padding:32px 16px;">
        <table role="presentation" width="100%" cellpadding="0" cellspacing="0" border="0" style="width:100%;max-width:` + fmt.Sprintf("%d", maxWidth) + `px;margin:0 auto;background-color:#ffffff;border:1px solid #e4e4e7;border-radius:14px;overflow:hidden;border-collapse:separate;border-spacing:0;">
          <tr>
            <td style="height:3px;line-height:3px;font-size:0;background-color:` + opts.Theme.Accent + `;">&nbsp;</td>
          </tr>
          <tr>
            <td style="padding:20px 28px 18px 28px;border-bottom:1px solid #f4f4f5;">
              <table role="presentation" width="100%" cellpadding="0" cellspacing="0" border="0" style="width:100%;border-collapse:collapse;">
                <tr>
                  <td valign="middle" style="padding:0;">
                    <table role="presentation" cellpadding="0" cellspacing="0" border="0" style="border-collapse:collapse;">
                      <tr>
                        <td valign="middle" style="padding-right:10px;">` + opts.BrandMarkHTML + `</td>
                        <td valign="middle" style="font-family:` + emailFontStack + `;font-size:15px;font-weight:700;letter-spacing:-0.01em;color:#09090b;">` + opts.SiteNameHTML + `</td>
                      </tr>
                    </table>
                  </td>` + pillCell + `
                </tr>
              </table>
            </td>
          </tr>
          <tr>
            <td style="padding:28px 28px 30px 28px;font-family:` + emailFontStack + `;font-size:14px;line-height:1.65;color:#3f3f46;">
              ` + titleBlock + `
              ` + opts.BodyHTML + `
            </td>
          </tr>
          <tr>
            <td style="padding:18px 28px 20px 28px;background-color:#fafafa;border-top:1px solid #f4f4f5;font-family:` + emailFontStack + `;">
              ` + footerNoteBlock + `
              ` + opts.BrandFooter + `
            </td>
          </tr>
        </table>
      </td>
    </tr>
  </table>
</body>
</html>`
}

func emailOTPBoxHTML(codeContent string) string {
	return `<table role="presentation" width="100%" cellpadding="0" cellspacing="0" border="0" style="width:100%;margin:20px 0;border-collapse:separate;">` +
		`<tr><td align="center" style="background-color:#fafafa;border:1px solid #e4e4e7;border-radius:10px;padding:20px 24px;">` +
		`<div style="font-family:` + emailMonoFontStack + `;font-size:32px;font-weight:700;letter-spacing:8px;color:#09090b;line-height:1.2;">` + codeContent + `</div>` +
		`</td></tr></table>`
}

func emailDarkButtonHTML(href, label string) string {
	return `<table role="presentation" cellpadding="0" cellspacing="0" border="0" style="margin:22px 0;border-collapse:separate;">` +
		`<tr><td align="center" style="border-radius:8px;background-color:#09090b;">` +
		`<a href="` + href + `" style="display:inline-block;padding:12px 24px;font-family:` + emailFontStack + `;font-size:14px;font-weight:600;color:#ffffff;text-decoration:none;border-radius:8px;background-color:#09090b;">` + label + `</a>` +
		`</td></tr></table>`
}

type emailKVRow struct {
	Label      string
	Value      string
	PreWrap    bool
	Emphasized bool
}

func emailKVTableHTML(rows []emailKVRow, fixedLayout bool) string {
	tableStyle := `width:100%;border-collapse:collapse;margin:18px 0;background-color:#fafafa;border:1px solid #e4e4e7;border-radius:10px;`
	if fixedLayout {
		tableStyle += `table-layout:fixed;`
	}
	var b strings.Builder
	_, _ = b.WriteString(`<table role="presentation" width="100%" cellpadding="0" cellspacing="0" border="0" style="`)
	_, _ = b.WriteString(tableStyle)
	_, _ = b.WriteString(`">`)
	for i, row := range rows {
		border := `border-bottom:1px solid #e4e4e7;`
		if i == len(rows)-1 {
			border = ``
		}
		labelStyle := `padding:11px 14px;font-size:13px;line-height:1.5;color:#71717a;font-weight:500;vertical-align:top;` + border
		valueStyle := `padding:11px 14px;font-size:13px;line-height:1.5;color:#09090b;font-weight:600;vertical-align:top;` + border
		if fixedLayout {
			labelStyle += `width:136px;`
			if row.PreWrap {
				valueStyle += `overflow-wrap:anywhere;word-break:break-all;white-space:pre-wrap;font-weight:500;`
			} else {
				valueStyle += `overflow-wrap:anywhere;word-break:break-word;`
			}
		} else {
			valueStyle += `text-align:right;`
		}
		if row.Emphasized {
			valueStyle += `color:#b91c1c;`
		}
		_, _ = b.WriteString(`<tr><td style="`)
		_, _ = b.WriteString(labelStyle)
		_, _ = b.WriteString(`">`)
		_, _ = b.WriteString(row.Label)
		_, _ = b.WriteString(`</td><td style="`)
		_, _ = b.WriteString(valueStyle)
		_, _ = b.WriteString(`">`)
		_, _ = b.WriteString(row.Value)
		_, _ = b.WriteString(`</td></tr>`)
	}
	_, _ = b.WriteString(`</table>`)
	return b.String()
}

// BuildBrandedTestEmailHTML builds a modern branded test email confirming SMTP or Resend setup.
func BuildBrandedTestEmailHTML(brand EmailBrandMeta, providerLabel string) string {
	normalized := normalizeEmailBrandMeta(brand)
	provider := strings.TrimSpace(providerLabel)
	if provider == "" {
		provider = "Email"
	}
	escapedSite := html.EscapeString(normalized.SiteName)
	escapedProvider := html.EscapeString(provider)

	body := `<p style="margin:0 0 14px 0;color:#3f3f46;">Your outbound email delivery is properly configured and ready to send transactional messages.</p>` +
		emailKVTableHTML([]emailKVRow{
			{Label: "Status", Value: `<span style="color:#047857;">&#10003; Verified &amp; operational</span>`},
			{Label: "Delivery provider", Value: escapedProvider},
			{Label: "Workspace", Value: escapedSite},
		}, false) +
		`<p style="margin:14px 0 0 0;font-size:13px;color:#71717a;">This test email confirms your ` + escapedProvider + ` settings are working correctly.</p>`

	return renderBrandedEmailFrame(brandedEmailFrameOptions{
		Theme:          emailThemeSuccess,
		BrandMarkHTML:  buildEmailBrandMarkHTML(normalized),
		SiteNameHTML:   escapedSite,
		PillText:       "Delivery Test",
		Title:          "Email Configuration Successful",
		BodyHTML:       body,
		FooterNoteHTML: "This is an automated test message sent by " + escapedSite + ".",
		BrandFooter:    buildEmailBrandFooterHTML(normalized),
	})
}
