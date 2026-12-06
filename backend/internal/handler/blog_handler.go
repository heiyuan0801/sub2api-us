package handler

import (
	"context"
	"errors"
	"io"
	"net/http"
	"strconv"

	"github.com/Wei-Shaw/sub2api/internal/pkg/pagination"
	"github.com/Wei-Shaw/sub2api/internal/pkg/response"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type BlogHandler struct{ posts service.BlogRepository }

func NewBlogHandler(posts service.BlogRepository) *BlogHandler { return &BlogHandler{posts} }

func (h *BlogHandler) PublicList(c *gin.Context) {
	page, size := response.ParsePagination(c)
	if c.Query("page_size") == "" && c.Query("limit") == "" {
		size = 12
	}
	locale := c.Query("lang")
	if locale != "" && !service.ValidBlogLocale(locale) {
		response.ErrorFrom(c, service.ErrBlogInvalid)
		return
	}
	items, total, err := h.posts.PublicPosts(c.Request.Context(), pagination.PaginationParams{Page: page, PageSize: size}, locale)
	if !response.ErrorFrom(c, err) {
		response.Paginated(c, items, total, page, size)
	}
}

func (h *BlogHandler) Publication(c *gin.Context) {
	slug := c.Param("slug")
	if !service.ValidPublicBlogSlug(slug) {
		response.ErrorFrom(c, service.ErrBlogNotFound)
		return
	}
	data, err := h.posts.Publication(c.Request.Context(), slug)
	if !response.ErrorFrom(c, err) {
		response.Success(c, data)
	}
}

func (h *BlogHandler) PublicMetadata(ctx context.Context, slug string) (*service.BlogPublication, error) {
	if !service.ValidPublicBlogSlug(slug) {
		return nil, nil
	}
	post, err := h.posts.PublicMetadata(ctx, slug)
	if errors.Is(err, service.ErrBlogNotFound) {
		return nil, nil
	}
	return post, err
}

func (h *BlogHandler) PublicSlugs(ctx context.Context) ([]string, error) {
	return h.posts.PublicSlugs(ctx)
}

func (h *BlogHandler) PublicSitemapEntries(ctx context.Context) ([]service.BlogSitemapEntry, error) {
	return h.posts.PublicSitemapEntries(ctx)
}

func (h *BlogHandler) PublicPublication(ctx context.Context, slug string) (*service.BlogPublication, error) {
	if !service.ValidPublicBlogSlug(slug) {
		return nil, nil
	}
	post, err := h.posts.Publication(ctx, slug)
	if errors.Is(err, service.ErrBlogNotFound) {
		return nil, nil
	}
	return post, err
}

func (h *BlogHandler) PublicSummaries(ctx context.Context, limit int) ([]service.BlogSummary, error) {
	if limit <= 0 {
		limit = 20
	}
	items, _, err := h.posts.PublicPosts(ctx, pagination.PaginationParams{Page: 1, PageSize: limit}, "")
	return items, err
}

func (h *BlogHandler) AdminList(c *gin.Context) {
	page, size := response.ParsePagination(c)
	items, total, err := h.posts.AdminPosts(c.Request.Context(), pagination.PaginationParams{Page: page, PageSize: size})
	if !response.ErrorFrom(c, err) {
		response.Paginated(c, items, total, page, size)
	}
}

func blogID(c *gin.Context) (int64, bool) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil || id <= 0 {
		response.ErrorFrom(c, service.ErrBlogNotFound)
		return 0, false
	}
	return id, true
}

func bindBlog(c *gin.Context, target any) bool {
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, 6*service.MaxDocMarkdownBytes+8192)
	if err := c.ShouldBindJSON(target); err != nil {
		response.ErrorFrom(c, service.ErrBlogInvalid)
		return false
	}
	return true
}

func (h *BlogHandler) Post(c *gin.Context) {
	if id, ok := blogID(c); ok {
		post, err := h.posts.Post(c.Request.Context(), id)
		if !response.ErrorFrom(c, err) {
			response.Success(c, post)
		}
	}
}

func (h *BlogHandler) Translations(c *gin.Context) {
	id, ok := blogID(c)
	if !ok {
		return
	}
	items, err := h.posts.BlogTranslations(c.Request.Context(), id)
	if !response.ErrorFrom(c, err) {
		response.Success(c, gin.H{"items": items})
	}
}

func (h *BlogHandler) QueueTranslations(c *gin.Context) {
	id, ok := blogID(c)
	if !ok {
		return
	}
	var in struct {
		Revision int64    `json:"revision" binding:"gt=0"`
		Locales  []string `json:"locales"`
	}
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, 4096)
	if err := c.ShouldBindJSON(&in); err != nil {
		response.ErrorFrom(c, service.ErrBlogInvalid)
		return
	}
	items, err := h.posts.EnqueueBlogTranslations(c.Request.Context(), id, in.Revision, in.Locales)
	if !response.ErrorFrom(c, err) {
		response.Accepted(c, gin.H{"items": items})
	}
}

func (h *BlogHandler) SavePost(c *gin.Context) {
	var id int64
	if c.Request.Method != http.MethodPost {
		var ok bool
		id, ok = blogID(c)
		if !ok {
			return
		}
	}
	var in service.BlogInput
	if bindBlog(c, &in) {
		post, err := h.posts.SavePost(c.Request.Context(), id, in)
		if !response.ErrorFrom(c, err) {
			response.Success(c, post)
		}
	}
}

func (h *BlogHandler) ChangePublication(c *gin.Context) {
	id, ok := blogID(c)
	if !ok {
		return
	}
	var change struct {
		Published *bool `json:"published" binding:"required"`
		Revision  int64 `json:"revision" binding:"gt=0"`
	}
	if bindBlog(c, &change) {
		post, err := h.posts.SetPublished(c.Request.Context(), id, change.Revision, *change.Published)
		if !response.ErrorFrom(c, err) {
			response.Success(c, post)
		}
	}
}

func (h *BlogHandler) DeletePost(c *gin.Context) {
	id, ok := blogID(c)
	if !ok {
		return
	}
	revision, err := strconv.ParseInt(c.Query("revision"), 10, 64)
	if err != nil || revision <= 0 {
		response.ErrorFrom(c, service.ErrBlogInvalid)
		return
	}
	if !response.ErrorFrom(c, h.posts.DeletePost(c.Request.Context(), id, revision)) {
		response.Success(c, nil)
	}
}

func (h *BlogHandler) UploadImage(c *gin.Context) {
	id, ok := blogID(c)
	if !ok {
		return
	}
	data, err := io.ReadAll(http.MaxBytesReader(c.Writer, c.Request.Body, service.MaxDocImageBytes))
	if err != nil {
		var tooLarge *http.MaxBytesError
		if errors.As(err, &tooLarge) {
			response.Error(c, http.StatusRequestEntityTooLarge, "Image must be at most 5 MiB")
		} else {
			response.ErrorFrom(c, service.ErrBlogInvalid)
		}
		return
	}
	path, err := h.posts.UploadImage(c.Request.Context(), id, data)
	if !response.ErrorFrom(c, err) {
		response.Success(c, gin.H{"path": path})
	}
}

func (h *BlogHandler) Image(c *gin.Context) {
	rawID := c.Param("image")
	imageID, err := uuid.Parse(rawID)
	if err != nil || len(rawID) != 36 {
		response.ErrorFrom(c, service.ErrBlogNotFound)
		return
	}
	var img *service.BlogImage
	if c.Param("id") == "" {
		img, err = h.posts.PublishedImage(c.Request.Context(), imageID)
	} else {
		postID, ok := blogID(c)
		if !ok {
			return
		}
		img, err = h.posts.AdminImage(c.Request.Context(), postID, imageID)
	}
	if !response.ErrorFrom(c, err) {
		c.Header("X-Content-Type-Options", "nosniff")
		c.Data(http.StatusOK, img.ContentType, img.Data)
	}
}
