package main

import (
	"crypto/sha256"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

type fakeRelease func(*http.Request) (*http.Response, error)

func (fn fakeRelease) RoundTrip(r *http.Request) (*http.Response, error) { return fn(r) }

const sample = "mock release payload"

func releaseClient(t *testing.T, tag, content string) *http.Client {
	t.Helper()
	c := updateClient()
	c.Transport = fakeRelease(func(r *http.Request) (*http.Response, error) {
		if r.Header.Get("Authorization") != "" || r.URL.RawQuery != "" || r.Method != "GET" {
			t.Error("unexpected user information")
		}
		body := content
		url := "https://github.com/" + repository + "/releases/download/" + tag + "/" + assetName
		if r.URL.String() == latestURL {
			body = fmt.Sprintf(`{"tag_name":"%s","assets":[{"name":"%s","browser_download_url":"%s","digest":"sha256:%x","size":%d}]}`, tag, assetName, url, sha256.Sum256([]byte(sample)), len(sample))
		} else if r.URL.String() != url {
			t.Fatal("unexpected origin")
		}
		return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(body)), ContentLength: -1}, nil
	})
	return c
}

func TestLatestVersion(t *testing.T) {
	for _, v := range []string{"v2.9.0", "v2.10.0", "v2.8.9", "v3.0.0"} {
		info, _, err := latest(t.Context(), releaseClient(t, v, sample), "v2.9.0")
		if err != nil || info.Available != (v == "v2.10.0" || v == "v3.0.0") {
			t.Fatal(v, err, info)
		}
	}
	for _, v := range []string{"v2.10.0-rc.1", "../../../test", "latest", "v2.9.01"} {
		if _, _, err := latest(t.Context(), releaseClient(t, v, sample), "v2.9.0"); err == nil {
			t.Error(v)
		}
	}
	for _, url := range []string{"https://example.com/", "http://release-assets.githubusercontent.com/", "https://release-assets.githubusercontent.com.evil.example/"} {
		req, _ := http.NewRequest("GET", url, nil)
		if updateClient().CheckRedirect(req, nil) == nil {
			t.Error("accepted", url)
		}
	}
}

func TestDownloadAndRestart(t *testing.T) {
	for _, body := range []string{"short", sample + "!", strings.Repeat("x", len(sample)), sample} {
		dir := t.TempDir()
		c := releaseClient(t, "v2.10.0", body)
		_, a, err := latest(t.Context(), c, "v2.9.0")
		if err != nil {
			t.Fatal(err)
		}
		path, err := a.download(t.Context(), c, dir, func(int) {})
		if body != sample {
			files, _ := os.ReadDir(dir)
			if err == nil || len(files) > 0 {
				t.Fatal("corrupt file accepted or left behind")
			}
			continue
		}
		if err != nil {
			t.Fatal(err)
		}
		u := updater{target: a, staged: path}
		exe := filepath.Join(dir, "my app.exe")
		if err = os.WriteFile(exe, []byte("original"), 0600); err != nil {
			t.Fatal(err)
		}
		expect := func(name, content string) {
			t.Helper()
			data, e := os.ReadFile(name)
			if e != nil || string(data) != content {
				t.Fatal(name, e)
			}
		}
		if u.install(exe, func(string) error { return errors.New("failed start") }) == nil {
			t.Fatal("expected rollback")
		}
		expect(exe, "original")
		if err = os.WriteFile(path, []byte("tampered"), 0600); err != nil {
			t.Fatal(err)
		}
		if u.install(exe, func(string) error { t.Fatal("ran tampered file"); return nil }) == nil {
			t.Fatal("tampering not detected")
		}
		expect(exe, "original")
		if err = os.WriteFile(path, []byte(sample), 0600); err != nil {
			t.Fatal(err)
		}
		if err = u.install(exe, func(p string) error { expect(p, sample); return nil }); err != nil {
			t.Fatal(err)
		}
		expect(exe+"."+currentTag+".bak", "original")
		expect(exe, sample)
	}
}

func TestLiveReleaseDownload(t *testing.T) {
	if os.Getenv("RELEASE_DOWNLOAD_TEST") != "1" {
		t.Skip("opt in to download public GitHub asset")
	}
	info, target, err := latest(t.Context(), updateClient(), "v0.0.0")
	if err != nil || !info.Available {
		t.Fatal(info, err)
	}
	if _, err = target.download(t.Context(), updateClient(), t.TempDir(), func(int) {}); err != nil {
		t.Fatal(err)
	}
	t.Log(info.Latest, target.Size, "verified")
}
