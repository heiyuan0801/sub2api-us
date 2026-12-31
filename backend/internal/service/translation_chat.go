package service

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"regexp"
	"strings"
	"time"
)

const (
	bilibiliTranslationBaseURL = "https://index-translate.bilibili.com/v1"
	bilibiliTranslationModel   = "Index-Translate-35B-A3B"
	translationMaxResponse     = 512 << 10
	translationMaxSSEBytes     = 4 << 20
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
			TLSHandshakeTimeout:   10 * time.Second,
			IdleConnTimeout:       60 * time.Second,
			ResponseHeaderTimeout: 150 * time.Second,
			MaxIdleConns:          8,
		},
		Timeout: 180 * time.Second,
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
	useStream := !chat.bilibili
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
		Stream:    useStream,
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
	if useStream {
		req.Header.Set("Accept", "text/event-stream, application/json")
	}
	if chat.bilibili {
		req.Header.Set("User-Agent", "Index-Translate-Client/1.0")
	} else if chat.apiKey != "" {
		req.Header.Set("Authorization", "Bearer "+chat.apiKey)
	}
	res, err := chat.client.Do(req)
	if err != nil {
		if isTranslationTimeout(ctx, err) {
			slog.Warn("Translation request timed out", "model", chat.model, "bilibili", chat.bilibili, "error", err)
			return "", errTranslationTimeout
		}
		if errors.Is(err, context.Canceled) || errors.Is(ctx.Err(), context.Canceled) {
			return "", context.Canceled
		}
		slog.Warn("Translation request failed", "model", chat.model, "bilibili", chat.bilibili, "error", err)
		return "", errTranslationRequest
	}
	defer func() { _ = res.Body.Close() }()
	if res.StatusCode == http.StatusTooManyRequests {
		slog.Warn("Translation upstream rate limited", "model", chat.model, "status", res.StatusCode)
		return "", errTranslationLimited
	}
	if res.StatusCode != http.StatusOK {
		snippet, _ := io.ReadAll(io.LimitReader(res.Body, 512))
		slog.Warn("Translation upstream returned non-200", "model", chat.model, "status", res.StatusCode, "body", strings.TrimSpace(string(snippet)))
		return "", errTranslationRequest
	}

	contentType := strings.ToLower(res.Header.Get("Content-Type"))
	if strings.Contains(contentType, "text/event-stream") {
		rawContent, err := readTranslationSSE(ctx, res.Body)
		if err != nil {
			return "", err
		}
		content := extractTranslationJSON(rawContent)
		if content == "" {
			return "", errTranslationOutput
		}
		return content, nil
	}

	raw, err := io.ReadAll(io.LimitReader(res.Body, translationMaxSSEBytes+1))
	if err != nil {
		if isTranslationTimeout(ctx, err) {
			return "", errTranslationTimeout
		}
		if errors.Is(err, context.Canceled) || errors.Is(ctx.Err(), context.Canceled) {
			return "", context.Canceled
		}
		return "", errTranslationOutput
	}
	trimmed := bytes.TrimSpace(raw)
	if bytes.HasPrefix(trimmed, []byte("data:")) || bytes.HasPrefix(trimmed, []byte(":")) || bytes.HasPrefix(trimmed, []byte("event:")) {
		rawContent, err := readTranslationSSE(ctx, bytes.NewReader(raw))
		if err != nil {
			return "", err
		}
		content := extractTranslationJSON(rawContent)
		if content == "" {
			return "", errTranslationOutput
		}
		return content, nil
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

func readTranslationSSE(ctx context.Context, body io.Reader) (string, error) {
	limited := io.LimitReader(body, translationMaxSSEBytes+1)
	scanner := bufio.NewScanner(limited)
	scanner.Buffer(make([]byte, 0, 64<<10), 512<<10)

	var content strings.Builder
	var bytesRead int
	for scanner.Scan() {
		line := scanner.Text()
		bytesRead += len(line) + 1
		if bytesRead > translationMaxSSEBytes {
			return "", errTranslationOutput
		}
		trimmed := strings.TrimSpace(line)
		if trimmed == "" || strings.HasPrefix(trimmed, ":") || !strings.HasPrefix(trimmed, "data:") {
			continue
		}
		data := strings.TrimSpace(strings.TrimPrefix(trimmed, "data:"))
		if data == "" || data == "[DONE]" {
			continue
		}
		var chunk struct {
			Choices []struct {
				FinishReason string `json:"finish_reason"`
				Delta        struct {
					Content string `json:"content"`
				} `json:"delta"`
				Message struct {
					Content string `json:"content"`
				} `json:"message"`
			} `json:"choices"`
		}
		if err := json.Unmarshal([]byte(data), &chunk); err != nil {
			continue
		}
		if len(chunk.Choices) == 0 {
			continue
		}
		ch := chunk.Choices[0]
		if ch.FinishReason == "length" || ch.FinishReason == "content_filter" {
			return "", errTranslationOutput
		}
		piece := ch.Delta.Content
		if piece == "" {
			piece = ch.Message.Content
		}
		if piece != "" {
			if content.Len()+len(piece) > translationMaxResponse {
				return "", errTranslationOutput
			}
			_, _ = content.WriteString(piece)
		}
	}
	if err := scanner.Err(); err != nil {
		if isTranslationTimeout(ctx, err) {
			return "", errTranslationTimeout
		}
		if errors.Is(err, context.Canceled) || (ctx != nil && errors.Is(ctx.Err(), context.Canceled)) {
			return "", context.Canceled
		}
		return "", errTranslationOutput
	}
	return content.String(), nil
}
