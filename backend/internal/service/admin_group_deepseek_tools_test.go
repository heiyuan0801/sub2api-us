//go:build unit

package service

import (
	"context"
	"encoding/json"
	"math"
	"testing"

	infraerrors "github.com/Wei-Shaw/sub2api/internal/pkg/errors"
	"github.com/stretchr/testify/require"
)

type deepSeekGroupRepoStub struct {
	GroupRepository
	created *Group
	group   *Group
	updated *Group
}

func (r *deepSeekGroupRepoStub) Create(_ context.Context, group *Group) error {
	group.ID = 77
	cp := *group
	r.created = &cp
	r.group = &cp
	return nil
}

func (r *deepSeekGroupRepoStub) GetByID(_ context.Context, _ int64) (*Group, error) {
	if r.group == nil {
		return nil, ErrGroupNotFound
	}
	cp := *r.group
	return &cp, nil
}

func (r *deepSeekGroupRepoStub) Update(_ context.Context, group *Group) error {
	cp := *group
	r.updated = &cp
	r.group = &cp
	return nil
}

func strPtrTest(s string) *string   { return &s }
func f64PtrTest(v float64) *float64 { return &v }
func boolPtrTest(v bool) *bool      { return &v }

func TestAdminGroup_CreateDeepSeekToolsPricingAndSearchProvider(t *testing.T) {
	repo := &deepSeekGroupRepoStub{}
	svc := &adminServiceImpl{groupRepo: repo}

	got, err := svc.CreateGroup(context.Background(), &CreateGroupInput{
		Name:                         "ds-tools",
		Platform:                     PlatformDeepseek,
		RateMultiplier:               1.5,
		ToolRateIndependent:          true,
		ToolRateMultiplier:           f64PtrTest(0.6),
		SearchPricePer1k:             f64PtrTest(7.5),
		FetchPricePer1k:              f64PtrTest(0), // explicit free
		OCRPricePer1kPages:           f64PtrTest(2.0),
		AudioTTSPricePerMillionChars: f64PtrTest(250.0),
		AudioSTTPricePerHour:         f64PtrTest(0.5),
		SearchProviderBaseURL:        strPtrTest("https://search.example.com/v1"),
		SearchProviderAPIKey:         strPtrTest("  sk-search-secret  "),
	})
	require.NoError(t, err)
	require.NotNil(t, got)
	require.True(t, got.ToolRateIndependent)
	require.InDelta(t, 0.6, got.ToolRateMultiplier, 1e-12)
	require.NotNil(t, got.SearchPricePer1k)
	require.InDelta(t, 7.5, *got.SearchPricePer1k, 1e-12)
	require.NotNil(t, got.FetchPricePer1k)
	require.Zero(t, *got.FetchPricePer1k)
	require.NotNil(t, got.OCRPricePer1kPages)
	require.InDelta(t, 2.0, *got.OCRPricePer1kPages, 1e-12)
	require.NotNil(t, got.AudioTTSPricePerMillionChars)
	require.InDelta(t, 250.0, *got.AudioTTSPricePerMillionChars, 1e-12)
	require.NotNil(t, got.AudioSTTPricePerHour)
	require.InDelta(t, 0.5, *got.AudioSTTPricePerHour, 1e-12)
	require.NotNil(t, got.SearchProviderBaseURL)
	require.Equal(t, "https://search.example.com/v1", *got.SearchProviderBaseURL)
	require.NotNil(t, got.SearchProviderAPIKey)
	require.Equal(t, "sk-search-secret", *got.SearchProviderAPIKey)
}

func TestAdminGroup_NonDeepSeekResetsDeepSeekOnlyToolFields(t *testing.T) {
	repo := &deepSeekGroupRepoStub{}
	svc := &adminServiceImpl{groupRepo: repo}

	got, err := svc.CreateGroup(context.Background(), &CreateGroupInput{
		Name:                "openai-g",
		Platform:            PlatformOpenAI,
		RateMultiplier:      1.0,
		ToolRateIndependent: true,
		ToolRateMultiplier:  f64PtrTest(0.5),
		FetchPricePer1k:     f64PtrTest(4.0),
	})
	require.NoError(t, err)
	require.False(t, got.ToolRateIndependent)
	require.InDelta(t, 1.0, got.ToolRateMultiplier, 1e-12)
	require.Nil(t, got.FetchPricePer1k)
}

func TestAdminGroup_RejectsInvalidSearchProviderBaseURLAndBadPricing(t *testing.T) {
	repo := &deepSeekGroupRepoStub{}
	svc := &adminServiceImpl{groupRepo: repo}

	for _, badURL := range []string{
		"http://127.0.0.1:8080/search",
		"https://169.254.169.254/latest",
		"ftp://search.example.com",
		"https://user:pass@search.example.com",
	} {
		_, err := svc.CreateGroup(context.Background(), &CreateGroupInput{
			Name:                  "ds-bad",
			Platform:              PlatformDeepseek,
			RateMultiplier:        1.0,
			SearchProviderBaseURL: strPtrTest(badURL),
		})
		require.Error(t, err, "badURL=%s must fail", badURL)
		require.Equal(t, "INVALID_SEARCH_PROVIDER_BASE_URL", infraerrors.Reason(err))
	}

	_, err := svc.CreateGroup(context.Background(), &CreateGroupInput{
		Name:               "ds-neg-mult",
		Platform:           PlatformDeepseek,
		RateMultiplier:     1.0,
		ToolRateMultiplier: f64PtrTest(-0.1),
	})
	require.Error(t, err)
	require.Equal(t, "INVALID_TOOL_RATE_MULTIPLIER", infraerrors.Reason(err))

	_, err = svc.CreateGroup(context.Background(), &CreateGroupInput{
		Name:               "ds-nan-ocr",
		Platform:           PlatformDeepseek,
		RateMultiplier:     1.0,
		OCRPricePer1kPages: f64PtrTest(math.NaN()),
	})
	require.Error(t, err)
	require.Equal(t, "INVALID_OCR_PRICE", infraerrors.Reason(err))
}

func TestAdminGroup_UpdateSearchProviderOriginChangeGuardAndClearSemantics(t *testing.T) {
	existing := &Group{
		ID:                    5,
		Name:                  "ds",
		Platform:              PlatformDeepseek,
		RateMultiplier:        1.0,
		SearchPricePer1k:      f64PtrTest(6.0),
		FetchPricePer1k:       f64PtrTest(4.0),
		OCRPricePer1kPages:    f64PtrTest(2.0),
		SearchProviderBaseURL: strPtrTest("https://search-a.example.com/v1"),
		SearchProviderAPIKey:  strPtrTest("sk-old-secret"),
	}
	repo := &deepSeekGroupRepoStub{group: existing}
	svc := &adminServiceImpl{groupRepo: repo}

	// Changing host without touching SearchProviderAPIKey must be rejected (prevents secret exfiltration).
	_, err := svc.UpdateGroup(context.Background(), 5, &UpdateGroupInput{
		SearchProviderBaseURL: strPtrTest("https://search-b.example.com/v1"),
	})
	require.Error(t, err)
	require.Equal(t, "SEARCH_PROVIDER_API_KEY_REQUIRED_ON_BASE_URL_CHANGE", infraerrors.Reason(err))

	// Same origin (path change only) may keep existing stored key.
	got, err := svc.UpdateGroup(context.Background(), 5, &UpdateGroupInput{
		SearchProviderBaseURL: strPtrTest("https://search-a.example.com/v2"),
	})
	require.NoError(t, err)
	require.Equal(t, "https://search-a.example.com/v2", *got.SearchProviderBaseURL)
	require.Equal(t, "sk-old-secret", *got.SearchProviderAPIKey)

	// Origin change accompanied by explicit empty key clears the key and succeeds.
	got, err = svc.UpdateGroup(context.Background(), 5, &UpdateGroupInput{
		SearchProviderBaseURL: strPtrTest("https://search-b.example.com/v1"),
		SearchProviderAPIKey:  strPtrTest(""),
		SearchPricePer1kSet:   true,
		SearchPricePer1k:      nil, // explicit null clears override
		FetchPricePer1kSet:    true,
		FetchPricePer1k:       f64PtrTest(-1), // negative clears override
		OCRPricePer1kPagesSet: true,
		OCRPricePer1kPages:    f64PtrTest(0), // zero = explicit free
	})
	require.NoError(t, err)
	require.Equal(t, "https://search-b.example.com/v1", *got.SearchProviderBaseURL)
	require.Equal(t, "", *got.SearchProviderAPIKey)
	require.Nil(t, got.SearchPricePer1k)
	require.Nil(t, got.FetchPricePer1k)
	require.NotNil(t, got.OCRPricePer1kPages)
	require.Zero(t, *got.OCRPricePer1kPages)
}

func TestAdminGroup_DuplicateCopiesToolPricingButOmitsSearchProviderCredentials(t *testing.T) {
	source := &Group{
		ID:                    10,
		Name:                  "ds-src",
		Platform:              PlatformDeepseek,
		Status:                StatusActive,
		RateMultiplier:        1.2,
		ToolRateIndependent:   true,
		ToolRateMultiplier:    0.75,
		SearchPricePer1k:      f64PtrTest(7.0),
		FetchPricePer1k:       f64PtrTest(3.0),
		OCRPricePer1kPages:    f64PtrTest(2.0),
		SearchProviderBaseURL: strPtrTest("https://search.example.com"),
		SearchProviderAPIKey:  strPtrTest("sk-do-not-clone"),
	}
	repo := newDuplicateGroupRepoStub(source)
	svc := &adminServiceImpl{groupRepo: repo, groupDuplicateRepo: repo}

	dup, err := svc.DuplicateGroup(context.Background(), 10, "admin:1", "idem-ds-dup")
	require.NoError(t, err)
	require.NotNil(t, dup)
	require.True(t, dup.ToolRateIndependent)
	require.InDelta(t, 0.75, dup.ToolRateMultiplier, 1e-12)
	require.NotNil(t, dup.SearchPricePer1k)
	require.InDelta(t, 7.0, *dup.SearchPricePer1k, 1e-12)
	require.NotNil(t, dup.FetchPricePer1k)
	require.InDelta(t, 3.0, *dup.FetchPricePer1k, 1e-12)
	require.NotNil(t, dup.OCRPricePer1kPages)
	require.InDelta(t, 2.0, *dup.OCRPricePer1kPages, 1e-12)
	require.Nil(t, dup.SearchProviderBaseURL, "duplicate group must not copy search_provider_base_url")
	require.Nil(t, dup.SearchProviderAPIKey, "duplicate group must not copy search_provider_api_key")
}

func TestAPIKeyAuthSnapshot_RoundTripsDeepSeekToolsAndSearchProviderFields(t *testing.T) {
	groupID := int64(42)
	orig := &APIKey{
		ID:      100,
		UserID:  200,
		Key:     "sk-roundtrip-ds",
		GroupID: &groupID,
		Status:  StatusActive,
		User:    &User{ID: 200, Status: StatusActive},
		Group: &Group{
			ID:                           groupID,
			Name:                         "ds",
			Platform:                     PlatformDeepseek,
			Status:                       StatusActive,
			RateMultiplier:               2.0,
			ToolRateIndependent:          true,
			ToolRateMultiplier:           0.5,
			SearchPricePer1k:             f64PtrTest(6.0),
			FetchPricePer1k:              f64PtrTest(0.0),
			OCRPricePer1kPages:           f64PtrTest(2.5),
			AudioTTSPricePerMillionChars: f64PtrTest(200.0),
			AudioSTTPricePerHour:         f64PtrTest(0.6),
			SearchProviderBaseURL:        strPtrTest("https://search.example.com"),
			SearchProviderAPIKey:         strPtrTest("sk-search-cached"),
		},
	}

	svc := &APIKeyService{}
	snap := svc.snapshotFromAPIKey(context.Background(), orig)
	require.NotNil(t, snap)
	require.Equal(t, apiKeyAuthSnapshotVersion, snap.Version)

	raw, err := json.Marshal(snap)
	require.NoError(t, err)
	var decoded APIKeyAuthSnapshot
	require.NoError(t, json.Unmarshal(raw, &decoded))

	restored := svc.snapshotToAPIKey(orig.Key, &decoded)
	require.NotNil(t, restored)
	require.NotNil(t, restored.Group)
	require.True(t, restored.Group.ToolRateIndependent)
	require.InDelta(t, 0.5, restored.Group.ToolRateMultiplier, 1e-12)
	require.Equal(t, orig.Group.SearchPricePer1k, restored.Group.SearchPricePer1k)
	require.Equal(t, orig.Group.FetchPricePer1k, restored.Group.FetchPricePer1k)
	require.Equal(t, orig.Group.OCRPricePer1kPages, restored.Group.OCRPricePer1kPages)
	require.Equal(t, orig.Group.AudioTTSPricePerMillionChars, restored.Group.AudioTTSPricePerMillionChars)
	require.Equal(t, orig.Group.AudioSTTPricePerHour, restored.Group.AudioSTTPricePerHour)
	require.Equal(t, orig.Group.SearchProviderBaseURL, restored.Group.SearchProviderBaseURL)
	require.Equal(t, orig.Group.SearchProviderAPIKey, restored.Group.SearchProviderAPIKey)
}

func TestEnabledDeepSeekTools_AdminLifecycleAndAuthSnapshotTriState(t *testing.T) {
	ctx := context.Background()
	repo := &deepSeekGroupRepoStub{}
	svc := &adminServiceImpl{groupRepo: repo}

	// 1. Create with explicit subset -> normalized in canonical order.
	subset := []string{DeepSeekToolsLabelTTS, DeepSeekToolsLabelSearch, DeepSeekToolsLabelSearch}
	created, err := svc.CreateGroup(ctx, &CreateGroupInput{
		Name:                 "ds-partial",
		Platform:             PlatformDeepseek,
		RateMultiplier:       0.35,
		EnabledDeepSeekTools: &subset,
	})
	require.NoError(t, err)
	require.Equal(t, []string{DeepSeekToolsLabelSearch, DeepSeekToolsLabelTTS}, created.EnabledDeepSeekTools)
	require.True(t, created.IsDeepSeekToolEnabled(DeepSeekToolsLabelSearch))
	require.True(t, created.IsDeepSeekToolEnabled(DeepSeekToolsLabelTTS))
	require.False(t, created.IsDeepSeekToolEnabled(DeepSeekToolsLabelFetch))

	// 2. Reject unknown tool label.
	bad := []string{"deepseek-tools-unknown"}
	_, err = svc.UpdateGroup(ctx, created.ID, &UpdateGroupInput{EnabledDeepSeekTools: &bad})
	require.Error(t, err)

	// 3. Omitting EnabledDeepSeekTools on Update leaves existing selection intact.
	newRate := 0.30
	updated, err := svc.UpdateGroup(ctx, created.ID, &UpdateGroupInput{RateMultiplier: &newRate})
	require.NoError(t, err)
	require.Equal(t, []string{DeepSeekToolsLabelSearch, DeepSeekToolsLabelTTS}, updated.EnabledDeepSeekTools)

	// 4. Updating with explicit empty slice [] disables all 5 tools (distinguished from nil).
	empty := []string{}
	disabled, err := svc.UpdateGroup(ctx, created.ID, &UpdateGroupInput{EnabledDeepSeekTools: &empty})
	require.NoError(t, err)
	require.NotNil(t, disabled.EnabledDeepSeekTools)
	require.Empty(t, disabled.EnabledDeepSeekTools)
	for _, tool := range DeepSeekToolCatalogOrder {
		require.False(t, disabled.IsDeepSeekToolEnabled(tool))
	}

	// 5. Auth cache snapshot JSON round-trip MUST preserve empty slice [] vs nil.
	apiSvc := &APIKeyService{}
	groupID := disabled.ID
	snapEmpty := apiSvc.snapshotFromAPIKey(ctx, &APIKey{
		ID: 1, UserID: 2, Key: "sk-empty", GroupID: &groupID, Status: StatusActive,
		User: &User{ID: 2, Status: StatusActive}, Group: disabled,
	})
	rawEmpty, err := json.Marshal(snapEmpty)
	require.NoError(t, err)
	var decEmpty APIKeyAuthSnapshot
	require.NoError(t, json.Unmarshal(rawEmpty, &decEmpty))
	restoredEmpty := apiSvc.snapshotToAPIKey("sk-empty", &decEmpty)
	require.NotNil(t, restoredEmpty.Group.EnabledDeepSeekTools)
	require.Empty(t, restoredEmpty.Group.EnabledDeepSeekTools)
	require.False(t, restoredEmpty.Group.IsDeepSeekToolEnabled(DeepSeekToolsLabelSearch))

	// 6. Switching platform off deepseek clears EnabledDeepSeekTools back to nil.
	switched, err := svc.UpdateGroup(ctx, created.ID, &UpdateGroupInput{Platform: PlatformOpenAI})
	require.NoError(t, err)
	require.Nil(t, switched.EnabledDeepSeekTools)
}
