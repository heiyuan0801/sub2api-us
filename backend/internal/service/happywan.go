package service

import (
	"bytes"
	"context"
	"fmt"
	"math"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/tidwall/gjson"
	"github.com/tidwall/sjson"
)

const (
	HappyWanEndpointCreate           GrokMediaEndpoint        = "happywan_create"
	HappyWanEndpointStatus           GrokMediaEndpoint        = "happywan_status"
	HappyWanEndpointCancel           GrokMediaEndpoint        = "happywan_cancel"
	OpenAIEndpointCapabilityHappyWan OpenAIEndpointCapability = "happywan"
)

// DefaultQwenModelIDs returns the default catalog exposed for Qwen / Alibaba Bailian groups
// when accounts have no explicit model mapping configured.
func DefaultQwenModelIDs() []string {
	return []string{
		"happywan",
		"happywan-prime",
		"happywan-prime-us",
		"qwen3-max",
		"qwen3-coder-plus",
		"qwen-max",
		"qwen-plus",
		"qwen-turbo",
		"qwen-vl-max",
	}
}

func (e GrokMediaEndpoint) IsHappyWan() bool {
	return e == HappyWanEndpointCreate || e == HappyWanEndpointStatus || e == HappyWanEndpointCancel
}

// HappyWanTaskKey isolates ownership and billing keys from other video providers.
func HappyWanTaskKey(id string) string { return "happywan:" + strings.TrimSpace(id) }

// GetHappyWanBaseURL resolves the Alibaba Bailian workspace-dedicated base URL for HappyWan
// video generation (`https://{WorkspaceId}.{region}.maas.aliyuncs.com` or custom relay URL).
// It checks `credentials.video_base_url` first so a single Qwen account can serve both
// DashScope text models and HappyWan video models, then falls back to `credentials.base_url`
// or adaptive `api_base_urls.chat_completions`.
func (a *Account) GetHappyWanBaseURL() string {
	if a == nil || a.Platform != PlatformQwen || a.Type != AccountTypeAPIKey {
		return ""
	}
	if videoBase := strings.TrimSpace(a.GetCredential("video_base_url")); videoBase != "" {
		return videoBase
	}
	if base := strings.TrimSpace(a.GetCredential("base_url")); base != "" {
		return base
	}
	if a.IsAdaptiveAPIProtocol() {
		if baseURLs, ok := a.Credentials["api_base_urls"].(map[string]any); ok {
			if chatBase, ok := baseURLs[APIProtocolChatCompletions].(string); ok && strings.TrimSpace(chatBase) != "" {
				return strings.TrimSpace(chatBase)
			}
		}
	}
	return ""
}

// HasHappyWanEndpoint reports whether the Qwen API key account has a usable HappyWan
// workspace or relay base URL configured. Per Alibaba Bailian documentation, HappyWan
// does NOT support generic DashScope hosts (`dashscope*.aliyuncs.com`), so accounts
// pointing solely at DashScope LLM endpoints are excluded when no `video_base_url` is set.
func (a *Account) HasHappyWanEndpoint() bool {
	if a == nil || a.Platform != PlatformQwen || a.Type != AccountTypeAPIKey {
		return false
	}
	if videoBase := strings.TrimSpace(a.GetCredential("video_base_url")); videoBase != "" {
		return !strings.ContainsAny(videoBase, "{}")
	}
	base := a.GetHappyWanBaseURL()
	if base == "" || strings.ContainsAny(base, "{}") {
		return false
	}
	return !isPureDashScopeLLMBaseURL(base)
}

func isPureDashScopeLLMBaseURL(raw string) bool {
	parsed, err := url.Parse(strings.TrimSpace(raw))
	if err != nil {
		return false
	}
	host := strings.ToLower(strings.TrimSuffix(parsed.Hostname(), "."))
	switch host {
	case "dashscope.aliyuncs.com", "dashscope-intl.aliyuncs.com", "dashscope-us.aliyuncs.com":
		return true
	default:
		return false
	}
}

func isHappyWanWorkspaceHost(raw string) bool {
	parsed, err := url.Parse(strings.TrimSpace(raw))
	if err != nil {
		return false
	}
	host := strings.ToLower(strings.TrimSuffix(parsed.Hostname(), "."))
	return strings.HasSuffix(host, ".maas.aliyuncs.com")
}

// ParseHappyWanRequest validates the structural requirements of Alibaba Bailian's
// HappyWan video synthesis request and extracts prompt, reference image URLs (for
// content moderation), resolution, and duration for billing & inflight estimation.
func ParseHappyWanRequest(body []byte) (GrokMediaRequestInfo, error) {
	info := GrokMediaRequestInfo{N: 1}
	if !gjson.ValidBytes(body) || !gjson.ParseBytes(body).IsObject() {
		return info, fmt.Errorf("request body must be a JSON object")
	}
	model := gjson.GetBytes(body, "model")
	if model.Type != gjson.String || strings.TrimSpace(model.String()) == "" {
		return info, fmt.Errorf("model is required")
	}
	info.Model = strings.TrimSpace(model.String())

	input := gjson.GetBytes(body, "input")
	if !input.Exists() || !input.IsObject() {
		return info, fmt.Errorf("input object is required")
	}

	promptRes := input.Get("prompt")
	if promptRes.Exists() && promptRes.Type != gjson.Null {
		if promptRes.Type != gjson.String {
			return info, fmt.Errorf("input.prompt must be a string")
		}
		info.Prompt = strings.TrimSpace(promptRes.String())
	}

	mediaRes := input.Get("media")
	hasMedia := false
	if mediaRes.Exists() && mediaRes.Type != gjson.Null {
		if !mediaRes.IsArray() {
			return info, fmt.Errorf("input.media must be an array")
		}
		items := mediaRes.Array()
		hasFrame := false
		hasReference := false
		for _, item := range items {
			if !item.IsObject() {
				return info, fmt.Errorf("input.media items must be JSON objects")
			}
			mediaType := strings.TrimSpace(item.Get("type").String())
			mediaURL := strings.TrimSpace(item.Get("url").String())
			if mediaType == "" || mediaURL == "" {
				return info, fmt.Errorf("input.media items require non-empty type and url")
			}
			switch mediaType {
			case "first_frame", "last_frame":
				hasFrame = true
				info.InputImageURLs = append(info.InputImageURLs, mediaURL)
			case "reference_image":
				hasReference = true
				info.InputImageURLs = append(info.InputImageURLs, mediaURL)
			case "reference_video", "reference_audio":
				hasReference = true
			}
		}
		if hasFrame && hasReference {
			return info, fmt.Errorf("first_frame/last_frame cannot be combined with reference_image/reference_video/reference_audio")
		}
		hasMedia = len(items) > 0
	}
	if info.Prompt == "" && !hasMedia {
		return info, fmt.Errorf("input.prompt or non-empty input.media is required")
	}

	// HappyWan defaults resolution to 1080P when omitted.
	info.Resolution = VideoBillingResolution1080P
	if resVal := gjson.GetBytes(body, "parameters.resolution"); resVal.Exists() && resVal.Type != gjson.Null {
		if resVal.Type != gjson.String {
			return info, fmt.Errorf("parameters.resolution must be a string")
		}
		resStr := strings.TrimSpace(resVal.String())
		if resStr != "" {
			normalized, ok := LookupVideoBillingResolution(resStr)
			if !ok || (normalized != VideoBillingResolution480P && normalized != VideoBillingResolution720P && normalized != VideoBillingResolution1080P) {
				return info, fmt.Errorf("parameters.resolution must be 480P, 720P, or 1080P")
			}
			info.Resolution = normalized
		}
	}

	// HappyWan accepts duration = -1 (smart duration) or integer in [2, 45].
	info.DurationSeconds = HappyWanVideoBillingDefaultDurationSeconds
	if durVal := gjson.GetBytes(body, "parameters.duration"); durVal.Exists() && durVal.Type != gjson.Null {
		if durVal.Type != gjson.Number {
			return info, fmt.Errorf("parameters.duration must be an integer")
		}
		rawFloat := durVal.Float()
		if rawFloat != math.Trunc(rawFloat) {
			return info, fmt.Errorf("parameters.duration must be an integer")
		}
		durInt := int(rawFloat)
		if durInt == -1 {
			info.DurationSeconds = HappyWanVideoBillingDefaultDurationSeconds
		} else if durInt >= 2 && durInt <= 45 {
			info.DurationSeconds = durInt
		} else {
			return info, fmt.Errorf("parameters.duration must be -1 or between 2 and 45")
		}
	}

	return info, nil
}

func hasHappyWanOSSMediaURL(body []byte) bool {
	media := gjson.GetBytes(body, "input.media")
	if !media.IsArray() {
		return false
	}
	for _, item := range media.Array() {
		rawURL := strings.TrimSpace(item.Get("url").String())
		if len(rawURL) >= 6 && strings.EqualFold(rawURL[:6], "oss://") {
			return true
		}
	}
	return false
}

func buildHappyWanURL(base string, endpoint GrokMediaEndpoint, taskID string) (string, error) {
	base = strings.TrimRight(strings.TrimSpace(base), "/")
	if base == "" {
		return "", fmt.Errorf("happywan account missing workspace base_url")
	}
	// Accept an origin (`https://{WorkspaceId}.{region}.maas.aliyuncs.com`),
	// an `/api/v1` base, or a pasted full synthesis endpoint URL.
	const synthesisSuffix = "/services/aigc/video-generation/video-synthesis"
	base = strings.TrimSuffix(base, synthesisSuffix)
	if !strings.HasSuffix(base, "/api/v1") {
		base += "/api/v1"
	}
	switch endpoint {
	case HappyWanEndpointCreate:
		return base + synthesisSuffix, nil
	case HappyWanEndpointStatus:
		if err := validateUpstreamPathSegment("HappyWan task ID", taskID); err != nil || strings.TrimSpace(taskID) == "" {
			return "", fmt.Errorf("invalid HappyWan task ID")
		}
		return base + "/tasks/" + taskID, nil
	case HappyWanEndpointCancel:
		if err := validateUpstreamPathSegment("HappyWan task ID", taskID); err != nil || strings.TrimSpace(taskID) == "" {
			return "", fmt.Errorf("invalid HappyWan task ID")
		}
		return base + "/tasks/" + taskID + "/cancel", nil
	default:
		return "", fmt.Errorf("unsupported HappyWan endpoint: %s", endpoint)
	}
}

// ForwardHappyWan proxies Alibaba Bailian's native asynchronous HappyWan video generation
// protocol while rewriting `model` via the account's mapping and enforcing the required
// `X-DashScope-Async: enable` header on task creation.
func (s *OpenAIGatewayService) ForwardHappyWan(
	ctx context.Context,
	c *gin.Context,
	account *Account,
	endpoint GrokMediaEndpoint,
	taskID string,
	body []byte,
) (*OpenAIForwardResult, error) {
	if !account.SupportsOpenAIEndpointCapability(OpenAIEndpointCapabilityHappyWan) || !endpoint.IsHappyWan() {
		return nil, fmt.Errorf("happywan requires a Qwen API key account with a workspace or custom video base URL")
	}
	base, err := s.validateUpstreamBaseURL(account.GetHappyWanBaseURL())
	if err != nil {
		return nil, err
	}
	rawTaskID := strings.TrimPrefix(strings.TrimSpace(taskID), "happywan:")
	target, err := buildHappyWanURL(base, endpoint, rawTaskID)
	if err != nil {
		return nil, err
	}

	model, upstreamModel := "", ""
	var createInfo GrokMediaRequestInfo
	method := http.MethodGet
	var reqBody []byte
	switch endpoint {
	case HappyWanEndpointCreate:
		createInfo, err = ParseHappyWanRequest(body)
		if err != nil {
			return nil, &GrokMediaInputValidationError{Reason: err.Error()}
		}
		model = createInfo.Model
		upstreamModel = account.GetMappedModel(model)
		reqBody, err = sjson.SetBytes(body, "model", upstreamModel)
		if err != nil {
			return nil, err
		}
		method = http.MethodPost
	case HappyWanEndpointCancel:
		method = http.MethodPost
	}

	token := strings.TrimSpace(account.GetCredential("api_key"))
	if token == "" {
		return nil, fmt.Errorf("happywan account missing api_key")
	}

	started := time.Now()
	req, err := http.NewRequestWithContext(ctx, method, target, bytes.NewReader(reqBody))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Accept", "application/json")
	if method == http.MethodPost {
		req.Header.Set("Content-Type", "application/json")
	}
	if endpoint == HappyWanEndpointCreate {
		// Alibaba Bailian HTTP video-synthesis only supports asynchronous mode.
		req.Header.Set("X-DashScope-Async", "enable")
		// Pass through X-DashScope-OssResourceResolve when supplied by the client, or
		// auto-enable it whenever input.media contains temporary oss:// resource URLs.
		if c != nil && c.Request != nil {
			if ossResolve := strings.TrimSpace(c.GetHeader("X-DashScope-OssResourceResolve")); ossResolve != "" {
				req.Header.Set("X-DashScope-OssResourceResolve", ossResolve)
			}
		}
		if req.Header.Get("X-DashScope-OssResourceResolve") == "" && hasHappyWanOSSMediaURL(body) {
			req.Header.Set("X-DashScope-OssResourceResolve", "enable")
		}
	}
	account.ApplyHeaderOverrides(req.Context(), req.Header)

	proxy := ""
	if account.ProxyID != nil && account.Proxy != nil {
		proxy = account.Proxy.URL()
	}
	resp, err := s.httpUpstream.Do(req, proxy, account.ID, account.Concurrency)
	SetOpsLatencyMs(c, OpsUpstreamLatencyMsKey, time.Since(started).Milliseconds())
	if err != nil {
		return nil, err
	}
	defer func() { _ = resp.Body.Close() }()

	responseBody, err := ReadUpstreamResponseBody(resp.Body, s.cfg, c, openAITooLargeError)
	if err != nil {
		return nil, err
	}
	// Do not retry ambiguous asynchronous creates: the upstream may already have
	// accepted a billable job. Preserve native error codes and response bodies.
	if resp.StatusCode >= 300 {
		writeGrokMediaResponse(c, resp, responseBody, s.responseHeaderFilter)
		return nil, fmt.Errorf("happywan upstream status %d", resp.StatusCode)
	}

	result := &OpenAIForwardResult{
		Model:           model,
		BillingModel:    model,
		UpstreamModel:   upstreamModel,
		Duration:        time.Since(started),
		ResponseHeaders: resp.Header.Clone(),
	}
	switch endpoint {
	case HappyWanEndpointCreate:
		id := strings.TrimSpace(gjson.GetBytes(responseBody, "output.task_id").String())
		if id == "" {
			return nil, fmt.Errorf("happywan create response missing output.task_id")
		}
		result.ResponseID = HappyWanTaskKey(id)
		result.VideoResolution = createInfo.Resolution
		result.VideoDurationSeconds = createInfo.DurationSeconds
	case HappyWanEndpointStatus:
		result.ResponseID = taskID
		status := strings.TrimSpace(gjson.GetBytes(responseBody, "output.task_status").String())
		if strings.EqualFold(status, "SUCCEEDED") {
			videoCount := int(gjson.GetBytes(responseBody, "usage.video_count").Int())
			if videoCount <= 0 {
				videoCount = 1
			}
			result.VideoCount = videoCount
			if sr := gjson.GetBytes(responseBody, "usage.SR"); sr.Exists() && sr.Int() > 0 {
				if tier, ok := LookupVideoBillingResolution(strconv.FormatInt(sr.Int(), 10)); ok {
					result.VideoResolution = tier
				}
			}
			durFloat := gjson.GetBytes(responseBody, "usage.duration").Float()
			if durFloat <= 0 {
				durFloat = gjson.GetBytes(responseBody, "usage.output_video_duration").Float()
			}
			if durFloat > 0 {
				secs := int(math.Round(durFloat))
				if secs < 1 {
					secs = 1
				}
				result.VideoDurationSeconds = secs
			}
		}
	case HappyWanEndpointCancel:
		result.ResponseID = taskID
	}

	writeGrokMediaResponse(c, resp, responseBody, s.responseHeaderFilter)
	return result, nil
}
