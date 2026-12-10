//go:build unit

package service

import (
	"context"
	"io"
	"net/http"
	"strings"
	"testing"

	"github.com/Wei-Shaw/sub2api/internal/config"
	"github.com/Wei-Shaw/sub2api/internal/pkg/tlsfingerprint"
	"github.com/stretchr/testify/require"
	"github.com/tidwall/gjson"
)

func happyWanTestAccount() *Account {
	return &Account{
		ID:       19,
		Platform: PlatformQwen,
		Type:     AccountTypeAPIKey,
		Credentials: map[string]any{
			"api_key":        "sk-bailian-secret",
			"base_url":       DefaultQwenBaseURL,
			"video_base_url": "https://ws-12345.us-east-1.maas.aliyuncs.com",
			"model_mapping":  map[string]any{"happywan-prime": "happywan-prime-us"},
		},
	}
}

func TestHappyWanNativeForwardingCreateStatusCancel(t *testing.T) {
	body := []byte(`{
		"model": "happywan-prime",
		"input": {
			"prompt": "视频1抱着图1弹奏民谣",
			"media": [
				{"type": "reference_image", "url": "https://example.com/girl.jpg"},
				{"type": "reference_video", "url": "https://example.com/role.mp4"},
				{"type": "reference_audio", "url": "https://example.com/bgm.mp3"}
			]
		},
		"parameters": {
			"reference_task_type": "reference",
			"resolution": "720P",
			"ratio": "adaptive",
			"duration": 10,
			"audio": true,
			"return_last_frame": true,
			"output_format": "mp4",
			"watermark": false
		}
	}`)
	createResp := `{"output":{"task_status":"PENDING","task_id":"0385dc79-5ff8-4d82-bcb6-123456"},"request_id":"req-1"}`
	upstream := &grokMediaContentUpstreamStub{response: grokMediaContentStatusResponse(createResp)}
	svc := &OpenAIGatewayService{httpUpstream: upstream}
	c, w := grokMediaContentTestContext(http.MethodPost, "/api/v1/services/aigc/video-generation/video-synthesis", nil)

	result, err := svc.ForwardHappyWan(context.Background(), c, happyWanTestAccount(), HappyWanEndpointCreate, "", body)
	require.NoError(t, err)
	require.JSONEq(t, createResp, w.Body.String())
	require.Equal(t, "happywan:0385dc79-5ff8-4d82-bcb6-123456", result.ResponseID)
	require.Equal(t, "happywan-prime", result.BillingModel)
	require.Equal(t, "happywan-prime-us", result.UpstreamModel)
	require.Equal(t, VideoBillingResolution720P, result.VideoResolution)
	require.Equal(t, 10, result.VideoDurationSeconds)
	require.Equal(t, "https://ws-12345.us-east-1.maas.aliyuncs.com/api/v1/services/aigc/video-generation/video-synthesis", upstream.request.URL.String())
	require.Equal(t, "Bearer sk-bailian-secret", upstream.request.Header.Get("Authorization"))
	require.Equal(t, "enable", upstream.request.Header.Get("X-DashScope-Async"))

	forwarded, err := io.ReadAll(upstream.request.Body)
	require.NoError(t, err)
	require.Equal(t, "happywan-prime-us", gjson.GetBytes(forwarded, "model").String())
	require.Equal(t, gjson.GetBytes(body, "input").Raw, gjson.GetBytes(forwarded, "input").Raw)
	require.Equal(t, gjson.GetBytes(body, "parameters").Raw, gjson.GetBytes(forwarded, "parameters").Raw)

	// Poll status across non-terminal and terminal states.
	for _, status := range []string{"PENDING", "RUNNING", "FAILED", "CANCELED", "UNKNOWN", "SUCCEEDED"} {
		t.Run(status, func(t *testing.T) {
			statusResp := `{"request_id":"req-2","output":{"task_id":"0385dc79-5ff8-4d82-bcb6-123456","task_status":"` + status + `","video_url":"https://oss.example/v.mp4"},"usage":{"video_count":1,"duration":45.0,"input_video_duration":15.0,"output_video_duration":30.0,"fps":24,"SR":1080,"ratio":"16:9"}}`
			stUpstream := &grokMediaContentUpstreamStub{response: grokMediaContentStatusResponse(statusResp)}
			stSvc := &OpenAIGatewayService{httpUpstream: stUpstream}
			sc, sw := grokMediaContentTestContext(http.MethodGet, "/api/v1/tasks/0385dc79-5ff8-4d82-bcb6-123456", nil)
			stRes, stErr := stSvc.ForwardHappyWan(context.Background(), sc, happyWanTestAccount(), HappyWanEndpointStatus, "happywan:0385dc79-5ff8-4d82-bcb6-123456", nil)
			require.NoError(t, stErr)
			require.JSONEq(t, statusResp, sw.Body.String())
			require.Equal(t, "/api/v1/tasks/0385dc79-5ff8-4d82-bcb6-123456", stUpstream.request.URL.Path)
			if status == "SUCCEEDED" {
				require.Equal(t, 1, stRes.VideoCount)
				require.Equal(t, VideoBillingResolution1080P, stRes.VideoResolution)
				require.Equal(t, 45, stRes.VideoDurationSeconds)
			} else {
				require.Zero(t, stRes.VideoCount)
				require.Zero(t, stRes.VideoDurationSeconds)
			}
		})
	}

	// Cancel task.
	cancelResp := `{"request_id":"req-3","output":{"task_id":"0385dc79-5ff8-4d82-bcb6-123456","task_status":"CANCELED"}}`
	cancelUpstream := &grokMediaContentUpstreamStub{response: grokMediaContentStatusResponse(cancelResp)}
	cancelSvc := &OpenAIGatewayService{httpUpstream: cancelUpstream}
	cc, cw := grokMediaContentTestContext(http.MethodPost, "/api/v1/tasks/0385dc79-5ff8-4d82-bcb6-123456/cancel", nil)
	_, err = cancelSvc.ForwardHappyWan(context.Background(), cc, happyWanTestAccount(), HappyWanEndpointCancel, "happywan:0385dc79-5ff8-4d82-bcb6-123456", nil)
	require.NoError(t, err)
	require.Equal(t, http.MethodPost, cancelUpstream.request.Method)
	require.Equal(t, "/api/v1/tasks/0385dc79-5ff8-4d82-bcb6-123456/cancel", cancelUpstream.request.URL.Path)
	require.JSONEq(t, cancelResp, cw.Body.String())
}

func TestHappyWanValidationURLBuilderAndCapability(t *testing.T) {
	// Invalid request bodies.
	for _, body := range []string{
		`{`,
		`[]`,
		`{}`,
		`{"model":"happywan"}`,
		`{"model":"happywan","input":{}}`,
		`{"model":"happywan","input":{"media":[]}}`,
		`{"model":"happywan","input":{"media":[{"type":"first_frame"}]}}`,
		`{"model":"happywan","input":{"media":[{"type":"first_frame","url":"https://a/1.png"},{"type":"reference_image","url":"https://a/2.png"}]}}`,
		`{"model":"happywan","input":{"prompt":"hi"},"parameters":{"resolution":"4K"}}`,
		`{"model":"happywan","input":{"prompt":"hi"},"parameters":{"duration":1}}`,
		`{"model":"happywan","input":{"prompt":"hi"},"parameters":{"duration":46}}`,
		`{"model":"happywan","input":{"prompt":"hi"},"parameters":{"duration":3.5}}`,
	} {
		_, err := ParseHappyWanRequest([]byte(body))
		require.Error(t, err, body)
	}

	// Valid requests (T2V defaults to 1080p / 5s; edit accepts duration -1; first+last frame extracts moderation images).
	t2v, err := ParseHappyWanRequest([]byte(`{"model":"happywan","input":{"prompt":"a cat on a roof"}}`))
	require.NoError(t, err)
	require.Equal(t, "happywan", t2v.Model)
	require.Equal(t, VideoBillingResolution1080P, t2v.Resolution)
	require.Equal(t, HappyWanVideoBillingDefaultDurationSeconds, t2v.DurationSeconds)
	require.Contains(t, string(t2v.ModerationBody()), "a cat on a roof")

	flf, err := ParseHappyWanRequest([]byte(`{
		"model":"happywan-prime",
		"input":{
			"prompt":"pumpkin splits open",
			"media":[
				{"type":"first_frame","url":"https://example.com/first.webp"},
				{"type":"last_frame","url":"https://example.com/last.webp"}
			]
		},
		"parameters":{"resolution":"480P","duration":45}
	}`))
	require.NoError(t, err)
	require.Equal(t, VideoBillingResolution480P, flf.Resolution)
	require.Equal(t, 45, flf.DurationSeconds)
	require.Equal(t, []string{"https://example.com/first.webp", "https://example.com/last.webp"}, flf.InputImageURLs)

	edit, err := ParseHappyWanRequest([]byte(`{
		"model":"happywan-prime",
		"input":{"prompt":"clay style","media":[{"type":"reference_video","url":"https://example.com/in.mp4"}]},
		"parameters":{"reference_task_type":"edit","ratio":"adaptive","duration":-1}
	}`))
	require.NoError(t, err)
	require.Equal(t, HappyWanVideoBillingDefaultDurationSeconds, edit.DurationSeconds)

	// URL builder accepts origin, /api/v1, and full synthesis URL across all regions, and rejects traversal IDs.
	for _, base := range []string{
		"https://ws-1.cn-beijing.maas.aliyuncs.com",
		"https://ws-1.ap-southeast-1.maas.aliyuncs.com/",
		"https://ws-1.ap-northeast-1.maas.aliyuncs.com/api/v1",
		"https://ws-1.eu-central-1.maas.aliyuncs.com/api/v1/",
		"https://ws-1.us-east-1.maas.aliyuncs.com/api/v1/services/aigc/video-generation/video-synthesis",
		"https://ws-1.cn-hongkong.maas.aliyuncs.com",
	} {
		createURL, err := buildHappyWanURL(base, HappyWanEndpointCreate, "")
		require.NoError(t, err, base)
		require.True(t, gjson.Valid(`"`+createURL+`"`))
		require.Contains(t, createURL, "/api/v1/services/aigc/video-generation/video-synthesis")
		require.NotContains(t, createURL, "/api/v1/api/v1")

		statusURL, err := buildHappyWanURL(base, HappyWanEndpointStatus, "task-uuid-1")
		require.NoError(t, err, base)
		require.True(t, statusURL[len(statusURL)-len("/api/v1/tasks/task-uuid-1"):] == "/api/v1/tasks/task-uuid-1")
	}
	for _, badID := range []string{"", "..", "a/b", "a?b", "a#b", "%2e%2e"} {
		_, err := buildHappyWanURL("https://ws-1.cn-beijing.maas.aliyuncs.com", HappyWanEndpointStatus, badID)
		require.Error(t, err, badID)
	}

	// Capability checks: pure DashScope LLM hosts are excluded when no video_base_url is set.
	llmOnly := &Account{
		Platform: PlatformQwen,
		Type:     AccountTypeAPIKey,
		Credentials: map[string]any{
			"api_key":  "sk-llm",
			"base_url": DefaultQwenBaseURL,
		},
	}
	require.False(t, llmOnly.SupportsOpenAIEndpointCapability(OpenAIEndpointCapabilityHappyWan))

	intlLLMOnly := &Account{
		Platform:    PlatformQwen,
		Type:        AccountTypeAPIKey,
		Credentials: map[string]any{"api_key": "sk-llm", "base_url": DefaultQwenIntlBaseURL},
	}
	require.False(t, intlLLMOnly.SupportsOpenAIEndpointCapability(OpenAIEndpointCapabilityHappyWan))

	placeholderVideo := &Account{
		Platform: PlatformQwen,
		Type:     AccountTypeAPIKey,
		Credentials: map[string]any{
			"api_key":        "sk-llm",
			"base_url":       DefaultQwenBaseURL,
			"video_base_url": "https://{WorkspaceId}.cn-beijing.maas.aliyuncs.com",
		},
	}
	require.False(t, placeholderVideo.SupportsOpenAIEndpointCapability(OpenAIEndpointCapabilityHappyWan))

	dedicatedWorkspace := &Account{
		Platform: PlatformQwen,
		Type:     AccountTypeAPIKey,
		Credentials: map[string]any{
			"api_key":  "sk-video",
			"base_url": "https://ws-999.cn-beijing.maas.aliyuncs.com",
		},
	}
	require.True(t, dedicatedWorkspace.SupportsOpenAIEndpointCapability(OpenAIEndpointCapabilityHappyWan))
	require.True(t, happyWanTestAccount().SupportsOpenAIEndpointCapability(OpenAIEndpointCapabilityHappyWan))
}

func TestHappyWanPreservesUpstreamErrorsWithoutRetry(t *testing.T) {
	upstream := &grokMediaContentUpstreamStub{
		response: grokMediaContentStatusResponse(`{"code":"InvalidApiKey","message":"No API-key provided.","request_id":"req-err"}`),
	}
	upstream.response.StatusCode = http.StatusUnauthorized
	svc := &OpenAIGatewayService{httpUpstream: upstream}
	c, w := grokMediaContentTestContext(http.MethodPost, "/api/v1/services/aigc/video-generation/video-synthesis", nil)
	_, err := svc.ForwardHappyWan(context.Background(), c, happyWanTestAccount(), HappyWanEndpointCreate, "", []byte(`{"model":"happywan","input":{"prompt":"waves"}}`))
	require.Error(t, err)
	require.Equal(t, http.StatusUnauthorized, w.Code)
	require.Contains(t, w.Body.String(), "InvalidApiKey")
	require.Len(t, upstream.requests, 1)
}

func TestHappyWanVideoBillingSupportsLongDurationsAndModelPricing(t *testing.T) {
	t.Parallel()
	billing := &BillingService{}

	// 45s generation at 1080p must NOT be clamped to Grok's 15s cap.
	cost45 := billing.CalculateVideoCost("happywan-prime", "1080p", 1, 45, nil, 1.0)
	require.InDelta(t, defaultHappyWanPrimeVideoPrice1080P*45, cost45.TotalCost, 1e-9)

	// 90s edit/extend total duration (45s input + 45s output) billed in full.
	cost90 := billing.CalculateVideoCost("happywan", "720p", 1, 90, nil, 1.0)
	require.InDelta(t, defaultHappyWanVideoPrice720P*90, cost90.TotalCost, 1e-9)

	// Group flat and per-model overrides work with vendor prefixes.
	flat720 := 0.12
	custom := billing.CalculateVideoCost("qwen/happywan-prime", "720P", 1, 20, &VideoPriceConfig{
		Price720P: &flat720,
		ModelPrices: NormalizeVideoModelPrices(map[string]map[string]float64{
			"happywan-prime": {"720p": 0.18},
		}),
	}, 0.5)
	require.InDelta(t, 0.18*20, custom.TotalCost, 1e-9)
	require.InDelta(t, 0.18*20*0.5, custom.ActualCost, 1e-9)

	// Grok still clamps to 15s (regression safety).
	grokClamped := billing.CalculateVideoCost("grok-imagine-video", "720p", 1, 999, nil, 1.0)
	require.InDelta(t, defaultGrokImagineVideoPrice720P*15, grokClamped.TotalCost, 1e-9)
}

func TestHappyWanOSSResourceResolveHeader(t *testing.T) {
	createResp := `{"output":{"task_status":"PENDING","task_id":"task-oss-1"},"request_id":"req-oss"}`

	t.Run("auto enables header when media contains oss url", func(t *testing.T) {
		upstream := &grokMediaContentUpstreamStub{response: grokMediaContentStatusResponse(createResp)}
		svc := &OpenAIGatewayService{httpUpstream: upstream}
		c, _ := grokMediaContentTestContext(http.MethodPost, "/api/v1/services/aigc/video-generation/video-synthesis", nil)
		body := []byte(`{"model":"happywan-prime","input":{"prompt":"waves","media":[{"type":"first_frame","url":"oss://dashscope-instant/demo/first.png"}]}}`)
		_, err := svc.ForwardHappyWan(context.Background(), c, happyWanTestAccount(), HappyWanEndpointCreate, "", body)
		require.NoError(t, err)
		require.Equal(t, "enable", upstream.request.Header.Get("X-DashScope-OssResourceResolve"))
	})

	t.Run("forwards explicit client header", func(t *testing.T) {
		upstream := &grokMediaContentUpstreamStub{response: grokMediaContentStatusResponse(createResp)}
		svc := &OpenAIGatewayService{httpUpstream: upstream}
		c, _ := grokMediaContentTestContext(http.MethodPost, "/api/v1/services/aigc/video-generation/video-synthesis", nil)
		c.Request.Header.Set("X-DashScope-OssResourceResolve", "enable")
		body := []byte(`{"model":"happywan","input":{"prompt":"waves"}}`)
		_, err := svc.ForwardHappyWan(context.Background(), c, happyWanTestAccount(), HappyWanEndpointCreate, "", body)
		require.NoError(t, err)
		require.Equal(t, "enable", upstream.request.Header.Get("X-DashScope-OssResourceResolve"))
	})

	t.Run("omits header for regular https media", func(t *testing.T) {
		upstream := &grokMediaContentUpstreamStub{response: grokMediaContentStatusResponse(createResp)}
		svc := &OpenAIGatewayService{httpUpstream: upstream}
		c, _ := grokMediaContentTestContext(http.MethodPost, "/api/v1/services/aigc/video-generation/video-synthesis", nil)
		body := []byte(`{"model":"happywan","input":{"prompt":"waves","media":[{"type":"first_frame","url":"https://example.com/first.png"}]}}`)
		_, err := svc.ForwardHappyWan(context.Background(), c, happyWanTestAccount(), HappyWanEndpointCreate, "", body)
		require.NoError(t, err)
		require.Empty(t, upstream.request.Header.Get("X-DashScope-OssResourceResolve"))
	})
}

type happyWanSequentialUpstreamStub struct {
	requests  []*http.Request
	responses []*http.Response
}

func (s *happyWanSequentialUpstreamStub) Do(req *http.Request, _ string, _ int64, _ int) (*http.Response, error) {
	s.requests = append(s.requests, req)
	idx := len(s.requests) - 1
	if idx < len(s.responses) {
		return s.responses[idx], nil
	}
	return grokMediaContentStatusResponse(`{}`), nil
}

func (s *happyWanSequentialUpstreamStub) DoWithTLS(req *http.Request, proxyURL string, accountID int64, accountConcurrency int, _ *tlsfingerprint.Profile) (*http.Response, error) {
	return s.Do(req, proxyURL, accountID, accountConcurrency)
}

func TestAccountTestServiceHappyWanVideoProbe(t *testing.T) {
	cfg := &config.Config{}

	t.Run("accepts async task and verifies status endpoint", func(t *testing.T) {
		upstream := &happyWanSequentialUpstreamStub{
			responses: []*http.Response{
				grokMediaContentStatusResponse(`{"output":{"task_status":"PENDING","task_id":"hw-task-99"},"request_id":"req-1"}`),
				grokMediaContentStatusResponse(`{"output":{"task_status":"RUNNING","task_id":"hw-task-99"},"request_id":"req-2"}`),
			},
		}
		testSvc := NewAccountTestService(nil, nil, nil, nil, nil, upstream, cfg, nil)
		res, err := testSvc.RunTestForAccount(context.Background(), happyWanTestAccount(), "happywan-prime")
		require.NoError(t, err)
		require.Equal(t, "success", res.Status)
		require.Contains(t, res.ResponseText, "hw-task-99")
		require.Len(t, upstream.requests, 2)
		require.Equal(t, http.MethodPost, upstream.requests[0].Method)
		require.Equal(t, "https://ws-12345.us-east-1.maas.aliyuncs.com/api/v1/services/aigc/video-generation/video-synthesis", upstream.requests[0].URL.String())
		require.Equal(t, "enable", upstream.requests[0].Header.Get("X-DashScope-Async"))
		require.Equal(t, http.MethodGet, upstream.requests[1].Method)
		require.Equal(t, "https://ws-12345.us-east-1.maas.aliyuncs.com/api/v1/tasks/hw-task-99", upstream.requests[1].URL.String())
	})

	t.Run("dedicated workspace account with empty model auto-routes to HappyWan", func(t *testing.T) {
		upstream := &happyWanSequentialUpstreamStub{
			responses: []*http.Response{
				grokMediaContentStatusResponse(`{"output":{"task_status":"PENDING","task_id":"hw-task-ws"},"request_id":"req-1"}`),
				grokMediaContentStatusResponse(`{"output":{"task_status":"SUCCEEDED","task_id":"hw-task-ws","video_url":"https://oss.example/out.mp4"},"request_id":"req-2"}`),
			},
		}
		workspaceAcc := &Account{
			ID:       20,
			Platform: PlatformQwen,
			Type:     AccountTypeAPIKey,
			Credentials: map[string]any{
				"api_key":  "sk-bailian-ws",
				"base_url": "https://ws-999.cn-beijing.maas.aliyuncs.com",
			},
		}
		testSvc := NewAccountTestService(nil, nil, nil, nil, nil, upstream, cfg, nil)
		res, err := testSvc.RunTestForAccount(context.Background(), workspaceAcc, "")
		require.NoError(t, err)
		require.Equal(t, "success", res.Status)
		require.Contains(t, res.ResponseText, "https://oss.example/out.mp4")
		require.Len(t, upstream.requests, 2)
		require.True(t, strings.HasPrefix(upstream.requests[0].URL.String(), "https://ws-999.cn-beijing.maas.aliyuncs.com/api/v1/"))
	})

	t.Run("fails cleanly when text-only Qwen account has no video_base_url", func(t *testing.T) {
		upstream := &happyWanSequentialUpstreamStub{}
		textOnlyAcc := &Account{
			ID:       21,
			Platform: PlatformQwen,
			Type:     AccountTypeAPIKey,
			Credentials: map[string]any{
				"api_key":  "sk-text-only",
				"base_url": DefaultQwenBaseURL,
			},
		}
		testSvc := NewAccountTestService(nil, nil, nil, nil, nil, upstream, cfg, nil)
		res, err := testSvc.RunTestForAccount(context.Background(), textOnlyAcc, "happywan-prime")
		require.NoError(t, err)
		require.Equal(t, "failed", res.Status)
		require.Contains(t, res.ErrorMessage, "video_base_url")
		require.Empty(t, upstream.requests)
	})
}
