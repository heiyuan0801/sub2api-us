package handler

import (
	"context"
	"errors"
	"io"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/pkg/response"
	"github.com/Wei-Shaw/sub2api/internal/server/middleware"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type DocsHandler struct {
	service     *service.DocsService
	siteBaseURL func(context.Context) string
}

func NewDocsHandler(docs *service.DocsService, settings *service.SettingService) *DocsHandler {
	h := &DocsHandler{service: docs}
	if settings != nil {
		h.siteBaseURL = settings.GetDocsSiteBaseURL
	}
	return h
}

func (h *DocsHandler) resolveSiteBaseURL(ctx context.Context) string {
	if h == nil || h.siteBaseURL == nil {
		return ""
	}
	return h.siteBaseURL(ctx)
}

func docsReply(c *gin.Context, data any, err error) {
	if !response.ErrorFrom(c, err) {
		response.Success(c, data)
	}
}

func docsRequestLocale(c *gin.Context) string {
	c.Writer.Header().Add("Vary", "Accept-Language")
	return service.ResolveDocRequestLocale(c.Query("lang"), c.GetHeader("Accept-Language"))
}

func (h *DocsHandler) Navigation(c *gin.Context) {
	_, signedIn := middleware.GetAuthSubjectFromContext(c)
	locale := docsRequestLocale(c)
	data, err := h.service.Navigation(c.Request.Context(), signedIn, locale)
	if err == nil {
		data = service.ApplyDocPlaceholderDomainToNavigation(data, h.resolveSiteBaseURL(c.Request.Context()))
	}
	docsReply(c, data, err)
}

func (h *DocsHandler) Search(c *gin.Context) {
	_, signedIn := middleware.GetAuthSubjectFromContext(c)
	locale := docsRequestLocale(c)
	data, err := h.service.Search(c.Request.Context(), c.Query("q"), signedIn, locale)
	if err == nil {
		data = service.ApplyDocPlaceholderDomainToSearchResults(data, h.resolveSiteBaseURL(c.Request.Context()))
	}
	docsReply(c, data, err)
}

func (h *DocsHandler) Publication(c *gin.Context) {
	_, signedIn := middleware.GetAuthSubjectFromContext(c)
	locale := docsRequestLocale(c)
	data, err := h.service.Publication(c.Request.Context(), c.Param("slug"), signedIn, locale)
	if err == nil {
		data = service.ApplyDocPlaceholderDomainToPublication(data, h.resolveSiteBaseURL(c.Request.Context()))
	}
	docsReply(c, data, err)
}

func (h *DocsHandler) AdminNavigation(c *gin.Context) {
	data, err := h.service.AdminNavigation(c.Request.Context())
	docsReply(c, data, err)
}

func docID(c *gin.Context) (int64, bool) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil || id <= 0 {
		response.ErrorFrom(c, service.ErrDocNotFound)
		return 0, false
	}
	return id, true
}

func docsBind(c *gin.Context, target any) bool {
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, 6*service.MaxDocMarkdownBytes+8192)
	if err := c.ShouldBindJSON(target); err != nil {
		response.ErrorFrom(c, service.ErrDocInvalid)
		return false
	}
	return true
}

func (h *DocsHandler) Article(c *gin.Context) {
	if id, ok := docID(c); ok {
		data, err := h.service.Article(c.Request.Context(), id)
		docsReply(c, data, err)
	}
}

func (h *DocsHandler) SaveArticle(c *gin.Context) {
	var id int64
	if c.Request.Method != http.MethodPost {
		var ok bool
		id, ok = docID(c)
		if !ok {
			return
		}
	}
	var input service.DocInput
	if docsBind(c, &input) {
		data, err := h.service.SaveArticle(c.Request.Context(), id, input)
		docsReply(c, data, err)
	}
}

func (h *DocsHandler) ChangePublication(c *gin.Context) {
	id, ok := docID(c)
	if !ok {
		return
	}
	var input struct {
		Revision  int64 `json:"revision" binding:"required"`
		Published *bool `json:"published" binding:"required"`
	}
	if !docsBind(c, &input) {
		return
	}
	var data *service.DocArticle
	var err error
	if *input.Published {
		data, err = h.service.Publish(c.Request.Context(), id, input.Revision)
	} else {
		data, err = h.service.Offline(c.Request.Context(), id, input.Revision)
	}
	docsReply(c, data, err)
}

func (h *DocsHandler) DeleteArticle(c *gin.Context) {
	id, ok := docID(c)
	if !ok {
		return
	}
	revision, err := strconv.ParseInt(c.Query("revision"), 10, 64)
	if err != nil || revision < 1 {
		response.ErrorFrom(c, service.ErrDocInvalid)
		return
	}
	docsReply(c, nil, h.service.DeleteArticle(c.Request.Context(), id, revision))
}

func (h *DocsHandler) SaveCategory(c *gin.Context) {
	var id int64
	if c.Request.Method != http.MethodPost {
		var ok bool
		id, ok = docID(c)
		if !ok {
			return
		}
	}
	var input struct {
		Name     string            `json:"name"`
		NameI18n map[string]string `json:"name_i18n"`
	}
	if docsBind(c, &input) {
		data, err := h.service.SaveCategory(c.Request.Context(), id, input.Name, input.NameI18n)
		docsReply(c, data, err)
	}
}

var syncTranslationHTTPTimeout = 45 * time.Second

func (h *DocsHandler) TranslateCategories(c *gin.Context) {
	var input service.DocCategoryTranslateInput
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, 32<<10)
	if err := c.ShouldBindJSON(&input); err != nil && !errors.Is(err, io.EOF) {
		response.ErrorFrom(c, service.ErrDocInvalid)
		return
	}
	ctx, cancel := context.WithTimeout(c.Request.Context(), syncTranslationHTTPTimeout)
	defer cancel()
	if strings.TrimSpace(input.Name) != "" {
		nameI18n, err := h.service.TranslateCategoryName(ctx, input.Name, input.Locales)
		if !response.ErrorFrom(c, err) {
			response.Success(c, gin.H{"name_i18n": nameI18n})
		}
		return
	}
	result, err := h.service.TranslateCategoriesBatch(ctx, input.CategoryID, input.Locales, input.Overwrite)
	docsReply(c, result, err)
}

func (h *DocsHandler) Translations(c *gin.Context) {
	id, ok := docID(c)
	if !ok {
		return
	}
	items, err := h.service.DocTranslations(c.Request.Context(), id)
	if !response.ErrorFrom(c, err) {
		if items == nil {
			items = []service.DocTranslation{}
		}
		response.Success(c, gin.H{"translations": items})
	}
}

func (h *DocsHandler) QueueTranslations(c *gin.Context) {
	id, ok := docID(c)
	if !ok {
		return
	}
	var in struct {
		Revision int64    `json:"revision" binding:"gt=0"`
		Locales  []string `json:"locales"`
	}
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, 4096)
	if err := c.ShouldBindJSON(&in); err != nil {
		response.ErrorFrom(c, service.ErrDocInvalid)
		return
	}
	items, err := h.service.EnqueueDocTranslations(c.Request.Context(), id, in.Revision, in.Locales)
	if !response.ErrorFrom(c, err) {
		if items == nil {
			items = []service.DocTranslation{}
		}
		response.Accepted(c, gin.H{"translations": items})
	}
}

func (h *DocsHandler) DeleteCategory(c *gin.Context) {
	if id, ok := docID(c); ok {
		docsReply(c, nil, h.service.DeleteCategory(c.Request.Context(), id))
	}
}

func (h *DocsHandler) Sort(c *gin.Context) {
	var input struct {
		IDs []int64 `json:"ids" binding:"required"`
	}
	if !docsBind(c, &input) {
		return
	}
	if c.Param("id") == "" {
		docsReply(c, nil, h.service.SortCategories(c.Request.Context(), input.IDs))
	} else if id, ok := docID(c); ok {
		docsReply(c, nil, h.service.SortArticles(c.Request.Context(), id, input.IDs))
	}
}

func (h *DocsHandler) UploadImage(c *gin.Context) {
	id, ok := docID(c)
	if !ok {
		return
	}
	data, err := io.ReadAll(http.MaxBytesReader(c.Writer, c.Request.Body, service.MaxDocImageBytes))
	if err != nil {
		response.Error(c, http.StatusRequestEntityTooLarge, "Image must be at most 5 MB")
		return
	}
	path, err := h.service.UploadImage(c.Request.Context(), id, data)
	docsReply(c, gin.H{"path": path}, err)
}

func (h *DocsHandler) Image(c *gin.Context) {
	var id int64
	if c.Param("id") != "" {
		var ok bool
		id, ok = docID(c)
		if !ok {
			return
		}
	}
	imageID, err := uuid.Parse(c.Param("image"))
	if err != nil {
		response.ErrorFrom(c, service.ErrDocNotFound)
		return
	}
	_, signedIn := middleware.GetAuthSubjectFromContext(c)
	asset, err := h.service.ReadImage(c.Request.Context(), id, imageID, signedIn)
	if !response.ErrorFrom(c, err) {
		c.Header("X-Content-Type-Options", "nosniff")
		c.Data(http.StatusOK, asset.ContentType, asset.Data)
	}
}

// PublicMetadata supplies only metadata for anonymously accessible publications.
func (h *DocsHandler) PublicMetadata(ctx context.Context, slug string) (title, description string, found bool, err error) {
	title, description, err = h.service.PublicMetadata(ctx, slug)
	if errors.Is(err, service.ErrDocNotFound) {
		return "", "", false, nil
	}
	if err != nil {
		return "", "", false, err
	}
	baseURL := h.resolveSiteBaseURL(ctx)
	return service.ReplaceDocPlaceholderDomain(title, baseURL), service.ReplaceDocPlaceholderDomain(description, baseURL), true, nil
}

// PublicSlugs lists anonymously accessible published documentation slugs and timestamps.
func (h *DocsHandler) PublicSlugs(ctx context.Context) ([]service.DocSlugEntry, error) {
	return h.service.PublicSlugs(ctx)
}

// PublicSitemapEntries returns anonymously accessible published docs with locale and translation locales.
func (h *DocsHandler) PublicSitemapEntries(ctx context.Context) ([]service.DocSlugEntry, error) {
	return h.service.PublicSlugs(ctx)
}

// PublicPublication returns a single anonymously accessible published doc including Markdown.
func (h *DocsHandler) PublicPublication(ctx context.Context, slug string) (*service.DocPublication, error) {
	return h.PublicPublicationForLocale(ctx, slug, "")
}

// PublicPublicationForLocale returns a localized anonymously accessible published doc including Markdown.
func (h *DocsHandler) PublicPublicationForLocale(ctx context.Context, slug, locale string) (*service.DocPublication, error) {
	pub, err := h.service.Publication(ctx, slug, false, locale)
	if errors.Is(err, service.ErrDocNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return service.ApplyDocPlaceholderDomainToPublication(pub, h.resolveSiteBaseURL(ctx)), nil
}

// PublicNavigation returns anonymously accessible documentation categories and article summaries.
func (h *DocsHandler) PublicNavigation(ctx context.Context) (*service.DocNavigation, error) {
	return h.PublicNavigationForLocale(ctx, "")
}

// PublicNavigationForLocale returns localized anonymously accessible documentation categories and article summaries.
func (h *DocsHandler) PublicNavigationForLocale(ctx context.Context, locale string) (*service.DocNavigation, error) {
	nav, err := h.service.Navigation(ctx, false, locale)
	if err != nil {
		return nil, err
	}
	return service.ApplyDocPlaceholderDomainToNavigation(nav, h.resolveSiteBaseURL(ctx)), nil
}
