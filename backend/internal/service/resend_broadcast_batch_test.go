//go:build unit

package service

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	infraerrors "github.com/Wei-Shaw/sub2api/internal/pkg/errors"
	"github.com/stretchr/testify/require"
)

type marketingUnsubRepoStub struct {
	mu     sync.Mutex
	emails map[string]string
}

func newMarketingUnsubRepoStub(initial ...string) *marketingUnsubRepoStub {
	m := make(map[string]string, len(initial))
	for _, e := range initial {
		m[strings.ToLower(strings.TrimSpace(e))] = "seed"
	}
	return &marketingUnsubRepoStub{emails: m}
}

func (r *marketingUnsubRepoStub) ListUnsubscribedEmails(_ context.Context) (map[string]struct{}, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	out := make(map[string]struct{}, len(r.emails))
	for e := range r.emails {
		out[e] = struct{}{}
	}
	return out, nil
}

func (r *marketingUnsubRepoStub) Unsubscribe(_ context.Context, email, reason string) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.emails[strings.ToLower(strings.TrimSpace(email))] = reason
	return nil
}

func (r *marketingUnsubRepoStub) Count(_ context.Context) (int64, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	return int64(len(r.emails)), nil
}

func TestDirectBatch_UnsubscribeTokenAndPersistence(t *testing.T) {
	ctx := context.Background()
	unsubRepo := newMarketingUnsubRepoStub()
	svc := newTestBroadcastService(t, map[string]string{
		SettingKeyResendAPIKey:               "re_test_12345",
		SettingKeyResendBroadcastFromEmail:   "news@openmo.dev",
		SettingKeyFrontendURL:                "https://openmo.dev",
		SettingKeyBroadcastUnsubscribeSecret: "0123456789abcdef0123456789abcdef",
	}, nil, nil, nil)
	svc.SetUnsubscribeRepository(unsubRepo)

	token := signMarketingUnsubscribeToken("0123456789abcdef0123456789abcdef", "Alice@Example.com")

	verified, err := svc.VerifyMarketingUnsubscribeToken(ctx, token)
	require.NoError(t, err)
	require.Equal(t, "alice@example.com", verified)

	// Tampered signature must fail.
	_, err = svc.VerifyMarketingUnsubscribeToken(ctx, token+"deadbeef")
	require.Error(t, err)

	// Opt-out persists and updates GetConfig count.
	unsubEmail, err := svc.UnsubscribeMarketingEmail(ctx, token, "rfc8058_one_click")
	require.NoError(t, err)
	require.Equal(t, "alice@example.com", unsubEmail)

	cfg, err := svc.GetConfig(ctx)
	require.NoError(t, err)
	require.Equal(t, int64(1), cfg.MarketingUnsubscribedCount)
}

func TestDirectBatch_PreviewAndSendAcrossBatches(t *testing.T) {
	ctx := context.Background()

	type capturedBatchEmail struct {
		From    string            `json:"from"`
		To      []string          `json:"to"`
		Subject string            `json:"subject"`
		HTML    string            `json:"html"`
		Headers map[string]string `json:"headers"`
	}

	var mu sync.Mutex
	var batchSizes []int
	var captured []capturedBatchEmail
	var nonBatchPaths []string

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/emails/batch" {
			mu.Lock()
			nonBatchPaths = append(nonBatchPaths, r.Method+" "+r.URL.Path)
			mu.Unlock()
			w.WriteHeader(http.StatusNotFound)
			return
		}
		var payload []capturedBatchEmail
		require.NoError(t, json.NewDecoder(r.Body).Decode(&payload))

		mu.Lock()
		batchSizes = append(batchSizes, len(payload))
		captured = append(captured, payload...)
		mu.Unlock()

		data := make([]map[string]string, len(payload))
		for i := range payload {
			data[i] = map[string]string{"id": fmt.Sprintf("em_%d", i+1)}
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{"data": data})
	}))
	defer srv.Close()

	// Build 107 users: 105 eligible + 1 opted-out + 1 invalid email.
	users := make([]User, 0, 107)
	for i := 1; i <= 105; i++ {
		users = append(users, User{
			ID:       int64(i),
			Email:    fmt.Sprintf("user%03d@example.com", i),
			Username: fmt.Sprintf("Dev%03d", i),
			Status:   StatusActive,
			Balance:  10,
		})
	}
	users = append(users,
		User{ID: 200, Email: "optedout@example.com", Username: "Opted", Status: StatusActive, Balance: 10},
		User{ID: 201, Email: "not-an-email", Username: "Broken", Status: StatusActive, Balance: 10},
	)

	unsubRepo := newMarketingUnsubRepoStub("optedout@example.com")
	svc := newTestBroadcastService(t, map[string]string{
		SettingKeyResendAPIKey:               "re_test_12345",
		SettingKeyResendBroadcastFromEmail:   "updates@mail.openmo.dev",
		SettingKeyResendBroadcastFromName:    "OpenMo",
		SettingKeyResendBroadcastReplyTo:     "support@openmo.dev",
		SettingKeyFrontendURL:                "https://openmo.dev",
		SettingKeyBroadcastUnsubscribeSecret: "secret-key-for-unit-tests",
	}, users, nil, srv)
	svc.SetUnsubscribeRepository(unsubRepo)

	preview, err := svc.PreviewDirectBatch(ctx, &DirectBatchPreviewRequest{
		AudienceFilter: BroadcastAudienceAllActive,
		Limit:          5000,
	})
	require.NoError(t, err)
	require.Equal(t, 105, preview.TotalMatched)
	require.Equal(t, 105, preview.EligibleRecipients)
	require.Equal(t, 1, preview.SkippedUnsubscribed)
	require.Equal(t, 1, preview.SkippedInvalid)
	require.Equal(t, 2, preview.BatchCount)
	require.Equal(t, ResendMaxBatchSize, preview.BatchSize)
	require.Equal(t, int64(1), preview.UnsubscribedTotal)
	require.Len(t, preview.SampleEmails, 5)

	job, err := svc.StartDirectBatchJob(ctx, &DirectBatchSendRequest{
		Name:           "Christmas 2026 Direct Batch",
		AudienceFilter: BroadcastAudienceAllActive,
		Subject:        "Merry Christmas from OpenMo",
		HTML:           "<p>Hello {{{FIRST_NAME|Developer}}}!</p><p><a href=\"{{{RESEND_UNSUBSCRIBE_URL}}}\">Unsubscribe</a></p>",
	})
	require.NoError(t, err)
	require.NotEmpty(t, job.JobID)
	require.Equal(t, 105, job.TotalMatched)
	require.Equal(t, 2, job.BatchesTotal)

	// Poll until completion.
	var finalJob *DirectBatchJob
	require.Eventually(t, func() bool {
		j, getErr := svc.GetDirectBatchJob(job.JobID)
		if getErr != nil {
			return false
		}
		finalJob = j
		return j.Status != SyncJobStatusRunning
	}, 5*time.Second, 20*time.Millisecond)

	require.Equal(t, SyncJobStatusCompleted, finalJob.Status)
	require.Equal(t, 105, finalJob.Processed)
	require.Equal(t, 105, finalJob.Sent)
	require.Equal(t, 0, finalJob.Failed)
	require.Equal(t, 1, finalJob.SkippedUnsubscribed)
	require.Equal(t, 1, finalJob.SkippedInvalid)
	require.Equal(t, 2, finalJob.BatchesCompleted)
	require.Empty(t, finalJob.Errors)

	mu.Lock()
	defer mu.Unlock()
	require.Empty(t, nonBatchPaths, "direct batch must never call /contacts or /broadcasts")
	require.Equal(t, []int{100, 5}, batchSizes)
	require.Len(t, captured, 105)

	first := captured[0]
	require.Equal(t, []string{"user001@example.com"}, first.To)
	require.Contains(t, first.HTML, "Hello Dev001!")
	require.Contains(t, first.HTML, "https://openmo.dev/api/v1/settings/marketing-unsubscribe?token=")
	require.Equal(t, "List-Unsubscribe=One-Click", first.Headers["List-Unsubscribe-Post"])
	require.True(t, strings.HasPrefix(first.Headers["List-Unsubscribe"], "<https://openmo.dev/api/v1/settings/marketing-unsubscribe?token="))
	require.True(t, strings.HasSuffix(first.Headers["List-Unsubscribe"], ">"))

	latest := svc.GetLatestDirectBatchJob()
	require.NotNil(t, latest)
	require.Equal(t, job.JobID, latest.JobID)
	require.Len(t, svc.ListDirectBatchJobs(), 1)
}

func TestDirectBatch_CancelAndConcurrentConflict(t *testing.T) {
	ctx := context.Background()

	blockFirstBatch := make(chan struct{})
	firstBatchEntered := make(chan struct{})

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		select {
		case <-firstBatchEntered:
		default:
			close(firstBatchEntered)
		}
		select {
		case <-blockFirstBatch:
		case <-r.Context().Done():
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{"data": []map[string]string{{"id": "em_1"}}})
	}))
	defer srv.Close()

	users := make([]User, 0, 120)
	for i := 1; i <= 120; i++ {
		users = append(users, User{
			ID:     int64(i),
			Email:  fmt.Sprintf("c%03d@example.com", i),
			Status: StatusActive,
		})
	}

	svc := newTestBroadcastService(t, map[string]string{
		SettingKeyResendAPIKey:             "re_test_12345",
		SettingKeyResendBroadcastFromEmail: "updates@mail.openmo.dev",
		SettingKeyFrontendURL:              "https://openmo.dev",
	}, users, nil, srv)

	job, err := svc.StartDirectBatchJob(ctx, &DirectBatchSendRequest{
		AudienceFilter: BroadcastAudienceAllActive,
		Subject:        "Test Cancel",
		HTML:           "<p>Body</p>",
	})
	require.NoError(t, err)

	<-firstBatchEntered

	// Starting a second concurrent direct batch must return 409 Conflict.
	_, err = svc.StartDirectBatchJob(ctx, &DirectBatchSendRequest{
		AudienceFilter: BroadcastAudienceAllActive,
		Subject:        "Second",
		HTML:           "<p>Body</p>",
	})
	require.Error(t, err)
	var appErr *infraerrors.ApplicationError
	require.ErrorAs(t, err, &appErr)
	require.Equal(t, http.StatusConflict, int(appErr.Code))

	cancelled, err := svc.CancelDirectBatchJob(job.JobID)
	require.NoError(t, err)
	require.Equal(t, SyncJobStatusCancelled, cancelled.Status)
	close(blockFirstBatch)

	require.Eventually(t, func() bool {
		j, err := svc.GetDirectBatchJob(job.JobID)
		return err == nil && j.Status == SyncJobStatusCancelled && j.FinishedAt != ""
	}, 3*time.Second, 20*time.Millisecond)
}
