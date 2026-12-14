package service

import (
	"context"
	"encoding/json"
	"net/http"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestTranslationChat_OpenAIUsesSSEAndIgnoresReasoning(t *testing.T) {
	var sawStream bool
	var sawAccept string
	chat := translationChat{
		baseURL:  "https://api.example.invalid/v1",
		model:    "deepseek-v4.1-flash",
		apiKey:   "sk-test",
		bilibili: false,
		client: &http.Client{
			Transport: docsTransRoundTripFunc(func(req *http.Request) (*http.Response, error) {
				var body struct {
					Stream bool `json:"stream"`
				}
				require.NoError(t, json.NewDecoder(req.Body).Decode(&body))
				sawStream = body.Stream
				sawAccept = req.Header.Get("Accept")
				sse := ": keep-alive\n\n" +
					`data: {"choices":[{"delta":{"reasoning_content":"thinking about {ignored}"}}]}` + "\n\n" +
					"data: {\"choices\":[{\"delta\":{\"content\":\"```json\\n{\\\"segments\\\":[\\\"Bonjour\\\"\"}}]}\n\n" +
					"data: {\"choices\":[{\"delta\":{\"content\":\"]}\\n```\"},\"finish_reason\":\"stop\"}]}\n\n" +
					"data: [DONE]\n\n"
				return &http.Response{
					StatusCode: http.StatusOK,
					Header:     http.Header{"Content-Type": []string{"text/event-stream; charset=utf-8"}},
					Body:       ioNopCloser([]byte(sse)),
				}, nil
			}),
		},
	}

	out, err := chat.complete(context.Background(), "translate", 0)
	require.NoError(t, err)
	require.True(t, sawStream)
	require.Contains(t, sawAccept, "text/event-stream")
	require.Equal(t, `{"segments":["Bonjour"]}`, out)
}

func TestTranslationChat_OpenAIFallsBackToJSONAndRejectsTruncatedSSE(t *testing.T) {
	jsonChat := translationChat{
		baseURL:  "https://api.example.invalid/v1",
		model:    "gpt-6.2-sol",
		apiKey:   "sk-test",
		bilibili: false,
		client: &http.Client{
			Transport: docsTransRoundTripFunc(func(_ *http.Request) (*http.Response, error) {
				resp := `{"choices":[{"finish_reason":"stop","message":{"content":"{\"segments\":[\"Hallo\"]}"}}]}`
				return &http.Response{
					StatusCode: http.StatusOK,
					Header:     http.Header{"Content-Type": []string{"application/json"}},
					Body:       ioNopCloser([]byte(resp)),
				}, nil
			}),
		},
	}
	out, err := jsonChat.complete(context.Background(), "translate", 0)
	require.NoError(t, err)
	require.Equal(t, `{"segments":["Hallo"]}`, out)

	truncChat := translationChat{
		baseURL:  "https://api.example.invalid/v1",
		model:    "gpt-6.2-sol",
		apiKey:   "sk-test",
		bilibili: false,
		client: &http.Client{
			Transport: docsTransRoundTripFunc(func(_ *http.Request) (*http.Response, error) {
				sse := `data: {"choices":[{"delta":{"content":"{\"segments\":[\"Hi"},"finish_reason":"length"}]}` + "\n\n"
				return &http.Response{
					StatusCode: http.StatusOK,
					Header:     http.Header{"Content-Type": []string{"text/event-stream"}},
					Body:       ioNopCloser([]byte(sse)),
				}, nil
			}),
		},
	}
	_, err = truncChat.complete(context.Background(), "translate", 0)
	require.ErrorIs(t, err, errTranslationOutput)
}

func TestTranslationBatchConstantsAreCompact(t *testing.T) {
	require.Equal(t, 3<<10, blogTranslationBatchBytes)
	require.Equal(t, 32, blogTranslationBatchSegments)
}
