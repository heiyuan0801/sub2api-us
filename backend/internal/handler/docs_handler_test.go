package handler

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
)

type stubDocsHandlerRepo struct {
	service.DocsRepository
	pub     *service.DocPublication
	nav     *service.DocNavigation
	search  []service.DocSearchResult
	article *service.DocArticle
}

func (r stubDocsHandlerRepo) Publication(context.Context, string, bool) (*service.DocPublication, error) {
	return r.pub, nil
}

func (r stubDocsHandlerRepo) Navigation(context.Context, bool) (*service.DocNavigation, error) {
	return r.nav, nil
}

func (r stubDocsHandlerRepo) Search(context.Context, string, bool) ([]service.DocSearchResult, error) {
	return r.search, nil
}

func (r stubDocsHandlerRepo) Article(context.Context, int64) (*service.DocArticle, error) {
	return r.article, nil
}

func TestDocsHandlerReplacesPlaceholderDomainOnPublicEndpoints(t *testing.T) {
	gin.SetMode(gin.TestMode)

	const sampleMarkdown = "```bash\ncurl https://your-sub2api.example/v1/models \\\n  -H \"Authorization: Bearer YOUR_API_KEY\"\n```\nhttp://your-sub2api.example/v1\nHost: your-sub2api.example"
	repo := stubDocsHandlerRepo{
		pub: &service.DocPublication{
			DocSummary: service.DocSummary{
				ID:          1,
				Slug:        "api",
				Title:       "API 接入",
				Description: "调用 https://your-sub2api.example/v1",
				Visibility:  "public",
			},
			Markdown:    sampleMarkdown,
			PublishedAt: time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC),
		},
		nav: &service.DocNavigation{
			Articles: []service.DocSummary{{
				ID:          1,
				Slug:        "api",
				Title:       "API 接入",
				Description: "调用 https://your-sub2api.example/v1",
				Visibility:  "public",
			}},
		},
		search: []service.DocSearchResult{{
			DocSummary: service.DocSummary{
				ID:          1,
				Slug:        "api",
				Title:       "API 接入",
				Description: "调用 https://your-sub2api.example/v1",
				Visibility:  "public",
			},
			Snippet: "curl https://your-sub2api.example/v1/models",
		}},
		article: &service.DocArticle{
			ID: 1,
			DocInput: service.DocInput{
				Slug:     "api",
				Title:    "API 接入",
				Markdown: sampleMarkdown,
			},
		},
	}

	svc := service.NewDocsService(repo, nil, nil)
	h := NewDocsHandler(svc, nil)
	baseURL := "https://api.openmo.ai"
	h.siteBaseURL = func(context.Context) string { return baseURL }

	r := gin.New()
	r.GET("/api/v1/docs", h.Navigation)
	r.GET("/api/v1/docs/articles/:slug", h.Publication)
	r.GET("/api/v1/docs/search", h.Search)
	r.GET("/api/v1/admin/docs/articles/:id", h.Article)

	// 1. Public Docs API /api/v1/docs/articles/:slug replaces placeholder domain and keeps YOUR_API_KEY
	wPub := httptest.NewRecorder()
	r.ServeHTTP(wPub, httptest.NewRequest(http.MethodGet, "/api/v1/docs/articles/api", nil))
	require.Equal(t, http.StatusOK, wPub.Code)
	var pubResp struct {
		Data service.DocPublication `json:"data"`
	}
	require.NoError(t, json.Unmarshal(wPub.Body.Bytes(), &pubResp))
	require.NotContains(t, pubResp.Data.Markdown, "your-sub2api.example")
	require.Contains(t, pubResp.Data.Markdown, "https://api.openmo.ai/v1/models")
	require.Contains(t, pubResp.Data.Markdown, "Host: api.openmo.ai")
	require.Contains(t, pubResp.Data.Markdown, "YOUR_API_KEY")
	require.Contains(t, pubResp.Data.Description, "https://api.openmo.ai/v1")

	// 2. Public Docs Navigation /api/v1/docs replaces placeholder domain
	wNav := httptest.NewRecorder()
	r.ServeHTTP(wNav, httptest.NewRequest(http.MethodGet, "/api/v1/docs", nil))
	require.Equal(t, http.StatusOK, wNav.Code)
	require.NotContains(t, wNav.Body.String(), "your-sub2api.example")
	require.Contains(t, wNav.Body.String(), "https://api.openmo.ai/v1")

	// 3. Public Docs Search replaces placeholder domain in snippet
	wSearch := httptest.NewRecorder()
	r.ServeHTTP(wSearch, httptest.NewRequest(http.MethodGet, "/api/v1/docs/search?q=models", nil))
	require.Equal(t, http.StatusOK, wSearch.Code)
	require.NotContains(t, wSearch.Body.String(), "your-sub2api.example")
	require.Contains(t, wSearch.Body.String(), "https://api.openmo.ai/v1/models")

	// 4. Admin editor endpoint preserves raw template placeholder
	wAdmin := httptest.NewRecorder()
	r.ServeHTTP(wAdmin, httptest.NewRequest(http.MethodGet, "/api/v1/admin/docs/articles/1", nil))
	require.Equal(t, http.StatusOK, wAdmin.Code)
	require.Contains(t, wAdmin.Body.String(), "your-sub2api.example")

	// 5. PublicPublication helper used by SSR and llms-full.txt also replaces placeholder
	pub, err := h.PublicPublication(context.Background(), "api")
	require.NoError(t, err)
	require.NotContains(t, pub.Markdown, "your-sub2api.example")
	require.Contains(t, pub.Markdown, "https://api.openmo.ai/v1/models")
	require.Contains(t, pub.Markdown, "YOUR_API_KEY")

	// 6. Empty configured URL preserves original placeholder
	baseURL = ""
	pubFallback, err := h.PublicPublication(context.Background(), "api")
	require.NoError(t, err)
	require.Contains(t, pubFallback.Markdown, "https://your-sub2api.example/v1/models")
}
