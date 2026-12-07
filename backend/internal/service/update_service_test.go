//go:build unit

package service

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

type updateServiceCacheStub struct {
	data string
}

func (s *updateServiceCacheStub) GetUpdateInfo(context.Context) (string, error) {
	if s.data == "" {
		return "", errors.New("cache miss")
	}
	return s.data, nil
}

func (s *updateServiceCacheStub) SetUpdateInfo(_ context.Context, data string, _ time.Duration) error {
	s.data = data
	return nil
}

type updateServiceGitHubClientStub struct {
	release        *GitHubRelease
	latestErr      error
	recentReleases []*GitHubRelease
	recentErr      error
	latestRepo     string
	recentRepo     string
}

func (s *updateServiceGitHubClientStub) FetchLatestRelease(_ context.Context, repo string) (*GitHubRelease, error) {
	s.latestRepo = repo
	return s.release, s.latestErr
}

func (s *updateServiceGitHubClientStub) FetchRecentReleases(_ context.Context, repo string, _ int) ([]*GitHubRelease, error) {
	s.recentRepo = repo
	return s.recentReleases, s.recentErr
}

func (s *updateServiceGitHubClientStub) DownloadFile(context.Context, string, string, int64) error {
	panic("DownloadFile should not be called when no update is available")
}

func (s *updateServiceGitHubClientStub) FetchChecksumFile(context.Context, string) ([]byte, error) {
	panic("FetchChecksumFile should not be called when no update is available")
}

func TestUpdateServicePerformUpdateNoUpdateReturnsSentinel(t *testing.T) {
	svc := NewUpdateService(
		&updateServiceCacheStub{},
		&updateServiceGitHubClientStub{
			release: &GitHubRelease{
				TagName: "v0.1.132",
				Name:    "v0.1.132",
			},
		},
		"0.1.132",
		"release",
	)

	err := svc.PerformUpdate(context.Background())

	require.Error(t, err)
	require.True(t, errors.Is(err, ErrNoUpdateAvailable))
	require.ErrorIs(t, err, ErrNoUpdateAvailable)
}

func newRollbackTestService(current string, releases []*GitHubRelease) *UpdateService {
	return NewUpdateService(
		&updateServiceCacheStub{},
		&updateServiceGitHubClientStub{recentReleases: releases},
		current,
		"release",
	)
}

func TestUpdateServiceListRollbackVersionsFiltersAndCaps(t *testing.T) {
	releases := []*GitHubRelease{
		{TagName: "v0.1.148", PublishedAt: "2026-07-09T00:00:00Z"},                       // newer than current: excluded
		{TagName: "v0.1.147", PublishedAt: "2026-07-08T00:00:00Z"},                       // current: excluded
		{TagName: "v0.1.146-rc1", PublishedAt: "2026-07-07T12:00:00Z", Prerelease: true}, // prerelease: excluded
		{TagName: "v0.1.146", PublishedAt: "2026-07-07T00:00:00Z"},
		{TagName: "v0.1.145", PublishedAt: "2026-07-06T00:00:00Z", Draft: true}, // draft: excluded
		{TagName: "v0.1.144", PublishedAt: "2026-07-05T00:00:00Z"},
		{TagName: "v0.1.144", PublishedAt: "2026-07-05T00:00:00Z"}, // duplicate: excluded
		{TagName: "v0.1.143", PublishedAt: "2026-07-04T00:00:00Z"},
		{TagName: "v0.1.142", PublishedAt: "2026-07-03T00:00:00Z"}, // beyond cap of 3: excluded
	}
	svc := newRollbackTestService("0.1.147", releases)

	versions, err := svc.ListRollbackVersions(context.Background())

	require.NoError(t, err)
	require.Len(t, versions, 3)
	require.Equal(t, "0.1.146", versions[0].Version)
	require.Equal(t, "0.1.144", versions[1].Version)
	require.Equal(t, "0.1.143", versions[2].Version)
}

func TestUpdateServiceListRollbackVersionsSortsUnorderedInput(t *testing.T) {
	releases := []*GitHubRelease{
		{TagName: "v0.1.144"},
		{TagName: "v0.1.146"},
		{TagName: "v0.1.145"},
	}
	svc := newRollbackTestService("0.1.147", releases)

	versions, err := svc.ListRollbackVersions(context.Background())

	require.NoError(t, err)
	require.Len(t, versions, 3)
	require.Equal(t, "0.1.146", versions[0].Version)
	require.Equal(t, "0.1.145", versions[1].Version)
	require.Equal(t, "0.1.144", versions[2].Version)
}

func TestUpdateServiceListRollbackVersionsEmptyWhenNoneOlder(t *testing.T) {
	releases := []*GitHubRelease{
		{TagName: "v0.1.147"},
		{TagName: "v0.1.148"},
	}
	svc := newRollbackTestService("0.1.147", releases)

	versions, err := svc.ListRollbackVersions(context.Background())

	require.NoError(t, err)
	require.Empty(t, versions)
}

func TestUpdateServiceListRollbackVersionsPropagatesFetchError(t *testing.T) {
	svc := NewUpdateService(
		&updateServiceCacheStub{},
		&updateServiceGitHubClientStub{recentErr: errors.New("github unavailable")},
		"0.1.147",
		"release",
	)

	_, err := svc.ListRollbackVersions(context.Background())

	require.Error(t, err)
	require.Contains(t, err.Error(), "github unavailable")
}

func TestUpdateServiceRollbackToVersionRejectsDisallowedTargets(t *testing.T) {
	releases := []*GitHubRelease{
		{TagName: "v0.1.148"},
		{TagName: "v0.1.147"},
		{TagName: "v0.1.146"},
		{TagName: "v0.1.145"},
		{TagName: "v0.1.144"},
		{TagName: "v0.1.143"},
		{TagName: "v0.1.142"},
	}
	svc := newRollbackTestService("0.1.147", releases)

	for _, target := range []string{
		"",         // empty
		"0.1.147",  // current version
		"v0.1.147", // current version with prefix
		"0.1.148",  // newer than current
		"0.1.142",  // older than the 3 most recent
		"9.9.9",    // nonexistent
	} {
		err := svc.RollbackToVersion(context.Background(), target)
		require.ErrorIs(t, err, ErrRollbackVersionNotAllowed, "target %q should be rejected", target)
	}
}

func TestUpdateServiceRollbackToVersionAcceptsVPrefix(t *testing.T) {
	// No platform asset in the release: the target passes the allowlist check
	// and fails later at asset lookup, proving the version itself was accepted.
	releases := []*GitHubRelease{
		{TagName: "v0.1.147"},
		{TagName: "v0.1.146"},
	}
	svc := newRollbackTestService("0.1.147", releases)

	err := svc.RollbackToVersion(context.Background(), "v0.1.146")

	require.Error(t, err)
	require.NotErrorIs(t, err, ErrRollbackVersionNotAllowed)
	require.Contains(t, err.Error(), "no compatible release found")
}

func TestUpdateServiceUsesOverseasGitHubRepo(t *testing.T) {
	stub := &updateServiceGitHubClientStub{
		release: &GitHubRelease{
			TagName: "v0.2.27-us.8",
			Name:    "Sub2API 0.2.27-us.8",
		},
		recentReleases: []*GitHubRelease{
			{TagName: "v0.2.27-us.7"},
		},
	}
	svc := NewUpdateService(&updateServiceCacheStub{}, stub, "0.2.27-us.8", "release")

	_, err := svc.CheckUpdate(context.Background(), true)
	require.NoError(t, err)
	require.Equal(t, "heiyuan0801/sub2api-us", stub.latestRepo)

	_, err = svc.ListRollbackVersions(context.Background())
	require.NoError(t, err)
	require.Equal(t, "heiyuan0801/sub2api-us", stub.recentRepo)
}

func TestCompareVersions_SemVerAndUSReleases(t *testing.T) {
	tests := []struct {
		current string
		latest  string
		want    int
	}{
		{"0.2.27-us.8", "0.2.27-us.9", -1},
		{"0.2.27-us.9", "0.2.27-us.10", -1},
		{"0.2.27-us.10", "0.2.28-us.1", -1},
		{"0.2.27-us.10", "0.2.27-us.2", 1},
		{"v0.2.27-us.8", "0.2.27-us.8", 0},
		{"0.2.27-us.8+build1", "0.2.27-us.8+build2", 0},
		{"0.2.27-rc.1", "0.2.27", -1},
		{"0.2.27", "0.2.27-rc.1", 1},
		{"0.2.27", "0.2.27", 0},
		{"0.2.27-alpha.1", "0.2.27-beta.1", -1},
		{"0.2.27-1", "0.2.27-alpha", -1},
		{"0.2.27-us", "0.2.27-us.1", -1},
	}
	for _, tc := range tests {
		require.Equal(t, tc.want, compareVersions(tc.current, tc.latest), "compareVersions(%q, %q)", tc.current, tc.latest)
	}
}

func TestUpdateServiceCheckUpdateDetectsUSReleaseUpgradeAndFallbacksOnLatest404(t *testing.T) {
	// Simulate GitHub /releases/latest returning 404 when only prerelease-flagged -us.X releases exist.
	stub := &updateServiceGitHubClientStub{
		latestErr: errors.New("404 Not Found"),
		recentReleases: []*GitHubRelease{
			{TagName: "v0.2.27-us.11", Draft: true},                        // draft: ignored
			{TagName: "v0.2.27-us.9", Prerelease: true},                    // older
			{TagName: "v0.2.27-us.10", Name: "v0.2.27-us.10", Prerelease: true}, // newest non-draft
			{TagName: "v0.2.27-us.8", Prerelease: true},
		},
	}
	svc := NewUpdateService(&updateServiceCacheStub{}, stub, "0.2.27-us.8", "release")

	info, err := svc.CheckUpdate(context.Background(), true)
	require.NoError(t, err)
	require.Equal(t, "0.2.27-us.10", info.LatestVersion)
	require.True(t, info.HasUpdate)
	require.Empty(t, info.Warning)
	require.Equal(t, "heiyuan0801/sub2api-us", stub.latestRepo)
	require.Equal(t, "heiyuan0801/sub2api-us", stub.recentRepo)
}

func TestUpdateServiceListRollbackVersionsIncludesUSReleasesEvenWhenPrereleaseFlagged(t *testing.T) {
	releases := []*GitHubRelease{
		{TagName: "v0.2.28-us.1", Prerelease: true},  // newer than current: excluded
		{TagName: "v0.2.27-us.10", Prerelease: true}, // current: excluded
		{TagName: "v0.2.27-us.9", Prerelease: true},  // older -us.X prerelease-flagged: included
		{TagName: "v0.2.27-us.8", Prerelease: true},  // older -us.X prerelease-flagged: included
		{TagName: "v0.2.27-us.7", Draft: true},       // draft: excluded
		{TagName: "v0.2.27-rc.1", Prerelease: true},  // non-us prerelease: excluded
		{TagName: "v0.2.27-us.6", Prerelease: false}, // older -us.X: included
		{TagName: "v0.2.27-us.5", Prerelease: true},  // beyond cap of 3: excluded
	}
	svc := newRollbackTestService("0.2.27-us.10", releases)

	versions, err := svc.ListRollbackVersions(context.Background())
	require.NoError(t, err)
	require.Len(t, versions, 3)
	require.Equal(t, "0.2.27-us.9", versions[0].Version)
	require.Equal(t, "0.2.27-us.8", versions[1].Version)
	require.Equal(t, "0.2.27-us.6", versions[2].Version)
}
