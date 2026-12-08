package admin

import (
	"context"
	"errors"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/domain"
	infraerrors "github.com/Wei-Shaw/sub2api/internal/pkg/errors"
	"github.com/Wei-Shaw/sub2api/internal/pkg/response"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/gin-gonic/gin"
)

var syncTranslationHTTPTimeout = 45 * time.Second

func formatTranslationBatchError(err error) string {
	var appErr *infraerrors.ApplicationError
	if errors.As(err, &appErr) && strings.TrimSpace(appErr.Message) != "" {
		return appErr.Message
	}
	if errors.Is(err, context.DeadlineExceeded) {
		return "the translation provider timed out; retry or switch to an OpenAI-compatible model in Translation Settings"
	}
	return err.Error()
}

func (h *GroupHandler) allowGroupTranslation(c *gin.Context) bool {
	if c.GetString("auth_method") != service.AuditAuthMethodJWT {
		response.Error(c, http.StatusForbidden, "Group translation requires an administrator session")
		return false
	}
	if h.translationService == nil {
		response.Error(c, http.StatusServiceUnavailable, "Group translation is unavailable")
		return false
	}
	return true
}

func (h *GroupHandler) GetTranslationSettings(c *gin.Context) {
	if !h.allowGroupTranslation(c) {
		return
	}
	settings, err := h.translationService.GetSettings(c.Request.Context())
	if !response.ErrorFrom(c, err) {
		response.Success(c, settings)
	}
}

func (h *GroupHandler) UpdateTranslationSettings(c *gin.Context) {
	if !h.allowGroupTranslation(c) {
		return
	}
	var input service.GroupTranslationSettingsInput
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, 32<<10)
	if err := c.ShouldBindJSON(&input); err != nil {
		response.BadRequest(c, "Invalid group translation settings")
		return
	}
	settings, err := h.translationService.UpdateSettings(c.Request.Context(), input)
	if !response.ErrorFrom(c, err) {
		response.Success(c, settings)
	}
}

func (h *GroupHandler) TranslateGroupText(c *gin.Context) {
	if !h.allowGroupTranslation(c) {
		return
	}
	var input service.GroupTranslationInput
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, 32<<10)
	if err := c.ShouldBindJSON(&input); err != nil {
		response.BadRequest(c, "Invalid group translation input")
		return
	}
	ctx, cancel := context.WithTimeout(c.Request.Context(), syncTranslationHTTPTimeout)
	defer cancel()
	translations, err := h.translationService.Translate(ctx, input)
	if !response.ErrorFrom(c, err) {
		response.Success(c, gin.H{"i18n": translations})
	}
}

type groupBatchTranslateRequest struct {
	Locales   []string `json:"locales"`
	Overwrite bool     `json:"overwrite"`
	GroupIDs  []int64  `json:"group_ids"`
}

type groupBatchTranslateError struct {
	GroupID   int64  `json:"group_id"`
	GroupName string `json:"group_name"`
	Error     string `json:"error"`
}

type groupBatchTranslateResponse struct {
	Total      int                        `json:"total"`
	Translated int                        `json:"translated"`
	Skipped    int                        `json:"skipped"`
	Failed     int                        `json:"failed"`
	Errors     []groupBatchTranslateError `json:"errors,omitempty"`
}

func (h *GroupHandler) TranslateMissingGroups(c *gin.Context) {
	if !h.allowGroupTranslation(c) {
		return
	}
	var input groupBatchTranslateRequest
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, 32<<10)
	if err := c.ShouldBindJSON(&input); err != nil && !errors.Is(err, io.EOF) {
		response.BadRequest(c, "Invalid batch group translation input")
		return
	}

	targetLocales := input.Locales
	if len(targetLocales) == 0 {
		targetLocales = service.DefaultTranslationLocales()
	} else {
		seen := make(map[string]bool, len(targetLocales))
		canonical := make([]string, 0, len(targetLocales))
		for _, raw := range targetLocales {
			trimmed := strings.TrimSpace(raw)
			if trimmed == "" {
				continue
			}
			loc := domain.CanonicalLocale(trimmed)
			if !seen[loc] {
				canonical = append(canonical, loc)
				seen[loc] = true
			}
		}
		if len(canonical) == 0 {
			canonical = service.DefaultTranslationLocales()
		}
		targetLocales = canonical
	}

	ctx, cancel := context.WithTimeout(c.Request.Context(), syncTranslationHTTPTimeout)
	defer cancel()
	groups, err := h.adminService.GetAllGroups(ctx)
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}

	if len(input.GroupIDs) > 0 {
		wanted := make(map[int64]struct{}, len(input.GroupIDs))
		for _, id := range input.GroupIDs {
			wanted[id] = struct{}{}
		}
		filtered := make([]service.Group, 0, len(input.GroupIDs))
		for _, g := range groups {
			if _, ok := wanted[g.ID]; ok {
				filtered = append(filtered, g)
			}
		}
		groups = filtered
	}

	result := groupBatchTranslateResponse{
		Total: len(groups),
	}

	for _, group := range groups {
		if ctx.Err() != nil {
			result.Failed++
			result.Errors = append(result.Errors, groupBatchTranslateError{
				GroupID:   group.ID,
				GroupName: group.Name,
				Error:     formatTranslationBatchError(ctx.Err()),
			})
			continue
		}

		name := strings.TrimSpace(group.Name)
		desc := strings.TrimSpace(group.Description)
		if name == "" {
			result.Skipped++
			continue
		}

		existingByLocale := make(map[string]domain.GroupLocaleText, len(group.I18n))
		for rawLoc, entry := range group.I18n {
			existingByLocale[domain.CanonicalLocale(rawLoc)] = entry
		}

		missingLocales := make([]string, 0, len(targetLocales))
		for _, loc := range targetLocales {
			if input.Overwrite {
				missingLocales = append(missingLocales, loc)
				continue
			}
			entry := existingByLocale[loc]
			needsName := strings.TrimSpace(entry.Name) == ""
			needsDesc := desc != "" && strings.TrimSpace(entry.Description) == ""
			if needsName || needsDesc {
				missingLocales = append(missingLocales, loc)
			}
		}

		if len(missingLocales) == 0 {
			result.Skipped++
			continue
		}

		translated, err := h.translationService.Translate(ctx, service.GroupTranslationInput{
			Name:        name,
			Description: desc,
			Locales:     missingLocales,
		})
		if err != nil {
			result.Failed++
			result.Errors = append(result.Errors, groupBatchTranslateError{
				GroupID:   group.ID,
				GroupName: group.Name,
				Error:     formatTranslationBatchError(err),
			})
			continue
		}

		merged := make(service.GroupI18n, len(existingByLocale)+len(translated))
		for loc, entry := range existingByLocale {
			merged[loc] = entry
		}
		for loc, incoming := range translated {
			canon := domain.CanonicalLocale(loc)
			cur := merged[canon]
			if input.Overwrite || strings.TrimSpace(cur.Name) == "" {
				cur.Name = incoming.Name
			}
			if desc != "" && (input.Overwrite || strings.TrimSpace(cur.Description) == "") {
				cur.Description = incoming.Description
			}
			merged[canon] = cur
		}

		if _, err := h.adminService.UpdateGroup(ctx, group.ID, &service.UpdateGroupInput{
			I18n: &merged,
		}); err != nil {
			result.Failed++
			result.Errors = append(result.Errors, groupBatchTranslateError{
				GroupID:   group.ID,
				GroupName: group.Name,
				Error:     err.Error(),
			})
			continue
		}
		result.Translated++
	}

	response.Success(c, result)
}
