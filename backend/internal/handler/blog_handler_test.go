package handler

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
)

type blogMetadataRepo struct {
	service.BlogRepository
	err error
}

func (r blogMetadataRepo) PublicMetadata(context.Context, string) (*service.BlogPublication, error) {
	return nil, r.err
}

func TestBlogMetadataDistinguishesOfflineFromDatabaseFailure(t *testing.T) {
	ctx := context.Background()
	dbError := errors.New("database offline")
	h := NewBlogHandler(blogMetadataRepo{err: dbError})
	post, err := h.PublicMetadata(ctx, "valid-post")
	require.Nil(t, post)
	require.ErrorIs(t, err, dbError)
	post, err = h.PublicMetadata(ctx, "bad/url")
	require.Nil(t, post)
	require.NoError(t, err)
	h = NewBlogHandler(blogMetadataRepo{err: service.ErrBlogNotFound})
	post, err = h.PublicMetadata(ctx, "draft-post")
	require.Nil(t, post)
	require.NoError(t, err)
}

type stubImportBlogRepo struct {
	service.BlogRepository
	nextID       int64
	bySlug       map[string]*service.BlogPost
	byID         map[int64]*service.BlogPost
	queuedLocReq map[int64]int
}

func newStubImportBlogRepo() *stubImportBlogRepo {
	return &stubImportBlogRepo{
		nextID:       1,
		bySlug:       map[string]*service.BlogPost{},
		byID:         map[int64]*service.BlogPost{},
		queuedLocReq: map[int64]int{},
	}
}

func (r *stubImportBlogRepo) PostBySlug(_ context.Context, slug string) (*service.BlogPost, error) {
	p, ok := r.bySlug[slug]
	if !ok {
		return nil, service.ErrBlogNotFound
	}
	cp := *p
	return &cp, nil
}

func (r *stubImportBlogRepo) SavePost(_ context.Context, id int64, in service.BlogInput) (*service.BlogPost, error) {
	norm, err := in.Normalize(id)
	if err != nil {
		return nil, err
	}
	loc := ""
	if norm.Locale != nil {
		loc = *norm.Locale
	}
	if id == 0 {
		id = r.nextID
		r.nextID++
		p := &service.BlogPost{
			BlogAdminSummary: service.BlogAdminSummary{
				ID:         id,
				BlogFields: norm.BlogFields,
				Locale:     loc,
				Revision:   1,
				Status:     "draft",
			},
			Markdown: norm.Markdown,
		}
		r.byID[id] = p
		r.bySlug[p.Slug] = p
		cp := *p
		return &cp, nil
	}
	existing, ok := r.byID[id]
	if !ok || existing.Revision != norm.Revision {
		return nil, service.ErrBlogConflict
	}
	existing.BlogFields = norm.BlogFields
	existing.Markdown = norm.Markdown
	if loc != "" {
		existing.Locale = loc
	}
	existing.Revision++
	r.bySlug[existing.Slug] = existing
	cp := *existing
	return &cp, nil
}

func (r *stubImportBlogRepo) SetPublished(_ context.Context, id, revision int64, published bool) (*service.BlogPost, error) {
	existing, ok := r.byID[id]
	if !ok || existing.Revision != revision {
		return nil, service.ErrBlogConflict
	}
	if published {
		existing.Status = "published"
		existing.Revision++
		existing.PublishedRevision = existing.Revision
		existing.PublishedSlug = existing.Slug
	}
	cp := *existing
	return &cp, nil
}

func (r *stubImportBlogRepo) EnqueueBlogTranslations(_ context.Context, id, revision int64, _ []string) ([]service.BlogTranslation, error) {
	existing, ok := r.byID[id]
	if !ok || existing.Revision != revision {
		return nil, service.ErrBlogConflict
	}
	r.queuedLocReq[id]++
	return []service.BlogTranslation{{Locale: "zh", State: "queued"}}, nil
}

func TestBlogImportPosts_JSONUpsertPublishAndTranslate(t *testing.T) {
	gin.SetMode(gin.TestMode)
	repo := newStubImportBlogRepo()
	h := NewBlogHandler(repo)
	router := gin.New()
	router.POST("/api/v1/admin/blog/posts/import", h.ImportPosts)

	payload := map[string]any{
		"mode":           "upsert",
		"publish":        true,
		"auto_translate": true,
		"posts": []map[string]any{
			{
				"slug":        "openrouter-alternatives",
				"title":       "OpenRouter Alternatives (2026)",
				"description": "Compare token pricing and zero data retention.",
				"locale":      "en",
				"markdown":    "# OpenRouter Alternatives\n\nBody text.",
			},
		},
		"markdown_files": []map[string]any{
			{
				"filename": "deepseek-pricing.md",
				"content":  "---\nslug: deepseek-api-pricing\ntitle: DeepSeek API Pricing\nlocale: en\n---\n\n# DeepSeek\n\nBody.",
			},
		},
	}
	raw, _ := json.Marshal(payload)
	req := httptest.NewRequest(http.MethodPost, "/api/v1/admin/blog/posts/import", bytes.NewReader(raw))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	require.Equal(t, http.StatusOK, w.Code)
	var envelope struct {
		Data service.BlogImportSummary `json:"data"`
	}
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &envelope))
	require.Equal(t, 2, envelope.Data.Created)
	require.Equal(t, 2, envelope.Data.Published)
	require.Equal(t, 2, envelope.Data.TranslationsQueued)
	require.Equal(t, 0, envelope.Data.Failed)

	// Re-import with mode=skip should skip existing slugs
	payload["mode"] = "skip"
	raw2, _ := json.Marshal(payload)
	req2 := httptest.NewRequest(http.MethodPost, "/api/v1/admin/blog/posts/import", bytes.NewReader(raw2))
	req2.Header.Set("Content-Type", "application/json")
	w2 := httptest.NewRecorder()
	router.ServeHTTP(w2, req2)
	require.Equal(t, http.StatusOK, w2.Code)
	var env2 struct {
		Data service.BlogImportSummary `json:"data"`
	}
	require.NoError(t, json.Unmarshal(w2.Body.Bytes(), &env2))
	require.Equal(t, 2, env2.Data.Skipped)

	// Re-import raw text/markdown with upsert updates existing post
	md := "---\nslug: deepseek-api-pricing\ntitle: DeepSeek API Pricing v2\nlocale: en\n---\n\nUpdated body."
	req3 := httptest.NewRequest(http.MethodPost, "/api/v1/admin/blog/posts/import?mode=upsert&publish=true", bytes.NewBufferString(md))
	req3.Header.Set("Content-Type", "text/markdown")
	w3 := httptest.NewRecorder()
	router.ServeHTTP(w3, req3)
	require.Equal(t, http.StatusOK, w3.Code)
	var env3 struct {
		Data service.BlogImportSummary `json:"data"`
	}
	require.NoError(t, json.Unmarshal(w3.Body.Bytes(), &env3))
	require.Equal(t, 1, env3.Data.Updated)
	require.Equal(t, 1, env3.Data.Published)
	require.Equal(t, "DeepSeek API Pricing v2", repo.bySlug["deepseek-api-pricing"].Title)
}
