package main

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"runtime"
	"strconv"
	"strings"
	"time"
)

const (
	AppVersion         = "v0.1.8.7"
	githubReleaseAPI   = "https://api.github.com/repos/QAbot-zh/code-switch/releases/latest"
	githubReleasePage  = "https://github.com/QAbot-zh/code-switch/releases"
	versionHTTPTimeout = 15 * time.Second
)

// UpdateInfo 描述版本检查结果与当前平台推荐安装包信息。
type UpdateInfo struct {
	CurrentVersion string `json:"current_version"`
	LatestVersion  string `json:"latest_version"`
	HasUpdate      bool   `json:"has_update"`
	ReleaseURL     string `json:"release_url"`
	DownloadURL    string `json:"download_url"`
	AssetName      string `json:"asset_name"`
	ReleaseNotes   string `json:"release_notes"`
	PublishedAt    string `json:"published_at"`
}

type githubReleaseAsset struct {
	Name               string `json:"name"`
	BrowserDownloadURL string `json:"browser_download_url"`
}

type githubReleaseResponse struct {
	TagName     string               `json:"tag_name"`
	HTMLURL     string               `json:"html_url"`
	Body        string               `json:"body"`
	PublishedAt string               `json:"published_at"`
	Assets      []githubReleaseAsset `json:"assets"`
}

type VersionService struct {
	version        string
	releaseAPIURL  string
	releasePageURL string
	httpClient     *http.Client
}

func NewVersionService() *VersionService {
	return &VersionService{
		version:        AppVersion,
		releaseAPIURL:  githubReleaseAPI,
		releasePageURL: githubReleasePage,
		httpClient:     &http.Client{Timeout: versionHTTPTimeout},
	}
}

func (vs *VersionService) CurrentVersion() string {
	if vs == nil || vs.version == "" {
		return AppVersion
	}
	return vs.version
}

// CheckForUpdate 请求 GitHub Releases API 检查最新版本并匹配当前平台安装包。
func (vs *VersionService) CheckForUpdate() (UpdateInfo, error) {
	return vs.checkForUpdateForPlatform(runtime.GOOS, runtime.GOARCH)
}

func (vs *VersionService) checkForUpdateForPlatform(goos, goarch string) (UpdateInfo, error) {
	current := vs.CurrentVersion()
	fallbackPage := githubReleasePage
	if vs != nil && vs.releasePageURL != "" {
		fallbackPage = vs.releasePageURL
	}
	info := UpdateInfo{
		CurrentVersion: current,
		ReleaseURL:     fallbackPage,
		DownloadURL:    fallbackPage,
	}

	apiURL := githubReleaseAPI
	if vs != nil && vs.releaseAPIURL != "" {
		apiURL = vs.releaseAPIURL
	}
	client := &http.Client{Timeout: versionHTTPTimeout}
	if vs != nil && vs.httpClient != nil {
		client = vs.httpClient
	}

	ctx, cancel := context.WithTimeout(context.Background(), versionHTTPTimeout)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, apiURL, nil)
	if err != nil {
		return info, fmt.Errorf("build release request: %w", err)
	}
	req.Header.Set("Accept", "application/vnd.github+json")
	req.Header.Set("User-Agent", "CodeSwitch/"+current)

	resp, err := client.Do(req)
	if err != nil {
		return info, fmt.Errorf("fetch latest release: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return info, fmt.Errorf("github release api returned %s", resp.Status)
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return info, fmt.Errorf("read release body: %w", err)
	}

	var release githubReleaseResponse
	if err := json.Unmarshal(body, &release); err != nil {
		return info, fmt.Errorf("parse release json: %w", err)
	}

	latestTag := strings.TrimSpace(release.TagName)
	info.LatestVersion = latestTag
	info.ReleaseNotes = strings.TrimSpace(release.Body)
	info.PublishedAt = strings.TrimSpace(release.PublishedAt)
	if strings.TrimSpace(release.HTMLURL) != "" {
		info.ReleaseURL = strings.TrimSpace(release.HTMLURL)
		info.DownloadURL = info.ReleaseURL
	}

	if latestTag != "" && compareSemver(current, latestTag) < 0 {
		info.HasUpdate = true
	}

	if assetName, downloadURL := matchPlatformAsset(goos, goarch, release.Assets); downloadURL != "" {
		info.AssetName = assetName
		info.DownloadURL = downloadURL
	}

	return info, nil
}

func compareSemver(current, remote string) int {
	curParts := parseVersionParts(current)
	remParts := parseVersionParts(remote)
	maxLen := len(curParts)
	if len(remParts) > maxLen {
		maxLen = len(remParts)
	}
	for i := 0; i < maxLen; i++ {
		var a, b int
		if i < len(curParts) {
			a = curParts[i]
		}
		if i < len(remParts) {
			b = remParts[i]
		}
		if a < b {
			return -1
		}
		if a > b {
			return 1
		}
	}
	return 0
}

func parseVersionParts(raw string) []int {
	cleaned := strings.TrimSpace(raw)
	cleaned = strings.TrimPrefix(cleaned, "v")
	cleaned = strings.TrimPrefix(cleaned, "V")
	if idx := strings.IndexAny(cleaned, "-+"); idx >= 0 {
		cleaned = cleaned[:idx]
	}
	if cleaned == "" {
		return []int{0}
	}
	segments := strings.Split(cleaned, ".")
	parts := make([]int, len(segments))
	for i, seg := range segments {
		n, err := strconv.Atoi(strings.TrimSpace(seg))
		if err != nil {
			n = 0
		}
		parts[i] = n
	}
	return parts
}

func matchPlatformAsset(goos, goarch string, assets []githubReleaseAsset) (string, string) {
	pick := func(matcher func(lowerName string) bool) (string, string) {
		for _, a := range assets {
			if strings.TrimSpace(a.BrowserDownloadURL) == "" {
				continue
			}
			if matcher(strings.ToLower(strings.TrimSpace(a.Name))) {
				return a.Name, a.BrowserDownloadURL
			}
		}
		return "", ""
	}

	switch goos {
	case "windows":
		if name, url := pick(func(n string) bool {
			return strings.HasSuffix(n, ".exe") && strings.Contains(n, "installer")
		}); url != "" {
			return name, url
		}
		return pick(func(n string) bool {
			return strings.HasSuffix(n, ".exe")
		})
	case "darwin":
		archTokens := []string{strings.ToLower(goarch)}
		if goarch == "amd64" {
			archTokens = append(archTokens, "x64", "x86_64")
		}
		if name, url := pick(func(n string) bool {
			if !strings.HasSuffix(n, ".zip") && !strings.HasSuffix(n, ".dmg") {
				return false
			}
			if !strings.Contains(n, "macos") && !strings.Contains(n, "darwin") {
				return false
			}
			for _, tok := range archTokens {
				if strings.Contains(n, tok) {
					return true
				}
			}
			return false
		}); url != "" {
			return name, url
		}
		return pick(func(n string) bool {
			return (strings.Contains(n, "macos") || strings.Contains(n, "darwin")) &&
				(strings.HasSuffix(n, ".zip") || strings.HasSuffix(n, ".dmg"))
		})
	case "linux":
		for _, ext := range []string{".deb", ".rpm", ".pkg.tar.zst", ".appimage"} {
			suffix := ext
			if name, url := pick(func(n string) bool {
				return strings.HasSuffix(n, suffix)
			}); url != "" {
				return name, url
			}
		}
	}
	return "", ""
}
