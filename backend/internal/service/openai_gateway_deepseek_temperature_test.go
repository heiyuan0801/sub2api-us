package service

import (
	"fmt"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestClampDeepSeekChatTemperature(t *testing.T) {
	const (
		proxy = "https://proxy.example/v1/chat/completions"
		ds    = "deepseek-v4.1-flash"
	)
	for _, tc := range []struct {
		name, platform, url, model string
		optIn                      any
		input, want                string
	}{
		{"official_invalid", PlatformDeepseek, DefaultDeepseekBaseURL, ds, nil, "59", "59"},
		{"official_boundary", PlatformDeepseek, DefaultDeepseekBaseURL, ds, nil, "2", "2"},
		{"official_negative", PlatformDeepseek, DefaultDeepseekBaseURL, ds, nil, "-1", "-1"},
		{"official_opt_in_ignored", PlatformOpenAI, "https://API.DeepSeek.com.:443/v1/chat/completions", ds, true, "59", "59"},
		{"dashscope", PlatformDeepseek, DefaultQwenBaseURL, ds, nil, "59", "1.99"},
		{"dashscope_intl", PlatformQwen, DefaultQwenIntlBaseURL, ds, nil, "-1", "0"},
		{"dashscope_us", PlatformOpenAI, DefaultQwenUSBaseURL, ds, nil, "2", "1.99"},
		{"dashscope_workspace", PlatformDeepseek, "https://ws.cn-beijing.dashscope.aliyuncs.com/v1", ds, nil, "2", "1.99"},
		{"bailian_coding", PlatformDeepseek, "https://coding.dashscope.aliyuncs.com/v1", ds, nil, "2", "1.99"},
		{"lookalike_domain", PlatformDeepseek, "https://coding-intl.dashscope.aliyuncs.com.evil.example", ds, nil, "59", "59"},
		{"maas_workspace", PlatformOpenAI, "https://ws.cn-beijing.maas.aliyuncs.com", ds, nil, "2", "1.99"},
		{"unrelated_model", PlatformQwen, DefaultQwenBaseURL, "qwen-plus", true, "59", "59"},
		{"opencode", PlatformOpenCodeGo, "https://opencode.ai/zen/go/v1", ds, nil, "2", "2"},
		{"proxy_default", PlatformDeepseek, proxy, ds, nil, "59", "59"},
		{"proxy_host_in_path", PlatformDeepseek, "https://proxy.example/dashscope.aliyuncs.com", ds, nil, "59", "59"},
		{"proxy_opt_in", PlatformDeepseek, proxy, ds, true, "59", "1.99"},
		{"proxy_other_model", PlatformOpenAI, proxy, "gpt-6.2-sol", true, "2", "2"},
		{"proxy_invalid_flag", PlatformDeepseek, proxy, ds, "true", "59", "59"},
		{"proxy_malformed_url", PlatformDeepseek, "https://[", ds, true, "59", "59"},
		{"normal", PlatformDeepseek, DefaultQwenBaseURL, ds, nil, "0.700", "0.700"},
		{"just_under_limit", PlatformDeepseek, DefaultQwenBaseURL, ds, nil, "1.995", "1.995"},
		{"zero", PlatformDeepseek, DefaultQwenBaseURL, ds, nil, "0", "0"},
		{"string", PlatformDeepseek, DefaultQwenBaseURL, ds, nil, `"2"`, `"2"`},
		{"null", PlatformDeepseek, DefaultQwenBaseURL, ds, nil, "null", "null"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			account := &Account{Platform: tc.platform, Type: AccountTypeAPIKey, Extra: map[string]any{DeepSeekTemperatureCompatExtraKey: tc.optIn}}
			const format = `{"model":%q, "temperature":%s, "top_p":8,"n":5,"max_tokens":0,"messages":[]}`
			body := []byte(fmt.Sprintf(format, tc.model, tc.input))
			require.Equal(t, fmt.Sprintf(format, tc.model, tc.want), string(clampDeepSeekChatTemperature(account, tc.url, body)))
		})
	}

	absent := []byte(`{"model":"deepseek-v4.1-flash","messages":[]}`)
	require.Equal(t, absent, clampDeepSeekChatTemperature(&Account{Platform: PlatformDeepseek}, DefaultQwenBaseURL, absent))
	body := []byte(`{"model":"deepseek-v4.1-flash","temperature":2,"messages":[]}`)
	require.Equal(t, body, clampDeepSeekChatTemperature(nil, DefaultQwenBaseURL, body))
}
