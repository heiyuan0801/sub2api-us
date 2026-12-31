//go:build unit

package handler

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
)

func makeAsset(tag, name string, size int64, digest string) githubAsset {
	return githubAsset{
		State:              "uploaded",
		Name:               name,
		Size:               size,
		Digest:             digest,
		BrowserDownloadURL: "https://github.com/heiyuan0801/cindy/releases/download/" + tag + "/" + name,
	}
}

func makeRelease(tag, name, body, publishedAt string, draft, prerelease bool, assets ...githubAsset) githubRelease {
	return githubRelease{
		TagName:     tag,
		Name:        name,
		Body:        body,
		Draft:       draft,
		Prerelease:  prerelease,
		PublishedAt: publishedAt,
		HTMLURL:     "https://github.com/heiyuan0801/cindy/releases/tag/" + tag,
		Assets:      assets,
	}
}

func pkgByID(t *testing.T, catalog DownloadsCatalog, id string) DownloadPackage {
	t.Helper()
	for _, pkg := range catalog.Packages {
		if pkg.ID == id {
			return pkg
		}
	}
	t.Fatalf("package %q not found", id)
	return DownloadPackage{}
}

func TestResolveDownloadsCatalog_DesktopAndInterleavedMobileAndFiltering(t *testing.T) {
	const shaArm = "ca0d6f72a76061a601017e8d46ca1439865568e6d338d85b367d5bd20d6612ca"
	const shaArmZip = "1c8c5a58f87a4fccaf20acaf7b9713ea1e206f26802eee1bc2dd17ed490896b9"
	const shaWin = "8fc2b6228b3071304625f8a325c467156a32defad95bd1291f2c0d11fe08bf7d"
	const shaApk = "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa"

	releases := []githubRelease{
		// Draft v0.2.8 must be ignored.
		makeRelease("v0.2.8", "OpenMo 0.2.8", "draft", "2026-12-31T10:00:00Z", true, false,
			makeAsset("v0.2.8", "OpenMo-0.2.8-darwin-arm64.dmg", 100, "sha256:"+shaArm)),
		// Prerelease v0.2.8-rc.1 must be ignored.
		makeRelease("v0.2.8-rc.1", "OpenMo 0.2.8 RC1", "rc", "2026-12-31T09:00:00Z", false, false,
			makeAsset("v0.2.8-rc.1", "OpenMo-0.2.8-rc.1-darwin-arm64.dmg", 100, "sha256:"+shaArm)),
		// Prerelease flag must be ignored even with clean semver tag.
		makeRelease("v0.2.9", "OpenMo 0.2.9", "pre", "2026-12-31T09:30:00Z", false, true,
			makeAsset("v0.2.9", "OpenMo-0.2.9-darwin-arm64.dmg", 100, "sha256:"+shaArm)),
		// Spoofed host / wrong repo release must be ignored.
		{
			TagName:     "v0.9.9",
			Name:        "Spoof",
			PublishedAt: "2026-12-31T12:00:00Z",
			HTMLURL:     "https://github.com/evil/cindy/releases/tag/v0.9.9",
			Assets: []githubAsset{
				{
					Name:               "OpenMo-0.9.9-darwin-arm64.dmg",
					Size:               100,
					BrowserDownloadURL: "https://github.com/evil/cindy/releases/download/v0.9.9/OpenMo-0.9.9-darwin-arm64.dmg",
				},
			},
		},
		// Mobile test release with android-test.apk and .ipa must NOT expose either.
		makeRelease("openmo-mobile-v0.3.0", "OpenMo Mobile 0.3.0", "mobile test", "2026-12-31T08:00:00Z", false, false,
			makeAsset("openmo-mobile-v0.3.0", "OpenMo-0.3.0-android-test.apk", 50000000, "sha256:"+shaApk),
			makeAsset("openmo-mobile-v0.3.0", "OpenMo-0.3.0-ios-appstore.ipa", 60000000, "sha256:"+shaApk)),
		// Valid stable mobile release (older version than 0.3.0 test-only, should supply Android release APK).
		makeRelease("openmo-mobile-v0.2.1", "OpenMo Mobile 0.2.1", "Android release notes", "2026-12-30T08:00:00Z", false, false,
			makeAsset("openmo-mobile-v0.2.1", "OpenMo-0.2.1-android-release.apk", 52428800, "sha256:"+shaApk),
			makeAsset("openmo-mobile-v0.2.1", "OpenMo-0.2.1-ios.ipa", 62428800, "sha256:"+shaApk),
			makeAsset("openmo-mobile-v0.2.1", "SHA256SUMS-android.txt", 256, "")),
		// Partial desktop v0.2.7: only macOS arm64 shipped; Windows/Linux/macOS x64 should fall back to v0.2.6.
		makeRelease("v0.2.7", "OpenMo 0.2.7", "## OpenMo 0.2.7\n- Hotfix for Apple Silicon", "2026-12-31T05:00:00Z", false, false,
			makeAsset("v0.2.7", "OpenMo-0.2.7-darwin-arm64.dmg", 285508141, "sha256:"+shaArm),
			makeAsset("v0.2.7", "OpenMo-0.2.7-darwin-arm64.zip", 261921665, "sha256:"+shaArmZip),
			// Update ZIP must never be selected as Windows installer.
			makeAsset("v0.2.7", "OpenMo-0.2.7-win32-x64-update.zip", 308089392, "sha256:"+shaWin),
			// Asset pointing to untrusted host must be rejected.
			githubAsset{
				State:              "uploaded",
				Name:               "OpenMo-0.2.7-linux-amd64.deb",
				Size:               212851480,
				BrowserDownloadURL: "https://evil.example/OpenMo-0.2.7-linux-amd64.deb",
			},
			makeAsset("v0.2.7", "SHA256SUMS.txt", 512, "")),
		// Full desktop v0.2.6.
		makeRelease("v0.2.6", "OpenMo 0.2.6", "## OpenMo 0.2.6", "2026-12-31T01:24:23Z", false, false,
			makeAsset("v0.2.6", "OpenMo-0.2.6-darwin-arm64.dmg", 280000000, ""),
			makeAsset("v0.2.6", "OpenMo-0.2.6-darwin-x64.dmg", 297865688, ""),
			makeAsset("v0.2.6", "OpenMo-0.2.6-win32-x64-Setup.exe", 229382827, "sha256:"+shaWin),
			makeAsset("v0.2.6", "OpenMo-0.2.6-win32-x64-update.zip", 308089392, ""),
			makeAsset("v0.2.6", "OpenMo-0.2.6-linux-amd64.deb", 212851480, ""),
			makeAsset("v0.2.6", "SHA256SUMS.txt", 674, "")),
	}

	now := time.Date(2026, 12, 31, 12, 0, 0, 0, time.UTC)
	catalog := ResolveDownloadsCatalog(releases, now)

	require.Equal(t, OpenMoReleasesRepo, catalog.Repository)
	require.Equal(t, OpenMoReleasesPageURL, catalog.ReleasesURL)
	require.False(t, catalog.Stale)

	arm := pkgByID(t, catalog, "macos_arm64")
	require.Equal(t, "available", arm.Status)
	require.Equal(t, "0.2.7", arm.Version)
	require.Equal(t, "OpenMo-0.2.7-darwin-arm64.dmg", arm.FileName)
	require.Equal(t, shaArm, arm.SHA256)
	require.Equal(t, "https://github.com/heiyuan0801/cindy/releases/download/v0.2.7/SHA256SUMS.txt", arm.ChecksumURL)
	require.Len(t, arm.Alternates, 1)
	require.Equal(t, "zip", arm.Alternates[0].Kind)
	require.Equal(t, "OpenMo-0.2.7-darwin-arm64.zip", arm.Alternates[0].FileName)

	x64 := pkgByID(t, catalog, "macos_x64")
	require.Equal(t, "available", x64.Status)
	require.Equal(t, "0.2.6", x64.Version)
	require.Equal(t, "OpenMo-0.2.6-darwin-x64.dmg", x64.FileName)
	require.Empty(t, x64.SHA256)

	win := pkgByID(t, catalog, "windows_x64")
	require.Equal(t, "available", win.Status)
	require.Equal(t, "0.2.6", win.Version)
	require.Equal(t, "OpenMo-0.2.6-win32-x64-Setup.exe", win.FileName)
	require.Equal(t, shaWin, win.SHA256)

	linux := pkgByID(t, catalog, "linux_amd64")
	require.Equal(t, "available", linux.Status)
	require.Equal(t, "0.2.6", linux.Version)
	require.Equal(t, "OpenMo-0.2.6-linux-amd64.deb", linux.FileName)

	android := pkgByID(t, catalog, "android_apk")
	require.Equal(t, "available", android.Status)
	require.Equal(t, "0.2.1", android.Version)
	require.Equal(t, "OpenMo-0.2.1-android-release.apk", android.FileName)
	require.Equal(t, "https://github.com/heiyuan0801/cindy/releases/download/openmo-mobile-v0.2.1/SHA256SUMS-android.txt", android.ChecksumURL)

	ios := pkgByID(t, catalog, "ios")
	require.Equal(t, "coming_soon", ios.Status)
	require.Empty(t, ios.DownloadURL)

	require.Len(t, catalog.Releases, 2)
	require.Equal(t, "desktop", catalog.Releases[0].Channel)
	require.Equal(t, "0.2.7", catalog.Releases[0].Version)
	require.Equal(t, "mobile", catalog.Releases[1].Channel)
	require.Equal(t, "0.2.1", catalog.Releases[1].Version)
}

func TestResolveDownloadsCatalog_DesktopOnlyLeavesAndroidUnavailableAndIOSComingSoon(t *testing.T) {
	releases := []githubRelease{
		makeRelease("v0.2.6", "OpenMo 0.2.6", "notes", "2026-12-31T01:24:23Z", false, false,
			makeAsset("v0.2.6", "OpenMo-0.2.6-darwin-arm64.dmg", 1000, "")),
	}

	catalog := ResolveDownloadsCatalog(releases, time.Now())
	require.Equal(t, "available", pkgByID(t, catalog, "macos_arm64").Status)
	require.Equal(t, "unavailable", pkgByID(t, catalog, "windows_x64").Status)
	require.Equal(t, "unavailable", pkgByID(t, catalog, "android_apk").Status)
	require.Equal(t, "coming_soon", pkgByID(t, catalog, "ios").Status)
	require.Len(t, catalog.Releases, 1)
}

func TestResolveDownloadsCatalog_SemverComparisonOverridesLexicalAndOrder(t *testing.T) {
	releases := []githubRelease{
		makeRelease("v0.9.0", "OpenMo 0.9.0", "older", "2026-12-31T12:00:00Z", false, false,
			makeAsset("v0.9.0", "OpenMo-0.9.0-linux-amd64.deb", 1000, "")),
		makeRelease("v0.10.0", "OpenMo 0.10.0", "newer", "2026-12-30T12:00:00Z", false, false,
			makeAsset("v0.10.0", "OpenMo-0.10.0-linux-amd64.deb", 1000, "")),
	}

	catalog := ResolveDownloadsCatalog(releases, time.Now())
	linux := pkgByID(t, catalog, "linux_amd64")
	require.Equal(t, "0.10.0", linux.Version)
}

func TestDownloadHandler_CacheETagStaleAndColdFallback(t *testing.T) {
	gin.SetMode(gin.TestMode)

	var (
		mu         sync.Mutex
		statusCode = http.StatusOK
		etag       = `"etag-v1"`
		calls      atomic.Int32
	)
	payload := []githubRelease{
		makeRelease("v0.2.6", "OpenMo 0.2.6", "Release notes", "2026-12-31T01:24:23Z", false, false,
			makeAsset("v0.2.6", "OpenMo-0.2.6-darwin-arm64.dmg", 285508141, "")),
	}

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls.Add(1)
		mu.Lock()
		code := statusCode
		curETag := etag
		mu.Unlock()

		if code != http.StatusOK {
			w.WriteHeader(code)
			return
		}
		if r.Header.Get("If-None-Match") == curETag {
			w.WriteHeader(http.StatusNotModified)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("ETag", curETag)
		_ = json.NewEncoder(w).Encode(payload)
	}))
	defer srv.Close()

	clock := time.Date(2026, 12, 31, 12, 0, 0, 0, time.UTC)
	h := newDownloadHandlerWithOptions(srv.URL, srv.Client(), func() time.Time { return clock }, 5*time.Minute, 24*time.Hour)

	router := gin.New()
	router.GET("/api/v1/public/downloads", h.GetPublicDownloads)

	// 1. Cold fetch populates cache.
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/v1/public/downloads", nil))
	require.Equal(t, http.StatusOK, rec.Code)
	require.Equal(t, int32(1), calls.Load())

	var env struct {
		Code int              `json:"code"`
		Data DownloadsCatalog `json:"data"`
	}
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &env))
	require.Equal(t, 0, env.Code)
	require.False(t, env.Data.Stale)
	require.Equal(t, "0.2.6", pkgByID(t, env.Data, "macos_arm64").Version)

	// 2. Within TTL hits cache without calling GitHub.
	clock = clock.Add(2 * time.Minute)
	rec2 := httptest.NewRecorder()
	router.ServeHTTP(rec2, httptest.NewRequest(http.MethodGet, "/api/v1/public/downloads", nil))
	require.Equal(t, http.StatusOK, rec2.Code)
	require.Equal(t, int32(1), calls.Load())

	// 3. Past fresh TTL sends If-None-Match and handles 304 Not Modified.
	clock = clock.Add(6 * time.Minute)
	rec3 := httptest.NewRecorder()
	router.ServeHTTP(rec3, httptest.NewRequest(http.MethodGet, "/api/v1/public/downloads", nil))
	require.Equal(t, http.StatusOK, rec3.Code)
	require.Equal(t, int32(2), calls.Load())

	// 4. Past fresh TTL when GitHub returns 429 rate-limit -> serves stale cached catalog with stale=true.
	mu.Lock()
	statusCode = http.StatusTooManyRequests
	mu.Unlock()
	clock = clock.Add(6 * time.Minute)
	rec4 := httptest.NewRecorder()
	router.ServeHTTP(rec4, httptest.NewRequest(http.MethodGet, "/api/v1/public/downloads", nil))
	require.Equal(t, http.StatusOK, rec4.Code)
	require.Equal(t, int32(3), calls.Load())

	var env4 struct {
		Code int              `json:"code"`
		Data DownloadsCatalog `json:"data"`
	}
	require.NoError(t, json.Unmarshal(rec4.Body.Bytes(), &env4))
	require.True(t, env4.Data.Stale)
	require.Equal(t, "0.2.6", pkgByID(t, env4.Data, "macos_arm64").Version)

	recRetry := httptest.NewRecorder()
	router.ServeHTTP(recRetry, httptest.NewRequest(http.MethodGet, "/api/v1/public/downloads", nil))
	require.Equal(t, http.StatusOK, recRetry.Code)
	require.Equal(t, int32(3), calls.Load())

	// 5. Cold cache + upstream failure returns 503 with official GitHub releases fallback URL.
	coldHandler := newDownloadHandlerWithOptions(srv.URL, srv.Client(), func() time.Time { return clock }, 5*time.Minute, 24*time.Hour)
	coldRouter := gin.New()
	coldRouter.GET("/api/v1/public/downloads", coldHandler.GetPublicDownloads)

	rec5 := httptest.NewRecorder()
	coldRouter.ServeHTTP(rec5, httptest.NewRequest(http.MethodGet, "/api/v1/public/downloads", nil))
	require.Equal(t, http.StatusServiceUnavailable, rec5.Code)
	require.Contains(t, rec5.Body.String(), OpenMoReleasesPageURL)
	require.Equal(t, "no-store", rec5.Header().Get("Cache-Control"))
}

func TestDownloadsAcceptOnlyPublishedAssetsForTheExactVersion(t *testing.T) {
	const name = "OpenMo-0.2.7-darwin-arm64.dmg"
	const tag = "v0.2.7"
	rel := makeRelease(tag, "", "", "2026-12-31T05:00:00Z", false, false, makeAsset(tag, name, 100, ""))
	wrongURL := rel.Assets[0]
	wrongURL.BrowserDownloadURL += "?other=1"
	unfinished := rel.Assets[0]
	unfinished.State = "starter"
	invalid := rel
	invalid.Assets = []githubAsset{wrongURL, unfinished, makeAsset("v0.2.8", name, 100, "")}
	unpublished := rel
	unpublished.PublishedAt = ""
	catalog := ResolveDownloadsCatalog([]githubRelease{invalid, unpublished}, time.Now())
	require.Equal(t, "unavailable", pkgByID(t, catalog, "macos_arm64").Status)
	require.Empty(t, catalog.Releases)
}

func TestDownloadsNoZipFromPreviousVersion(t *testing.T) {
	old := makeRelease("v0.2.6", "", "", "2026-12-30T01:24:23Z", false, false,
		makeAsset("v0.2.6", "OpenMo-0.2.6-darwin-arm64.dmg", 100, ""),
		makeAsset("v0.2.6", "OpenMo-0.2.6-darwin-arm64.zip", 110, ""))
	latest := makeRelease("v0.2.7", "", "", "2026-12-31T01:24:23Z", false, false,
		makeAsset("v0.2.7", "OpenMo-0.2.7-darwin-arm64.dmg", 120, ""))
	arm := pkgByID(t, ResolveDownloadsCatalog([]githubRelease{old, latest}, time.Now()), "macos_arm64")
	require.Equal(t, "0.2.7", arm.Version)
	require.Empty(t, arm.Alternates)
}
