package handler

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"regexp"
	"strings"
	"sync"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/pkg/response"
	"github.com/gin-gonic/gin"
	"golang.org/x/mod/semver"
	"golang.org/x/sync/singleflight"
)

const (
	// OpenMoReleasesRepo is the fixed official GitHub repository hosting OpenMo installers.
	OpenMoReleasesRepo = "heiyuan0801/cindy"
	// OpenMoReleasesPageURL is the official fallback URL when GitHub API is unavailable.
	OpenMoReleasesPageURL = "https://github.com/" + OpenMoReleasesRepo + "/releases"

	defaultGitHubReleasesAPIURL = "https://api.github.com/repos/" + OpenMoReleasesRepo + "/releases"
	downloadCacheFreshTTL       = 5 * time.Minute
	downloadCacheStaleTTL       = 24 * time.Hour
	downloadFetchTimeout        = 8 * time.Second
	downloadRetryDelay          = 30 * time.Second
	downloadMaxResponseBytes    = 2 << 20
	downloadPageSize            = 30
	downloadMaxPages            = 3
	downloadMaxNotesLen         = 8192
)

var sha256Pattern = regexp.MustCompile(`^sha256:([0-9a-fA-F]{64})$`)

// DownloadAlternate represents an optional secondary asset for a platform (such as macOS ZIP archive).
type DownloadAlternate struct {
	Kind        string `json:"kind"`
	FileName    string `json:"file_name"`
	DownloadURL string `json:"download_url"`
	Size        int64  `json:"size"`
	SHA256      string `json:"sha256,omitempty"`
}

// DownloadPackage describes the latest verified stable package for a specific platform and architecture.
type DownloadPackage struct {
	ID          string              `json:"id"`
	Channel     string              `json:"channel"`
	Platform    string              `json:"platform"`
	Arch        string              `json:"arch"`
	Format      string              `json:"format,omitempty"`
	Status      string              `json:"status"`
	Version     string              `json:"version,omitempty"`
	Tag         string              `json:"tag,omitempty"`
	PublishedAt string              `json:"published_at,omitempty"`
	FileName    string              `json:"file_name,omitempty"`
	DownloadURL string              `json:"download_url,omitempty"`
	ReleaseURL  string              `json:"release_url,omitempty"`
	ChecksumURL string              `json:"checksum_url,omitempty"`
	Size        int64               `json:"size,omitempty"`
	SHA256      string              `json:"sha256,omitempty"`
	Alternates  []DownloadAlternate `json:"alternates,omitempty"`
}

// DownloadReleaseNote summarizes a resolved stable release's notes for display.
type DownloadReleaseNote struct {
	Channel     string `json:"channel"`
	Version     string `json:"version"`
	Tag         string `json:"tag"`
	Name        string `json:"name,omitempty"`
	PublishedAt string `json:"published_at,omitempty"`
	ReleaseURL  string `json:"release_url"`
	ChecksumURL string `json:"checksum_url,omitempty"`
	Body        string `json:"body,omitempty"`
}

// DownloadsCatalog is the public API payload consumed by the /download page.
type DownloadsCatalog struct {
	Repository  string                `json:"repository"`
	ReleasesURL string                `json:"releases_url"`
	FetchedAt   string                `json:"fetched_at"`
	Stale       bool                  `json:"stale"`
	Packages    []DownloadPackage     `json:"packages"`
	Releases    []DownloadReleaseNote `json:"releases"`
}

type githubRelease struct {
	TagName     string        `json:"tag_name"`
	Name        string        `json:"name"`
	Body        string        `json:"body"`
	Draft       bool          `json:"draft"`
	Prerelease  bool          `json:"prerelease"`
	PublishedAt string        `json:"published_at"`
	HTMLURL     string        `json:"html_url"`
	Assets      []githubAsset `json:"assets"`
}

type githubAsset struct {
	State              string `json:"state"`
	Name               string `json:"name"`
	Size               int64  `json:"size"`
	Digest             string `json:"digest"`
	BrowserDownloadURL string `json:"browser_download_url"`
}

type cachedDownloads struct {
	catalog   DownloadsCatalog
	etag      string
	fetchedAt time.Time
}

// DownloadHandler serves cached public GitHub release metadata for OpenMo installers.
type DownloadHandler struct {
	apiBaseURL string
	httpClient *http.Client
	now        func() time.Time
	freshTTL   time.Duration
	staleTTL   time.Duration

	mu      sync.RWMutex
	cache   *cachedDownloads
	retryAt time.Time
	group   singleflight.Group
}

// NewDownloadHandler creates a DownloadHandler backed by the official GitHub Releases API.
func NewDownloadHandler() *DownloadHandler {
	return newDownloadHandlerWithOptions(defaultGitHubReleasesAPIURL, nil, nil, downloadCacheFreshTTL, downloadCacheStaleTTL)
}

func newDownloadHandlerWithOptions(
	apiBaseURL string,
	httpClient *http.Client,
	now func() time.Time,
	freshTTL time.Duration,
	staleTTL time.Duration,
) *DownloadHandler {
	if strings.TrimSpace(apiBaseURL) == "" {
		apiBaseURL = defaultGitHubReleasesAPIURL
	}
	if httpClient == nil {
		httpClient = &http.Client{
			Timeout: downloadFetchTimeout,
			CheckRedirect: func(*http.Request, []*http.Request) error {
				return http.ErrUseLastResponse
			},
		}
	}
	if now == nil {
		now = time.Now
	}
	if freshTTL <= 0 {
		freshTTL = downloadCacheFreshTTL
	}
	if staleTTL <= 0 {
		staleTTL = downloadCacheStaleTTL
	}
	return &DownloadHandler{
		apiBaseURL: strings.TrimRight(apiBaseURL, "/"),
		httpClient: httpClient,
		now:        now,
		freshTTL:   freshTTL,
		staleTTL:   staleTTL,
	}
}

// GetPublicDownloads handles GET /api/v1/public/downloads without requiring authentication.
func (h *DownloadHandler) GetPublicDownloads(c *gin.Context) {
	catalog, err := h.getCatalog(c.Request.Context())
	if err != nil {
		c.Header("Cache-Control", "no-store")
		c.JSON(http.StatusServiceUnavailable, response.Response{
			Code:    http.StatusServiceUnavailable,
			Message: "Unable to load latest release metadata right now.",
			Reason:  "DOWNLOADS_UNAVAILABLE",
			Data: gin.H{
				"repository":   OpenMoReleasesRepo,
				"releases_url": OpenMoReleasesPageURL,
			},
		})
		return
	}

	if catalog.Stale {
		c.Header("Cache-Control", "public, max-age=30")
	} else {
		c.Header("Cache-Control", "public, max-age=60, stale-while-revalidate=300")
	}
	response.Success(c, catalog)
}

func (h *DownloadHandler) getCatalog(ctx context.Context) (DownloadsCatalog, error) {
	now := h.now().UTC()
	h.mu.RLock()
	cached := h.cache
	h.mu.RUnlock()

	if cached != nil && now.Sub(cached.fetchedAt) < h.freshTTL {
		out := cached.catalog
		out.Stale = false
		return out, nil
	}

	val, err, _ := h.group.Do("openmo-downloads", func() (any, error) {
		// Re-check cache after entering singleflight in case another goroutine just refreshed it.
		checkNow := h.now().UTC()
		h.mu.RLock()
		current := h.cache
		retryAt := h.retryAt
		h.mu.RUnlock()
		if current != nil && checkNow.Sub(current.fetchedAt) < h.freshTTL {
			out := current.catalog
			out.Stale = false
			return out, nil
		}

		if checkNow.Before(retryAt) {
			return h.onFetchFailure(current, checkNow, errors.New("release feed temporarily unavailable"))
		}
		fetchCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), downloadFetchTimeout)
		defer cancel()

		var priorETag string
		if current != nil {
			priorETag = current.etag
		}

		releases, etag, notModified, fetchErr := h.fetchGitHubReleases(fetchCtx, priorETag)
		if fetchErr != nil {
			h.mu.Lock()
			h.retryAt = h.now().UTC().Add(downloadRetryDelay)
			h.mu.Unlock()
			return h.onFetchFailure(current, h.now().UTC(), fetchErr)
		}

		refreshedAt := h.now().UTC()
		var catalog DownloadsCatalog
		if notModified && current != nil {
			catalog = current.catalog
			catalog.FetchedAt = refreshedAt.Format(time.RFC3339)
		} else {
			catalog = ResolveDownloadsCatalog(releases, refreshedAt)
		}
		h.mu.Lock()
		h.cache = &cachedDownloads{
			catalog:   catalog,
			etag:      etag,
			fetchedAt: refreshedAt,
		}
		h.mu.Unlock()
		return catalog, nil
	})
	if err != nil {
		return DownloadsCatalog{}, err
	}
	catalog, ok := val.(DownloadsCatalog)
	if !ok {
		return DownloadsCatalog{}, errors.New("unexpected downloads catalog type")
	}
	return catalog, nil
}

func (h *DownloadHandler) onFetchFailure(cached *cachedDownloads, now time.Time, err error) (DownloadsCatalog, error) {
	if cached == nil || now.Sub(cached.fetchedAt) >= h.staleTTL {
		return DownloadsCatalog{}, err
	}
	result := cached.catalog
	result.Stale = true
	return result, nil
}

func (h *DownloadHandler) fetchGitHubReleases(ctx context.Context, etag string) ([]githubRelease, string, bool, error) {
	var all []githubRelease
	var firstPageETag string

	for page := 1; page <= downloadMaxPages; page++ {
		pageURL := fmt.Sprintf("%s?per_page=%d&page=%d", h.apiBaseURL, downloadPageSize, page)
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, pageURL, nil)
		if err != nil {
			return nil, "", false, err
		}
		req.Header.Set("Accept", "application/vnd.github+json")
		req.Header.Set("X-GitHub-Api-Version", "2022-11-28")
		req.Header.Set("User-Agent", "OpenMo-Website-Downloads/1.0")
		if page == 1 && etag != "" {
			req.Header.Set("If-None-Match", etag)
		}

		resp, err := h.httpClient.Do(req)
		if err != nil {
			return nil, "", false, err
		}

		body, readErr := io.ReadAll(io.LimitReader(resp.Body, downloadMaxResponseBytes+1))
		_ = resp.Body.Close()

		if page == 1 && etag != "" && resp.StatusCode == http.StatusNotModified {
			return nil, etag, true, nil
		}
		if readErr != nil {
			return nil, "", false, readErr
		}
		if len(body) > downloadMaxResponseBytes {
			return nil, "", false, errors.New("github releases payload exceeded size limit")
		}
		if resp.StatusCode != http.StatusOK {
			return nil, "", false, fmt.Errorf("github releases api returned status %d", resp.StatusCode)
		}

		var pageReleases []githubRelease
		if err := json.Unmarshal(body, &pageReleases); err != nil {
			return nil, "", false, fmt.Errorf("decode github releases: %w", err)
		}
		if pageReleases == nil {
			return nil, "", false, errors.New("unexpected null GitHub releases response")
		}
		if page == 1 {
			firstPageETag = strings.TrimSpace(resp.Header.Get("ETag"))
		} else {
			// An ETag for page one cannot validate assets selected from later pages.
			firstPageETag = ""
		}

		all = append(all, pageReleases...)

		if len(pageReleases) < downloadPageSize || allTargetSlotsResolved(all) {
			break
		}
	}

	return all, firstPageETag, false, nil
}

func allTargetSlotsResolved(releases []githubRelease) bool {
	for _, pkg := range ResolveDownloadsCatalog(releases, time.Time{}).Packages {
		if pkg.Status == "unavailable" {
			return false
		}
	}
	return true
}

type downloadTarget struct {
	id, channel, platform, arch, suffix, format string
}

var downloadTargets = []downloadTarget{
	{"macos_arm64", "desktop", "macos", "arm64", "darwin-arm64.dmg", "dmg"},
	{"macos_x64", "desktop", "macos", "x64", "darwin-x64.dmg", "dmg"},
	{"windows_x64", "desktop", "windows", "x64", "win32-x64-Setup.exe", "exe"},
	{"linux_amd64", "desktop", "linux", "amd64", "linux-amd64.deb", "deb"},
	{"android_apk", "mobile", "android", "universal", "android-release.apk", "apk"},
}

func ResolveDownloadsCatalog(releases []githubRelease, fetchedAt time.Time) DownloadsCatalog {
	catalog := DownloadsCatalog{Repository: OpenMoReleasesRepo, ReleasesURL: OpenMoReleasesPageURL, Releases: []DownloadReleaseNote{}}
	if !fetchedAt.IsZero() {
		catalog.FetchedAt = fetchedAt.UTC().Format(time.RFC3339)
	}
	notes := make(map[string]DownloadReleaseNote)
	for _, target := range downloadTargets {
		pkg := DownloadPackage{ID: target.id, Channel: target.channel, Platform: target.platform, Arch: target.arch, Format: target.format, Status: "unavailable"}
		for _, rel := range releases {
			if rel.Draft || rel.Prerelease || rel.HTMLURL != OpenMoReleasesPageURL+"/tag/"+rel.TagName {
				continue
			}
			if _, err := time.Parse(time.RFC3339, rel.PublishedAt); err != nil {
				continue
			}
			tag := rel.TagName
			if target.channel == "mobile" {
				var ok bool
				tag, ok = strings.CutPrefix(tag, "openmo-mobile-")
				if !ok {
					continue
				}
			}
			if tag == "" || semver.Canonical(tag) != tag || semver.Prerelease(tag) != "" || semver.Compare(tag, "v"+pkg.Version) <= 0 {
				continue
			}
			version := strings.TrimPrefix(tag, "v")
			asset, ok := findTrustedAsset(rel, "OpenMo-"+version+"-"+target.suffix)
			if !ok {
				continue
			}
			checksum, _ := findTrustedAsset(rel, "SHA256SUMS.txt")
			if target.channel == "mobile" {
				if mobile, ok := findTrustedAsset(rel, "SHA256SUMS-android.txt"); ok {
					checksum = mobile
				}
			}
			pkg.Status, pkg.Version, pkg.Tag = "available", version, rel.TagName
			pkg.PublishedAt, pkg.ReleaseURL, pkg.ChecksumURL = rel.PublishedAt, rel.HTMLURL, checksum.BrowserDownloadURL
			pkg.FileName, pkg.Size, pkg.DownloadURL, pkg.SHA256 = asset.Name, asset.Size, asset.BrowserDownloadURL, normalizeSHA256(asset.Digest)
			pkg.Alternates = nil
			if target.platform == "macos" {
				if zip, ok := findTrustedAsset(rel, strings.TrimSuffix(asset.Name, ".dmg")+".zip"); ok {
					pkg.Alternates = []DownloadAlternate{{Kind: "zip", FileName: zip.Name, Size: zip.Size, DownloadURL: zip.BrowserDownloadURL, SHA256: normalizeSHA256(zip.Digest)}}
				}
			}
			if semver.Compare(tag, "v"+notes[target.channel].Version) > 0 {
				body := strings.TrimSpace(rel.Body)
				if len(body) > downloadMaxNotesLen {
					body = strings.ToValidUTF8(body[:downloadMaxNotesLen], "")
				}
				notes[target.channel] = DownloadReleaseNote{Channel: target.channel, Version: version, Tag: rel.TagName, Name: rel.Name, PublishedAt: rel.PublishedAt, ReleaseURL: rel.HTMLURL, ChecksumURL: pkg.ChecksumURL, Body: body}
			}
		}
		catalog.Packages = append(catalog.Packages, pkg)
	}
	catalog.Packages = append(catalog.Packages, DownloadPackage{ID: "ios", Channel: "mobile", Platform: "ios", Arch: "universal", Status: "coming_soon"})
	for _, ch := range []string{"desktop", "mobile"} {
		if n, ok := notes[ch]; ok {
			catalog.Releases = append(catalog.Releases, n)
		}
	}
	return catalog
}

func findTrustedAsset(rel githubRelease, exactName string) (githubAsset, bool) {
	expected := OpenMoReleasesPageURL + "/download/" + rel.TagName + "/" + exactName
	for _, asset := range rel.Assets {
		if asset.Name == exactName && asset.State == "uploaded" && asset.Size > 0 && asset.BrowserDownloadURL == expected {
			return asset, true
		}
	}
	return githubAsset{}, false
}

func normalizeSHA256(digest string) string {
	m := sha256Pattern.FindStringSubmatch(strings.TrimSpace(digest))
	if m == nil {
		return ""
	}
	return strings.ToLower(m[1])
}
