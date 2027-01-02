package service

import "strings"

const (
	VideoBillingResolution360P  = "360p"
	VideoBillingResolution480P  = "480p"
	VideoBillingResolution720P  = "720p"
	VideoBillingResolution768P  = "768p"
	VideoBillingResolution1080P = "1080p"
	VideoBillingResolution1088P = "1088p"
	VideoBillingResolution2K    = "2k"
	VideoBillingResolution4K    = "4k"
)

// xAI 视频生成按秒计费，duration 请求参数允许 1-15 秒；未指定时上游默认生成 8 秒。
// 计费时长必须与上游实际消耗对齐，否则用户可通过拉长 duration 套利（提交时长由用户控制）。
const (
	VideoBillingMinDurationSeconds     = 1
	VideoBillingMaxDurationSeconds     = 15
	VideoBillingDefaultDurationSeconds = 8

	// HappyWan 全能参考视频支持单次生成 2-45 秒，且视频编辑/延长按
	// 输入视频时长 + 输出视频时长之和计费（最高约 90 秒）；上限放宽到 120 秒避免截断真实计费。
	HappyWanVideoBillingMinDurationSeconds     = 1
	HappyWanVideoBillingMaxDurationSeconds     = 120
	HappyWanVideoBillingDefaultDurationSeconds = 5

	// 聚合 AI 视频模型（PixVerse V7 60s、Kling 4.5 45s、Seedance 30s、含参考视频叠加）通用时长上限。
	VideoRelayBillingMaxDurationSeconds = 120
)

// IsHappyWanModel 报告模型名是否属于阿里云百炼 HappyWan 视频生成系列。
func IsHappyWanModel(model string) bool {
	m := strings.ToLower(strings.TrimSpace(model))
	for _, prefix := range []string{"qwen/", "dashscope/", "aliyun/"} {
		if strings.HasPrefix(m, prefix) {
			m = strings.TrimPrefix(m, prefix)
			break
		}
	}
	return m == "happywan" || strings.HasPrefix(m, "happywan-")
}

// NormalizeVideoBillingDurationSecondsOrDefault 归一化计费用视频时长：
// 未指定（<=0）按上游默认 8 秒计，超出上游允许区间按边界收敛。
func NormalizeVideoBillingDurationSecondsOrDefault(durationSeconds int) int {
	if durationSeconds <= 0 {
		return VideoBillingDefaultDurationSeconds
	}
	if durationSeconds < VideoBillingMinDurationSeconds {
		return VideoBillingMinDurationSeconds
	}
	if durationSeconds > VideoBillingMaxDurationSeconds {
		return VideoBillingMaxDurationSeconds
	}
	return durationSeconds
}

// NormalizeVideoBillingDurationSecondsForModel 按模型族归一化视频计费时长：
// HappyWan 与聚合 AI 视频模型（最长 60s / 超分最长 7200s）保留真实秒数；
// Grok Imagine Video 沿用 1-15s（默认 8s）规则。
func NormalizeVideoBillingDurationSecondsForModel(model string, durationSeconds int) int {
	if IsHappyWanModel(model) {
		if durationSeconds <= 0 {
			return HappyWanVideoBillingDefaultDurationSeconds
		}
		if durationSeconds < HappyWanVideoBillingMinDurationSeconds {
			return HappyWanVideoBillingMinDurationSeconds
		}
		if durationSeconds > HappyWanVideoBillingMaxDurationSeconds {
			return HappyWanVideoBillingMaxDurationSeconds
		}
		return durationSeconds
	}
	if isGrokVideoBillingModel(model) {
		return NormalizeVideoBillingDurationSecondsOrDefault(durationSeconds)
	}
	if spec, ok := LookupVideoModelSpec(model); ok {
		if durationSeconds <= 0 {
			if spec.DefaultSeconds > 0 {
				return spec.DefaultSeconds
			}
			return VideoBillingDefaultDurationSeconds
		}
		minSec := spec.MinSeconds
		if minSec <= 0 {
			minSec = VideoBillingMinDurationSeconds
		}
		maxSec := spec.MaxSeconds
		if maxSec < VideoRelayBillingMaxDurationSeconds {
			maxSec = VideoRelayBillingMaxDurationSeconds
		}
		if durationSeconds < minSec {
			return minSec
		}
		if durationSeconds > maxSec {
			return maxSec
		}
		return durationSeconds
	}
	return NormalizeVideoBillingDurationSecondsOrDefault(durationSeconds)
}

func lookupBaseVideoBillingResolution(raw string) (string, bool) {
	switch strings.ToLower(strings.TrimSpace(raw)) {
	case "360", "360p":
		return VideoBillingResolution360P, true
	case "480", "480p", "sd":
		return VideoBillingResolution480P, true
	case "720", "720p", "hd":
		return VideoBillingResolution720P, true
	case "768", "768p":
		return VideoBillingResolution768P, true
	case "1080", "1080p", "full_hd", "full-hd", "fhd":
		return VideoBillingResolution1080P, true
	case "1088", "1088p":
		return VideoBillingResolution1088P, true
	case "2k", "1440", "1440p", "qhd":
		return VideoBillingResolution2K, true
	case "4k", "2160", "2160p", "uhd":
		return VideoBillingResolution4K, true
	default:
		return "", false
	}
}

// LookupVideoBillingResolution 归一化分辨率并报告是否为已知档位。
// 支持全部标准档位（360p/480p/720p/768p/1080p/1088p/2k/4k）以及含参考视频后缀（如 720p-ref、4k-ref-sec）。
// 配置解析路径必须用它而不是 OrDefault：把无法识别的档位（如拼错的 "1080i"、"8k"）
// 静默折算成 480p，会让管理员配的高分辨率单价被挂到低分辨率档上。
func LookupVideoBillingResolution(resolution string) (string, bool) {
	raw := strings.ToLower(strings.TrimSpace(resolution))
	if raw == "" {
		return "", false
	}
	for _, suffix := range []string{"-ref-sec", "-ref"} {
		if strings.HasSuffix(raw, suffix) {
			baseRaw := strings.TrimSuffix(raw, suffix)
			if base, ok := lookupBaseVideoBillingResolution(baseRaw); ok {
				return base + suffix, true
			}
			return "", false
		}
	}
	return lookupBaseVideoBillingResolution(raw)
}

// NormalizeVideoBillingResolutionOrDefault 用于运行时计费：上游回传的分辨率
// 缺失或无法识别时按最低档兜底，保证请求仍可计费。
func NormalizeVideoBillingResolutionOrDefault(resolution string) string {
	if normalized, ok := LookupVideoBillingResolution(resolution); ok {
		return normalized
	}
	return VideoBillingResolution480P
}

// NormalizeVideoBillingResolutionForModel 按模型族归一化视频计费分辨率：
// HappyWan 文档默认分辨率为 1080P；聚合 AI 视频模型采用各自规格默认档位；其余模型沿用 480p 兜底。
func NormalizeVideoBillingResolutionForModel(model, resolution string) string {
	if normalized, ok := LookupVideoBillingResolution(resolution); ok {
		return normalized
	}
	if IsHappyWanModel(model) {
		return VideoBillingResolution1080P
	}
	if spec, ok := LookupVideoModelSpec(model); ok && spec.DefaultResolution != "" {
		return spec.DefaultResolution
	}
	return VideoBillingResolution480P
}
