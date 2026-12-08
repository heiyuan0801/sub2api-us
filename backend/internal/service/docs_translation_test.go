package service

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/config"
	infraerrors "github.com/Wei-Shaw/sub2api/internal/pkg/errors"
	"github.com/google/uuid"
	"github.com/stretchr/testify/require"
)

func TestDocLocaleHelpers(t *testing.T) {
	require.Equal(t, "zh", InferDocLocale("快速开始", "Configure API key"))
	require.Equal(t, "zh", InferDocLocale("Quickstart", "使用文档说明"))
	require.Equal(t, "en", InferDocLocale("Quickstart", "Configure your API key"))

	require.Equal(t, "ja", EffectiveDocLocale("ja", "快速开始", "中文"))
	require.Equal(t, "zh", EffectiveDocLocale("", "快速开始", ""))
	require.Equal(t, "en", EffectiveDocLocale("invalid", "Quickstart", "Hello"))

	targets, err := DocTargetLocales("zh", nil)
	require.NoError(t, err)
	require.Len(t, targets, 8)
	require.NotContains(t, targets, "zh")

	targets, err = DocTargetLocales("zh", []string{"en", "ja"})
	require.NoError(t, err)
	require.Equal(t, []string{"en", "ja"}, targets)

	_, err = DocTargetLocales("zh", []string{"zh"})
	require.ErrorIs(t, err, ErrDocInvalid)

	_, err = DocTargetLocales("zh", []string{"xx"})
	require.ErrorIs(t, err, ErrDocInvalid)
}

func TestDocCategoryI18nAndRequestLocale(t *testing.T) {
	i18n, err := NormalizeDocCategoryNameI18n(map[string]string{
		"EN":    "  Quickstart ",
		"ja":    "クイックスタート",
		"pt-br": "Início rápido",
		"de":    "   ",
	})
	require.NoError(t, err)
	require.Equal(t, map[string]string{
		"en":    "Quickstart",
		"ja":    "クイックスタート",
		"pt-BR": "Início rápido",
	}, i18n)

	require.Equal(t, "クイックスタート", LocalizeDocCategoryName("快速开始", i18n, "ja"))
	require.Equal(t, "Quickstart", LocalizeDocCategoryName("快速开始", i18n, "en-US"))
	require.Equal(t, "快速开始", LocalizeDocCategoryName("快速开始", i18n, "fr"))
	require.Equal(t, "快速开始", LocalizeDocCategoryName("快速开始", i18n, ""))

	require.Equal(t, "ja", ResolveDocRequestLocale("ja", "en-US,en;q=0.9"))
	require.Equal(t, "zh-TW", ResolveDocRequestLocale("zh-Hant", ""))
	require.Equal(t, "zh", ResolveDocRequestLocale("", "zh-CN,zh;q=0.9,en;q=0.8"))
	require.Equal(t, "ja", ResolveDocRequestLocale("", "pt-PT;q=0.7,ja;q=0.9"))
	require.Equal(t, "pt-BR", ResolveDocRequestLocale("", "pt;q=0.8,fr;q=0.5"))
	require.Equal(t, "", ResolveDocRequestLocale("", ""))
}

func TestTranslateDocArticlePreservesMarkdownStructureAndSEOFields(t *testing.T) {
	const image = "/api/v1/docs/images/11111111-2222-4333-8444-555555555555"
	article := DocArticle{
		ID: 42,
		DocInput: DocInput{
			Slug:           "quickstart",
			Title:          "快速开始",
			Description:    "创建 API 密钥并验证连接",
			SEOTitle:       "快速开始指南",
			SEODescription: "几分钟完成 API 接入",
			Locale:         "zh",
			Markdown: "## 创建密钥\n\n点击 [API 密钥](/keys) 页面。\n\n" +
				"> [!TIP]\n> 先测试连通性。\n\n![配置截图](" + image + ")\n\n" +
				"```bash\ncurl https://your-sub2api.example/v1/models\n```\n\n运行 `curl /v1/models`。\n",
		},
	}

	out, err := translateDocArticle(context.Background(), article, "ja", func(_ context.Context, prompt string) (string, error) {
		require.Contains(t, prompt, "Simplified Chinese into Japanese")
		require.NotContains(t, prompt, image)
		require.NotContains(t, prompt, "your-sub2api.example")
		require.NotContains(t, prompt, "[!TIP]")
		_, data, ok := strings.Cut(prompt, "\n\n")
		require.True(t, ok)
		var batch docTranslationBatch
		require.NoError(t, json.Unmarshal([]byte(data), &batch))
		translated := docTranslatedBatch{
			Title:          "クイックスタート",
			Description:    "APIキーを作成して接続を確認",
			SEOTitle:       "クイックスタートガイド",
			SEODescription: "数分でAPI連携を完了",
			Segments:       make([]string, len(batch.Segments)),
		}
		for i, seg := range batch.Segments {
			switch seg {
			case "创建密钥":
				translated.Segments[i] = "APIキーの作成"
			case "API 密钥":
				translated.Segments[i] = "APIキー"
			case "先测试连通性。":
				translated.Segments[i] = "まず接続を確認してください。"
			case "配置截图":
				translated.Segments[i] = "設定スクリーンショット"
			default:
				translated.Segments[i] = seg
			}
		}
		raw, err := json.Marshal(translated)
		return string(raw), err
	})
	require.NoError(t, err)
	require.Equal(t, "クイックスタート", out.Title)
	require.Equal(t, "APIキーを作成して接続を確認", out.Description)
	require.Equal(t, "クイックスタートガイド", out.SEOTitle)
	require.Equal(t, "数分でAPI連携を完了", out.SEODescription)
	require.Contains(t, out.Markdown, "## APIキーの作成")
	require.Contains(t, out.Markdown, "[APIキー](/keys)")
	require.Contains(t, out.Markdown, "> [!TIP]\n> まず接続を確認してください。")
	require.Contains(t, out.Markdown, "![設定スクリーンショット]("+image+")")
	require.Contains(t, out.Markdown, "```bash\ncurl https://your-sub2api.example/v1/models\n```")
	require.Contains(t, out.Markdown, "`curl /v1/models`")
}

type stubTranslationSettingRepo struct {
	SettingRepository
	values map[string]string
}

func (r *stubTranslationSettingRepo) GetMultiple(_ context.Context, keys []string) (map[string]string, error) {
	out := make(map[string]string, len(keys))
	for _, k := range keys {
		if v, ok := r.values[k]; ok {
			out[k] = v
		}
	}
	return out, nil
}

type stubTranslationEncryptor struct{}

func (stubTranslationEncryptor) Encrypt(plaintext string) (string, error) {
	return "enc:" + plaintext, nil
}
func (stubTranslationEncryptor) Decrypt(ciphertext string) (string, error) {
	return strings.TrimPrefix(ciphertext, "enc:"), nil
}

func TestGroupTranslationServiceResolveChatAndSharedWorkers(t *testing.T) {
	// 1. Nil service falls back to default Bilibili chat
	var nilSvc *GroupTranslationService
	chat, err := nilSvc.ResolveChat(context.Background())
	require.NoError(t, err)
	require.True(t, chat.bilibili)
	require.Equal(t, bilibiliTranslationBaseURL, chat.baseURL)
	require.Equal(t, bilibiliTranslationModel, chat.model)

	// 2. Configured OpenAI-compatible provider resolves with decrypted API key
	cfgRaw, err := json.Marshal(GroupTranslationSettings{
		Provider: groupTranslationOpenAI,
		BaseURL:  "https://api.openai.com/v1",
		Model:    "gpt-4.1-mini",
	})
	require.NoError(t, err)
	credRaw, err := json.Marshal(groupTranslationCredential{
		BaseURL:    "https://api.openai.com/v1",
		Ciphertext: "enc:sk-test-shared-key",
	})
	require.NoError(t, err)
	repo := &stubTranslationSettingRepo{values: map[string]string{
		SettingKeyGroupTranslationConfig: string(cfgRaw),
		SettingKeyGroupTranslationAPIKey: string(credRaw),
	}}
	svc := NewGroupTranslationService(repo, stubTranslationEncryptor{}, &config.Config{})
	resolved, err := svc.ResolveChat(context.Background())
	require.NoError(t, err)
	require.False(t, resolved.bilibili)
	require.Equal(t, "https://api.openai.com/v1", resolved.baseURL)
	require.Equal(t, "gpt-4.1-mini", resolved.model)
	require.Equal(t, "sk-test-shared-key", resolved.apiKey)

	// 3. Both BlogTranslationWorker and DocsTranslationWorker resolve the live shared provider
	blogWorker := ProvideBlogTranslationWorker(nil, svc, nil)
	blogChat, err := blogWorker.resolveChat(context.Background())
	require.NoError(t, err)
	require.Equal(t, "sk-test-shared-key", blogChat.apiKey)
	require.Equal(t, "gpt-4.1-mini", blogChat.model)

	docsWorker := ProvideDocsTranslationWorker(nil, svc, nil)
	docsChat, err := docsWorker.resolveChat(context.Background())
	require.NoError(t, err)
	require.Equal(t, "sk-test-shared-key", docsChat.apiKey)
	require.Equal(t, "gpt-4.1-mini", docsChat.model)

	// 4. Nil translator falls back cleanly to Bilibili
	fallbackBlog := ProvideBlogTranslationWorker(nil, nil, nil)
	fbChat, err := fallbackBlog.resolveChat(context.Background())
	require.NoError(t, err)
	require.True(t, fbChat.bilibili)
	require.Equal(t, bilibiliTranslationModel, fbChat.model)
}

type stubDocsWorkerRepo struct {
	DocsRepository
	article  *DocArticle
	job      *DocTranslationJob
	renewed  int
	finished *DocTranslationOutput
	failure  string
}

func (r *stubDocsWorkerRepo) ClaimDocTranslation(context.Context) (*DocTranslationJob, error) {
	j := r.job
	r.job = nil
	return j, nil
}
func (r *stubDocsWorkerRepo) Article(context.Context, int64) (*DocArticle, error) {
	return r.article, nil
}
func (r *stubDocsWorkerRepo) RenewDocTranslation(context.Context, DocTranslationJob) (bool, error) {
	r.renewed++
	return true, nil
}
func (r *stubDocsWorkerRepo) FinishDocTranslation(_ context.Context, _ DocTranslationJob, out *DocTranslationOutput, failure string) error {
	r.finished = out
	r.failure = failure
	return nil
}

func TestDocsTranslationWorkerRunsJobEndToEnd(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		require.Equal(t, "/chat/completions", r.URL.Path)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"choices":[{"finish_reason":"stop","message":{"content":"{\"title\":\"Quickstart\",\"description\":\"Create key\",\"seo_title\":\"Quickstart SEO\",\"seo_description\":\"Guide\",\"segments\":[\"Overview\",\"Hello world\"]}"}}]}`))
	}))
	defer srv.Close()

	article := &DocArticle{
		ID: 7,
		DocInput: DocInput{
			Slug:           "quickstart",
			Title:          "快速开始",
			Description:    "创建密钥",
			SEOTitle:       "快速开始 SEO",
			SEODescription: "指南",
			Locale:         "zh",
			Markdown:       "## 概览\n\n你好世界",
		},
	}
	repo := &stubDocsWorkerRepo{
		article: article,
		job: &DocTranslationJob{
			ArticleID:  7,
			Locale:     "en",
			SourceHash: article.TranslationSourceHash(),
			Token:      uuid.New(),
			Attempts:   1,
		},
	}
	worker := &DocsTranslationWorker{
		docs: repo,
		chat: translationChat{
			client:  srv.Client(),
			baseURL: srv.URL,
			model:   "test-model",
		},
	}
	worked, err := worker.translateNext(context.Background())
	require.NoError(t, err)
	require.True(t, worked)
	require.Empty(t, repo.failure)
	require.NotNil(t, repo.finished)
	require.Equal(t, "Quickstart", repo.finished.Title)
	require.Equal(t, "Create key", repo.finished.Description)
	require.Equal(t, "Quickstart SEO", repo.finished.SEOTitle)
	require.Equal(t, "Guide", repo.finished.SEODescription)
	require.Contains(t, repo.finished.Markdown, "## Overview")
	require.Contains(t, repo.finished.Markdown, "Hello world")
	require.Equal(t, 1, repo.renewed)
}

func TestExtractTranslationJSON(t *testing.T) {
	require.Equal(t, `{"en":"Docs"}`, extractTranslationJSON(`{"en":"Docs"}`))
	require.Equal(t, `{"en":"Docs"}`, extractTranslationJSON("<think>\nlet me reason {x}\n</think>\n{\"en\":\"Docs\"}"))
	require.Equal(t, `{"en":"Docs","ja":"ドキュメント"}`, extractTranslationJSON("<THINK>hmm</THINK>\n```json\n{\"en\":\"Docs\",\"ja\":\"ドキュメント\"}\n```"))
	require.Equal(t, `{"en":"API {v1}","ja":"API"}`, extractTranslationJSON("Sure, here is the JSON:\n{\"en\":\"API {v1}\",\"ja\":\"API\"}\nHope this helps!"))
	require.Equal(t, `{"en":"Docs"}`, extractTranslationJSON("Note {ignored}: {\"en\":\"Docs\"}"))
	require.Equal(t, "", extractTranslationJSON("<think>only thought</think>   "))
}

type docsTransRoundTripFunc func(*http.Request) (*http.Response, error)

func (f docsTransRoundTripFunc) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

func TestTranslationTimeoutAndBilibiliMaxTokensAndThinkExtraction(t *testing.T) {
	// 1. Verify Bilibili max_tokens sizing & <think>/fenced JSON resilience
	var lastMaxTokens int
	svc := NewGroupTranslationService(&stubTranslationSettingRepo{}, nil, &config.Config{})
	svc.SetHTTPClient(&http.Client{
		Transport: docsTransRoundTripFunc(func(req *http.Request) (*http.Response, error) {
			var body struct {
				MaxTokens int `json:"max_tokens"`
			}
			require.NoError(t, json.NewDecoder(req.Body).Decode(&body))
			lastMaxTokens = body.MaxTokens

			var content string
			if body.MaxTokens == 1024 {
				content = "<think>translating category</think>\n```json\n{\"en\":\"Quickstart\",\"ja\":\"クイックスタート\"}\n```"
			} else {
				content = "Here is the translation:\n<think>reasoning</think>\n{\"en\":{\"name\":\"Pro\",\"description\":\"Fast\"},\"ja\":{\"name\":\"プロ\",\"description\":\"高速\"}}\nThanks!"
			}
			resp, err := json.Marshal(map[string]any{
				"choices": []map[string]any{
					{"finish_reason": "stop", "message": map[string]string{"content": content}},
				},
			})
			require.NoError(t, err)
			return &http.Response{
				StatusCode: http.StatusOK,
				Header:     http.Header{"Content-Type": []string{"application/json"}},
				Body:       ioNopCloser(resp),
			}, nil
		}),
	})

	catRes, err := svc.TranslateCategoryName(context.Background(), "快速开始", []string{"en", "ja"})
	require.NoError(t, err)
	require.Equal(t, 1024, lastMaxTokens)
	require.Equal(t, map[string]string{"en": "Quickstart", "ja": "クイックスタート"}, catRes)

	grpRes, err := svc.Translate(context.Background(), GroupTranslationInput{
		Name:        "专业版",
		Description: "快速",
		Locales:     []string{"en", "ja"},
	})
	require.NoError(t, err)
	require.Equal(t, 4096, lastMaxTokens)
	require.Equal(t, "Pro", grpRes["en"].Name)
	require.Equal(t, "高速", grpRes["ja"].Description)

	// 2. Verify context.DeadlineExceeded maps to HTTP 504 TRANSLATION_UPSTREAM_TIMEOUT
	timeoutSvc := NewGroupTranslationService(&stubTranslationSettingRepo{}, nil, &config.Config{})
	timeoutSvc.SetHTTPClient(&http.Client{
		Transport: docsTransRoundTripFunc(func(req *http.Request) (*http.Response, error) {
			<-req.Context().Done()
			return nil, req.Context().Err()
		}),
	})
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Millisecond)
	defer cancel()
	_, err = timeoutSvc.TranslateCategoryName(ctx, "快速开始", []string{"en"})
	require.Error(t, err)
	statusCode, status := infraerrors.ToHTTP(err)
	require.Equal(t, http.StatusGatewayTimeout, statusCode)
	require.Equal(t, "TRANSLATION_UPSTREAM_TIMEOUT", status.Reason)
	require.Contains(t, status.Message, "timed out")

	ctx2, cancel2 := context.WithTimeout(context.Background(), 20*time.Millisecond)
	defer cancel2()
	_, err = timeoutSvc.Translate(ctx2, GroupTranslationInput{Name: "Pro", Locales: []string{"en"}})
	require.Error(t, err)
	statusCode2, status2 := infraerrors.ToHTTP(err)
	require.Equal(t, http.StatusGatewayTimeout, statusCode2)
	require.Equal(t, "TRANSLATION_UPSTREAM_TIMEOUT", status2.Reason)
}

type stubBatchDocsRepo struct {
	DocsRepository
	categories []DocCategory
	mu         sync.Mutex
	saved      map[int64]DocCategory
}

func (r *stubBatchDocsRepo) AdminNavigation(context.Context) (*DocAdminNavigation, error) {
	return &DocAdminNavigation{Categories: r.categories}, nil
}

func (r *stubBatchDocsRepo) SaveCategory(_ context.Context, id int64, name string, nameI18n map[string]string) (*DocCategory, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.saved == nil {
		r.saved = make(map[int64]DocCategory)
	}
	cat := DocCategory{ID: id, Name: name, NameI18n: nameI18n}
	r.saved[id] = cat
	return &cat, nil
}

func TestTranslateCategoriesBatchBoundedConcurrencyAndOrder(t *testing.T) {
	repo := &stubBatchDocsRepo{
		categories: []DocCategory{
			{ID: 1, Name: "Cat One"},
			{ID: 2, Name: "Cat Two", NameI18n: map[string]string{"en": "Cat Two", "ja": "カテゴリ2"}},
			{ID: 3, Name: "Cat Three"},
			{ID: 4, Name: "Cat Four"},
			{ID: 5, Name: "Cat Five"},
		},
	}

	var active int32
	var maxActive int32
	translator := NewGroupTranslationService(&stubTranslationSettingRepo{}, nil, &config.Config{})
	translator.SetHTTPClient(&http.Client{
		Transport: docsTransRoundTripFunc(func(req *http.Request) (*http.Response, error) {
			cur := atomic.AddInt32(&active, 1)
			for {
				prev := atomic.LoadInt32(&maxActive)
				if cur <= prev || atomic.CompareAndSwapInt32(&maxActive, prev, cur) {
					break
				}
			}
			defer atomic.AddInt32(&active, -1)

			var payload struct {
				Messages []struct {
					Content string `json:"content"`
				} `json:"messages"`
			}
			require.NoError(t, json.NewDecoder(req.Body).Decode(&payload))
			_, jsonPart, _ := strings.Cut(payload.Messages[0].Content, "\n\n")
			var in struct {
				Name    string   `json:"name"`
				Locales []string `json:"locales"`
			}
			require.NoError(t, json.Unmarshal([]byte(jsonPart), &in))

			// Deliberately stagger response latencies so earlier items finish AFTER later items
			switch in.Name {
			case "Cat One":
				time.Sleep(60 * time.Millisecond)
			case "Cat Three":
				time.Sleep(40 * time.Millisecond)
			default:
				time.Sleep(15 * time.Millisecond)
			}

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
				Body:       ioNopCloser(resp),
			}, nil
		}),
	})

	docsSvc := ProvideDocsService(repo, nil, nil, translator)
	res, err := docsSvc.TranslateCategoriesBatch(context.Background(), 0, []string{"en", "ja"}, false)
	require.NoError(t, err)
	require.Equal(t, 5, res.Total)
	require.Equal(t, 4, res.Translated)
	require.Equal(t, 1, res.Skipped)
	require.Equal(t, 0, res.Failed)
	require.Len(t, res.Categories, 5)
	// Exact original order preserved despite staggered completion
	for i, expectedID := range []int64{1, 2, 3, 4, 5} {
		require.Equal(t, expectedID, res.Categories[i].ID)
	}
	require.Equal(t, "ja:Cat One", res.Categories[0].NameI18n["ja"])
	require.Equal(t, "カテゴリ2", res.Categories[1].NameI18n["ja"])
	require.Equal(t, "ja:Cat Five", res.Categories[4].NameI18n["ja"])
	// Bounded concurrency: >1 concurrent worker used, never exceeding 3
	require.GreaterOrEqual(t, atomic.LoadInt32(&maxActive), int32(2))
	require.LessOrEqual(t, atomic.LoadInt32(&maxActive), int32(3))

	// Pre-canceled context records failures cleanly without hanging
	canceledCtx, cancel := context.WithCancel(context.Background())
	cancel()
	resCanceled, err := docsSvc.TranslateCategoriesBatch(canceledCtx, 0, []string{"en", "ja"}, false)
	require.NoError(t, err)
	require.Equal(t, 5, resCanceled.Total)
	require.Equal(t, 5, resCanceled.Failed)
	require.Equal(t, 0, resCanceled.Translated)
}

func ioNopCloser(b []byte) *bytesReadCloser {
	return &bytesReadCloser{Reader: strings.NewReader(string(b))}
}

type bytesReadCloser struct {
	*strings.Reader
}

func (*bytesReadCloser) Close() error { return nil }
