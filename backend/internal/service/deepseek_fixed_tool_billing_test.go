//go:build unit

package service

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/Wei-Shaw/sub2api/internal/config"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
)

func TestDeepSeekStandaloneToolFeesFollowToolMultiplierPolicy(t *testing.T) {
	gin.SetMode(gin.TestMode)
	for _, endpoint := range []string{DeepSeekToolsPathSearch, DeepSeekToolsPathFetch} {
		for _, independent := range []bool{false, true} {
			for _, userRate := range []float64{0, 0.25, 3} {
				t.Run(fmt.Sprintf("%s/independent=%t/rate=%g", endpoint, independent, userRate), func(t *testing.T) {
					recorder := httptest.NewRecorder()
					c, _ := gin.CreateTestContext(recorder)
					c.Request = httptest.NewRequest(http.MethodPost, endpoint, nil)

					respBody := `{"results":[{"title":"Example","url":"https://example.com"}],"title":"Example","content":"Page body"}`
					upstream := &httpUpstreamRecorder{
						resp: &http.Response{
							StatusCode: http.StatusOK,
							Header:     http.Header{"Content-Type": {"application/json"}, "X-Request-Id": {"synthetic-fixed-tool"}},
							Body:       io.NopCloser(strings.NewReader(respBody)),
						},
					}
					forwarder := &OpenAIGatewayService{cfg: &config.Config{}, httpUpstream: upstream}
					account := &Account{
						ID: 9, Type: AccountTypeAPIKey, Platform: PlatformDeepseek,
						Credentials: map[string]any{"api_key": "synthetic-key", "base_url": "https://api.deepseek.com"},
					}
					result, err := forwarder.ForwardDeepSeekTools(context.Background(), c, account, nil, endpoint, "", []byte(`{"query":"example","url":"https://example.com"}`))
					require.NoError(t, err)
					require.NotNil(t, result)
					require.True(t, result.FixedToolBilling)
					require.Equal(t, 1, result.WebSearchCalls)

					logs := &openAIRecordUsageLogRepoStub{inserted: true}
					settlement := &openAIRecordUsageBillingRepoStub{}
					rates := &openAIUserGroupRateRepoStub{rate: &userRate}
					svc := newOpenAIRecordUsageServiceWithBillingRepoForTest(logs, settlement, &openAIRecordUsageUserRepoStub{}, &openAIRecordUsageSubRepoStub{}, rates)

					price := 5.0
					group := &Group{
						ID: 36, Platform: PlatformDeepseek, RateMultiplier: 2,
						ToolRateIndependent: independent, ToolRateMultiplier: 0.8,
						SearchPricePer1k: &price,
					}
					key := &APIKey{ID: 7, GroupID: &group.ID, Group: group}
					require.NoError(t, svc.RecordUsage(context.Background(), &OpenAIRecordUsageInput{
						Result: result, APIKey: key, User: &User{ID: 8}, Account: account,
						InboundEndpoint: endpoint, UpstreamEndpoint: endpoint,
					}))
					require.Equal(t, 1, settlement.calls)
					require.Equal(t, 1, logs.calls)
					require.Positive(t, rates.calls)

					wantRate := userRate
					if independent {
						wantRate = 0.8
					}
					wantActual := QuantizeUsageBillingAmount(0.005 * wantRate)
					require.InDelta(t, wantActual, settlement.lastCmd.BalanceCost, 1e-12)
					require.InDelta(t, 0.005, logs.lastLog.TotalCost, 1e-12)
					require.InDelta(t, wantActual, logs.lastLog.ActualCost, 1e-12)
					require.InDelta(t, wantRate, logs.lastLog.RateMultiplier, 1e-12)
				})
			}
		}
	}
}

func TestDeepSeekMediaToolRecordUsage_OCR_TTS_ASR(t *testing.T) {
	cases := []struct {
		name           string
		result         *OpenAIForwardResult
		group          *Group
		wantTotalCost  float64
		wantActualCost float64
		wantRate       float64
	}{
		{
			name: "ocr 4 pages default price independent multiplier",
			result: &OpenAIForwardResult{
				RequestID:        "ocr-1",
				Model:            DeepSeekToolsLabelOCR,
				OCRPages:         4,
				FixedToolBilling: true,
			},
			group: &Group{
				ID: 36, Platform: PlatformDeepseek, RateMultiplier: 2.0,
				ToolRateIndependent: true, ToolRateMultiplier: 0.5,
			},
			wantTotalCost:  4 * 0.0015,
			wantActualCost: QuantizeUsageBillingAmount(4 * 0.0015 * 0.5),
			wantRate:       0.5,
		},
		{
			name: "tts 1000 billable chars follows group multiplier when not independent",
			result: &OpenAIForwardResult{
				RequestID:        "tts-1",
				Model:            DeepSeekToolsLabelTTS,
				AudioUsage:       &AudioUsage{Mode: "tts", DurationOrUnits: 1000.0 / 1_000_000.0},
				FixedToolBilling: true,
			},
			group: &Group{
				ID: 36, Platform: PlatformDeepseek, RateMultiplier: 1.5,
				ToolRateIndependent: false, ToolRateMultiplier: 0.5,
			},
			wantTotalCost:  0.3,
			wantActualCost: QuantizeUsageBillingAmount(0.3 * 1.5),
			wantRate:       1.5,
		},
		{
			name: "asr 60 seconds custom rate independent multiplier",
			result: &OpenAIForwardResult{
				RequestID:        "asr-1",
				Model:            DeepSeekToolsLabelASR,
				AudioUsage:       &AudioUsage{Mode: "stt", DurationOrUnits: 60.0 / 3600.0},
				FixedToolBilling: true,
			},
			group: &Group{
				ID: 36, Platform: PlatformDeepseek, RateMultiplier: 2.0,
				ToolRateIndependent:  true,
				ToolRateMultiplier:   1.2,
				AudioSTTPricePerHour: f64PtrTest(1.2),
			},
			wantTotalCost:  1.2 * (60.0 / 3600.0),
			wantActualCost: QuantizeUsageBillingAmount(1.2 * (60.0 / 3600.0) * 1.2),
			wantRate:       1.2,
		},
		{
			name: "ocr explicit zero price bills free",
			result: &OpenAIForwardResult{
				RequestID:        "ocr-free",
				Model:            DeepSeekToolsLabelOCR,
				OCRPages:         10,
				FixedToolBilling: true,
			},
			group: &Group{
				ID: 36, Platform: PlatformDeepseek, RateMultiplier: 2.0,
				OCRPricePer1kPages: f64PtrTest(0),
			},
			wantTotalCost:  0,
			wantActualCost: 0,
			wantRate:       2.0,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			logs := &openAIRecordUsageLogRepoStub{inserted: true}
			settlement := &openAIRecordUsageBillingRepoStub{}
			svc := newOpenAIRecordUsageServiceWithBillingRepoForTest(logs, settlement, &openAIRecordUsageUserRepoStub{}, &openAIRecordUsageSubRepoStub{}, nil)

			key := &APIKey{ID: 7, GroupID: &tc.group.ID, Group: tc.group}
			account := &Account{ID: 9, Type: AccountTypeAPIKey, Platform: PlatformDeepseek}
			require.NoError(t, svc.RecordUsage(context.Background(), &OpenAIRecordUsageInput{
				Result:  tc.result,
				APIKey:  key,
				User:    &User{ID: 8},
				Account: account,
			}))
			require.Equal(t, 1, logs.calls)
			require.InDelta(t, tc.wantTotalCost, logs.lastLog.TotalCost, 1e-12)
			require.InDelta(t, tc.wantActualCost, logs.lastLog.ActualCost, 1e-12)
			require.InDelta(t, tc.wantRate, logs.lastLog.RateMultiplier, 1e-12)
			if tc.wantActualCost > 0 {
				require.Equal(t, 1, settlement.calls)
				require.InDelta(t, tc.wantActualCost, settlement.lastCmd.BalanceCost, 1e-12)
			}
		})
	}
}

func TestInflightEstimator_DeepSeekToolsRespectToolMultiplier(t *testing.T) {
	billing := NewBillingService(&config.Config{}, nil)
	svc := &OpenAIGatewayService{cfg: &config.Config{}, billingService: billing}
	groupID := int64(36)
	group := &Group{
		ID:                  groupID,
		Platform:            PlatformDeepseek,
		RateMultiplier:      3.0,
		ToolRateIndependent: true,
		ToolRateMultiplier:  0.5,
	}
	key := &APIKey{ID: 1, GroupID: &groupID, Group: group, User: &User{ID: 8}}

	// Search: official $0.005 * 0.5 = $0.0025 (independent multiplier, ignoring 3.0)
	cost, ok := svc.EstimateInflightReservation(context.Background(), key, InflightEstimateRequest{
		Model:       DeepSeekToolsLabelSearch,
		Kind:        InflightEstimatePerRequest,
		SearchCalls: 1,
	})
	require.True(t, ok)
	require.InDelta(t, 0.0025, cost, 1e-12)

	// OCR: 10 pages * $0.0015 * 0.5 = $0.0075
	cost, ok = svc.EstimateInflightReservation(context.Background(), key, InflightEstimateRequest{
		Model: DeepSeekToolsLabelOCR,
		Kind:  InflightEstimatePerRequest,
		Units: 10,
	})
	require.True(t, ok)
	require.InDelta(t, 0.0075, cost, 1e-12)

	// ASR: 120s/3600 * $0.78 * 0.5 = $0.013
	cost, ok = svc.EstimateInflightReservation(context.Background(), key, InflightEstimateRequest{
		Model:      DeepSeekToolsLabelASR,
		Kind:       InflightEstimateAudio,
		AudioMode:  "stt",
		AudioUnits: 120.0 / 3600.0,
	})
	require.True(t, ok)
	require.InDelta(t, (120.0/3600.0)*0.78*0.5, cost, 1e-12)

	// Explicit free fetch -> cost 0
	group.FetchPricePer1k = f64PtrTest(0)
	cost, ok = svc.EstimateInflightReservation(context.Background(), key, InflightEstimateRequest{
		Model:       DeepSeekToolsLabelFetch,
		Kind:        InflightEstimatePerRequest,
		SearchCalls: 1,
	})
	require.True(t, ok)
	require.Zero(t, cost)
}
