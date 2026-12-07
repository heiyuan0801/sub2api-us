package admin

import (
	"html"
	"strings"

	"github.com/Wei-Shaw/sub2api/internal/handler/dto"
	"github.com/Wei-Shaw/sub2api/internal/pkg/response"
	"github.com/Wei-Shaw/sub2api/internal/service"

	"github.com/gin-gonic/gin"
)

// TestSMTPRequest 测试邮件服务连接请求（支持 SMTP 与 Resend）
type TestSMTPRequest struct {
	EmailProvider   string `json:"email_provider"`
	SMTPHost        string `json:"smtp_host"`
	SMTPPort        int    `json:"smtp_port"`
	SMTPUsername    string `json:"smtp_username"`
	SMTPPassword    string `json:"smtp_password"`
	SMTPUseTLS      *bool  `json:"smtp_use_tls"`
	ResendAPIKey    string `json:"resend_api_key"`
	ResendFromEmail string `json:"resend_from_email"`
	ResendFromName  string `json:"resend_from_name"`
	ResendReplyTo   string `json:"resend_reply_to"`
}

func resolveSMTPUseTLS(requested *bool, savedConfig *service.SMTPConfig) bool {
	if requested != nil {
		return *requested
	}
	return savedConfig != nil && savedConfig.UseTLS
}

func (h *SettingHandler) resolveTestEmailProvider(c *gin.Context, requested string, hasSMTPOverrides, hasResendOverrides bool) (string, bool) {
	if strings.TrimSpace(requested) != "" {
		provider, err := service.NormalizeEmailProvider(requested)
		if err != nil {
			response.BadRequest(c, err.Error())
			return "", false
		}
		return provider, true
	}
	if hasSMTPOverrides && !hasResendOverrides {
		return service.EmailProviderSMTP, true
	}
	if hasResendOverrides && !hasSMTPOverrides {
		return service.EmailProviderResend, true
	}
	provider, err := h.emailService.GetEmailProvider(c.Request.Context())
	if err != nil {
		return service.EmailProviderSMTP, true
	}
	return provider, true
}

func (h *SettingHandler) buildResendTestConfig(
	c *gin.Context,
	reqAPIKey, reqFromEmail, reqFromName, reqReplyTo string,
	requireFrom bool,
) (*service.ResendConfig, bool) {
	if strings.ContainsAny(reqAPIKey, "\r\n") {
		response.BadRequest(c, "Resend API key must not contain line breaks")
		return nil, false
	}
	if strings.ContainsAny(reqFromName, "\r\n") {
		response.BadRequest(c, "Resend from name must not contain line breaks")
		return nil, false
	}

	var savedConfig *service.ResendConfig
	if cfg, err := h.emailService.GetSavedResendConfig(c.Request.Context()); err == nil && cfg != nil {
		savedConfig = cfg
	}

	apiKey := strings.TrimSpace(reqAPIKey)
	if apiKey == "" && savedConfig != nil {
		apiKey = savedConfig.APIKey
	}
	if apiKey == "" {
		response.BadRequest(c, "Resend API key is required")
		return nil, false
	}

	fromEmail := strings.TrimSpace(reqFromEmail)
	if fromEmail != "" {
		validatedFrom, err := service.ValidateOptionalEmailAddress(fromEmail, "Resend from email")
		if err != nil {
			response.BadRequest(c, err.Error())
			return nil, false
		}
		fromEmail = validatedFrom
	} else if savedConfig != nil {
		fromEmail = savedConfig.From
	}
	if requireFrom && fromEmail == "" {
		response.BadRequest(c, "Resend from email is required")
		return nil, false
	}

	fromName := strings.TrimSpace(reqFromName)
	if fromName == "" && savedConfig != nil {
		fromName = savedConfig.FromName
	}

	replyTo := strings.TrimSpace(reqReplyTo)
	if replyTo != "" {
		validatedReplyTo, err := service.ValidateOptionalEmailAddress(replyTo, "Resend reply-to email")
		if err != nil {
			response.BadRequest(c, err.Error())
			return nil, false
		}
		replyTo = validatedReplyTo
	} else if savedConfig != nil {
		replyTo = savedConfig.ReplyTo
	}

	return &service.ResendConfig{
		APIKey:   apiKey,
		From:     fromEmail,
		FromName: fromName,
		ReplyTo:  replyTo,
	}, true
}

// TestSMTPConnection 测试SMTP/Resend连接
// POST /api/v1/admin/settings/test-smtp
func (h *SettingHandler) TestSMTPConnection(c *gin.Context) {
	var req TestSMTPRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "Invalid request: "+err.Error())
		return
	}

	req.SMTPHost = strings.TrimSpace(req.SMTPHost)
	req.SMTPUsername = strings.TrimSpace(req.SMTPUsername)
	hasSMTPOverrides := req.SMTPHost != "" || req.SMTPUsername != "" || strings.TrimSpace(req.SMTPPassword) != "" || req.SMTPPort > 0 || req.SMTPUseTLS != nil
	hasResendOverrides := strings.TrimSpace(req.ResendAPIKey) != "" || strings.TrimSpace(req.ResendFromEmail) != "" || strings.TrimSpace(req.ResendFromName) != "" || strings.TrimSpace(req.ResendReplyTo) != ""

	provider, ok := h.resolveTestEmailProvider(c, req.EmailProvider, hasSMTPOverrides, hasResendOverrides)
	if !ok {
		return
	}

	if provider == service.EmailProviderResend {
		resendCfg, valid := h.buildResendTestConfig(c, req.ResendAPIKey, req.ResendFromEmail, req.ResendFromName, req.ResendReplyTo, false)
		if !valid {
			return
		}
		if err := h.emailService.TestResendConnectionWithConfig(c.Request.Context(), resendCfg); err != nil {
			response.BadRequest(c, "Resend connection test failed: "+err.Error())
			return
		}
		response.Success(c, gin.H{
			"message":  "Resend connection successful",
			"provider": service.EmailProviderResend,
		})
		return
	}

	var savedConfig *service.SMTPConfig
	if cfg, err := h.emailService.GetSMTPConfig(c.Request.Context()); err == nil && cfg != nil {
		savedConfig = cfg
	}

	if req.SMTPHost == "" && savedConfig != nil {
		req.SMTPHost = savedConfig.Host
	}
	if req.SMTPPort <= 0 {
		if savedConfig != nil && savedConfig.Port > 0 {
			req.SMTPPort = savedConfig.Port
		} else {
			req.SMTPPort = 587
		}
	}
	if req.SMTPUsername == "" && savedConfig != nil {
		req.SMTPUsername = savedConfig.Username
	}
	password := strings.TrimSpace(req.SMTPPassword)
	if password == "" && savedConfig != nil {
		password = savedConfig.Password
	}
	if req.SMTPHost == "" {
		response.BadRequest(c, "SMTP host is required")
		return
	}

	config := &service.SMTPConfig{
		Host:     req.SMTPHost,
		Port:     req.SMTPPort,
		Username: req.SMTPUsername,
		Password: password,
		UseTLS:   resolveSMTPUseTLS(req.SMTPUseTLS, savedConfig),
	}

	err := h.emailService.TestSMTPConnectionWithConfig(config)
	if err != nil {
		response.BadRequest(c, "SMTP connection test failed: "+err.Error())
		return
	}

	response.Success(c, gin.H{
		"message":  "SMTP connection successful",
		"provider": service.EmailProviderSMTP,
	})
}

// SendTestEmailRequest 发送测试邮件请求（支持 SMTP 与 Resend）
type SendTestEmailRequest struct {
	Email           string `json:"email" binding:"required,email"`
	EmailProvider   string `json:"email_provider"`
	SMTPHost        string `json:"smtp_host"`
	SMTPPort        int    `json:"smtp_port"`
	SMTPUsername    string `json:"smtp_username"`
	SMTPPassword    string `json:"smtp_password"`
	SMTPFrom        string `json:"smtp_from_email"`
	SMTPFromName    string `json:"smtp_from_name"`
	SMTPUseTLS      *bool  `json:"smtp_use_tls"`
	ResendAPIKey    string `json:"resend_api_key"`
	ResendFromEmail string `json:"resend_from_email"`
	ResendFromName  string `json:"resend_from_name"`
	ResendReplyTo   string `json:"resend_reply_to"`
}

func buildTestEmailHTML(siteName, providerLabel string) string {
	return `
<!DOCTYPE html>
<html>
<head>
    <meta charset="UTF-8">
    <style>
        body { font-family: -apple-system, BlinkMacSystemFont, 'Segoe UI', Roboto, sans-serif; background-color: #f5f5f5; margin: 0; padding: 20px; }
        .container { max-width: 600px; margin: 0 auto; background-color: #ffffff; border-radius: 8px; overflow: hidden; box-shadow: 0 2px 8px rgba(0,0,0,0.1); }
        .header { background: linear-gradient(135deg, #667eea 0%, #764ba2 100%); color: white; padding: 30px; text-align: center; }
        .content { padding: 40px 30px; text-align: center; }
        .success { color: #10b981; font-size: 48px; margin-bottom: 20px; }
        .footer { background-color: #f8f9fa; padding: 20px; text-align: center; color: #999; font-size: 12px; }
    </style>
</head>
<body>
    <div class="container">
        <div class="header">
            <h1>` + html.EscapeString(siteName) + `</h1>
        </div>
        <div class="content">
            <div class="success">✓</div>
            <h2>Email Configuration Successful!</h2>
            <p>This is a test email to verify your ` + html.EscapeString(providerLabel) + ` settings are working correctly.</p>
        </div>
        <div class="footer">
            <p>This is an automated test message.</p>
        </div>
    </div>
</body>
</html>
`
}

// SendTestEmail 发送测试邮件
// POST /api/v1/admin/settings/send-test-email
func (h *SettingHandler) SendTestEmail(c *gin.Context) {
	var req SendTestEmailRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "Invalid request: "+err.Error())
		return
	}

	req.SMTPHost = strings.TrimSpace(req.SMTPHost)
	req.SMTPUsername = strings.TrimSpace(req.SMTPUsername)
	req.SMTPFrom = strings.TrimSpace(req.SMTPFrom)
	req.SMTPFromName = strings.TrimSpace(req.SMTPFromName)

	hasSMTPOverrides := req.SMTPHost != "" || req.SMTPUsername != "" || strings.TrimSpace(req.SMTPPassword) != "" || req.SMTPFrom != "" || req.SMTPFromName != "" || req.SMTPPort > 0 || req.SMTPUseTLS != nil
	hasResendOverrides := strings.TrimSpace(req.ResendAPIKey) != "" || strings.TrimSpace(req.ResendFromEmail) != "" || strings.TrimSpace(req.ResendFromName) != "" || strings.TrimSpace(req.ResendReplyTo) != ""

	provider, ok := h.resolveTestEmailProvider(c, req.EmailProvider, hasSMTPOverrides, hasResendOverrides)
	if !ok {
		return
	}

	siteName := "Sub2API"
	if h.settingService != nil {
		if name := strings.TrimSpace(h.settingService.GetSiteName(c.Request.Context())); name != "" {
			siteName = name
		}
	}
	subject := "[" + siteName + "] Test Email"

	if provider == service.EmailProviderResend {
		resendCfg, valid := h.buildResendTestConfig(c, req.ResendAPIKey, req.ResendFromEmail, req.ResendFromName, req.ResendReplyTo, true)
		if !valid {
			return
		}
		body := buildTestEmailHTML(siteName, "Resend")
		emailID, err := h.emailService.SendEmailWithResendConfig(c.Request.Context(), resendCfg, req.Email, subject, body, "")
		if err != nil {
			response.BadRequest(c, "Failed to send test email via Resend: "+err.Error())
			return
		}
		payload := gin.H{
			"message":  "Test email sent successfully",
			"provider": service.EmailProviderResend,
		}
		if emailID != "" {
			payload["email_id"] = emailID
		}
		response.Success(c, payload)
		return
	}

	var savedConfig *service.SMTPConfig
	if cfg, err := h.emailService.GetSMTPConfig(c.Request.Context()); err == nil && cfg != nil {
		savedConfig = cfg
	}

	if req.SMTPHost == "" && savedConfig != nil {
		req.SMTPHost = savedConfig.Host
	}
	if req.SMTPPort <= 0 {
		if savedConfig != nil && savedConfig.Port > 0 {
			req.SMTPPort = savedConfig.Port
		} else {
			req.SMTPPort = 587
		}
	}
	if req.SMTPUsername == "" && savedConfig != nil {
		req.SMTPUsername = savedConfig.Username
	}
	password := strings.TrimSpace(req.SMTPPassword)
	if password == "" && savedConfig != nil {
		password = savedConfig.Password
	}
	if req.SMTPFrom == "" && savedConfig != nil {
		req.SMTPFrom = savedConfig.From
	}
	if req.SMTPFromName == "" && savedConfig != nil {
		req.SMTPFromName = savedConfig.FromName
	}
	if req.SMTPHost == "" {
		response.BadRequest(c, "SMTP host is required")
		return
	}

	config := &service.SMTPConfig{
		Host:     req.SMTPHost,
		Port:     req.SMTPPort,
		Username: req.SMTPUsername,
		Password: password,
		From:     req.SMTPFrom,
		FromName: req.SMTPFromName,
		UseTLS:   resolveSMTPUseTLS(req.SMTPUseTLS, savedConfig),
	}

	body := buildTestEmailHTML(siteName, "SMTP")
	if err := h.emailService.SendEmailWithConfig(config, req.Email, subject, body); err != nil {
		response.BadRequest(c, "Failed to send test email: "+err.Error())
		return
	}

	response.Success(c, gin.H{
		"message":  "Test email sent successfully",
		"provider": service.EmailProviderSMTP,
	})
}

// ListEmailTemplates returns all editable notification email templates.
// GET /api/v1/admin/settings/email-templates
func (h *SettingHandler) ListEmailTemplates(c *gin.Context) {
	if h.notificationEmailService == nil {
		response.InternalError(c, "notification email service is not configured")
		return
	}
	events := h.notificationEmailService.ListEventInfos()
	templates, err := h.notificationEmailService.ListTemplates(c.Request.Context())
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, dto.EmailTemplateListResponse{
		Events:       emailTemplateEventOptionsToDTO(events),
		Locales:      h.notificationEmailService.SupportedLocales(),
		Templates:    emailTemplateSummariesToDTO(templates),
		Placeholders: emailTemplatePlaceholderUnion(events),
	})
}

// GetEmailTemplate returns one editable notification email template.
// GET /api/v1/admin/settings/email-templates/:event/:locale
func (h *SettingHandler) GetEmailTemplate(c *gin.Context) {
	if h.notificationEmailService == nil {
		response.InternalError(c, "notification email service is not configured")
		return
	}
	tmpl, err := h.notificationEmailService.GetTemplate(c.Request.Context(), c.Param("event"), c.Param("locale"))
	if err != nil {
		response.BadRequest(c, err.Error())
		return
	}
	response.Success(c, emailTemplateDetailToDTO(tmpl))
}

// UpdateEmailTemplate saves an override for one event/locale template.
// PUT /api/v1/admin/settings/email-templates/:event/:locale
func (h *SettingHandler) UpdateEmailTemplate(c *gin.Context) {
	if h.notificationEmailService == nil {
		response.InternalError(c, "notification email service is not configured")
		return
	}
	var req dto.UpdateEmailTemplateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "Invalid request: "+err.Error())
		return
	}
	tmpl, err := h.notificationEmailService.UpdateTemplate(c.Request.Context(), c.Param("event"), c.Param("locale"), req.Subject, req.HTML)
	if err != nil {
		response.BadRequest(c, err.Error())
		return
	}
	response.Success(c, emailTemplateDetailToDTO(tmpl))
}

// RestoreOfficialEmailTemplate removes an override and returns the built-in template.
// POST /api/v1/admin/settings/email-templates/:event/:locale/restore-official
func (h *SettingHandler) RestoreOfficialEmailTemplate(c *gin.Context) {
	if h.notificationEmailService == nil {
		response.InternalError(c, "notification email service is not configured")
		return
	}
	tmpl, err := h.notificationEmailService.RestoreOfficialTemplate(c.Request.Context(), c.Param("event"), c.Param("locale"))
	if err != nil {
		response.BadRequest(c, err.Error())
		return
	}
	response.Success(c, emailTemplateDetailToDTO(tmpl))
}

// PreviewEmailTemplate renders a template with safe sample variables without saving it.
// POST /api/v1/admin/settings/email-templates/preview
func (h *SettingHandler) PreviewEmailTemplate(c *gin.Context) {
	if h.notificationEmailService == nil {
		response.InternalError(c, "notification email service is not configured")
		return
	}
	var req dto.PreviewEmailTemplateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "Invalid request: "+err.Error())
		return
	}
	preview, err := h.notificationEmailService.PreviewTemplate(c.Request.Context(), service.NotificationEmailPreviewInput{
		Event:     req.Event,
		Locale:    req.Locale,
		Subject:   req.Subject,
		HTML:      req.HTML,
		Variables: req.Variables,
	})
	if err != nil {
		response.BadRequest(c, err.Error())
		return
	}
	response.Success(c, dto.EmailTemplatePreviewResponse{Subject: preview.Subject, HTML: preview.HTML})
}

func emailTemplateEventOptionsToDTO(events []service.NotificationEmailEventInfo) []dto.EmailTemplateEventOption {
	items := make([]dto.EmailTemplateEventOption, 0, len(events))
	for _, event := range events {
		items = append(items, dto.EmailTemplateEventOption{
			Value:       event.Event,
			Label:       event.Label,
			Description: event.Description,
			Category:    event.Category,
			Optional:    event.Optional,
		})
	}
	return items
}

func emailTemplateSummariesToDTO(templates []service.NotificationEmailTemplate) []dto.EmailTemplateSummary {
	items := make([]dto.EmailTemplateSummary, 0, len(templates))
	for _, tmpl := range templates {
		items = append(items, dto.EmailTemplateSummary{
			Event:     tmpl.Event,
			Locale:    tmpl.Locale,
			Subject:   tmpl.Subject,
			IsCustom:  tmpl.IsCustom,
			UpdatedAt: emailTemplateUpdatedAt(tmpl),
		})
	}
	return items
}

func emailTemplateDetailToDTO(tmpl service.NotificationEmailTemplate) dto.EmailTemplateDetail {
	return dto.EmailTemplateDetail{
		Event:        tmpl.Event,
		Locale:       tmpl.Locale,
		Subject:      tmpl.Subject,
		HTML:         tmpl.HTML,
		IsCustom:     tmpl.IsCustom,
		UpdatedAt:    emailTemplateUpdatedAt(tmpl),
		Placeholders: tmpl.Placeholders,
	}
}

func emailTemplateUpdatedAt(tmpl service.NotificationEmailTemplate) string {
	if tmpl.UpdatedAt == nil {
		return ""
	}
	return tmpl.UpdatedAt.Format("2006-01-02T15:04:05Z07:00")
}

func emailTemplatePlaceholderUnion(events []service.NotificationEmailEventInfo) []string {
	seen := make(map[string]struct{})
	placeholders := make([]string, 0)
	for _, event := range events {
		for _, placeholder := range event.Placeholders {
			if _, ok := seen[placeholder]; ok {
				continue
			}
			seen[placeholder] = struct{}{}
			placeholders = append(placeholders, placeholder)
		}
	}
	return placeholders
}
