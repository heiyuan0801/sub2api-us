package service

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"math"
	"mime"
	"mime/multipart"
	"net/http"
	"net/textproto"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/tidwall/gjson"
	"github.com/tidwall/sjson"
)

const (
	VideoRelayEndpointCreate           GrokMediaEndpoint        = "video_relay_create"
	VideoRelayEndpointStatus           GrokMediaEndpoint        = "video_relay_status"
	VideoRelayEndpointContent          GrokMediaEndpoint        = "video_relay_content"
	OpenAIEndpointCapabilityVideoRelay OpenAIEndpointCapability = "video_relay"

	videoRelayTaskPrefix              = "video:"
	videoRelayMaxModerationImageBytes = 10 << 20
)

// VideoBillingKind describes how an aggregated AI Video model is metered.
type VideoBillingKind string

const (
	VideoBillingPerSecond         VideoBillingKind = "per_second"
	VideoBillingPerSecondOnly     VideoBillingKind = "per_second_only"
	VideoBillingPerSecondPlusRef  VideoBillingKind = "per_second_plus_ref"
	VideoBillingPerSecondVideoRef VideoBillingKind = "per_second_video_ref"
	VideoBillingPerRequest        VideoBillingKind = "per_request"
	VideoBillingPerRequestRes     VideoBillingKind = "per_request_res"
	VideoBillingFlatPlusRef       VideoBillingKind = "flat_plus_ref"
)

// VideoModelSpec defines metadata, vendor grouping, and metering bounds for a video model.
type VideoModelSpec struct {
	ID                string
	Vendor            string
	VendorLabel       string
	BillingKind       VideoBillingKind
	MinSeconds        int
	MaxSeconds        int
	DefaultSeconds    int
	Resolutions       []string
	DefaultResolution string
}

// IsPerRequest reports whether the model is metered per clip rather than per output second.
func (s VideoModelSpec) IsPerRequest() bool {
	switch s.BillingKind {
	case VideoBillingPerRequest, VideoBillingPerRequestRes, VideoBillingFlatPlusRef:
		return true
	default:
		return false
	}
}

// AddsReferenceVideoSeconds reports whether measured reference video seconds add to the charge.
func (s VideoModelSpec) AddsReferenceVideoSeconds() bool {
	return s.BillingKind == VideoBillingPerSecondPlusRef || s.BillingKind == VideoBillingFlatPlusRef
}

// UsesReferenceVideoTier reports whether requests with a reference video use a separate "<res>-ref" tier.
func (s VideoModelSpec) UsesReferenceVideoTier() bool {
	return s.BillingKind == VideoBillingPerSecondVideoRef
}

// defaultVideoModelSpecs is the built-in catalog for the aggregated AI Video platform,
// organized by model vendor for clear multi-vendor grouping across admin & plaza UIs.
var defaultVideoModelSpecs = []VideoModelSpec{
	// Google Gemini
	{
		ID: "gemini-omni-1.2-flash", Vendor: "google", VendorLabel: "Google Gemini",
		BillingKind: VideoBillingPerSecond, MinSeconds: 3, MaxSeconds: 15, DefaultSeconds: 5,
		Resolutions: []string{"360p", "720p", "1080p", "4k"}, DefaultResolution: "720p",
	},
	// ByteDance Seedance
	{
		ID: "seedance2.6", Vendor: "seedance", VendorLabel: "Seedance",
		BillingKind: VideoBillingPerSecondVideoRef, MinSeconds: 4, MaxSeconds: 30, DefaultSeconds: 5,
		Resolutions: []string{"720p", "1080p", "4k"}, DefaultResolution: "720p",
	},
	{
		ID: "seedance2.6-flash", Vendor: "seedance", VendorLabel: "Seedance",
		BillingKind: VideoBillingPerSecondVideoRef, MinSeconds: 4, MaxSeconds: 30, DefaultSeconds: 5,
		Resolutions: []string{"480p", "720p", "1080p"}, DefaultResolution: "720p",
	},
	{
		ID: "seedance2.6-eco", Vendor: "seedance", VendorLabel: "Seedance",
		BillingKind: VideoBillingPerSecondPlusRef, MinSeconds: 10, MaxSeconds: 30, DefaultSeconds: 10,
		Resolutions: []string{"720p", "1080p", "4k"}, DefaultResolution: "720p",
	},
	{
		ID: "seedance2.6-flash-fixed", Vendor: "seedance", VendorLabel: "Seedance",
		BillingKind: VideoBillingFlatPlusRef, MinSeconds: 4, MaxSeconds: 30, DefaultSeconds: 5,
		Resolutions: []string{"720p"}, DefaultResolution: "720p",
	},
	{
		ID: "seedance2.5", Vendor: "seedance", VendorLabel: "Seedance",
		BillingKind: VideoBillingPerSecondVideoRef, MinSeconds: 4, MaxSeconds: 30, DefaultSeconds: 4,
		Resolutions: []string{"480p", "720p", "1080p", "4k"}, DefaultResolution: "480p",
	},
	{
		ID: "seedance2.5-flash", Vendor: "seedance", VendorLabel: "Seedance",
		BillingKind: VideoBillingPerSecond, MinSeconds: 4, MaxSeconds: 30, DefaultSeconds: 4,
		Resolutions: []string{"480p", "720p"}, DefaultResolution: "480p",
	},
	{
		ID: "seedance2.5-eco", Vendor: "seedance", VendorLabel: "Seedance",
		BillingKind: VideoBillingPerSecondPlusRef, MinSeconds: 10, MaxSeconds: 30, DefaultSeconds: 10,
		Resolutions: []string{"480p", "720p", "1080p"}, DefaultResolution: "480p",
	},
	{
		ID: "seedance2.5-fixed", Vendor: "seedance", VendorLabel: "Seedance",
		BillingKind: VideoBillingPerRequest, MinSeconds: 4, MaxSeconds: 30, DefaultSeconds: 5,
		Resolutions: []string{"720p"}, DefaultResolution: "720p",
	},
	{
		ID: "seedance2.5-flash-fixed", Vendor: "seedance", VendorLabel: "Seedance",
		BillingKind: VideoBillingFlatPlusRef, MinSeconds: 4, MaxSeconds: 30, DefaultSeconds: 5,
		Resolutions: []string{"480p", "720p"}, DefaultResolution: "480p",
	},
	{
		ID: "seedance2.0", Vendor: "seedance", VendorLabel: "Seedance",
		BillingKind: VideoBillingPerSecond, MinSeconds: 4, MaxSeconds: 15, DefaultSeconds: 4,
		Resolutions: []string{"480p", "720p", "1080p", "4k"}, DefaultResolution: "480p",
	},
	{
		ID: "seedance2.0-fast", Vendor: "seedance", VendorLabel: "Seedance",
		BillingKind: VideoBillingPerSecond, MinSeconds: 4, MaxSeconds: 15, DefaultSeconds: 4,
		Resolutions: []string{"480p", "720p"}, DefaultResolution: "480p",
	},
	{
		ID: "seedance2.0-mini", Vendor: "seedance", VendorLabel: "Seedance",
		BillingKind: VideoBillingPerSecond, MinSeconds: 4, MaxSeconds: 15, DefaultSeconds: 4,
		Resolutions: []string{"480p", "720p"}, DefaultResolution: "480p",
	},
	{
		ID: "seedance2.0-fixed", Vendor: "seedance", VendorLabel: "Seedance",
		BillingKind: VideoBillingFlatPlusRef, MinSeconds: 4, MaxSeconds: 15, DefaultSeconds: 4,
		Resolutions: []string{"480p", "720p", "1080p", "4k"}, DefaultResolution: "480p",
	},
	{
		ID: "seedance2.0-fast-fixed", Vendor: "seedance", VendorLabel: "Seedance",
		BillingKind: VideoBillingFlatPlusRef, MinSeconds: 4, MaxSeconds: 15, DefaultSeconds: 4,
		Resolutions: []string{"480p", "720p"}, DefaultResolution: "480p",
	},
	// Kuaishou Kling
	{
		ID: "kling-4.5", Vendor: "kling", VendorLabel: "Kling",
		BillingKind: VideoBillingPerSecond, MinSeconds: 4, MaxSeconds: 45, DefaultSeconds: 5,
		Resolutions: []string{"480p", "1080p"}, DefaultResolution: "1080p",
	},
	// Alibaba Wan / HappyWan
	{
		ID: "wan-3.0", Vendor: "wan", VendorLabel: "Wan",
		BillingKind: VideoBillingPerSecond, MinSeconds: 2, MaxSeconds: 30, DefaultSeconds: 5,
		Resolutions: []string{"480p", "720p", "1080p"}, DefaultResolution: "480p",
	},
	{
		ID: "happywan", Vendor: "wan", VendorLabel: "Wan",
		BillingKind: VideoBillingPerSecondPlusRef, MinSeconds: 4, MaxSeconds: 45, DefaultSeconds: 5,
		Resolutions: []string{"480p", "720p", "1080p"}, DefaultResolution: "480p",
	},
	{
		ID: "happywan-官方满血", Vendor: "wan", VendorLabel: "Wan",
		BillingKind: VideoBillingPerSecondPlusRef, MinSeconds: 4, MaxSeconds: 45, DefaultSeconds: 5,
		Resolutions: []string{"480p", "720p", "1080p"}, DefaultResolution: "720p",
	},
	{
		ID: "happywan-fixed", Vendor: "wan", VendorLabel: "Wan",
		BillingKind: VideoBillingPerRequestRes, MinSeconds: 5, MaxSeconds: 45, DefaultSeconds: 5,
		Resolutions: []string{"480p", "720p"}, DefaultResolution: "720p",
	},
	// PixVerse
	{
		ID: "pixverse-v7", Vendor: "pixverse", VendorLabel: "PixVerse",
		BillingKind: VideoBillingPerSecondPlusRef, MinSeconds: 4, MaxSeconds: 60, DefaultSeconds: 5,
		Resolutions: []string{"480p", "720p", "1080p", "2k"}, DefaultResolution: "480p",
	},
	// xAI Grok
	{
		ID: "grok-imagine-video-1.5", Vendor: "xai", VendorLabel: "xAI Grok",
		BillingKind: VideoBillingPerSecond, MinSeconds: 1, MaxSeconds: 15, DefaultSeconds: 6,
		Resolutions: []string{"480p", "720p", "1080p"}, DefaultResolution: "480p",
	},
	// MiniMax
	{
		ID: "minimax-h3", Vendor: "minimax", VendorLabel: "MiniMax",
		BillingKind: VideoBillingPerSecond, MinSeconds: 2, MaxSeconds: 30, DefaultSeconds: 5,
		Resolutions: []string{"480p", "768p", "1088p"}, DefaultResolution: "480p",
	},
	// Sand.ai MAGI
	{
		ID: "magi2", Vendor: "magi", VendorLabel: "MAGI",
		BillingKind: VideoBillingPerSecond, MinSeconds: 2, MaxSeconds: 30, DefaultSeconds: 5,
		Resolutions: []string{"480p", "768p", "1088p"}, DefaultResolution: "480p",
	},
	{
		ID: "magi2-fixed", Vendor: "magi", VendorLabel: "MAGI",
		BillingKind: VideoBillingPerRequest, MinSeconds: 5, MaxSeconds: 30, DefaultSeconds: 5,
		Resolutions: []string{"1080p"}, DefaultResolution: "1080p",
	},
	{
		ID: "magi2.5-fixed", Vendor: "magi", VendorLabel: "MAGI",
		BillingKind: VideoBillingPerRequest, MinSeconds: 4, MaxSeconds: 30, DefaultSeconds: 5,
		Resolutions: []string{"1080p"}, DefaultResolution: "1080p",
	},
	// Muse
	{
		ID: "muse-video", Vendor: "muse", VendorLabel: "Muse",
		BillingKind: VideoBillingPerSecondOnly, MinSeconds: 4, MaxSeconds: 30, DefaultSeconds: 4,
		Resolutions: []string{"720p", "1080p"}, DefaultResolution: "720p",
	},
	// Video Tools
	{
		ID: "视频超分", Vendor: "tools", VendorLabel: "Video Tools",
		BillingKind: VideoBillingPerSecondOnly, MinSeconds: 1, MaxSeconds: 7200, DefaultSeconds: 1,
		Resolutions: nil, DefaultResolution: "",
	},
}

var videoModelSpecIndex = func() map[string]VideoModelSpec {
	m := make(map[string]VideoModelSpec, len(defaultVideoModelSpecs)+4)
	for _, spec := range defaultVideoModelSpecs {
		m[strings.ToLower(spec.ID)] = spec
	}
	if muse, ok := m["muse-video"]; ok {
		m["muse-video-2.0"] = muse
		m["muse-video-2"] = muse
	}
	return m
}()

// DefaultVideoModelSpecs returns a copy of all built-in aggregated AI Video model specs.
func DefaultVideoModelSpecs() []VideoModelSpec {
	out := make([]VideoModelSpec, len(defaultVideoModelSpecs))
	for i, spec := range defaultVideoModelSpecs {
		specCopy := spec
		if len(spec.Resolutions) > 0 {
			specCopy.Resolutions = append([]string(nil), spec.Resolutions...)
		}
		out[i] = specCopy
	}
	return out
}

// DefaultVideoModelIDs returns the built-in catalog of video model IDs in vendor-grouped display order.
func DefaultVideoModelIDs() []string {
	ids := make([]string, 0, len(defaultVideoModelSpecs))
	for _, spec := range defaultVideoModelSpecs {
		ids = append(ids, spec.ID)
	}
	return ids
}

// LookupVideoModelSpec looks up a built-in aggregated AI Video model specification.
func LookupVideoModelSpec(model string) (VideoModelSpec, bool) {
	m := strings.ToLower(strings.TrimSpace(model))
	m = strings.TrimPrefix(m, "video/")
	if m == "" {
		return VideoModelSpec{}, false
	}
	spec, ok := videoModelSpecIndex[m]
	return spec, ok
}

// IsVideoRelayModel reports whether model matches a known aggregated AI Video catalog model.
func IsVideoRelayModel(model string) bool {
	_, ok := LookupVideoModelSpec(model)
	return ok
}

func (e GrokMediaEndpoint) IsVideoRelay() bool {
	return e == VideoRelayEndpointCreate || e == VideoRelayEndpointStatus || e == VideoRelayEndpointContent
}

// VideoRelayTaskKey isolates ownership and billing keys for aggregated AI Video tasks
// from Grok, Seedance, and Bailian HappyWan task namespaces.
func VideoRelayTaskKey(id string) string {
	trimmed := strings.TrimSpace(id)
	if trimmed == "" {
		return ""
	}
	if strings.HasPrefix(trimmed, videoRelayTaskPrefix) {
		return trimmed
	}
	return videoRelayTaskPrefix + trimmed
}

// ParseVideoRelayRequest parses a standard OpenAI-compatible async video creation payload
// in either application/json or multipart/form-data format.
func ParseVideoRelayRequest(contentType string, body []byte) (GrokMediaRequestInfo, error) {
	info := GrokMediaRequestInfo{N: 1}
	mediaType, params, _ := mime.ParseMediaType(strings.TrimSpace(contentType))
	if strings.EqualFold(mediaType, "multipart/form-data") {
		boundary := strings.TrimSpace(params["boundary"])
		if boundary == "" {
			return info, fmt.Errorf("multipart/form-data missing boundary")
		}
		if err := parseVideoRelayMultipartRequest(body, boundary, &info); err != nil {
			return info, err
		}
	} else if gjson.ValidBytes(body) && gjson.ParseBytes(body).IsObject() {
		parseVideoRelayJSONRequest(body, &info)
	} else {
		return info, fmt.Errorf("request body must be a JSON object or multipart/form-data")
	}

	info.Model = strings.TrimSpace(info.Model)
	if info.Model == "" {
		return info, fmt.Errorf("model is required")
	}
	info.Prompt = strings.TrimSpace(info.Prompt)
	info.Size = strings.TrimSpace(info.Size)
	if info.N <= 0 {
		info.N = 1
	}

	spec, hasSpec := LookupVideoModelSpec(info.Model)
	rawResolution := strings.TrimSpace(info.Resolution)
	if rawResolution == "" && info.Size != "" {
		rawResolution = inferVideoResolutionFromSize(info.Size)
	}
	if normalized, ok := LookupVideoBillingResolution(rawResolution); ok {
		info.Resolution = normalized
	} else if hasSpec {
		info.Resolution = spec.DefaultResolution
	} else {
		info.Resolution = NormalizeVideoBillingResolutionForModel(info.Model, rawResolution)
	}

	if info.DurationSeconds <= 0 {
		if hasSpec && spec.DefaultSeconds > 0 {
			info.DurationSeconds = spec.DefaultSeconds
		} else {
			info.DurationSeconds = NormalizeVideoBillingDurationSecondsForModel(info.Model, 0)
		}
	} else {
		info.DurationSeconds = NormalizeVideoBillingDurationSecondsForModel(info.Model, info.DurationSeconds)
	}

	return info, nil
}

func parseVideoRelayJSONRequest(body []byte, info *GrokMediaRequestInfo) {
	if info == nil {
		return
	}
	info.Model = strings.TrimSpace(gjson.GetBytes(body, "model").String())
	info.Prompt = strings.TrimSpace(gjson.GetBytes(body, "prompt").String())
	if info.Prompt == "" {
		if content := gjson.GetBytes(body, "content"); content.IsArray() {
			var parts []string
			for _, item := range content.Array() {
				if t := strings.TrimSpace(item.Get("text").String()); t != "" {
					parts = append(parts, t)
				}
			}
			info.Prompt = strings.Join(parts, "\n")
		}
	}
	info.Size = strings.TrimSpace(gjson.GetBytes(body, "size").String())
	info.AspectRatio = strings.TrimSpace(firstNonEmpty(
		gjson.GetBytes(body, "aspect_ratio").String(),
		gjson.GetBytes(body, "ratio").String(),
	))
	info.Resolution = strings.TrimSpace(gjson.GetBytes(body, "resolution").String())

	if sec, ok := parsePositiveVideoSeconds(gjson.GetBytes(body, "seconds")); ok {
		info.DurationSeconds = sec
	} else if dur, ok := parsePositiveVideoSeconds(gjson.GetBytes(body, "duration")); ok {
		info.DurationSeconds = dur
	}
	if n := gjson.GetBytes(body, "n"); n.Exists() && n.Int() > 0 {
		info.N = int(n.Int())
	}

	appendImages := func(res gjson.Result) {
		if !res.Exists() || res.Type == gjson.Null {
			return
		}
		if res.IsArray() {
			for _, item := range res.Array() {
				if u := extractGrokMediaImageURL(item); u != "" {
					info.InputImageURLs = append(info.InputImageURLs, u)
				}
			}
			return
		}
		if u := extractGrokMediaImageURL(res); u != "" {
			info.InputImageURLs = append(info.InputImageURLs, u)
		}
	}
	for _, field := range []string{
		"image", "image_url", "input_reference", "reference_image",
		"first_frame", "firstFrame", "start_image_url", "first_frame_url", "first_image", "first_image_url", "start_frame",
		"last_frame", "lastFrame", "end_image_url", "last_frame_url", "last_image", "last_image_url", "end_frame", "end_image",
		"images", "reference_images", "referenceImages", "reference_image_urls", "image_urls",
	} {
		appendImages(gjson.GetBytes(body, field))
	}

	for _, field := range []string{
		"video", "videos", "video_url", "video_urls",
		"reference_videos", "referenceVideos",
		"previous_video", "previousVideo", "input_video",
	} {
		if hasNonEmptyJSONMediaField(gjson.GetBytes(body, field)) {
			info.HasReferenceVideo = true
			break
		}
	}
	if refs := gjson.GetBytes(body, "references"); refs.IsArray() {
		for _, item := range refs.Array() {
			refType := strings.ToLower(strings.TrimSpace(item.Get("type").String()))
			if refType == "video" || refType == "reference_video" || refType == "video_url" ||
				strings.TrimSpace(item.Get("video_url").String()) != "" {
				info.HasReferenceVideo = true
			} else if refType == "image" || refType == "image_url" || refType == "reference_image" {
				if u := extractGrokMediaImageURL(item); u != "" {
					info.InputImageURLs = append(info.InputImageURLs, u)
				}
			}
		}
	}
}

func parseVideoRelayMultipartRequest(body []byte, boundary string, info *GrokMediaRequestInfo) error {
	if info == nil {
		return nil
	}
	reader := multipart.NewReader(bytes.NewReader(body), boundary)
	for {
		part, err := reader.NextPart()
		if err == io.EOF {
			return nil
		}
		if err != nil {
			return fmt.Errorf("invalid multipart/form-data payload: %w", err)
		}
		name := strings.TrimSpace(part.FormName())
		fileName := strings.TrimSpace(part.FileName())
		partContentType := strings.TrimSpace(part.Header.Get("Content-Type"))

		if fileName != "" {
			if isVideoRelayVideoField(name, fileName, partContentType) {
				info.HasReferenceVideo = true
				_, _ = io.Copy(io.Discard, part)
				_ = part.Close()
				continue
			}
			if isVideoRelayImageField(name, partContentType) {
				limited := io.LimitReader(part, videoRelayMaxModerationImageBytes+1)
				data, readErr := io.ReadAll(limited)
				_ = part.Close()
				if readErr == nil && len(data) > 0 && len(data) <= videoRelayMaxModerationImageBytes {
					info.Uploads = append(info.Uploads, OpenAIImagesUpload{
						FieldName:   name,
						FileName:    fileName,
						ContentType: partContentType,
						Data:        data,
					})
				}
				continue
			}
			_, _ = io.Copy(io.Discard, part)
			_ = part.Close()
			continue
		}

		// Text form fields are small metadata; read up to 2 MiB defensively.
		data, readErr := io.ReadAll(io.LimitReader(part, 2<<20))
		_ = part.Close()
		if readErr != nil {
			return fmt.Errorf("failed to read multipart field %q: %w", name, readErr)
		}
		value := strings.TrimSpace(string(data))
		if value == "" {
			continue
		}
		switch name {
		case "model":
			info.Model = value
		case "prompt":
			info.Prompt = value
		case "size":
			info.Size = value
		case "aspect_ratio", "ratio":
			info.AspectRatio = value
		case "resolution":
			info.Resolution = value
		case "seconds", "duration":
			if sec, ok := parsePositiveVideoSecondsString(value); ok {
				info.DurationSeconds = sec
			}
		case "n":
			if n, err := strconv.Atoi(value); err == nil && n > 0 {
				info.N = n
			}
		case "video", "videos", "video_url", "video_urls",
			"reference_videos", "referenceVideos",
			"previous_video", "previousVideo", "input_video":
			info.HasReferenceVideo = true
		case "references":
			if gjson.Valid(value) {
				refs := gjson.Parse(value)
				if refs.IsArray() {
					for _, item := range refs.Array() {
						t := strings.ToLower(strings.TrimSpace(item.Get("type").String()))
						if t == "video" || t == "reference_video" || t == "video_url" ||
							strings.TrimSpace(item.Get("video_url").String()) != "" {
							info.HasReferenceVideo = true
						}
					}
				}
			}
		case "image", "image_url", "input_reference", "reference_image",
			"first_frame", "firstFrame", "start_image_url", "first_frame_url", "first_image", "first_image_url", "start_frame",
			"last_frame", "lastFrame", "end_image_url", "last_frame_url", "last_image", "last_image_url", "end_frame", "end_image",
			"images", "reference_images", "referenceImages", "reference_image_urls", "image_urls":
			info.InputImageURLs = append(info.InputImageURLs, value)
		}
	}
}

func isVideoRelayVideoField(fieldName, fileName, contentType string) bool {
	lowerField := strings.ToLower(strings.TrimSpace(fieldName))
	lowerCT := strings.ToLower(strings.TrimSpace(contentType))
	if strings.HasPrefix(lowerCT, "video/") {
		return true
	}
	switch lowerField {
	case "video", "videos", "reference_videos", "reference_video", "input_video", "previous_video":
		return true
	}
	if strings.HasPrefix(lowerField, "video[") || strings.HasPrefix(lowerField, "videos[") ||
		strings.HasPrefix(lowerField, "reference_videos[") {
		return true
	}
	lowerFile := strings.ToLower(strings.TrimSpace(fileName))
	for _, ext := range []string{".mp4", ".mov", ".webm", ".mkv", ".avi", ".m4v"} {
		if strings.HasSuffix(lowerFile, ext) {
			return true
		}
	}
	return false
}

func isVideoRelayImageField(fieldName, contentType string) bool {
	lowerCT := strings.ToLower(strings.TrimSpace(contentType))
	if strings.HasPrefix(lowerCT, "image/") {
		return true
	}
	lowerField := strings.ToLower(strings.TrimSpace(fieldName))
	switch lowerField {
	case "image", "images", "input_reference", "reference_image", "reference_images",
		"first_frame", "firstframe", "first_image", "start_frame",
		"last_frame", "lastframe", "last_image", "end_frame", "end_image":
		return true
	}
	return strings.HasPrefix(lowerField, "image[") || strings.HasPrefix(lowerField, "images[") ||
		strings.HasPrefix(lowerField, "reference_images[")
}

func hasNonEmptyJSONMediaField(res gjson.Result) bool {
	if !res.Exists() || res.Type == gjson.Null {
		return false
	}
	if res.IsArray() {
		for _, item := range res.Array() {
			if hasNonEmptyJSONMediaField(item) {
				return true
			}
		}
		return false
	}
	if res.Type == gjson.String {
		return strings.TrimSpace(res.String()) != ""
	}
	if res.IsObject() {
		for _, key := range []string{"url", "video_url", "file_id", "uri", "data"} {
			if strings.TrimSpace(res.Get(key).String()) != "" {
				return true
			}
		}
	}
	return false
}

func parsePositiveVideoSeconds(res gjson.Result) (int, bool) {
	if !res.Exists() || res.Type == gjson.Null {
		return 0, false
	}
	switch res.Type {
	case gjson.Number:
		f := res.Float()
		if !math.IsNaN(f) && !math.IsInf(f, 0) && f > 0 {
			secs := int(math.Round(f))
			if secs < 1 {
				secs = 1
			}
			return secs, true
		}
	case gjson.String:
		return parsePositiveVideoSecondsString(res.String())
	}
	return 0, false
}

func parsePositiveVideoSecondsString(raw string) (int, bool) {
	s := strings.TrimSpace(raw)
	s = strings.TrimSuffix(strings.TrimSuffix(s, "s"), "S")
	s = strings.TrimSpace(s)
	if s == "" {
		return 0, false
	}
	f, err := strconv.ParseFloat(s, 64)
	if err != nil || math.IsNaN(f) || math.IsInf(f, 0) || f <= 0 {
		return 0, false
	}
	secs := int(math.Round(f))
	if secs < 1 {
		secs = 1
	}
	return secs, true
}

// inferVideoResolutionFromSize maps pixel dimensions such as "1280x720" or "3840x2160"
// onto canonical video billing resolution tiers.
func inferVideoResolutionFromSize(size string) string {
	s := strings.ToLower(strings.TrimSpace(size))
	if normalized, ok := LookupVideoBillingResolution(s); ok {
		return normalized
	}
	parts := strings.Split(s, "x")
	if len(parts) != 2 {
		return ""
	}
	w, errW := strconv.Atoi(strings.TrimSpace(parts[0]))
	h, errH := strconv.Atoi(strings.TrimSpace(parts[1]))
	if errW != nil || errH != nil || w <= 0 || h <= 0 {
		return ""
	}
	shortEdge := min(w, h)
	switch {
	case shortEdge >= 2160:
		return VideoBillingResolution4K
	case shortEdge >= 1440:
		return VideoBillingResolution2K
	case shortEdge >= 1088:
		return VideoBillingResolution1088P
	case shortEdge >= 1024:
		return VideoBillingResolution1080P
	case shortEdge >= 768:
		return VideoBillingResolution768P
	case shortEdge >= 700:
		return VideoBillingResolution720P
	case shortEdge >= 450:
		return VideoBillingResolution480P
	default:
		return VideoBillingResolution360P
	}
}

func buildVideoRelayURL(base string, endpoint GrokMediaEndpoint, taskID string) (string, error) {
	base = strings.TrimRight(strings.TrimSpace(base), "/")
	if base == "" {
		return "", fmt.Errorf("video account missing base_url")
	}
	for _, suffix := range []string{"/v1/videos/generations", "/v1/videos", "/videos/generations", "/videos", "/v1"} {
		if strings.HasSuffix(strings.ToLower(base), suffix) {
			base = strings.TrimRight(base[:len(base)-len(suffix)], "/")
			break
		}
	}
	switch endpoint {
	case VideoRelayEndpointCreate:
		return base + "/v1/videos", nil
	case VideoRelayEndpointStatus:
		if err := validateUpstreamPathSegment("video task ID", taskID); err != nil || strings.TrimSpace(taskID) == "" {
			return "", fmt.Errorf("invalid video task ID")
		}
		return base + "/v1/videos/" + url.PathEscape(strings.TrimSpace(taskID)), nil
	case VideoRelayEndpointContent:
		if err := validateUpstreamPathSegment("video task ID", taskID); err != nil || strings.TrimSpace(taskID) == "" {
			return "", fmt.Errorf("invalid video task ID")
		}
		return base + "/v1/videos/" + url.PathEscape(strings.TrimSpace(taskID)) + "/content", nil
	default:
		return "", fmt.Errorf("unsupported video relay endpoint: %s", endpoint)
	}
}

func rewriteVideoRelayMultipartModel(contentType string, body []byte, upstreamModel string) ([]byte, string, error) {
	_, params, err := mime.ParseMediaType(strings.TrimSpace(contentType))
	if err != nil {
		return nil, "", err
	}
	boundary := strings.TrimSpace(params["boundary"])
	if boundary == "" {
		return nil, "", fmt.Errorf("multipart/form-data missing boundary")
	}

	reader := multipart.NewReader(bytes.NewReader(body), boundary)
	var out bytes.Buffer
	writer := multipart.NewWriter(&out)
	replacedModel := false

	for {
		part, nextErr := reader.NextPart()
		if nextErr == io.EOF {
			break
		}
		if nextErr != nil {
			return nil, "", nextErr
		}
		name := strings.TrimSpace(part.FormName())
		fileName := part.FileName()

		if name == "model" && fileName == "" {
			_, _ = io.Copy(io.Discard, part)
			_ = part.Close()
			if !replacedModel {
				if err := writer.WriteField("model", upstreamModel); err != nil {
					return nil, "", err
				}
				replacedModel = true
			}
			continue
		}

		hdr := make(textproto.MIMEHeader, len(part.Header))
		for k, vals := range part.Header {
			copied := make([]string, len(vals))
			copy(copied, vals)
			hdr[k] = copied
		}
		dst, createErr := writer.CreatePart(hdr)
		if createErr != nil {
			_ = part.Close()
			return nil, "", createErr
		}
		if _, copyErr := io.Copy(dst, part); copyErr != nil {
			_ = part.Close()
			return nil, "", copyErr
		}
		_ = part.Close()
	}

	if !replacedModel {
		if err := writer.WriteField("model", upstreamModel); err != nil {
			return nil, "", err
		}
	}
	if err := writer.Close(); err != nil {
		return nil, "", err
	}
	return out.Bytes(), writer.FormDataContentType(), nil
}

func unwrapVideoRelayResponseObject(body []byte) gjson.Result {
	root := gjson.ParseBytes(body)
	if !root.IsObject() {
		return root
	}
	if data := root.Get("data"); data.IsObject() &&
		(data.Get("status").Exists() || data.Get("id").Exists() || data.Get("task_id").Exists() || data.Get("usage").Exists()) {
		return data
	}
	return root
}

// VideoRelayStatusSnapshot holds normalized metadata parsed from an upstream
// GET /v1/videos/:id status response.
type VideoRelayStatusSnapshot struct {
	TaskID                string
	TaskKey               string
	Status                string
	Model                 string
	Resolution            string
	DurationSeconds       int
	ReferenceVideoSeconds int
	UsageState            string
	HasUsage              bool
	Completed             bool
	TerminalFailed        bool
}

func isVideoRelayCompletedStatus(status string) bool {
	switch strings.ToLower(strings.TrimSpace(status)) {
	case "completed", "succeeded", "success", "done":
		return true
	default:
		return false
	}
}

func isVideoRelayTerminalFailureStatus(status string) bool {
	switch strings.ToLower(strings.TrimSpace(status)) {
	case "failed", "fail", "canceled", "cancelled", "expired", "error", "rejected":
		return true
	default:
		return false
	}
}

// IsVideoRelayUsageProvisional reports whether an upstream usage.state indicates
// usage measurement (such as reference video seconds) is not yet finalized.
func IsVideoRelayUsageProvisional(state string) bool {
	switch strings.ToLower(strings.TrimSpace(state)) {
	case "provisional", "pending", "estimating", "measuring":
		return true
	default:
		return false
	}
}

func isVideoRelayUsageExplicitFinal(state string) bool {
	switch strings.ToLower(strings.TrimSpace(state)) {
	case "final", "confirmed", "settled":
		return true
	default:
		return false
	}
}

// IsVideoRelayFinalUsageConfirmed reports whether a completed async video status
// snapshot carries sufficiently confirmed usage to execute one-shot billing.
//
// Models billed with additive reference video seconds (per_second_plus_ref,
// flat_plus_ref) when a reference video was attached must never settle on
// provisional or unconfirmed usage, otherwise downloading /content before final
// measurement would permanently underbill the reference video duration.
func IsVideoRelayFinalUsageConfirmed(
	model string,
	hasReferenceVideo bool,
	usageState string,
	hasUsage bool,
	referenceVideoSeconds int,
) bool {
	if IsVideoRelayUsageProvisional(usageState) {
		return false
	}
	if hasReferenceVideo {
		if spec, ok := LookupVideoModelSpec(model); ok && spec.AddsReferenceVideoSeconds() {
			if isVideoRelayUsageExplicitFinal(usageState) {
				return true
			}
			if referenceVideoSeconds > 0 {
				return true
			}
			// Neither explicit final state nor measured reference seconds yet;
			// defer settlement so a later status poll or background reconciler
			// bills against confirmed final usage.
			_ = hasUsage
			return false
		}
	}
	return true
}

// ParseVideoRelayStatusBody extracts normalized task status and usage metrics
// from an upstream GET /v1/videos/:id JSON response.
func ParseVideoRelayStatusBody(body []byte, rawTaskID string) VideoRelayStatusSnapshot {
	rawTaskID = strings.TrimPrefix(strings.TrimSpace(rawTaskID), videoRelayTaskPrefix)
	obj := unwrapVideoRelayResponseObject(body)
	status := strings.ToLower(strings.TrimSpace(obj.Get("status").String()))
	usage := obj.Get("usage")
	usageState := strings.ToLower(strings.TrimSpace(usage.Get("state").String()))

	snap := VideoRelayStatusSnapshot{
		TaskID:         rawTaskID,
		TaskKey:        VideoRelayTaskKey(rawTaskID),
		Status:         status,
		Model:          strings.TrimSpace(obj.Get("model").String()),
		UsageState:     usageState,
		HasUsage:       usage.Exists() && usage.IsObject(),
		Completed:      isVideoRelayCompletedStatus(status),
		TerminalFailed: isVideoRelayTerminalFailureStatus(status),
	}

	if rawRes := firstNonEmpty(
		usage.Get("resolution").String(),
		obj.Get("resolution").String(),
		inferVideoResolutionFromSize(obj.Get("size").String()),
	); rawRes != "" {
		if tier, ok := LookupVideoBillingResolution(rawRes); ok {
			snap.Resolution = tier
		}
	}
	for _, cand := range []gjson.Result{
		usage.Get("seconds"),
		usage.Get("duration"),
		obj.Get("duration_seconds"),
		obj.Get("seconds"),
		obj.Get("duration"),
		obj.Get("result.duration_s"),
	} {
		if sec, ok := parsePositiveVideoSeconds(cand); ok {
			snap.DurationSeconds = sec
			break
		}
	}
	for _, cand := range []gjson.Result{
		usage.Get("reference_video_seconds"),
		usage.Get("ref_video_seconds"),
		usage.Get("input_video_seconds"),
		obj.Get("reference_video_seconds"),
	} {
		if refSec, ok := parsePositiveVideoSeconds(cand); ok {
			snap.ReferenceVideoSeconds = refSec
			break
		}
	}
	return snap
}

func forwardResultFromVideoRelayStatus(snap VideoRelayStatusSnapshot, duration time.Duration, headers http.Header) *OpenAIForwardResult {
	res := &OpenAIForwardResult{
		ResponseID:            snap.TaskKey,
		Model:                 snap.Model,
		Duration:              duration,
		ResponseHeaders:       headers,
		VideoResolution:       snap.Resolution,
		VideoDurationSeconds:  snap.DurationSeconds,
		VideoReferenceSeconds: snap.ReferenceVideoSeconds,
		VideoUsageState:       snap.UsageState,
		VideoHasUsage:         snap.HasUsage,
		VideoCompleted:        snap.Completed,
		VideoTerminalFailed:   snap.TerminalFailed,
	}
	if snap.Completed && !IsVideoRelayUsageProvisional(snap.UsageState) {
		res.VideoCount = 1
	}
	return res
}

// FetchVideoRelayStatus queries upstream GET /v1/videos/:id directly (without
// writing to a client HTTP response) so /content downloads and the background
// reconciler can confirm final upstream usage before one-shot settlement.
func (s *OpenAIGatewayService) FetchVideoRelayStatus(
	ctx context.Context,
	account *Account,
	taskID string,
) (*OpenAIForwardResult, int, error) {
	if s == nil || s.httpUpstream == nil {
		return nil, 0, fmt.Errorf("video relay upstream client is unavailable")
	}
	if account == nil || !account.SupportsOpenAIEndpointCapability(OpenAIEndpointCapabilityVideoRelay) {
		return nil, 0, fmt.Errorf("video relay requires a video platform API key account with base_url and api_key")
	}
	base, err := s.validateUpstreamBaseURL(account.GetOpenAIBaseURL())
	if err != nil {
		return nil, 0, err
	}
	rawTaskID := strings.TrimPrefix(strings.TrimSpace(taskID), videoRelayTaskPrefix)
	target, err := buildVideoRelayURL(base, VideoRelayEndpointStatus, rawTaskID)
	if err != nil {
		return nil, 0, err
	}
	token := strings.TrimSpace(account.GetOpenAIProtocolAPIKey())
	if token == "" {
		return nil, 0, fmt.Errorf("video account missing api_key")
	}

	started := time.Now()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, target, nil)
	if err != nil {
		return nil, 0, err
	}
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Accept", "application/json")
	account.ApplyHeaderOverrides(req.Context(), req.Header)

	proxy := ""
	if account.ProxyID != nil && account.Proxy != nil {
		proxy = account.Proxy.URL()
	}
	resp, err := s.httpUpstream.Do(req, proxy, account.ID, account.Concurrency)
	if err != nil {
		return nil, 0, err
	}
	defer func() { _ = resp.Body.Close() }()

	responseBody, err := ReadUpstreamResponseBody(resp.Body, s.cfg, nil, openAITooLargeError)
	if err != nil {
		return nil, resp.StatusCode, err
	}
	if resp.StatusCode >= 300 {
		return nil, resp.StatusCode, fmt.Errorf("video relay status upstream status %d", resp.StatusCode)
	}
	snap := ParseVideoRelayStatusBody(responseBody, rawTaskID)
	return forwardResultFromVideoRelayStatus(snap, time.Since(started), resp.Header.Clone()), resp.StatusCode, nil
}

// ForwardVideoRelay proxies standard OpenAI-compatible asynchronous video endpoints
// (POST /v1/videos, GET /v1/videos/:id, GET /v1/videos/:id/content) for platform=video accounts.
func (s *OpenAIGatewayService) ForwardVideoRelay(
	ctx context.Context,
	c *gin.Context,
	account *Account,
	endpoint GrokMediaEndpoint,
	taskID string,
	body []byte,
	contentType string,
) (*OpenAIForwardResult, error) {
	if !account.SupportsOpenAIEndpointCapability(OpenAIEndpointCapabilityVideoRelay) || !endpoint.IsVideoRelay() {
		return nil, fmt.Errorf("video relay requires a video platform API key account with base_url and api_key")
	}
	base, err := s.validateUpstreamBaseURL(account.GetOpenAIBaseURL())
	if err != nil {
		return nil, err
	}
	rawTaskID := strings.TrimPrefix(strings.TrimSpace(taskID), videoRelayTaskPrefix)
	target, err := buildVideoRelayURL(base, endpoint, rawTaskID)
	if err != nil {
		return nil, err
	}

	token := strings.TrimSpace(account.GetOpenAIProtocolAPIKey())
	if token == "" {
		return nil, fmt.Errorf("video account missing api_key")
	}

	model, upstreamModel := "", ""
	var createInfo GrokMediaRequestInfo
	method := http.MethodGet
	if endpoint == VideoRelayEndpointContent && c != nil && c.Request != nil && c.Request.Method == http.MethodHead {
		method = http.MethodHead
	}
	var reqBody []byte
	reqContentType := ""

	if endpoint == VideoRelayEndpointCreate {
		createInfo, err = ParseVideoRelayRequest(contentType, body)
		if err != nil {
			return nil, &GrokMediaInputValidationError{Reason: err.Error()}
		}
		model = createInfo.Model
		upstreamModel = account.GetMappedModel(model)
		method = http.MethodPost

		mediaType, _, _ := mime.ParseMediaType(strings.TrimSpace(contentType))
		if strings.EqualFold(mediaType, "multipart/form-data") {
			if upstreamModel == model {
				// Zero-copy passthrough keeps exact multipart boundaries & binary files intact.
				reqBody = body
				reqContentType = contentType
			} else {
				reqBody, reqContentType, err = rewriteVideoRelayMultipartModel(contentType, body, upstreamModel)
				if err != nil {
					return nil, &GrokMediaInputValidationError{Reason: err.Error()}
				}
			}
		} else {
			if upstreamModel != model {
				reqBody, err = sjson.SetBytes(body, "model", upstreamModel)
				if err != nil {
					return nil, err
				}
			} else {
				reqBody = body
			}
			reqContentType = "application/json"
		}
	}

	started := time.Now()
	var bodyReader io.Reader
	if len(reqBody) > 0 {
		bodyReader = bytes.NewReader(reqBody)
	}
	req, err := http.NewRequestWithContext(ctx, method, target, bodyReader)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Authorization", "Bearer "+token)
	if endpoint == VideoRelayEndpointContent {
		req.Header.Set("Accept", "*/*")
		if c != nil && c.Request != nil {
			if rangeHdr := strings.TrimSpace(c.GetHeader("Range")); rangeHdr != "" {
				req.Header.Set("Range", rangeHdr)
			}
			if ifRange := strings.TrimSpace(c.GetHeader("If-Range")); ifRange != "" {
				req.Header.Set("If-Range", ifRange)
			}
		}
	} else {
		req.Header.Set("Accept", "application/json")
	}
	if reqContentType != "" {
		req.Header.Set("Content-Type", reqContentType)
	}
	if endpoint == VideoRelayEndpointCreate && c != nil && c.Request != nil {
		if idem := strings.TrimSpace(c.GetHeader("Idempotency-Key")); idem != "" {
			req.Header.Set("Idempotency-Key", idem)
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

	if endpoint == VideoRelayEndpointContent {
		if resp.StatusCode >= 300 {
			errBody, readErr := ReadUpstreamResponseBody(resp.Body, s.cfg, c, openAITooLargeError)
			if readErr != nil {
				return nil, readErr
			}
			writeGrokMediaResponse(c, resp, errBody, s.responseHeaderFilter)
			MarkResponseCommitted(c)
			return nil, fmt.Errorf("video relay content upstream status %d", resp.StatusCode)
		}
		if err := writeGrokMediaContentResponse(c, resp); err != nil {
			return nil, err
		}
		// Never settle directly from /content bytes: download responses omit final
		// upstream usage (such as measured reference_video_seconds). The handler
		// queries GET /v1/videos/:id when unclaimed and settles only once usage is final.
		return &OpenAIForwardResult{
			ResponseID:      VideoRelayTaskKey(rawTaskID),
			Duration:        time.Since(started),
			ResponseHeaders: resp.Header.Clone(),
			VideoCount:      0,
		}, nil
	}

	responseBody, err := ReadUpstreamResponseBody(resp.Body, s.cfg, c, openAITooLargeError)
	if err != nil {
		return nil, err
	}
	// Do not failover ambiguous async video create errors: upstream may have accepted a billable job.
	if resp.StatusCode >= 300 {
		writeGrokMediaResponse(c, resp, responseBody, s.responseHeaderFilter)
		MarkResponseCommitted(c)
		return nil, fmt.Errorf("video relay upstream status %d", resp.StatusCode)
	}

	result := &OpenAIForwardResult{
		Model:           model,
		BillingModel:    model,
		UpstreamModel:   upstreamModel,
		Duration:        time.Since(started),
		ResponseHeaders: resp.Header.Clone(),
	}
	obj := unwrapVideoRelayResponseObject(responseBody)

	switch endpoint {
	case VideoRelayEndpointCreate:
		id := firstNonEmpty(
			obj.Get("id").String(),
			obj.Get("task_id").String(),
			gjson.GetBytes(responseBody, "id").String(),
			gjson.GetBytes(responseBody, "task_id").String(),
		)
		if id == "" {
			return nil, fmt.Errorf("video relay create response missing task id")
		}
		result.ResponseID = VideoRelayTaskKey(id)
		result.VideoResolution = createInfo.Resolution
		result.VideoDurationSeconds = createInfo.DurationSeconds
		result.VideoHasReferenceVideo = createInfo.HasReferenceVideo
	case VideoRelayEndpointStatus:
		snap := ParseVideoRelayStatusBody(responseBody, rawTaskID)
		result = forwardResultFromVideoRelayStatus(snap, time.Since(started), resp.Header.Clone())

		if proxyURL := grokMediaContentProxyURL(c, rawTaskID); proxyURL != "" {
			responseBody = rewriteGrokMediaVideoContentURLs(responseBody, rawTaskID, proxyURL)
		}
	}

	writeGrokMediaResponse(c, resp, responseBody, s.responseHeaderFilter)
	return result, nil
}
