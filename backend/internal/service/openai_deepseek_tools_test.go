//go:build unit

package service

import (
	"bytes"
	"context"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"net/netip"
	"strings"
	"testing"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/config"
	"github.com/Wei-Shaw/sub2api/internal/util/urlvalidator"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
)

func TestForwardDeepSeekToolsSearchPassesThrough(t *testing.T) {
	gin.SetMode(gin.TestMode)
	body := []byte(`{"query":"DeepSeek V4 发布","count":5,"need_content":true,"future_field":1}`)
	recorder := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(recorder)
	c.Request = httptest.NewRequest(http.MethodPost, "/v1/tools/search", bytes.NewReader(body))
	c.Request.Header.Set("Content-Type", "application/json")

	upstream := &httpUpstreamRecorder{resp: &http.Response{
		StatusCode: http.StatusOK,
		Header:     http.Header{"Content-Type": []string{"application/json"}, "X-Request-Id": []string{"ds-req-1"}},
		Body:       io.NopCloser(strings.NewReader(`{"results":[{"title":"t","url":"https://example.com"}]}`)),
	}}
	svc := &OpenAIGatewayService{cfg: &config.Config{}, httpUpstream: upstream}
	account := &Account{
		ID:       7,
		Platform: PlatformDeepseek,
		Type:     AccountTypeAPIKey,
		Credentials: map[string]any{
			"api_key":  "ds-key",
			"base_url": "https://api.deepseek.com",
		},
	}

	result, err := svc.ForwardDeepSeekTools(context.Background(), c, account, nil, DeepSeekToolsPathSearch, "", body)

	require.NoError(t, err)
	require.NotNil(t, result)
	require.Equal(t, 1, result.WebSearchCalls)
	require.True(t, result.FixedToolBilling)
	require.Equal(t, DeepSeekToolsLabelSearch, result.Model)
	require.Equal(t, "ds-req-1", result.RequestID)
	require.Equal(t, http.StatusOK, recorder.Code)
	require.JSONEq(t, `{"results":[{"title":"t","url":"https://example.com"}]}`, recorder.Body.String())

	require.Equal(t, "https://api.deepseek.com/v1/tools/search", upstream.lastReq.URL.String())
	require.Equal(t, "Bearer ds-key", upstream.lastReq.Header.Get("Authorization"))
	require.Equal(t, string(body), string(upstream.lastBody))
}

func TestForwardDeepSeekToolsIndependentProviderSSRFAndNoAccountProxy(t *testing.T) {
	gin.SetMode(gin.TestMode)
	body := []byte(`{"query":"probe"}`)

	t.Run("uses public group search provider with public-hosts-only, redirects-disabled, and zero account proxy", func(t *testing.T) {
		recorder := httptest.NewRecorder()
		c, _ := gin.CreateTestContext(recorder)
		c.Request = httptest.NewRequest(http.MethodPost, "/v1/tools/search", bytes.NewReader(body))

		upstream := &httpUpstreamRecorder{resp: &http.Response{
			StatusCode: http.StatusOK,
			Header:     http.Header{"Content-Type": []string{"application/json"}},
			Body:       io.NopCloser(strings.NewReader(`{"results":[{"title":"ok"}]}`)),
		}}
		svc := &OpenAIGatewayService{cfg: &config.Config{}, httpUpstream: upstream}
		proxyID := int64(99)
		account := &Account{
			ID:       8,
			Platform: PlatformDeepseek,
			Type:     AccountTypeAPIKey,
			ProxyID:  &proxyID,
			Proxy:    &Proxy{Protocol: "http", Host: "proxy.internal", Port: 8080},
			Credentials: map[string]any{
				"api_key":  "model-account-key",
				"base_url": "https://api.deepseek.com",
			},
		}
		groupBase := "https://search.example.com"
		groupKey := "search-only-key"
		group := &Group{ID: 36, SearchProviderBaseURL: &groupBase, SearchProviderAPIKey: &groupKey}

		ctx := urlvalidator.WithResolver(context.Background(), func(_ context.Context, _ string) ([]netip.Addr, error) {
			return []netip.Addr{netip.MustParseAddr("93.184.216.34")}, nil
		})
		res, err := svc.ForwardDeepSeekTools(ctx, c, account, group, DeepSeekToolsPathSearch, "", body)
		require.NoError(t, err)
		require.NotNil(t, res)
		require.Equal(t, "https://search.example.com/v1/tools/search", upstream.lastReq.URL.String())
		require.Equal(t, "Bearer search-only-key", upstream.lastReq.Header.Get("Authorization"))
		require.Empty(t, upstream.lastProxyURL, "independent group search provider must NEVER reuse model account proxy")
		require.True(t, HTTPUpstreamPublicHostsOnly(upstream.lastReq.Context()), "must enforce dial-time public hosts only")
		require.True(t, HTTPUpstreamRedirectsDisabled(upstream.lastReq.Context()), "must disable redirects")
	})

	t.Run("rejects private, loopback, metadata, and DNS-failed group search URLs", func(t *testing.T) {
		cases := []struct {
			name string
			url  string
			res  urlvalidator.Resolver
		}{
			{"loopback_ip", "https://127.0.0.1", nil},
			{"private_ip", "https://10.0.0.5", nil},
			{"metadata_ip", "https://169.254.169.254", nil},
			{"localhost", "https://localhost", nil},
			{"dns_resolves_private", "https://rebind.example.com", func(_ context.Context, _ string) ([]netip.Addr, error) {
				return []netip.Addr{netip.MustParseAddr("127.0.0.1")}, nil
			}},
			{"dns_lookup_error", "https://nxdomain.example.com", func(_ context.Context, _ string) ([]netip.Addr, error) {
				return nil, errors.New("no such host")
			}},
		}
		for _, tc := range cases {
			t.Run(tc.name, func(t *testing.T) {
				recorder := httptest.NewRecorder()
				c, _ := gin.CreateTestContext(recorder)
				c.Request = httptest.NewRequest(http.MethodPost, "/v1/tools/search", bytes.NewReader(body))
				upstream := &httpUpstreamRecorder{}
				svc := &OpenAIGatewayService{cfg: &config.Config{}, httpUpstream: upstream}
				account := &Account{
					ID: 8, Platform: PlatformDeepseek, Type: AccountTypeAPIKey,
					Credentials: map[string]any{"api_key": "model-key", "base_url": "https://api.deepseek.com"},
				}
				u := tc.url
				group := &Group{ID: 36, SearchProviderBaseURL: &u}
				ctx := context.Background()
				if tc.res != nil {
					ctx = urlvalidator.WithResolver(ctx, tc.res)
				}
				res, err := svc.ForwardDeepSeekTools(ctx, c, account, group, DeepSeekToolsPathSearch, "", body)
				require.ErrorIs(t, err, errDeepSeekSearchTargetNotAllowed)
				require.Nil(t, res)
				require.Nil(t, upstream.lastReq, "blocked SSRF target must never reach upstream transport")
			})
		}
	})
}

func TestForwardDeepSeekToolsVersionedBaseDoesNotDuplicateV1(t *testing.T) {
	for _, endpoint := range []string{DeepSeekToolsPathSearch, DeepSeekToolsPathFetch} {
		t.Run(endpoint, func(t *testing.T) {
			recorder := httptest.NewRecorder()
			c, _ := gin.CreateTestContext(recorder)
			c.Request = httptest.NewRequest(http.MethodPost, endpoint, nil)
			upstream := &httpUpstreamRecorder{resp: &http.Response{
				StatusCode: http.StatusOK, Header: make(http.Header),
				Body: io.NopCloser(strings.NewReader(`{"results":[],"content":""}`)),
			}}
			svc := &OpenAIGatewayService{cfg: &config.Config{}, httpUpstream: upstream}
			account := &Account{ID: 7, Platform: PlatformDeepseek, Type: AccountTypeAPIKey,
				Credentials: map[string]any{"api_key": "model-key", "base_url": "https://api.deepseek.com/v1/"}}
			_, err := svc.ForwardDeepSeekTools(context.Background(), c, account, nil, endpoint, "", []byte(`{}`))
			require.NoError(t, err)
			require.Equal(t, "https://api.deepseek.com"+endpoint, upstream.lastReq.URL.String())
		})
	}
}

func TestForwardDeepSeekToolsBillsOnly200WithResults(t *testing.T) {
	cases := []struct {
		name, endpoint, response string
		status                   int
		billable                 bool
	}{
		{"search results", DeepSeekToolsPathSearch, `{"results":[{"title":"Result"}]}`, http.StatusOK, true},
		{"empty search", DeepSeekToolsPathSearch, `{"results":[]}`, http.StatusOK, false},
		{"missing results", DeepSeekToolsPathSearch, `{}`, http.StatusOK, false},
		{"invalid results", DeepSeekToolsPathSearch, `{"results":"not an array"}`, http.StatusOK, false},
		{"malformed json", DeepSeekToolsPathSearch, `{"results":[`, http.StatusOK, false},
		{"html response", DeepSeekToolsPathSearch, `<html>error</html>`, http.StatusOK, false},
		{"201 results", DeepSeekToolsPathSearch, `{"results":[{"title":"Result"}]}`, http.StatusCreated, false},
		{"204 search", DeepSeekToolsPathSearch, ``, http.StatusNoContent, false},
		{"fetch content", DeepSeekToolsPathFetch, `{"content":"# Actual page"}`, http.StatusOK, true},
		{"empty fetch", DeepSeekToolsPathFetch, `{"content":""}`, http.StatusOK, false},
		{"whitespace fetch", DeepSeekToolsPathFetch, `{"content":" \n\t "}`, http.StatusOK, false},
		{"missing content", DeepSeekToolsPathFetch, `{"title":"Only a title"}`, http.StatusOK, false},
		{"invalid content", DeepSeekToolsPathFetch, `{"content":{"text":"wrong type"}}`, http.StatusOK, false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			recorder := httptest.NewRecorder()
			c, _ := gin.CreateTestContext(recorder)
			c.Request = httptest.NewRequest(http.MethodPost, tc.endpoint, nil)
			upstream := &httpUpstreamRecorder{resp: &http.Response{
				StatusCode: tc.status, Header: make(http.Header), Body: io.NopCloser(strings.NewReader(tc.response)),
			}}
			svc := &OpenAIGatewayService{cfg: &config.Config{}, httpUpstream: upstream}
			account := &Account{ID: 7, Platform: PlatformDeepseek, Type: AccountTypeAPIKey,
				Credentials: map[string]any{"api_key": "test-key", "base_url": "https://api.deepseek.com"}}
			result, err := svc.ForwardDeepSeekTools(context.Background(), c, account, nil, tc.endpoint, "", []byte(`{}`))
			require.NoError(t, err)
			require.Equal(t, tc.status, recorder.Code)
			require.Equal(t, tc.response, recorder.Body.String())
			if tc.billable {
				require.NotNil(t, result)
				require.Equal(t, 1, result.WebSearchCalls)
				require.True(t, result.FixedToolBilling)
			} else {
				require.Nil(t, result)
			}
		})
	}
}

func TestHasIndependentDeepSeekSearchProvider(t *testing.T) {
	baseURL, credential, blank := "https://api.deepseek.com", "search-only-key", " \t "
	for _, tc := range []struct {
		name  string
		group *Group
		want  bool
	}{
		{"nil", nil, false},
		{"empty", &Group{}, false},
		{"whitespace", &Group{SearchProviderBaseURL: &blank, SearchProviderAPIKey: &blank}, false},
		{"url override", &Group{SearchProviderBaseURL: &baseURL}, true},
		{"key override", &Group{SearchProviderAPIKey: &credential}, true},
		{"both overrides", &Group{SearchProviderBaseURL: &baseURL, SearchProviderAPIKey: &credential}, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			require.Equal(t, tc.want, HasIndependentDeepSeekSearchProvider(tc.group))
		})
	}
}

type deepSeekToolsAccountStateRecorder struct {
	AccountRepository
	tempUnscheduleCalls int
}

func (r *deepSeekToolsAccountStateRecorder) SetTempUnschedulable(context.Context, int64, time.Time, string) error {
	r.tempUnscheduleCalls++
	return nil
}

func TestForwardDeepSeekToolsIndependentProviderErrorsDoNotFailoverOrPunishAccount(t *testing.T) {
	for _, status := range []int{http.StatusUnauthorized, http.StatusTooManyRequests, http.StatusServiceUnavailable} {
		t.Run(http.StatusText(status), func(t *testing.T) {
			recorder := httptest.NewRecorder()
			c, _ := gin.CreateTestContext(recorder)
			c.Request = httptest.NewRequest(http.MethodPost, "/v1/tools/search", nil)
			response := `{"error":{"message":"independent search provider failure"}}`
			upstream := &httpUpstreamRecorder{resp: &http.Response{
				StatusCode: status, Header: make(http.Header), Body: io.NopCloser(strings.NewReader(response)),
			}}
			svc := &OpenAIGatewayService{cfg: &config.Config{}, httpUpstream: upstream}
			account := &Account{ID: 7, Platform: PlatformDeepseek, Type: AccountTypeAPIKey,
				Credentials: map[string]any{"api_key": "model-key", "base_url": "https://api.deepseek.com"}}
			key := "independent-search-key"
			result, err := svc.ForwardDeepSeekTools(context.Background(), c, account,
				&Group{SearchProviderAPIKey: &key}, DeepSeekToolsPathSearch, "", []byte(`{"query":"probe"}`))
			require.NoError(t, err, "changing model accounts cannot fix the independent provider")
			require.Nil(t, result)
			require.Equal(t, status, recorder.Code)
			require.Equal(t, response, recorder.Body.String())
		})
	}

	t.Run("transport error returns 502 without touching model account health", func(t *testing.T) {
		recorder := httptest.NewRecorder()
		c, _ := gin.CreateTestContext(recorder)
		c.Request = httptest.NewRequest(http.MethodPost, "/v1/tools/search", nil)
		upstream := &httpUpstreamRecorder{err: errors.New("dial tcp: connection refused")}
		repo := &deepSeekToolsAccountStateRecorder{}
		svc := &OpenAIGatewayService{cfg: &config.Config{}, httpUpstream: upstream, accountRepo: repo}
		account := &Account{ID: 7, Platform: PlatformDeepseek, Type: AccountTypeAPIKey,
			Credentials: map[string]any{"api_key": "model-key", "base_url": "https://api.deepseek.com"}}
		key := "independent-search-key"
		result, err := svc.ForwardDeepSeekTools(context.Background(), c, account,
			&Group{SearchProviderAPIKey: &key}, DeepSeekToolsPathSearch, "", []byte(`{"query":"probe"}`))
		require.NoError(t, err)
		require.Nil(t, result)
		require.Equal(t, http.StatusBadGateway, recorder.Code)
		require.Contains(t, recorder.Body.String(), "DeepSeek search provider request failed")
		require.NotContains(t, recorder.Body.String(), "connection refused")
		require.Zero(t, repo.tempUnscheduleCalls)
	})
}

func TestForwardDeepSeekToolsFailoverAndProxyFailClosed(t *testing.T) {
	gin.SetMode(gin.TestMode)

	t.Run("400 and 413 pass through without failover even with FailoverOn400", func(t *testing.T) {
		for _, status := range []int{http.StatusBadRequest, http.StatusRequestEntityTooLarge} {
			recorder := httptest.NewRecorder()
			c, _ := gin.CreateTestContext(recorder)
			c.Request = httptest.NewRequest(http.MethodPost, DeepSeekToolsPathSearch, nil)
			upstream := &httpUpstreamRecorder{resp: &http.Response{
				StatusCode: status,
				Header:     http.Header{"Content-Type": []string{"application/json"}},
				Body:       io.NopCloser(strings.NewReader(`{"error":{"message":"bad request"}}`)),
			}}
			svc := &OpenAIGatewayService{
				cfg:          &config.Config{Gateway: config.GatewayConfig{FailoverOn400: true}},
				httpUpstream: upstream,
			}
			account := &Account{ID: 11, Platform: PlatformDeepseek, Type: AccountTypeAPIKey,
				Credentials: map[string]any{"api_key": "ds-test-key", "base_url": "https://api.deepseek.com"}}
			res, err := svc.ForwardDeepSeekTools(context.Background(), c, account, nil, DeepSeekToolsPathSearch, "", []byte(`{"query":"test"}`))
			require.NoError(t, err)
			require.Nil(t, res)
			require.Equal(t, status, recorder.Code)
		}
	})

	t.Run("429 triggers failover preserving Retry-After", func(t *testing.T) {
		recorder := httptest.NewRecorder()
		c, _ := gin.CreateTestContext(recorder)
		c.Request = httptest.NewRequest(http.MethodPost, DeepSeekToolsPathSearch, nil)
		upstream := &httpUpstreamRecorder{resp: &http.Response{
			StatusCode: http.StatusTooManyRequests,
			Header:     http.Header{"Content-Type": []string{"application/json"}, "Retry-After": []string{"7"}},
			Body:       io.NopCloser(strings.NewReader(`{"error":{"message":"QPS 100 exceeded"}}`)),
		}}
		svc := &OpenAIGatewayService{cfg: &config.Config{}, httpUpstream: upstream}
		account := &Account{ID: 12, Platform: PlatformDeepseek, Type: AccountTypeAPIKey,
			Credentials: map[string]any{"api_key": "ds-test-key", "base_url": "https://api.deepseek.com"}}
		res, err := svc.ForwardDeepSeekTools(context.Background(), c, account, nil, DeepSeekToolsPathSearch, "", []byte(`{"query":"burst"}`))
		require.Nil(t, res)
		var failoverErr *UpstreamFailoverError
		require.ErrorAs(t, err, &failoverErr)
		require.Equal(t, http.StatusTooManyRequests, failoverErr.StatusCode)
		require.Equal(t, "7", failoverErr.ResponseHeaders.Get("Retry-After"))
	})

	t.Run("fails closed when account ProxyID is set but Proxy is nil", func(t *testing.T) {
		recorder := httptest.NewRecorder()
		c, _ := gin.CreateTestContext(recorder)
		c.Request = httptest.NewRequest(http.MethodPost, DeepSeekToolsPathSearch, nil)
		upstream := &httpUpstreamRecorder{}
		svc := &OpenAIGatewayService{cfg: &config.Config{}, httpUpstream: upstream}
		proxyID := int64(55)
		account := &Account{
			ID: 13, Platform: PlatformDeepseek, Type: AccountTypeAPIKey, ProxyID: &proxyID,
			Credentials: map[string]any{"api_key": "ds-test-key", "base_url": "https://api.deepseek.com"},
		}
		res, err := svc.ForwardDeepSeekTools(context.Background(), c, account, nil, DeepSeekToolsPathSearch, "", []byte(`{"query":"x"}`))
		require.Error(t, err)
		require.Nil(t, res)
		require.Nil(t, upstream.lastReq)
	})
}
