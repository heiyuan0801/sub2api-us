package service

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"regexp"
	"strings"
	"time"
)

const (
	bilibiliTranslationBaseURL = "https://index-translate.bilibili.com/v1"
	bilibiliTranslationModel   = "Index-Translate-35B-A3B"
	translationMaxResponse     = 512 << 10
)

var (
	errTranslationRequest = errors.New("translation provider unavailable")
	errTranslationLimited = errors.New("translation provider rate limited")
	errTranslationTimeout = errors.New("translation provider timed out")
	errTranslationOutput  = errors.New("translation provider returned incomplete output")
	thinkBlockPattern     = regexp.MustCompile(`(?is)<think>.*?</think>`)
)

func isTranslationTimeout(ctx context.Context, err error) bool {
	if errors.Is(err, context.DeadlineExceeded) || (ctx != nil && errors.Is(ctx.Err(), context.DeadlineExceeded)) {
		return true
	}
	var netErr interface{ Timeout() bool }
	return errors.As(err, &netErr) && netErr.Timeout()
}

// extractTranslationJSON strips optional <think>...</think> blocks and Markdown
// code fences from LLM output, and safely extracts the outermost JSON object
// when surrounding prose is present.
func extractTranslationJSON(content string) string {
	cleaned := strings.TrimSpace(thinkBlockPattern.ReplaceAllString(content, ""))
	if strings.HasPrefix(cleaned, "```") {
		if _, afterFirstLine, ok := strings.Cut(cleaned, "\n"); ok {
			if end := strings.LastIndex(afterFirstLine, "```"); end >= 0 {
				cleaned = strings.TrimSpace(afterFirstLine[:end])
			}
		}
	}
	if cleaned == "" {
		return ""
	}
	if strings.HasPrefix(cleaned, "{") && json.Valid([]byte(cleaned)) {
		return cleaned
	}
	if extracted := extractOutermostJSONObject(cleaned); extracted != "" {
		return extracted
	}
	return cleaned
}

func extractOutermostJSONObject(s string) string {
	for offset := 0; offset < len(s); {
		rel := strings.IndexByte(s[offset:], '{')
		if rel < 0 {
			return ""
		}
		start := offset + rel
		depth := 0
		inString := false
		escaped := false
		matched := false
		for i := start; i < len(s); i++ {
			ch := s[i]
			if inString {
				if escaped {
					escaped = false
				} else if ch == '\\' {
					escaped = true
				} else if ch == '"' {
					inString = false
				}
				continue
			}
			switch ch {
			case '"':
				inString = true
			case '{':
				depth++
			case '}':
				depth--
				if depth == 0 {
					candidate := s[start : i+1]
					if json.Valid([]byte(candidate)) {
						return candidate
					}
					matched = true
				}
			}
			if matched {
				break
			}
		}
		if !matched {
			return ""
		}
		offset = start + 1
	}
	return ""
}

func newTranslationHTTPClient() *http.Client {
	return &http.Client{
		Transport: &http.Transport{
			DialContext:           safeDialContext,
			ForceAttemptHTTP2:     true,
			TLSHandshakeTimeout:   5 * time.Second,
			IdleConnTimeout:       60 * time.Second,
			ResponseHeaderTimeout: 75 * time.Second,
			MaxIdleConns:          8,
		},
		Timeout: 80 * time.Second,
		CheckRedirect: func(_ *http.Request, _ []*http.Request) error {
			return http.ErrUseLastResponse
		},
	}
}

type translationChat struct {
	client   *http.Client
	baseURL  string
	model    string
	apiKey   string
	bilibili bool
}

func (chat translationChat) complete(ctx context.Context, prompt string, maxTokens int) (string, error) {
	payload := struct {
		Model       string              `json:"model"`
		Messages    []map[string]string `json:"messages"`
		Stream      bool                `json:"stream"`
		Template    map[string]bool     `json:"chat_template_kwargs,omitempty"`
		Temperature *int                `json:"temperature,omitempty"`
		MaxTokens   int                 `json:"max_tokens,omitempty"`
	}{
		Model:     chat.model,
		Messages:  []map[string]string{{"role": "user", "content": prompt}},
		MaxTokens: maxTokens,
	}
	if chat.bilibili {
		payload.Template = map[string]bool{"enable_thinking": false}
		payload.Temperature = new(int)
	}
	body, err := json.Marshal(payload)
	if err != nil {
		return "", errTranslationRequest
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, chat.baseURL+"/chat/completions", bytes.NewReader(body))
	if err != nil {
		return "", errTranslationRequest
	}
	req.Header.Set("Content-Type", "application/json")
	if chat.bilibili {
		req.Header.Set("User-Agent", "Index-Translate-Client/1.0")
	} else if chat.apiKey != "" {
		req.Header.Set("Authorization", "Bearer "+chat.apiKey)
	}
	res, err := chat.client.Do(req)
	if err != nil {
		if isTranslationTimeout(ctx, err) {
			return "", errTranslationTimeout
		}
		if errors.Is(err, context.Canceled) || errors.Is(ctx.Err(), context.Canceled) {
			return "", context.Canceled
		}
		return "", errTranslationRequest
	}
	defer func() { _ = res.Body.Close() }()
	if res.StatusCode == http.StatusTooManyRequests {
		return "", errTranslationLimited
	}
	if res.StatusCode != http.StatusOK {
		return "", errTranslationRequest
	}
	raw, err := io.ReadAll(io.LimitReader(res.Body, translationMaxResponse+1))
	if err != nil {
		if isTranslationTimeout(ctx, err) {
			return "", errTranslationTimeout
		}
		if errors.Is(err, context.Canceled) || errors.Is(ctx.Err(), context.Canceled) {
			return "", context.Canceled
		}
		return "", errTranslationOutput
	}
	if len(raw) > translationMaxResponse {
		return "", errTranslationOutput
	}
	var reply struct {
		Choices []struct {
			FinishReason string `json:"finish_reason"`
			Message      struct {
				Content string `json:"content"`
			} `json:"message"`
		} `json:"choices"`
	}
	if err := json.Unmarshal(raw, &reply); err != nil || len(reply.Choices) == 0 ||
		reply.Choices[0].FinishReason == "length" || reply.Choices[0].FinishReason == "content_filter" {
		return "", errTranslationOutput
	}
	content := extractTranslationJSON(reply.Choices[0].Message.Content)
	if content == "" {
		return "", errTranslationOutput
	}
	return content, nil
}
