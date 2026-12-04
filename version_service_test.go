package main

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestVersionCompareSemver(t *testing.T) {
	cases := []struct {
		cur, rem string
		want     int
	}{
		{"v0.1.8.7", "v0.1.8.8", -1},
		{"v0.1.8.7", "v0.1.8.7", 0},
		{"v0.1.8.8", "v0.1.8.7", 1},
		{"v0.1.8.7", "v0.2.0", -1},
		{"0.1.8.7", "v0.1.8.10", -1},
	}
	for _, tc := range cases {
		if got := compareSemver(tc.cur, tc.rem); got != tc.want {
			t.Errorf("compareSemver(%q, %q) = %d, want %d", tc.cur, tc.rem, got, tc.want)
		}
	}
}

func TestVersionServiceCheckForUpdate(t *testing.T) {
	releaseJSON := `{
		"tag_name": "v0.1.9.0",
		"html_url": "https://github.com/QAbot-zh/code-switch/releases/tag/v0.1.9.0",
		"body": "## 更新亮点\n- 新增版本检查",
		"published_at": "2026-12-04T10:00:00Z",
		"assets": [
			{"name": "CodeSwitch.exe", "browser_download_url": "https://example.com/CodeSwitch.exe"},
			{"name": "CodeSwitch-amd64-installer.exe", "browser_download_url": "https://example.com/CodeSwitch-amd64-installer.exe"},
			{"name": "codeswitch-macos-arm64.zip", "browser_download_url": "https://example.com/codeswitch-macos-arm64.zip"},
			{"name": "codeswitch-macos-amd64.zip", "browser_download_url": "https://example.com/codeswitch-macos-amd64.zip"},
			{"name": "codeswitch-linux-amd64.deb", "browser_download_url": "https://example.com/codeswitch-linux-amd64.deb"}
		]
	}`

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(releaseJSON))
	}))
	defer server.Close()

	vs := &VersionService{
		version:        "v0.1.8.7",
		releaseAPIURL:  server.URL,
		releasePageURL: githubReleasePage,
		httpClient:     server.Client(),
	}

	// 1. Windows 优先匹配 installer.exe
	info, err := vs.checkForUpdateForPlatform("windows", "amd64")
	if err != nil {
		t.Fatalf("windows check error: %v", err)
	}
	if !info.HasUpdate || info.LatestVersion != "v0.1.9.0" {
		t.Fatalf("expected HasUpdate=true and v0.1.9.0, got %+v", info)
	}
	if info.AssetName != "CodeSwitch-amd64-installer.exe" || info.DownloadURL != "https://example.com/CodeSwitch-amd64-installer.exe" {
		t.Fatalf("unexpected windows asset: %+v", info)
	}

	// 2. macOS arm64 匹配 macos-arm64.zip
	infoMacArm, err := vs.checkForUpdateForPlatform("darwin", "arm64")
	if err != nil {
		t.Fatalf("darwin/arm64 check error: %v", err)
	}
	if infoMacArm.AssetName != "codeswitch-macos-arm64.zip" {
		t.Fatalf("unexpected darwin/arm64 asset: %+v", infoMacArm)
	}

	// 3. macOS amd64 匹配 macos-amd64.zip
	infoMacAmd, err := vs.checkForUpdateForPlatform("darwin", "amd64")
	if err != nil {
		t.Fatalf("darwin/amd64 check error: %v", err)
	}
	if infoMacAmd.AssetName != "codeswitch-macos-amd64.zip" {
		t.Fatalf("unexpected darwin/amd64 asset: %+v", infoMacAmd)
	}

	// 4. Linux 匹配 .deb
	infoLinux, err := vs.checkForUpdateForPlatform("linux", "amd64")
	if err != nil {
		t.Fatalf("linux check error: %v", err)
	}
	if infoLinux.AssetName != "codeswitch-linux-amd64.deb" {
		t.Fatalf("unexpected linux asset: %+v", infoLinux)
	}

	// 5. 未知平台回退 ReleaseURL
	infoFallback, err := vs.checkForUpdateForPlatform("freebsd", "amd64")
	if err != nil {
		t.Fatalf("fallback check error: %v", err)
	}
	if infoFallback.DownloadURL != infoFallback.ReleaseURL || infoFallback.AssetName != "" {
		t.Fatalf("expected fallback to ReleaseURL, got %+v", infoFallback)
	}

	// 6. 当前版本等于远端版本时 HasUpdate=false
	vs.version = "v0.1.9.0"
	infoLatest, err := vs.checkForUpdateForPlatform("windows", "amd64")
	if err != nil {
		t.Fatalf("latest check error: %v", err)
	}
	if infoLatest.HasUpdate {
		t.Fatalf("expected HasUpdate=false when versions match, got %+v", infoLatest)
	}
}

func TestVersionServiceCheckForUpdateHTTPError(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "rate limit exceeded", http.StatusForbidden)
	}))
	defer server.Close()

	vs := &VersionService{
		version:        "v0.1.8.7",
		releaseAPIURL:  server.URL,
		releasePageURL: githubReleasePage,
		httpClient:     server.Client(),
	}
	if _, err := vs.checkForUpdateForPlatform("windows", "amd64"); err == nil {
		t.Fatalf("expected error on 403 response")
	}
}
