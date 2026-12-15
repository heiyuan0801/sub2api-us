//go:build unit

package service

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	infraerrors "github.com/Wei-Shaw/sub2api/internal/pkg/errors"
	"github.com/Wei-Shaw/sub2api/internal/pkg/pagination"
	"github.com/stretchr/testify/require"
)

type broadcastUserRepoStub struct {
	UserRepository
	users []User
}

func (r *broadcastUserRepoStub) ListWithFilters(_ context.Context, params pagination.PaginationParams, filters UserListFilters) ([]User, *pagination.PaginationResult, error) {
	filtered := make([]User, 0, len(r.users))
	for _, u := range r.users {
		if !filters.IncludeDeleted && u.DeletedAt != nil {
			continue
		}
		if filters.Status != "" && u.Status != filters.Status {
			continue
		}
		uCopy := u
		if filters.IncludeSubscriptions != nil && !*filters.IncludeSubscriptions {
			uCopy.Subscriptions = nil
		}
		filtered = append(filtered, uCopy)
	}
	total := int64(len(filtered))
	limit := params.Limit()
	offset := params.Offset()
	pages := int((total + int64(limit) - 1) / int64(limit))
	if pages == 0 {
		pages = 1
	}
	if offset >= len(filtered) {
		return []User{}, &pagination.PaginationResult{
			Total:    total,
			Page:     params.Page,
			PageSize: limit,
			Pages:    pages,
		}, nil
	}
	end := offset + limit
	if end > len(filtered) {
		end = len(filtered)
	}
	return filtered[offset:end], &pagination.PaginationResult{
		Total:    total,
		Page:     params.Page,
		PageSize: limit,
		Pages:    pages,
	}, nil
}

type broadcastUserSubRepoStub struct {
	UserSubscriptionRepository
	byGroup map[int64][]UserSubscription
}

func (r *broadcastUserSubRepoStub) ListByGroupID(_ context.Context, groupID int64, params pagination.PaginationParams) ([]UserSubscription, *pagination.PaginationResult, error) {
	items := r.byGroup[groupID]
	total := int64(len(items))
	limit := params.Limit()
	offset := params.Offset()
	pages := int((total + int64(limit) - 1) / int64(limit))
	if pages == 0 {
		pages = 1
	}
	if offset >= len(items) {
		return []UserSubscription{}, &pagination.PaginationResult{
			Total:    total,
			Page:     params.Page,
			PageSize: limit,
			Pages:    pages,
		}, nil
	}
	end := offset + limit
	if end > len(items) {
		end = len(items)
	}
	return items[offset:end], &pagination.PaginationResult{
		Total:    total,
		Page:     params.Page,
		PageSize: limit,
		Pages:    pages,
	}, nil
}

func newTestBroadcastService(
	t *testing.T,
	settings map[string]string,
	users []User,
	subsByGroup map[int64][]UserSubscription,
	srv *httptest.Server,
) *ResendBroadcastService {
	t.Helper()
	settingRepo := &resendSettingRepoStub{values: settings}
	userRepo := &broadcastUserRepoStub{users: users}
	var subRepo UserSubscriptionRepository
	if subsByGroup != nil {
		subRepo = &broadcastUserSubRepoStub{byGroup: subsByGroup}
	}
	svc := NewResendBroadcastService(settingRepo, userRepo, subRepo)
	svc.SetRateControlForTesting(0, 3, func(context.Context, time.Duration) error { return nil }, func() time.Time {
		return time.Date(2026, 6, 1, 12, 0, 0, 0, time.UTC)
	})
	if srv != nil {
		require.NoError(t, svc.SetResendHTTPClientAndBaseURL(srv.Client(), srv.URL))
	}
	return svc
}

func TestResendBroadcastService_GetConfigFallbackAndSubdomainIsolation(t *testing.T) {
	ctx := context.Background()

	// 1. Dedicated broadcast sender configured and distinct from transactional sender
	svc := newTestBroadcastService(t, map[string]string{
		SettingKeyEmailProvider:            EmailProviderResend,
		SettingKeyResendAPIKey:             "re_full_access_key",
		SettingKeyResendFromEmail:          "noreply@mail.example.com",
		SettingKeyResendFromName:           "Sub2API Mail",
		SettingKeyResendReplyTo:            "support@example.com",
		SettingKeyResendBroadcastFromEmail: "news@news.example.com",
		SettingKeyResendBroadcastFromName:  "Sub2API Updates",
		SettingKeyResendBroadcastReplyTo:   "marketing@example.com",
		SettingKeySiteName:                 "Sub2API",
	}, nil, nil, nil)

	cfg, err := svc.GetConfig(ctx)
	require.NoError(t, err)
	require.True(t, cfg.ResendConfigured)
	require.Equal(t, EmailProviderResend, cfg.EmailProvider)
	require.Equal(t, "news@news.example.com", cfg.BroadcastFromEmail)
	require.Equal(t, "Sub2API Updates", cfg.BroadcastFromName)
	require.Equal(t, "marketing@example.com", cfg.BroadcastReplyTo)
	require.True(t, cfg.UsingDedicatedBroadcastFrom)
	require.Equal(t, "noreply@mail.example.com", cfg.TransactionalFromEmail)

	// 2. Empty broadcast settings fall back to transactional Resend settings -> SiteName
	svcFallback := newTestBroadcastService(t, map[string]string{
		SettingKeyEmailProvider:   EmailProviderSMTP,
		SettingKeyResendAPIKey:    "re_full_access_key",
		SettingKeyResendFromEmail: "noreply@mail.example.com",
		SettingKeyResendReplyTo:   "support@example.com",
		SettingKeySiteName:        "Sub2API US",
	}, nil, nil, nil)

	cfg, err = svcFallback.GetConfig(ctx)
	require.NoError(t, err)
	require.True(t, cfg.ResendConfigured)
	require.Equal(t, EmailProviderSMTP, cfg.EmailProvider)
	require.Equal(t, "noreply@mail.example.com", cfg.BroadcastFromEmail)
	require.Equal(t, "Sub2API US", cfg.BroadcastFromName)
	require.Equal(t, "support@example.com", cfg.BroadcastReplyTo)
	require.False(t, cfg.UsingDedicatedBroadcastFrom)

	// 3. Same email as transactional (case-insensitive) -> UsingDedicatedBroadcastFrom = false
	svcSame := newTestBroadcastService(t, map[string]string{
		SettingKeyResendAPIKey:             "re_key",
		SettingKeyResendFromEmail:          "noreply@mail.example.com",
		SettingKeyResendBroadcastFromEmail: "NoReply@mail.example.com",
	}, nil, nil, nil)
	cfg, err = svcSame.GetConfig(ctx)
	require.NoError(t, err)
	require.False(t, cfg.UsingDedicatedBroadcastFrom)
}

func TestResendBroadcastService_SegmentsCRUDAndPermissionErrors(t *testing.T) {
	ctx := context.Background()
	secretKey := "re_secret_segments_key_999"

	var (
		mu              sync.Mutex
		mode            = "ok"
		createdSegNames []string
		deletedSegIDs   []string
	)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		require.Equal(t, "Bearer "+secretKey, r.Header.Get("Authorization"))
		w.Header().Set("Content-Type", "application/json")

		mu.Lock()
		curMode := mode
		mu.Unlock()

		switch curMode {
		case "sending_only":
			w.WriteHeader(http.StatusUnauthorized)
			_, _ = w.Write([]byte(`{"statusCode":401,"name":"restricted_api_key","message":"This API key is restricted to only send emails"}`))
			return
		case "forbidden_leak":
			w.WriteHeader(http.StatusForbidden)
			_, _ = w.Write([]byte(`{"message":"Access denied for ` + secretKey + `"}`))
			return
		case "invalid_key_leak":
			w.WriteHeader(http.StatusUnauthorized)
			_, _ = w.Write([]byte(`{"statusCode":401,"name":"validation_error","message":"API key is invalid (` + secretKey + `)"}`))
			return
		case "server_error_leak":
			w.WriteHeader(http.StatusInternalServerError)
			_, _ = w.Write([]byte(`{"message":"upstream boom with ` + secretKey + `"}`))
			return
		}

		switch {
		case r.Method == http.MethodGet && r.URL.Path == "/segments":
			_, _ = w.Write([]byte(`{"object":"list","data":[{"id":"seg_1","name":"All Users","created_at":"2026-01-01T00:00:00Z"}],"has_more":false}`))
		case r.Method == http.MethodPost && r.URL.Path == "/segments":
			var body map[string]string
			require.NoError(t, json.NewDecoder(r.Body).Decode(&body))
			mu.Lock()
			createdSegNames = append(createdSegNames, body["name"])
			mu.Unlock()
			w.WriteHeader(http.StatusCreated)
			_, _ = w.Write([]byte(`{"id":"seg_2","name":"` + body["name"] + `","object":"segment"}`))
		case r.Method == http.MethodDelete && strings.HasPrefix(r.URL.Path, "/segments/"):
			id := strings.TrimPrefix(r.URL.Path, "/segments/")
			mu.Lock()
			deletedSegIDs = append(deletedSegIDs, id)
			mu.Unlock()
			_, _ = w.Write([]byte(`{"id":"` + id + `","object":"segment","deleted":true}`))
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer srv.Close()

	svc := newTestBroadcastService(t, map[string]string{
		SettingKeyResendAPIKey: secretKey,
	}, nil, nil, srv)

	// List
	list, err := svc.ListSegments(ctx)
	require.NoError(t, err)
	require.Len(t, list.Items, 1)
	require.Equal(t, "seg_1", list.Items[0].ID)
	require.Equal(t, "All Users", list.Items[0].Name)

	// Create
	created, err := svc.CreateSegment(ctx, "  VIP Customers  ")
	require.NoError(t, err)
	require.Equal(t, "seg_2", created.ID)
	require.Equal(t, "VIP Customers", created.Name)
	require.Equal(t, []string{"VIP Customers"}, createdSegNames)

	// Validation
	_, err = svc.CreateSegment(ctx, "   ")
	require.True(t, infraerrors.IsBadRequest(err))
	_, err = svc.CreateSegment(ctx, "Line1\r\nLine2")
	require.True(t, infraerrors.IsBadRequest(err))

	// Delete
	del, err := svc.DeleteSegment(ctx, "seg_2")
	require.NoError(t, err)
	require.True(t, del.Deleted)
	require.Equal(t, []string{"seg_2"}, deletedSegIDs)

	// Unsafe ID rejected
	_, err = svc.DeleteSegment(ctx, "../contacts")
	require.True(t, infraerrors.IsBadRequest(err))

	// Sending-only 401 -> RESEND_FULL_ACCESS_KEY_REQUIRED (403)
	mu.Lock()
	mode = "sending_only"
	mu.Unlock()
	_, err = svc.ListSegments(ctx)
	require.Error(t, err)
	require.Equal(t, "RESEND_FULL_ACCESS_KEY_REQUIRED", infraerrors.Reason(err))
	require.True(t, infraerrors.IsForbidden(err))

	// 403 -> RESEND_FULL_ACCESS_KEY_REQUIRED and no secret leak
	mu.Lock()
	mode = "forbidden_leak"
	mu.Unlock()
	_, err = svc.ListSegments(ctx)
	require.Error(t, err)
	require.Equal(t, "RESEND_FULL_ACCESS_KEY_REQUIRED", infraerrors.Reason(err))
	require.NotContains(t, err.Error(), secretKey)

	// Upstream Resend 401 (invalid API key) -> HTTP 400 RESEND_AUTH_FAILED (never 401) and redacts key
	mu.Lock()
	mode = "invalid_key_leak"
	mu.Unlock()
	_, err = svc.ListSegments(ctx)
	require.Error(t, err)
	require.Equal(t, "RESEND_AUTH_FAILED", infraerrors.Reason(err))
	require.True(t, infraerrors.IsBadRequest(err))
	require.False(t, infraerrors.IsUnauthorized(err))
	require.NotContains(t, err.Error(), secretKey)
	require.Contains(t, err.Error(), "[REDACTED]")

	// 500 error redacts API key
	mu.Lock()
	mode = "server_error_leak"
	mu.Unlock()
	_, err = svc.ListSegments(ctx)
	require.Error(t, err)
	require.NotContains(t, err.Error(), secretKey)
	require.Contains(t, err.Error(), "[REDACTED]")
}

func TestResendBroadcastService_PreviewSyncFiltersAndFreeTierLimit(t *testing.T) {
	ctx := context.Background()
	now := time.Date(2026, 6, 1, 12, 0, 0, 0, time.UTC)
	deletedAt := now.Add(-2 * time.Hour)

	users := []User{
		{ID: 1, Email: "Alice@Example.com", Username: "alice", Status: StatusActive, Balance: 15.0, AllowedGroups: []int64{10}, CreatedAt: now.AddDate(0, -6, 0), UpdatedAt: now.Add(-48 * time.Hour)},
		{ID: 2, Email: "alice@example.com", Username: "alice_dup", Status: StatusActive, Balance: 5.0, CreatedAt: now.Add(-24 * time.Hour), UpdatedAt: now.Add(-24 * time.Hour)},
		{ID: 3, Email: "bob@example.com", Username: "bob", Status: StatusActive, Balance: 0, Subscriptions: []UserSubscription{{UserID: 3, GroupID: 10, Status: SubscriptionStatusActive, ExpiresAt: now.Add(24 * time.Hour)}}, CreatedAt: now.AddDate(0, -3, 0), UpdatedAt: now.AddDate(0, -3, 0)},
		{ID: 4, Email: "expiredsub@example.com", Username: "exp", Status: StatusActive, Balance: 0, Subscriptions: []UserSubscription{{UserID: 4, GroupID: 10, Status: SubscriptionStatusActive, ExpiresAt: now.Add(-1 * time.Hour)}}, CreatedAt: now.AddDate(0, -3, 0), UpdatedAt: now.AddDate(0, -3, 0)},
		{ID: 5, Email: "subrepo@example.com", Username: "subrepo", Status: StatusActive, Balance: 0, CreatedAt: now.AddDate(0, -3, 0), UpdatedAt: now.AddDate(0, -3, 0)},
		{ID: 6, Email: "not-an-email", Username: "bad", Status: StatusActive, Balance: 99, CreatedAt: now, UpdatedAt: now},
		{ID: 7, Email: "disabled@example.com", Username: "disabled", Status: StatusDisabled, Balance: 50, CreatedAt: now, UpdatedAt: now},
		{ID: 8, Email: "deleted@example.com", Username: "deleted", Status: StatusActive, Balance: 50, DeletedAt: &deletedAt, CreatedAt: now, UpdatedAt: now},
	}
	subsByGroup := map[int64][]UserSubscription{
		10: {
			{UserID: 5, GroupID: 10, Status: SubscriptionStatusActive, ExpiresAt: now.Add(48 * time.Hour)},
		},
	}

	svc := newTestBroadcastService(t, map[string]string{SettingKeyResendAPIKey: "re_key"}, users, subsByGroup, nil)

	// all_active: IDs 1 (2 deduped), 3, 4, 5 -> 4 unique valid emails
	prev, err := svc.PreviewSync(ctx, &SyncContactsPreviewRequest{AudienceFilter: BroadcastAudienceAllActive})
	require.NoError(t, err)
	require.Equal(t, 4, prev.TotalMatched)
	require.Equal(t, ResendFreeTierContactLimit, prev.FreeTierLimit)
	require.False(t, prev.ExceedsFreeTier)
	require.Len(t, prev.SampleEmails, 4)
	require.Equal(t, "al***@example.com", prev.SampleEmails[0])

	// positive_balance: only ID 1 (ID 2 is deduped duplicate, ID 6 invalid, ID 7 disabled, ID 8 deleted)
	prev, err = svc.PreviewSync(ctx, &SyncContactsPreviewRequest{AudienceFilter: BroadcastAudiencePositiveBalance})
	require.NoError(t, err)
	require.Equal(t, 1, prev.TotalMatched)

	// group=10: ID 1 (AllowedGroups), ID 3 (active subscription), ID 5 (userSubRepo); excludes ID 4 (expired)
	prev, err = svc.PreviewSync(ctx, &SyncContactsPreviewRequest{AudienceFilter: BroadcastAudienceGroup, GroupID: 10})
	require.NoError(t, err)
	require.Equal(t, 3, prev.TotalMatched)

	// recent_active (7 days): ID 1 (updated 48h ago; ID 2 deduped)
	prev, err = svc.PreviewSync(ctx, &SyncContactsPreviewRequest{AudienceFilter: BroadcastAudienceRecentActive, Days: 7})
	require.NoError(t, err)
	require.Equal(t, 1, prev.TotalMatched)

	// Validation
	_, err = svc.PreviewSync(ctx, &SyncContactsPreviewRequest{AudienceFilter: BroadcastAudienceGroup, GroupID: 0})
	require.True(t, infraerrors.IsBadRequest(err))
	_, err = svc.PreviewSync(ctx, &SyncContactsPreviewRequest{AudienceFilter: "unknown"})
	require.True(t, infraerrors.IsBadRequest(err))

	// Exceeds free tier (> 1000)
	manyUsers := make([]User, 0, 1005)
	for i := 1; i <= 1005; i++ {
		manyUsers = append(manyUsers, User{
			ID:     int64(i),
			Email:  fmt.Sprintf("user%d@example.com", i),
			Status: StatusActive,
		})
	}
	svcMany := newTestBroadcastService(t, map[string]string{SettingKeyResendAPIKey: "re_key"}, manyUsers, nil, nil)
	prev, err = svcMany.PreviewSync(ctx, &SyncContactsPreviewRequest{AudienceFilter: BroadcastAudienceAllActive})
	require.NoError(t, err)
	require.Equal(t, 1005, prev.TotalMatched)
	require.True(t, prev.ExceedsFreeTier)
	require.Len(t, prev.SampleEmails, 5)
}

func TestResendBroadcastService_SyncContactsPreservesUnsubscribedAndRetries429(t *testing.T) {
	ctx := context.Background()
	secretKey := "re_sync_secret_key_777"

	var (
		mu              sync.Mutex
		createdPayloads []map[string]any
		patchedPaths    []string
		addedSegPaths   []string
		rateLimitHits   int
		sleepDurations  []time.Duration
	)

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		require.Equal(t, "Bearer "+secretKey, r.Header.Get("Authorization"))
		w.Header().Set("Content-Type", "application/json")

		switch {
		case r.Method == http.MethodGet && r.URL.Path == "/segments/seg_target":
			_, _ = w.Write([]byte(`{"id":"seg_target","name":"Target Segment","object":"segment"}`))

		case r.Method == http.MethodGet && r.URL.Path == "/contacts":
			// Existing contacts:
			// - unsub@example.com has unsubscribed=true -> MUST NEVER be overwritten!
			// - existing@example.com has unsubscribed=false -> link to segment
			// - already@example.com is already in seg_target -> no redundant link call
			_, _ = w.Write([]byte(`{
				"object":"list",
				"has_more":false,
				"data":[
					{"id":"ct_unsub","email":"unsub@example.com","first_name":"OptedOut","unsubscribed":true},
					{"id":"ct_exist","email":"existing@example.com","first_name":"Exist","unsubscribed":false},
					{"id":"ct_already","email":"already@example.com","first_name":"Already","unsubscribed":false}
				]
			}`))

		case r.Method == http.MethodGet && r.URL.Path == "/segments/seg_target/contacts":
			_, _ = w.Write([]byte(`{
				"object":"list",
				"has_more":false,
				"data":[
					{"id":"ct_already","email":"already@example.com","unsubscribed":false}
				]
			}`))

		case r.Method == http.MethodPatch:
			mu.Lock()
			patchedPaths = append(patchedPaths, r.URL.Path)
			mu.Unlock()
			t.Errorf("unexpected PATCH request to %s — sync must never overwrite unsubscribed contacts", r.URL.Path)
			w.WriteHeader(http.StatusInternalServerError)

		case r.Method == http.MethodPost && r.URL.Path == "/contacts":
			var body map[string]any
			require.NoError(t, json.NewDecoder(r.Body).Decode(&body))
			if body["email"] == "unsub@example.com" {
				t.Errorf("CRITICAL: POST /contacts called for already-unsubscribed contact!")
			}
			// Simulate transient 429 on first create attempt for newuser@example.com
			mu.Lock()
			if body["email"] == "newuser@example.com" && rateLimitHits == 0 {
				rateLimitHits++
				mu.Unlock()
				w.Header().Set("Retry-After", "1")
				w.WriteHeader(http.StatusTooManyRequests)
				_, _ = w.Write([]byte(`{"message":"Too many requests"}`))
				return
			}
			if body["email"] == "fail@example.com" {
				mu.Unlock()
				w.WriteHeader(http.StatusUnprocessableEntity)
				_, _ = w.Write([]byte(`{"message":"bad contact for ` + secretKey + `"}`))
				return
			}
			createdPayloads = append(createdPayloads, body)
			mu.Unlock()
			w.WriteHeader(http.StatusCreated)
			_, _ = w.Write([]byte(`{"object":"contact","id":"ct_new_1"}`))

		case r.Method == http.MethodPost && strings.HasPrefix(r.URL.Path, "/contacts/") && strings.Contains(r.URL.Path, "/segments/"):
			mu.Lock()
			addedSegPaths = append(addedSegPaths, r.URL.Path)
			mu.Unlock()
			_, _ = w.Write([]byte(`{"object":"segment","id":"seg_target"}`))

		default:
			t.Errorf("unexpected Resend request: %s %s", r.Method, r.URL.Path)
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer srv.Close()

	users := []User{
		{ID: 1, Email: "unsub@example.com", Username: "OptedOut", Status: StatusActive},
		{ID: 2, Email: "existing@example.com", Username: "Existing User", Status: StatusActive},
		{ID: 3, Email: "already@example.com", Username: "AlreadyInSeg", Status: StatusActive},
		{ID: 4, Email: "NewUser@Example.com", Username: "Jane Doe", Status: StatusActive},
		{ID: 5, Email: "newuser@example.com", Username: "Jane Duplicate", Status: StatusActive}, // deduplicated
		{ID: 6, Email: "not-valid-email", Username: "Bad", Status: StatusActive},              // skipped_invalid
		{ID: 7, Email: "fail@example.com", Username: "fail@example.com", Status: StatusActive},
	}

	svc := newTestBroadcastService(t, map[string]string{
		SettingKeyResendAPIKey: secretKey,
	}, users, nil, srv)
	svc.SetRateControlForTesting(0, 3, func(_ context.Context, d time.Duration) error {
		mu.Lock()
		sleepDurations = append(sleepDurations, d)
		mu.Unlock()
		return nil
	}, nil)

	res, err := svc.SyncContactsToSegment(ctx, &SyncContactsRequest{
		SegmentID:      "seg_target",
		AudienceFilter: BroadcastAudienceAllActive,
	})
	require.NoError(t, err)
	require.Equal(t, "seg_target", res.SegmentID)
	require.Equal(t, "Target Segment", res.SegmentName)
	require.Equal(t, 6, res.TotalMatched) // 7 users minus 1 case-insensitive duplicate
	require.Equal(t, 1, res.Created)
	require.Equal(t, 2, res.LinkedExisting)        // existing@example.com + already@example.com
	require.Equal(t, 1, res.PreservedUnsubscribed) // unsub@example.com
	require.Equal(t, 1, res.SkippedInvalid)        // not-valid-email
	require.Equal(t, 1, res.Failed)                // fail@example.com
	require.Len(t, res.Errors, 1)
	require.NotContains(t, res.Errors[0], secretKey)
	require.Contains(t, res.Errors[0], "[REDACTED]")

	// Verify unsubscribed contact was NEVER patched or re-created
	require.Empty(t, patchedPaths)
	require.Len(t, createdPayloads, 1)
	require.Equal(t, "newuser@example.com", createdPayloads[0]["email"])
	require.Equal(t, "Jane", createdPayloads[0]["first_name"])
	// Verify already@example.com did not cause a redundant segment add call
	require.Equal(t, []string{"/contacts/ct_exist/segments/seg_target"}, addedSegPaths)
	// Verify 429 Retry-After=1s was respected
	require.Contains(t, sleepDurations, time.Second)
}

func TestResendBroadcastService_SyncContactsCreatesNewSegmentInline(t *testing.T) {
	ctx := context.Background()
	var createdSegment string
	var createdContactSegments []any

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch {
		case r.Method == http.MethodPost && r.URL.Path == "/segments":
			var body map[string]string
			require.NoError(t, json.NewDecoder(r.Body).Decode(&body))
			createdSegment = body["name"]
			w.WriteHeader(http.StatusCreated)
			_, _ = w.Write([]byte(`{"id":"seg_created","name":"` + body["name"] + `","object":"segment"}`))
		case r.Method == http.MethodGet && r.URL.Path == "/contacts":
			_, _ = w.Write([]byte(`{"object":"list","has_more":false,"data":[]}`))
		case r.Method == http.MethodPost && r.URL.Path == "/contacts":
			var body map[string]any
			require.NoError(t, json.NewDecoder(r.Body).Decode(&body))
			createdContactSegments, _ = body["segments"].([]any)
			w.WriteHeader(http.StatusCreated)
			_, _ = w.Write([]byte(`{"object":"contact","id":"ct_1"}`))
		default:
			t.Errorf("unexpected request: %s %s", r.Method, r.URL.Path)
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer srv.Close()

	svc := newTestBroadcastService(t, map[string]string{
		SettingKeyResendAPIKey: "re_key",
	}, []User{{ID: 1, Email: "solo@example.com", Username: "Solo", Status: StatusActive}}, nil, srv)

	res, err := svc.SyncContactsToSegment(ctx, &SyncContactsRequest{
		CreateSegmentName: "Paying Users Q2",
		AudienceFilter:    BroadcastAudienceAllActive,
	})
	require.NoError(t, err)
	require.Equal(t, "Paying Users Q2", createdSegment)
	require.Equal(t, "seg_created", res.SegmentID)
	require.Equal(t, "Paying Users Q2", res.SegmentName)
	require.Equal(t, 1, res.Created)
	require.Len(t, createdContactSegments, 1)
}

func TestResendBroadcastService_BroadcastsCRUDComplianceFooterAndTestPreview(t *testing.T) {
	ctx := context.Background()

	var (
		mu              sync.Mutex
		lastCreateBody  map[string]any
		lastSendBody    map[string]any
		lastEmailBody   map[string]any
		lastDeletedPath string
	)

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		raw, _ := io.ReadAll(r.Body)

		mu.Lock()
		defer mu.Unlock()

		switch {
		case r.Method == http.MethodGet && r.URL.Path == "/broadcasts":
			_, _ = w.Write([]byte(`{
				"object":"list",
				"has_more":false,
				"data":[
					{"id":"bc_1","name":"Launch","segment_id":"seg_1","from":"Sub2API News <news@news.example.com>","subject":"New Models","status":"draft","created_at":"2026-06-01T00:00:00Z"}
				]
			}`))
		case r.Method == http.MethodPost && r.URL.Path == "/broadcasts":
			lastCreateBody = map[string]any{}
			require.NoError(t, json.Unmarshal(raw, &lastCreateBody))
			w.WriteHeader(http.StatusCreated)
			_, _ = w.Write([]byte(`{"id":"bc_new"}`))
		case r.Method == http.MethodGet && r.URL.Path == "/broadcasts/bc_new":
			status := "draft"
			if sendVal, ok := lastCreateBody["send"].(bool); ok && sendVal {
				if sched, _ := lastCreateBody["scheduled_at"].(string); sched != "" {
					status = "scheduled"
				} else {
					status = "queued"
				}
			}
			resp := map[string]any{
				"id":           "bc_new",
				"name":         lastCreateBody["name"],
				"segment_id":   lastCreateBody["segment_id"],
				"from":         lastCreateBody["from"],
				"subject":      lastCreateBody["subject"],
				"reply_to":     lastCreateBody["reply_to"],
				"status":       status,
				"scheduled_at": lastCreateBody["scheduled_at"],
				"html":         lastCreateBody["html"],
				"text":         lastCreateBody["text"],
			}
			_ = json.NewEncoder(w).Encode(resp)
		case r.Method == http.MethodPost && r.URL.Path == "/broadcasts/bc_1/send":
			lastSendBody = map[string]any{}
			if len(raw) > 0 {
				require.NoError(t, json.Unmarshal(raw, &lastSendBody))
			}
			_, _ = w.Write([]byte(`{"id":"bc_1"}`))
		case r.Method == http.MethodDelete && r.URL.Path == "/broadcasts/bc_1":
			lastDeletedPath = r.URL.Path
			_, _ = w.Write([]byte(`{"object":"broadcast","id":"bc_1","deleted":true}`))
		case r.Method == http.MethodPost && r.URL.Path == "/emails":
			lastEmailBody = map[string]any{}
			require.NoError(t, json.Unmarshal(raw, &lastEmailBody))
			_, _ = w.Write([]byte(`{"id":"re_preview_123"}`))
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer srv.Close()

	svc := newTestBroadcastService(t, map[string]string{
		SettingKeyResendAPIKey:             "re_full_key",
		SettingKeyResendFromEmail:          "noreply@mail.example.com",
		SettingKeyResendBroadcastFromEmail: "news@news.example.com",
		SettingKeyResendBroadcastFromName:  "Sub2API News",
		SettingKeyResendBroadcastReplyTo:   "hello@example.com",
	}, nil, nil, srv)

	// 1. List broadcasts
	list, err := svc.ListBroadcasts(ctx)
	require.NoError(t, err)
	require.Len(t, list.Items, 1)
	require.Equal(t, "bc_1", list.Items[0].ID)

	// 2. Create draft broadcast WITHOUT unsubscribe token -> auto-injects footer & escapes preheader
	created, err := svc.CreateBroadcast(ctx, &CreateBroadcastInput{
		Name:        "Model Launch",
		SegmentID:   "seg_1",
		Subject:     "Introducing Claude & GPT Updates",
		PreviewText: "Check <script>alert(1)</script> inside",
		HTML:        "<html><body><p>Hello {{{FIRST_NAME|there}}}</p></body></html>",
		Text:        "Hello there!",
	})
	require.NoError(t, err)
	require.Equal(t, "bc_new", created.ID)
	require.Equal(t, "draft", created.Status)
	require.Equal(t, "Sub2API News <news@news.example.com>", lastCreateBody["from"])
	require.Equal(t, []any{"hello@example.com"}, lastCreateBody["reply_to"])
	sentHTML, _ := lastCreateBody["html"].(string)
	require.Equal(t, 1, strings.Count(sentHTML, ResendUnsubscribeURLToken))
	require.Contains(t, sentHTML, `&lt;script&gt;alert(1)&lt;/script&gt;`)
	require.NotContains(t, sentHTML, `<script>`)
	sentText, _ := lastCreateBody["text"].(string)
	require.Equal(t, 1, strings.Count(sentText, ResendUnsubscribeURLToken))

	// 3. Create broadcast WITH existing unsubscribe token -> NO double-injection!
	createdWithToken, err := svc.CreateBroadcast(ctx, &CreateBroadcastInput{
		Name:        "Scheduled Promo",
		SegmentID:   "seg_1",
		Subject:     "Holiday Promo",
		HTML:        `<p>Promo! <a href="{{{RESEND_UNSUBSCRIBE_URL}}}">Opt out</a></p>`,
		Text:        `Promo! Opt out: {{{RESEND_UNSUBSCRIBE_URL}}}`,
		SendNow:     true,
		ScheduledAt: "2026-12-25T10:00:00Z",
	})
	require.NoError(t, err)
	require.Equal(t, "scheduled", createdWithToken.Status)
	require.Equal(t, true, lastCreateBody["send"])
	require.Equal(t, "2026-12-25T10:00:00Z", lastCreateBody["scheduled_at"])
	sentHTML, _ = lastCreateBody["html"].(string)
	require.Equal(t, 1, strings.Count(sentHTML, ResendUnsubscribeURLToken))
	sentText, _ = lastCreateBody["text"].(string)
	require.Equal(t, 1, strings.Count(sentText, ResendUnsubscribeURLToken))

	// 4. Create broadcast validation: scheduled_at without send_now, CR/LF injection
	_, err = svc.CreateBroadcast(ctx, &CreateBroadcastInput{
		SegmentID:   "seg_1",
		Subject:     "Draft",
		HTML:        "<p>Hi</p>",
		SendNow:     false,
		ScheduledAt: "2026-12-25T10:00:00Z",
	})
	require.True(t, infraerrors.IsBadRequest(err))

	_, err = svc.CreateBroadcast(ctx, &CreateBroadcastInput{
		SegmentID: "seg_1",
		Subject:   "Injected\r\nBcc: evil@example.com",
		HTML:      "<p>Hi</p>",
	})
	require.True(t, infraerrors.IsBadRequest(err))

	_, err = svc.CreateBroadcast(ctx, &CreateBroadcastInput{
		SegmentID: "seg_1",
		Subject:   "Ok",
		FromName:  "Bad\nName",
		HTML:      "<p>Hi</p>",
	})
	require.True(t, infraerrors.IsBadRequest(err))

	// 5. Send existing draft (immediate & scheduled)
	sendRes, err := svc.SendBroadcast(ctx, "bc_1", "")
	require.NoError(t, err)
	require.Equal(t, "bc_1", sendRes.ID)
	require.Equal(t, "queued", sendRes.Status)

	sendSchedRes, err := svc.SendBroadcast(ctx, "bc_1", "2026-12-30T08:00:00Z")
	require.NoError(t, err)
	require.Equal(t, "scheduled", sendSchedRes.Status)
	require.Equal(t, "2026-12-30T08:00:00Z", lastSendBody["scheduled_at"])

	// 6. Delete draft
	delRes, err := svc.DeleteBroadcast(ctx, "bc_1")
	require.NoError(t, err)
	require.True(t, delRes.Deleted)
	require.Equal(t, "/broadcasts/bc_1", lastDeletedPath)

	// 7. Test preview send renders merge tags & prefixes [Test]
	testRes, err := svc.SendTestPreview(ctx, &BroadcastTestSendInput{
		ToEmail: "admin@example.com",
		Subject: "Big Launch",
		HTML:    `<p>Hi {{{FIRST_NAME|friend}}}, welcome {{{FIRST_NAME}}}!</p>`,
		Text:    `Hi {{{FIRST_NAME|friend}}}`,
	})
	require.NoError(t, err)
	require.Equal(t, "re_preview_123", testRes.EmailID)
	require.Equal(t, "[Test] Big Launch", testRes.Subject)
	require.Equal(t, "Sub2API News <news@news.example.com>", lastEmailBody["from"])
	require.Equal(t, []any{"admin@example.com"}, lastEmailBody["to"])
	require.Equal(t, "[Test] Big Launch", lastEmailBody["subject"])
	previewHTML, _ := lastEmailBody["html"].(string)
	require.Contains(t, previewHTML, "Hi friend, welcome Preview User!")
	require.Contains(t, previewHTML, `href="#unsubscribe-preview"`)
	require.NotContains(t, previewHTML, ResendUnsubscribeURLToken)

	// Does not double-prefix [Test]
	testRes2, err := svc.SendTestPreview(ctx, &BroadcastTestSendInput{
		ToEmail: "admin@example.com",
		Subject: "[Test] Already Prefixed",
		HTML:    `<p>Hi</p>`,
	})
	require.NoError(t, err)
	require.Equal(t, "[Test] Already Prefixed", testRes2.Subject)
}

func TestResendBroadcastService_AsyncSyncJobLifecycleConflictAndCancel(t *testing.T) {
	gate := make(chan struct{})
	firstEntered := make(chan struct{}, 1)

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch {
		case r.Method == http.MethodGet && r.URL.Path == "/segments/seg_async":
			_, _ = w.Write([]byte(`{"id":"seg_async","name":"Async Target","object":"segment"}`))
		case r.Method == http.MethodGet && r.URL.Path == "/contacts":
			_, _ = w.Write([]byte(`{"object":"list","data":[],"has_more":false}`))
		case r.Method == http.MethodGet && r.URL.Path == "/segments/seg_async/contacts":
			_, _ = w.Write([]byte(`{"object":"list","data":[],"has_more":false}`))
		case r.Method == http.MethodPost && r.URL.Path == "/contacts":
			select {
			case firstEntered <- struct{}{}:
			default:
			}
			select {
			case <-gate:
			case <-r.Context().Done():
				return
			}
			w.WriteHeader(http.StatusCreated)
			_, _ = w.Write([]byte(`{"object":"contact","id":"ct_async"}`))
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer srv.Close()

	svc := newTestBroadcastService(
		t,
		map[string]string{
			SettingKeyResendAPIKey: "re_async_test_key",
		},
		[]User{
			{ID: 1, Email: "u1@example.com", Username: "User1", Status: StatusActive},
			{ID: 2, Email: "u2@example.com", Username: "User2", Status: StatusActive},
		},
		nil,
		srv,
	)
	svc.SetRateControlForTesting(0, 1, func(ctx context.Context, _ time.Duration) error { return ctx.Err() }, nil)

	// Cancel the HTTP caller's ctx immediately after StartSyncContactsJob returns —
	// the background job must keep running cleanly.
	reqCtx, reqCancel := context.WithCancel(context.Background())
	job, err := svc.StartSyncContactsJob(reqCtx, &SyncContactsRequest{
		SegmentID:      "seg_async",
		AudienceFilter: BroadcastAudienceAllActive,
	})
	reqCancel()
	require.NoError(t, err)
	require.Equal(t, SyncJobStatusRunning, job.Status)
	require.Equal(t, 2, job.TotalMatched)

	<-firstEntered

	// Starting a second job while the first is running returns 409 conflict
	_, err = svc.StartSyncContactsJob(context.Background(), &SyncContactsRequest{
		SegmentID:      "seg_async",
		AudienceFilter: BroadcastAudienceAllActive,
	})
	require.Error(t, err)
	require.Contains(t, err.Error(), "already running")

	// Cancel running job
	cancelled, err := svc.CancelSyncContactsJob(job.JobID)
	require.NoError(t, err)
	require.Equal(t, SyncJobStatusCancelled, cancelled.Status)

	// Now a fresh job can start and complete to 100%
	close(gate)
	job2, err := svc.StartSyncContactsJob(context.Background(), &SyncContactsRequest{
		SegmentID:      "seg_async",
		AudienceFilter: BroadcastAudienceAllActive,
	})
	require.NoError(t, err)
	deadline := time.Now().Add(3 * time.Second)
	var finalJob *SyncContactsJob
	for time.Now().Before(deadline) {
		finalJob, err = svc.GetSyncContactsJob(job2.JobID)
		require.NoError(t, err)
		if finalJob.Status != SyncJobStatusRunning {
			break
		}
		time.Sleep(10 * time.Millisecond)
	}
	require.NotNil(t, finalJob)
	require.Equal(t, SyncJobStatusCompleted, finalJob.Status)
	require.Equal(t, 2, finalJob.Processed)
	require.Equal(t, 2, finalJob.Created)
}
