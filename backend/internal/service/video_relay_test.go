//go:build unit

package service

import (
	"bytes"
	"context"
	"io"
	"mime"
	"mime/multipart"
	"net/http"
	"net/textproto"
	"testing"

	"github.com/Wei-Shaw/sub2api/internal/config"
	"github.com/stretchr/testify/require"
	"github.com/tidwall/gjson"
)

func videoRelayTestAccount() *Account {
	return &Account{
		ID:       71,
		Platform: PlatformVideo,
		Type:     AccountTypeAPIKey,
		Credentials: map[string]any{
			"api_key":  "sk-video-secret",
			"base_url": "https://video-upstream.example.com",
		},
	}
}

func TestVideoRelayCatalogSpecsAndAliases(t *testing.T) {
	specs := DefaultVideoModelSpecs()
	ids := DefaultVideoModelIDs()
	require.Len(t, specs, 28)
	require.Len(t, ids, 28)

	seen := make(map[string]struct{}, len(specs))
	vendors := make(map[string]int)
	for _, spec := range specs {
		require.NotEmpty(t, spec.ID)
		require.NotEmpty(t, spec.Vendor)
		require.NotEmpty(t, spec.VendorLabel)
		require.NotEmpty(t, spec.BillingKind)
		require.Positive(t, spec.MaxSeconds)
		_, dup := seen[spec.ID]
		require.False(t, dup, "duplicate model id: %s", spec.ID)
		seen[spec.ID] = struct{}{}
		vendors[spec.Vendor]++
	}
	require.GreaterOrEqual(t, len(vendors), 9)

	muse, ok := LookupVideoModelSpec("muse-video-2.0")
	require.True(t, ok)
	require.Equal(t, "muse-video", muse.ID)
	require.Equal(t, "muse", muse.Vendor)

	omni, ok := LookupVideoModelSpec("video/gemini-omni-1.2-flash")
	require.True(t, ok)
	require.Equal(t, "google", omni.Vendor)
	require.Equal(t, VideoBillingResolution720P, omni.DefaultResolution)

	upscale, ok := LookupVideoModelSpec("视频超分")
	require.True(t, ok)
	require.Equal(t, "tools", upscale.Vendor)
	require.Equal(t, 7200, upscale.MaxSeconds)
}

func TestParseVideoRelayRequestJSONAndMultipart(t *testing.T) {
	// JSON request with size inference, string seconds, and reference videos.
	info, err := ParseVideoRelayRequest("application/json", []byte(`{
		"model": "seedance2.6",
		"prompt": "cyberpunk rain at night",
		"seconds": "12s",
		"size": "3840x2160",
		"reference_images": ["https://example.com/a.jpg"],
		"reference_videos": ["https://example.com/ref.mp4"]
	}`))
	require.NoError(t, err)
	require.Equal(t, "seedance2.6", info.Model)
	require.Equal(t, VideoBillingResolution4K, info.Resolution)
	require.Equal(t, 12, info.DurationSeconds)
	require.True(t, info.HasReferenceVideo)
	require.Equal(t, []string{"https://example.com/a.jpg"}, info.InputImageURLs)

	// Long duration models (60s pixverse-v7, 45s kling-4.5) must NOT clamp to 15s.
	pix, err := ParseVideoRelayRequest("application/json", []byte(`{
		"model": "pixverse-v7",
		"prompt": "ocean waves",
		"seconds": 60,
		"resolution": "2k"
	}`))
	require.NoError(t, err)
	require.Equal(t, VideoBillingResolution2K, pix.Resolution)
	require.Equal(t, 60, pix.DurationSeconds)
	require.False(t, pix.HasReferenceVideo)

	// Multipart request with local image + local video files.
	var buf bytes.Buffer
	mw := multipart.NewWriter(&buf)
	require.NoError(t, mw.WriteField("model", "happywan"))
	require.NoError(t, mw.WriteField("prompt", "dancing in snow"))
	require.NoError(t, mw.WriteField("seconds", "10"))
	require.NoError(t, mw.WriteField("resolution", "1080p"))
	imgHdr := make(textproto.MIMEHeader)
	imgHdr.Set("Content-Disposition", `form-data; name="first_frame"; filename="frame.png"`)
	imgHdr.Set("Content-Type", "image/png")
	imgPart, err := mw.CreatePart(imgHdr)
	require.NoError(t, err)
	_, err = imgPart.Write([]byte("fake-png-bytes"))
	require.NoError(t, err)

	vidHdr := make(textproto.MIMEHeader)
	vidHdr.Set("Content-Disposition", `form-data; name="reference_videos"; filename="clip.mp4"`)
	vidHdr.Set("Content-Type", "video/mp4")
	vidPart, err := mw.CreatePart(vidHdr)
	require.NoError(t, err)
	_, err = vidPart.Write([]byte("fake-mp4-bytes"))
	require.NoError(t, err)
	require.NoError(t, mw.Close())

	mpInfo, err := ParseVideoRelayRequest(mw.FormDataContentType(), buf.Bytes())
	require.NoError(t, err)
	require.Equal(t, "happywan", mpInfo.Model)
	require.Equal(t, VideoBillingResolution1080P, mpInfo.Resolution)
	require.Equal(t, 10, mpInfo.DurationSeconds)
	require.True(t, mpInfo.HasReferenceVideo)
	// Only image upload is staged for moderation; video binary is NOT copied into Uploads.
	require.Len(t, mpInfo.Uploads, 1)
	require.Equal(t, "frame.png", mpInfo.Uploads[0].FileName)

	// Invalid payloads fail cleanly.
	_, err = ParseVideoRelayRequest("application/json", []byte(`{"prompt":"no model"}`))
	require.Error(t, err)
	_, err = ParseVideoRelayRequest("text/plain", []byte("not json"))
	require.Error(t, err)
}

func TestForwardVideoRelayJSONMultipartStatusAndStreamingContent(t *testing.T) {
	// 1) JSON create with model mapping.
	account := videoRelayTestAccount()
	account.Credentials["model_mapping"] = map[string]any{"seedance2.6": "seedance2.6-upstream"}
	createResp := `{"id":"vid_12345","object":"video","status":"queued","progress":0}`
	upstream := &grokMediaContentUpstreamStub{response: grokMediaContentStatusResponse(createResp)}
	svc := &OpenAIGatewayService{httpUpstream: upstream}
	c, w := grokMediaContentTestContext(http.MethodPost, "/v1/videos", nil)
	c.Request.Header.Set("Idempotency-Key", "idem-1")

	res, err := svc.ForwardVideoRelay(
		context.Background(), c, account, VideoRelayEndpointCreate, "",
		[]byte(`{"model":"seedance2.6","prompt":"sunrise","seconds":10,"resolution":"4k","reference_videos":["https://example.com/r.mp4"]}`),
		"application/json",
	)
	require.NoError(t, err)
	require.Equal(t, "video:vid_12345", res.ResponseID)
	require.Equal(t, "seedance2.6", res.BillingModel)
	require.Equal(t, "seedance2.6-upstream", res.UpstreamModel)
	require.Equal(t, VideoBillingResolution4K, res.VideoResolution)
	require.Equal(t, 10, res.VideoDurationSeconds)
	require.True(t, res.VideoHasReferenceVideo)
	require.Equal(t, "https://video-upstream.example.com/v1/videos", upstream.request.URL.String())
	require.Equal(t, "Bearer sk-video-secret", upstream.request.Header.Get("Authorization"))
	require.Equal(t, "idem-1", upstream.request.Header.Get("Idempotency-Key"))
	sentJSON, err := io.ReadAll(upstream.request.Body)
	require.NoError(t, err)
	require.Equal(t, "seedance2.6-upstream", gjson.GetBytes(sentJSON, "model").String())
	require.JSONEq(t, createResp, w.Body.String())

	// 2) Multipart zero-copy passthrough when model is NOT remapped.
	plainAccount := videoRelayTestAccount()
	var mpBuf bytes.Buffer
	mw := multipart.NewWriter(&mpBuf)
	require.NoError(t, mw.WriteField("model", "kling-4.5"))
	require.NoError(t, mw.WriteField("prompt", "forest drone shot"))
	fw, err := mw.CreateFormFile("first_frame", "start.jpg")
	require.NoError(t, err)
	_, err = fw.Write([]byte("JPEGDATA"))
	require.NoError(t, err)
	require.NoError(t, mw.Close())

	mpUpstream := &grokMediaContentUpstreamStub{response: grokMediaContentStatusResponse(`{"id":"vid_mp1","status":"queued"}`)}
	mpSvc := &OpenAIGatewayService{httpUpstream: mpUpstream}
	mpc, _ := grokMediaContentTestContext(http.MethodPost, "/v1/videos", nil)
	mpRes, err := mpSvc.ForwardVideoRelay(context.Background(), mpc, plainAccount, VideoRelayEndpointCreate, "", mpBuf.Bytes(), mw.FormDataContentType())
	require.NoError(t, err)
	require.Equal(t, "video:vid_mp1", mpRes.ResponseID)
	require.Equal(t, mw.FormDataContentType(), mpUpstream.request.Header.Get("Content-Type"))
	forwardedMP, err := io.ReadAll(mpUpstream.request.Body)
	require.NoError(t, err)
	require.Equal(t, mpBuf.Bytes(), forwardedMP)

	// 3) Multipart model rewrite preserves binary file intact.
	mappedAccount := videoRelayTestAccount()
	mappedAccount.Credentials["model_mapping"] = map[string]any{"kling-4.5": "kling-4.5-pro"}
	rwUpstream := &grokMediaContentUpstreamStub{response: grokMediaContentStatusResponse(`{"id":"vid_mp2","status":"queued"}`)}
	rwSvc := &OpenAIGatewayService{httpUpstream: rwUpstream}
	rwc, _ := grokMediaContentTestContext(http.MethodPost, "/v1/videos", nil)
	_, err = rwSvc.ForwardVideoRelay(context.Background(), rwc, mappedAccount, VideoRelayEndpointCreate, "", mpBuf.Bytes(), mw.FormDataContentType())
	require.NoError(t, err)
	_, params, err := mime.ParseMediaType(rwUpstream.request.Header.Get("Content-Type"))
	require.NoError(t, err)
	rwBytes, err := io.ReadAll(rwUpstream.request.Body)
	require.NoError(t, err)
	mr := multipart.NewReader(bytes.NewReader(rwBytes), params["boundary"])
	var gotModel, gotFile string
	for {
		p, perr := mr.NextPart()
		if perr == io.EOF {
			break
		}
		require.NoError(t, perr)
		val, _ := io.ReadAll(p)
		if p.FormName() == "model" {
			gotModel = string(val)
		}
		if p.FormName() == "first_frame" {
			gotFile = string(val)
		}
	}
	require.Equal(t, "kling-4.5-pro", gotModel)
	require.Equal(t, "JPEGDATA", gotFile)

	// 4) Status polling: queued / failed / provisional do NOT trigger billing; completed+final DOES and rewrites upstream URL.
	statusCases := []struct {
		name      string
		body      string
		wantCount int
		wantSec   int
		wantRef   int
		wantRes   string
	}{
		{name: "queued", body: `{"id":"vid_12345","status":"queued"}`, wantCount: 0},
		{name: "failed", body: `{"id":"vid_12345","status":"failed","error":{"message":"nsfw"}}`, wantCount: 0},
		{name: "provisional", body: `{"id":"vid_12345","status":"completed","usage":{"state":"provisional","seconds":10,"resolution":"1080p"}}`, wantCount: 0, wantSec: 10, wantRes: "1080p"},
		{
			name:      "completed_final",
			body:      `{"id":"vid_12345","status":"completed","url":"https://video-upstream.example.com/v1/videos/vid_12345/content","usage":{"state":"final","seconds":10,"resolution":"1080p","reference_video_seconds":6}}`,
			wantCount: 1, wantSec: 10, wantRef: 6, wantRes: "1080p",
		},
	}
	for _, tc := range statusCases {
		t.Run(tc.name, func(t *testing.T) {
			stUp := &grokMediaContentUpstreamStub{response: grokMediaContentStatusResponse(tc.body)}
			stSvc := &OpenAIGatewayService{httpUpstream: stUp}
			sc, sw := grokMediaContentTestContext(http.MethodGet, "/v1/videos/vid_12345", nil)
			stRes, stErr := stSvc.ForwardVideoRelay(context.Background(), sc, plainAccount, VideoRelayEndpointStatus, "video:vid_12345", nil, "")
			require.NoError(t, stErr)
			require.Equal(t, tc.wantCount, stRes.VideoCount)
			require.Equal(t, tc.wantSec, stRes.VideoDurationSeconds)
			require.Equal(t, tc.wantRef, stRes.VideoReferenceSeconds)
			require.Equal(t, tc.wantRes, stRes.VideoResolution)
			if tc.name == "completed_final" {
				// Upstream vendor domain MUST NOT leak into rewritten /content URL.
				require.NotContains(t, sw.Body.String(), "video-upstream.example.com")
				require.Equal(t, "/v1/videos/vid_12345/content", gjson.Get(sw.Body.String(), "url").String())
			}
		})
	}

	// 5) Streaming /content download preserves headers, forwards Range, and does NOT blindly set VideoCount=1
	// (handler settles via FetchVideoRelayStatus only once final upstream usage is confirmed).
	mp4Payload := []byte("FTYPMP4STREAMINGCONTENT")
	contentResp := &http.Response{
		StatusCode:    http.StatusOK,
		ContentLength: int64(len(mp4Payload)),
		Header: http.Header{
			"Content-Type":        []string{"video/mp4"},
			"Accept-Ranges":       []string{"bytes"},
			"Content-Disposition": []string{`inline; filename="vid_12345.mp4"`},
		},
		Body: io.NopCloser(bytes.NewReader(mp4Payload)),
	}
	dlUp := &grokMediaContentUpstreamStub{response: contentResp}
	dlSvc := &OpenAIGatewayService{httpUpstream: dlUp}
	dc, dw := grokMediaContentTestContext(http.MethodGet, "/v1/videos/vid_12345/content", nil)
	dc.Request.Header.Set("Range", "bytes=0-10")
	dlRes, err := dlSvc.ForwardVideoRelay(context.Background(), dc, plainAccount, VideoRelayEndpointContent, "video:vid_12345", nil, "")
	require.NoError(t, err)
	require.Equal(t, 0, dlRes.VideoCount)
	require.Equal(t, "bytes=0-10", dlUp.request.Header.Get("Range"))
	require.Equal(t, "video/mp4", dw.Header().Get("Content-Type"))
	require.Equal(t, mp4Payload, dw.Body.Bytes())
}

func TestVideoRelayFinalUsageConfirmationAndFetchStatus(t *testing.T) {
	// Additive reference-video model (pixverse-v7) with reference video attached:
	// must NOT confirm final usage when provisional, or when neither state=final nor ref seconds exist.
	require.False(t, IsVideoRelayFinalUsageConfirmed("pixverse-v7", true, "provisional", true, 0))
	require.False(t, IsVideoRelayFinalUsageConfirmed("pixverse-v7", true, "provisional", true, 10))
	require.False(t, IsVideoRelayFinalUsageConfirmed("pixverse-v7", true, "", false, 0))
	require.False(t, IsVideoRelayFinalUsageConfirmed("pixverse-v7", true, "", true, 0))
	require.True(t, IsVideoRelayFinalUsageConfirmed("pixverse-v7", true, "final", true, 10))
	require.True(t, IsVideoRelayFinalUsageConfirmed("pixverse-v7", true, "final", true, 0))
	require.True(t, IsVideoRelayFinalUsageConfirmed("pixverse-v7", true, "", true, 10))

	// Without a reference video, pixverse-v7 confirms as soon as not provisional.
	require.True(t, IsVideoRelayFinalUsageConfirmed("pixverse-v7", false, "", false, 0))
	require.False(t, IsVideoRelayFinalUsageConfirmed("pixverse-v7", false, "provisional", true, 0))

	// Flat+ref model (seedance2.0-fixed) follows the same safeguard when reference video is attached.
	require.False(t, IsVideoRelayFinalUsageConfirmed("seedance2.0-fixed", true, "provisional", true, 0))
	require.False(t, IsVideoRelayFinalUsageConfirmed("seedance2.0-fixed", true, "", true, 0))
	require.True(t, IsVideoRelayFinalUsageConfirmed("seedance2.0-fixed", true, "final", true, 5))

	// Tier-based ref model (seedance2.6) does not add reference seconds, so non-provisional confirms immediately.
	require.True(t, IsVideoRelayFinalUsageConfirmed("seedance2.6", true, "", false, 0))
	require.False(t, IsVideoRelayFinalUsageConfirmed("seedance2.6", true, "provisional", true, 0))

	// FetchVideoRelayStatus parses final usage and terminal failure cleanly.
	account := videoRelayTestAccount()
	up := &grokMediaContentUpstreamStub{
		response: grokMediaContentStatusResponse(`{"id":"pix_1","model":"pixverse-v7","status":"completed","usage":{"state":"final","seconds":60,"resolution":"2k","reference_video_seconds":10}}`),
	}
	svc := &OpenAIGatewayService{httpUpstream: up}
	res, status, err := svc.FetchVideoRelayStatus(context.Background(), account, "video:pix_1")
	require.NoError(t, err)
	require.Equal(t, http.StatusOK, status)
	require.Equal(t, "video:pix_1", res.ResponseID)
	require.Equal(t, "pixverse-v7", res.Model)
	require.Equal(t, 1, res.VideoCount)
	require.True(t, res.VideoCompleted)
	require.False(t, res.VideoTerminalFailed)
	require.Equal(t, "final", res.VideoUsageState)
	require.True(t, res.VideoHasUsage)
	require.Equal(t, VideoBillingResolution2K, res.VideoResolution)
	require.Equal(t, 60, res.VideoDurationSeconds)
	require.Equal(t, 10, res.VideoReferenceSeconds)

	failUp := &grokMediaContentUpstreamStub{
		response: grokMediaContentStatusResponse(`{"id":"pix_2","status":"cancelled"}`),
	}
	failSvc := &OpenAIGatewayService{httpUpstream: failUp}
	failRes, failStatus, err := failSvc.FetchVideoRelayStatus(context.Background(), account, "video:pix_2")
	require.NoError(t, err)
	require.Equal(t, http.StatusOK, failStatus)
	require.Equal(t, 0, failRes.VideoCount)
	require.False(t, failRes.VideoCompleted)
	require.True(t, failRes.VideoTerminalFailed)
}

func TestCalculateOpenAIVideoCostAllBillingKindsAndTiers(t *testing.T) {
	p := func(v float64) *float64 { return &v }
	groupID := int64(501)
	group := &Group{ID: groupID, Platform: PlatformVideo, RateMultiplier: 1.0}
	apiKey := &APIKey{ID: 99, GroupID: &groupID, Group: group}

	channelSvc := newTestChannelServiceWithCache(t, &channelCache{
		pricingByGroupModel: map[channelModelKey]*ChannelModelPricing{
			{groupID: groupID, platform: PlatformVideo, model: "pixverse-v7"}: {
				Platform:    PlatformVideo,
				Models:      []string{"pixverse-v7"},
				BillingMode: BillingModeVideo,
				Intervals: []PricingInterval{
					{TierLabel: "480P", PerRequestPrice: p(0.04)},
					{TierLabel: "2K", PerRequestPrice: p(0.17)},
				},
			},
			{groupID: groupID, platform: PlatformVideo, model: "seedance2.6"}: {
				Platform:    PlatformVideo,
				Models:      []string{"seedance2.6"},
				BillingMode: BillingModeVideo,
				Intervals: []PricingInterval{
					{TierLabel: "4K", PerRequestPrice: p(0.75)},
					{TierLabel: "4K-ref", PerRequestPrice: p(1.25)},
				},
			},
			{groupID: groupID, platform: PlatformVideo, model: "magi2-fixed"}: {
				Platform:        PlatformVideo,
				Models:          []string{"magi2-fixed"},
				BillingMode:     BillingModePerRequest,
				PerRequestPrice: p(1.60),
			},
			{groupID: groupID, platform: PlatformVideo, model: "seedance2.0-fixed"}: {
				Platform:    PlatformVideo,
				Models:      []string{"seedance2.0-fixed"},
				BillingMode: BillingModePerRequest,
				Intervals: []PricingInterval{
					{TierLabel: "1080p", PerRequestPrice: p(1.70)},
					{TierLabel: "1080p-ref-sec", PerRequestPrice: p(0.12)},
				},
			},
		},
		channelByGroupID: map[int64]*Channel{
			groupID: {ID: 88, Status: StatusActive},
		},
		groupPlatform:           map[int64]string{groupID: PlatformVideo},
		wildcardByGroupPlatform: map[channelGroupPlatformKey][]*wildcardPricingEntry{},
		mappingByGroupModel:     map[channelModelKey]string{},
	})
	resolver := NewModelPricingResolver(channelSvc, nil)
	svc := &OpenAIGatewayService{
		billingService: &BillingService{},
		channelService: channelSvc,
		resolver:       resolver,
	}
	ctx := context.Background()

	// 1) per_second_plus_ref (pixverse-v7 60s @ 2K + 10s ref video = 70s × $0.17 = $11.90).
	c1 := svc.calculateOpenAIVideoCost(ctx, "pixverse-v7", apiKey, &OpenAIForwardResult{
		VideoCount:            1,
		VideoResolution:       "2k",
		VideoDurationSeconds:  60,
		VideoReferenceSeconds: 10,
	}, 1.0)
	require.InDelta(t, 70*0.17, c1.TotalCost, 1e-9)
	require.Equal(t, string(BillingModeVideo), c1.BillingMode)

	// 2) per_second_video_ref (seedance2.6 with ref video -> 4K-ref tier $1.25/s × 10s = $12.50; without ref -> 4K $0.75/s × 10s = $7.50).
	c2Ref := svc.calculateOpenAIVideoCost(ctx, "seedance2.6", apiKey, &OpenAIForwardResult{
		VideoCount:             1,
		VideoResolution:        "4k",
		VideoDurationSeconds:   10,
		VideoHasReferenceVideo: true,
	}, 1.0)
	require.InDelta(t, 12.50, c2Ref.TotalCost, 1e-9)

	c2Plain := svc.calculateOpenAIVideoCost(ctx, "seedance2.6", apiKey, &OpenAIForwardResult{
		VideoCount:             1,
		VideoResolution:        "4k",
		VideoDurationSeconds:   10,
		VideoHasReferenceVideo: false,
	}, 1.0)
	require.InDelta(t, 7.50, c2Plain.TotalCost, 1e-9)

	// 3) per_request flat (magi2-fixed: flat $1.60 regardless of 30s duration).
	c3 := svc.calculateOpenAIVideoCost(ctx, "magi2-fixed", apiKey, &OpenAIForwardResult{
		VideoCount:           1,
		VideoResolution:      "1080p",
		VideoDurationSeconds: 30,
	}, 1.0)
	require.InDelta(t, 1.60, c3.TotalCost, 1e-9)

	// 4) flat_plus_ref (seedance2.0-fixed 1080p: $1.70 flat + 5s × $0.12 = $2.30).
	c4 := svc.calculateOpenAIVideoCost(ctx, "seedance2.0-fixed", apiKey, &OpenAIForwardResult{
		VideoCount:            1,
		VideoResolution:       "1080p",
		VideoDurationSeconds:  10,
		VideoReferenceSeconds: 5,
	}, 1.0)
	require.InDelta(t, 2.30, c4.TotalCost, 1e-9)

	// 5) On PlatformVideo, Channel per-model pricing MUST beat flat group fallback video_price_480p/1080p.
	group.VideoPrice480P = p(0.01)
	group.VideoPrice1080P = p(0.02)
	c5FlatFixed := svc.calculateOpenAIVideoCost(ctx, "magi2-fixed", apiKey, &OpenAIForwardResult{
		VideoCount:           1,
		VideoResolution:      "1080p",
		VideoDurationSeconds: 10,
	}, 1.0)
	require.InDelta(t, 1.60, c5FlatFixed.TotalCost, 1e-9)
	// Unpriced model in channel still falls back gracefully to group flat video_price_1080p.
	c5Fallback := svc.calculateOpenAIVideoCost(ctx, "unlisted-video-model", apiKey, &OpenAIForwardResult{
		VideoCount:           1,
		VideoResolution:      "1080p",
		VideoDurationSeconds: 10,
	}, 1.0)
	require.InDelta(t, 0.20, c5Fallback.TotalCost, 1e-9)
}

func TestVideoRelayHeadContentAndCompositePlatformInference(t *testing.T) {
	// HEAD /content must forward HEAD and NOT trigger billing (VideoCount == 0).
	plainAccount := videoRelayTestAccount()
	headResp := &http.Response{
		StatusCode:    http.StatusOK,
		ContentLength: 4096,
		Header:        http.Header{"Content-Type": []string{"video/mp4"}, "Accept-Ranges": []string{"bytes"}},
		Body:          io.NopCloser(bytes.NewReader(nil)),
	}
	headUp := &grokMediaContentUpstreamStub{response: headResp}
	headSvc := &OpenAIGatewayService{httpUpstream: headUp}
	hc, hw := grokMediaContentTestContext(http.MethodHead, "/v1/videos/vid_12345/content", nil)
	hRes, err := headSvc.ForwardVideoRelay(context.Background(), hc, plainAccount, VideoRelayEndpointContent, "video:vid_12345", nil, "")
	require.NoError(t, err)
	require.Equal(t, http.MethodHead, headUp.request.Method)
	require.Equal(t, 0, hRes.VideoCount)
	require.Equal(t, "video/mp4", hw.Header().Get("Content-Type"))

	// Composite platform inference recognizes video/ prefix and dedicated video model families.
	for _, m := range []string{"video/custom-1", "seedance2.6", "kling-4.5", "pixverse-v7", "magi2", "magi2.5-fixed", "muse-video", "wan-3.0", "视频超分", "gemini-omni-1.2-flash"} {
		platform, ok := DetectModelPlatform(m)
		require.True(t, ok, "model=%s", m)
		require.Equal(t, PlatformVideo, platform, "model=%s", m)
	}
}

func TestVideoPlatformAccountCapabilitiesAndValidation(t *testing.T) {
	acc := videoRelayTestAccount()
	require.True(t, acc.IsVideo())
	require.True(t, acc.IsOpenAICompatible())
	require.True(t, acc.IsHeaderOverrideEligible())
	require.True(t, acc.SupportsOpenAIEndpointCapability(OpenAIEndpointCapabilityVideoRelay))
	require.Equal(t, "https://video-upstream.example.com", acc.GetOpenAIBaseURL())
	require.Equal(t, "sk-video-secret", acc.GetOpenAIProtocolAPIKey())
	require.True(t, DefaultAllowImageGenerationForPlatform(PlatformVideo))

	// Missing base_url or api_key disables capability.
	missingBase := &Account{Platform: PlatformVideo, Type: AccountTypeAPIKey, Credentials: map[string]any{"api_key": "sk-1"}}
	require.False(t, missingBase.SupportsOpenAIEndpointCapability(OpenAIEndpointCapabilityVideoRelay))
	require.Equal(t, "", missingBase.GetOpenAIBaseURL())

	// Non-APIKey account rejected on create.
	_, err := buildAccountForCreate(&CreateAccountInput{Name: "bad", Platform: PlatformVideo, Type: AccountTypeOAuth}, nil)
	require.Error(t, err)
	created, err := buildAccountForCreate(&CreateAccountInput{Name: "ok", Platform: PlatformVideo, Type: AccountTypeAPIKey}, nil)
	require.NoError(t, err)
	require.Equal(t, PlatformVideo, created.Platform)

	// Path traversal rejected by URL builder.
	_, err = buildVideoRelayURL("https://video-upstream.example.com", VideoRelayEndpointStatus, "../secret")
	require.Error(t, err)
	statusURL, err := buildVideoRelayURL("https://video-upstream.example.com/v1/", VideoRelayEndpointStatus, "task_abc")
	require.NoError(t, err)
	require.Equal(t, "https://video-upstream.example.com/v1/videos/task_abc", statusURL)

	// Channel monitor v2 default catalog exposes all 28 video models.
	require.Len(t, channelMonitorV2AccountDefaultModels(acc), 28)
}

func TestAccountTestServiceVideoProbe(t *testing.T) {
	cfg := &config.Config{}

	t.Run("probes GET /v1/models with zero video generation spend", func(t *testing.T) {
		upstream := &happyWanSequentialUpstreamStub{
			responses: []*http.Response{
				grokMediaContentStatusResponse(`{"object":"list","data":[{"id":"seedance2.6"},{"id":"kling-4.5"}]}`),
			},
		}
		testSvc := NewAccountTestService(nil, nil, nil, nil, nil, upstream, cfg, nil)
		res, err := testSvc.RunTestForAccount(context.Background(), videoRelayTestAccount(), "seedance2.6")
		require.NoError(t, err)
		require.Equal(t, "success", res.Status)
		require.Contains(t, res.ResponseText, "2 models available")
		require.Contains(t, res.ResponseText, `"seedance2.6" confirmed`)
		require.Len(t, upstream.requests, 1)
		require.Equal(t, http.MethodGet, upstream.requests[0].Method)
		require.Equal(t, "https://video-upstream.example.com/v1/models", upstream.requests[0].URL.String())
		require.Equal(t, "Bearer sk-video-secret", upstream.requests[0].Header.Get("Authorization"))
	})

	t.Run("fails cleanly when base_url is missing", func(t *testing.T) {
		upstream := &happyWanSequentialUpstreamStub{}
		badAcc := &Account{
			ID:          72,
			Platform:    PlatformVideo,
			Type:        AccountTypeAPIKey,
			Credentials: map[string]any{"api_key": "sk-only"},
		}
		testSvc := NewAccountTestService(nil, nil, nil, nil, nil, upstream, cfg, nil)
		res, err := testSvc.RunTestForAccount(context.Background(), badAcc, "seedance2.6")
		require.NoError(t, err)
		require.Equal(t, "failed", res.Status)
		require.Contains(t, res.ErrorMessage, "base_url")
		require.Empty(t, upstream.requests)
	})
}
