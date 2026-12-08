package handler

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/config"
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

func (r stubDocsHandlerRepo) Publication(context.Context, string, bool, string) (*service.DocPublication, error) {
	return r.pub, nil
}

func (r stubDocsHandlerRepo) Navigation(context.Context, bool, string) (*service.DocNavigation, error) {
	return r.nav, nil
}

func (r stubDocsHandlerRepo) Search(context.Context, string, bool, string) ([]service.DocSearchResult, error) {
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

type stubMultilingualDocsRepo struct {
	service.DocsRepository
	lastNavLocale    string
	lastPubLocale    string
	lastSearchLocale string
	categories       []service.DocCategory
	savedCategories  map[int64]service.DocCategory
	translations     []service.DocTranslation
	enqueuedLocales  []string
}

func (r *stubMultilingualDocsRepo) Navigation(_ context.Context, _ bool, locale string) (*service.DocNavigation, error) {
	r.lastNavLocale = locale
	return &service.DocNavigation{
		Categories: []service.DocCategory{{ID: 1, Name: "cat-" + locale}},
		Articles: []service.DocSummary{{
			ID: 1, CategoryID: 1, Slug: "quickstart", Title: "title-" + locale, Visibility: "public",
			Locale: locale, AvailableLocales: []string{"zh", "en", "ja"},
		}},
	}, nil
}

func (r *stubMultilingualDocsRepo) Publication(_ context.Context, slug string, _ bool, locale string) (*service.DocPublication, error) {
	r.lastPubLocale = locale
	return &service.DocPublication{
		DocSummary: service.DocSummary{
			ID: 1, CategoryID: 1, Slug: slug, Title: "pub-" + locale, Visibility: "public",
			Locale: locale, AvailableLocales: []string{"zh", "en", "ja"},
		},
		OriginalLocale: "zh",
		Markdown:       "body-" + locale,
	}, nil
}

func (r *stubMultilingualDocsRepo) Search(_ context.Context, _ string, _ bool, locale string) ([]service.DocSearchResult, error) {
	r.lastSearchLocale = locale
	return []service.DocSearchResult{{
		DocSummary: service.DocSummary{ID: 1, CategoryID: 1, Slug: "quickstart", Title: "search-" + locale, Visibility: "public"},
		Snippet:    "snippet-" + locale,
	}}, nil
}

func (r *stubMultilingualDocsRepo) AdminNavigation(context.Context) (*service.DocAdminNavigation, error) {
	return &service.DocAdminNavigation{Categories: r.categories}, nil
}

func (r *stubMultilingualDocsRepo) SaveCategory(_ context.Context, id int64, name string, nameI18n map[string]string) (*service.DocCategory, error) {
	if id == 0 {
		id = 99
	}
	cat := service.DocCategory{ID: id, Name: name, NameI18n: nameI18n}
	if r.savedCategories == nil {
		r.savedCategories = make(map[int64]service.DocCategory)
	}
	r.savedCategories[id] = cat
	return &cat, nil
}

func (r *stubMultilingualDocsRepo) DocTranslations(context.Context, int64) ([]service.DocTranslation, error) {
	return r.translations, nil
}

func (r *stubMultilingualDocsRepo) EnqueueDocTranslations(_ context.Context, _ int64, _ int64, locales []string) ([]service.DocTranslation, error) {
	r.enqueuedLocales = locales
	return r.translations, nil
}

type stubDocsSettingsRepo struct {
	service.SettingRepository
}

func (stubDocsSettingsRepo) GetMultiple(context.Context, []string) (map[string]string, error) {
	return map[string]string{}, nil
}

type docsRoundTripFunc func(*http.Request) (*http.Response, error)

func (f docsRoundTripFunc) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

func TestDocsHandlerMultilingualPublicAndAdminContracts(t *testing.T) {
	gin.SetMode(gin.TestMode)

	repo := &stubMultilingualDocsRepo{
		categories: []service.DocCategory{
			{ID: 1, Name: "快速开始", NameI18n: map[string]string{"en": "Quickstart"}},
			{ID: 2, Name: "常见问题", NameI18n: map[string]string{"en": "FAQ", "ja": "よくある質問"}},
		},
		translations: []service.DocTranslation{
			{Locale: "ja", State: "ready", Title: "クイックスタート", Published: true, CurrentIsLive: true},
		},
	}

	translator := service.NewGroupTranslationService(stubDocsSettingsRepo{}, nil, &config.Config{})
	translator.SetHTTPClient(&http.Client{
		Transport: docsRoundTripFunc(func(req *http.Request) (*http.Response, error) {
			raw, _ := io.ReadAll(req.Body)
			var payload struct {
				Messages []struct {
					Content string `json:"content"`
				} `json:"messages"`
			}
			_ = json.Unmarshal(raw, &payload)
			_, jsonPart, _ := strings.Cut(payload.Messages[0].Content, "\n\n")
			var in struct {
				Name    string   `json:"name"`
				Locales []string `json:"locales"`
			}
			_ = json.Unmarshal([]byte(jsonPart), &in)
			out := make(map[string]string, len(in.Locales))
			for _, loc := range in.Locales {
				out[loc] = loc + ":" + in.Name
			}
			encoded, _ := json.Marshal(out)
			resp, _ := json.Marshal(map[string]any{
				"choices": []map[string]any{
					{"finish_reason": "stop", "message": map[string]string{"content": string(encoded)}},
				},
			})
			return &http.Response{
				StatusCode: http.StatusOK,
				Header:     http.Header{"Content-Type": []string{"application/json"}},
				Body:       io.NopCloser(bytes.NewReader(resp)),
			}, nil
		}),
	})

	svc := service.ProvideDocsService(repo, nil, nil, translator)
	h := NewDocsHandler(svc, nil)

	r := gin.New()
	r.GET("/api/v1/docs", h.Navigation)
	r.GET("/api/v1/docs/navigation", h.Navigation)
	r.GET("/api/v1/docs/articles/:slug", h.Publication)
	r.GET("/api/v1/docs/search", h.Search)
	r.POST("/api/v1/admin/docs/categories", h.SaveCategory)
	r.POST("/api/v1/admin/docs/categories/translate", h.TranslateCategories)
	r.GET("/api/v1/admin/docs/articles/:id/translations", h.Translations)
	r.POST("/api/v1/admin/docs/articles/:id/translations", h.QueueTranslations)

	// 1. Public /docs/navigation respects ?lang= and falls back to Accept-Language
	wNav := httptest.NewRecorder()
	r.ServeHTTP(wNav, httptest.NewRequest(http.MethodGet, "/api/v1/docs/navigation?lang=ja", nil))
	require.Equal(t, http.StatusOK, wNav.Code)
	require.Equal(t, "ja", repo.lastNavLocale)

	wNavHdr := httptest.NewRecorder()
	reqHdr := httptest.NewRequest(http.MethodGet, "/api/v1/docs", nil)
	reqHdr.Header.Set("Accept-Language", "fr-FR,fr;q=0.9,en;q=0.8")
	r.ServeHTTP(wNavHdr, reqHdr)
	require.Equal(t, http.StatusOK, wNavHdr.Code)
	require.Equal(t, "fr", repo.lastNavLocale)

	// 2. Public /docs/articles/:slug?lang=ja returns locale, original_locale, available_locales
	wPub := httptest.NewRecorder()
	r.ServeHTTP(wPub, httptest.NewRequest(http.MethodGet, "/api/v1/docs/articles/quickstart?lang=ja", nil))
	require.Equal(t, http.StatusOK, wPub.Code)
	require.Equal(t, "ja", repo.lastPubLocale)
	require.Contains(t, wPub.Body.String(), `"original_locale":"zh"`)
	require.Contains(t, wPub.Body.String(), `"available_locales":["zh","en","ja"]`)

	// 3. Public /docs/search?q=key&lang=ko passes locale
	wSearch := httptest.NewRecorder()
	r.ServeHTTP(wSearch, httptest.NewRequest(http.MethodGet, "/api/v1/docs/search?q=key&lang=ko", nil))
	require.Equal(t, http.StatusOK, wSearch.Code)
	require.Equal(t, "ko", repo.lastSearchLocale)

	// 4. Admin single-name category translate does not mutate DB and returns { name_i18n }
	wCatSingle := httptest.NewRecorder()
	reqSingle := httptest.NewRequest(http.MethodPost, "/api/v1/admin/docs/categories/translate", strings.NewReader(`{"name":"快速开始","locales":["en","ja"]}`))
	reqSingle.Header.Set("Content-Type", "application/json")
	r.ServeHTTP(wCatSingle, reqSingle)
	require.Equal(t, http.StatusOK, wCatSingle.Code)
	require.Empty(t, repo.savedCategories)
	require.Contains(t, wCatSingle.Body.String(), `"name_i18n":{"en":"en:快速开始","ja":"ja:快速开始"}`)

	// 5. Admin batch category translate fills missing locales & skips complete categories
	wCatBatch := httptest.NewRecorder()
	reqBatch := httptest.NewRequest(http.MethodPost, "/api/v1/admin/docs/categories/translate", strings.NewReader(`{"locales":["en","ja"],"overwrite":false}`))
	reqBatch.Header.Set("Content-Type", "application/json")
	r.ServeHTTP(wCatBatch, reqBatch)
	require.Equal(t, http.StatusOK, wCatBatch.Code)
	var catBatchResp struct {
		Data service.DocCategoryBatchTranslateResult `json:"data"`
	}
	require.NoError(t, json.Unmarshal(wCatBatch.Body.Bytes(), &catBatchResp))
	require.Equal(t, 2, catBatchResp.Data.Total)
	require.Equal(t, 1, catBatchResp.Data.Translated)
	require.Equal(t, 1, catBatchResp.Data.Skipped)
	require.Equal(t, 0, catBatchResp.Data.Failed)
	require.Equal(t, "Quickstart", repo.savedCategories[1].NameI18n["en"])
	require.Equal(t, "ja:快速开始", repo.savedCategories[1].NameI18n["ja"])

	// 6. Admin GET/POST /articles/:id/translations return { translations: [...] }
	wGetTrans := httptest.NewRecorder()
	r.ServeHTTP(wGetTrans, httptest.NewRequest(http.MethodGet, "/api/v1/admin/docs/articles/7/translations", nil))
	require.Equal(t, http.StatusOK, wGetTrans.Code)
	require.Contains(t, wGetTrans.Body.String(), `"translations":[{`)
	require.Contains(t, wGetTrans.Body.String(), `"current_is_live":true`)

	wPostTrans := httptest.NewRecorder()
	reqPostTrans := httptest.NewRequest(http.MethodPost, "/api/v1/admin/docs/articles/7/translations", strings.NewReader(`{"revision":2,"locales":["en","ja"]}`))
	reqPostTrans.Header.Set("Content-Type", "application/json")
	r.ServeHTTP(wPostTrans, reqPostTrans)
	require.Equal(t, http.StatusAccepted, wPostTrans.Code)
	require.Equal(t, []string{"en", "ja"}, repo.enqueuedLocales)
	require.Contains(t, wPostTrans.Body.String(), `"translations":[{`)
}

func TestDocsHandlerTranslateCategoriesTimeoutReturns504AndBoundedBatch(t *testing.T) {
	gin.SetMode(gin.TestMode)

	origTimeout := syncTranslationHTTPTimeout
	syncTranslationHTTPTimeout = 30 * time.Millisecond
	t.Cleanup(func() { syncTranslationHTTPTimeout = origTimeout })

	repo := &stubMultilingualDocsRepo{
		categories: []service.DocCategory{
			{ID: 1, Name: "快速开始"},
		},
	}
	translator := service.NewGroupTranslationService(stubDocsSettingsRepo{}, nil, &config.Config{})
	translator.SetHTTPClient(&http.Client{
		Transport: docsRoundTripFunc(func(req *http.Request) (*http.Response, error) {
			<-req.Context().Done()
			return nil, req.Context().Err()
		}),
	})

	svc := service.ProvideDocsService(repo, nil, nil, translator)
	h := NewDocsHandler(svc, nil)

	r := gin.New()
	r.POST("/api/v1/admin/docs/categories/translate", h.TranslateCategories)

	// 1. Single category name translation returns HTTP 504 JSON with TRANSLATION_UPSTREAM_TIMEOUT
	wSingle := httptest.NewRecorder()
	reqSingle := httptest.NewRequest(http.MethodPost, "/api/v1/admin/docs/categories/translate", strings.NewReader(`{"name":"快速开始","locales":["en","ja"]}`))
	reqSingle.Header.Set("Content-Type", "application/json")
	r.ServeHTTP(wSingle, reqSingle)
	require.Equal(t, http.StatusGatewayTimeout, wSingle.Code)
	require.Contains(t, wSingle.Body.String(), `"reason":"TRANSLATION_UPSTREAM_TIMEOUT"`)
	require.Contains(t, wSingle.Body.String(), "timed out")

	// 2. Batch category translation returns cleanly within handler timeout instead of hanging
	wBatch := httptest.NewRecorder()
	reqBatch := httptest.NewRequest(http.MethodPost, "/api/v1/admin/docs/categories/translate", strings.NewReader(`{"locales":["en","ja"],"overwrite":false}`))
	reqBatch.Header.Set("Content-Type", "application/json")
	r.ServeHTTP(wBatch, reqBatch)
	require.Equal(t, http.StatusOK, wBatch.Code)
	var batchResp struct {
		Data service.DocCategoryBatchTranslateResult `json:"data"`
	}
	require.NoError(t, json.Unmarshal(wBatch.Body.Bytes(), &batchResp))
	require.Equal(t, 1, batchResp.Data.Total)
	require.Equal(t, 1, batchResp.Data.Failed)
}
