package main

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"go/version"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
	"time"

	"github.com/wailsapp/wails/v2/pkg/runtime"
	"github.com/weixiao-czy/data_base_agent/internal/release"
)

const (
	currentTag = "v" + release.Version
	repository = "weixiao-czy/LiteratureAgent"
	latestURL  = "https://api.github.com/repos/" + repository + "/releases/latest"
	assetName  = "LiteratureSearchAgent.exe"
)

var stableTag = regexp.MustCompile(`^v(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)$`)
var errBusy = errors.New("正在处理更新，请稍候")
var errCheck = errors.New("暂时无法连接 GitHub，请稍后重试")
var errInvalid = errors.New("发布信息不完整，无法安全下载")
var errVerify = errors.New("文件大小或 SHA-256 校验失败，已阻止更新")

type asset struct {
	Name   string `json:"name"`
	URL    string `json:"browser_download_url"`
	Digest string `json:"digest"`
	Size   int64  `json:"size"`
}

type UpdateInfo struct {
	Latest    string `json:"latest"`
	Available bool   `json:"available"`
	Size      int64  `json:"size"`
}

// Paths, URLs and file hashes stay on the Go side of the WebView bridge.
type updater struct {
	mu     sync.Mutex
	cancel context.CancelFunc
	target asset
	staged string
}

func updateClient() *http.Client {
	return &http.Client{CheckRedirect: func(req *http.Request, via []*http.Request) error {
		if len(via) > 3 || req.URL.Scheme != "https" || req.URL.User != nil || req.URL.Host != "release-assets.githubusercontent.com" {
			return errInvalid
		}
		return nil
	}}
}

func request(ctx context.Context, client *http.Client, url string) (*http.Response, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, errInvalid
	}
	req.Header.Set("User-Agent", "LiteratureAgent-Updater")
	resp, err := client.Do(req)
	if err != nil {
		return nil, errCheck
	}
	if resp.StatusCode != http.StatusOK {
		resp.Body.Close()
		if resp.StatusCode == 403 || resp.StatusCode == 429 {
			return nil, errors.New("GitHub 暂时限制了访问，请稍后重试")
		}
		return nil, errCheck
	}
	return resp, nil
}

func latest(ctx context.Context, client *http.Client, current string) (UpdateInfo, asset, error) {
	var info UpdateInfo
	resp, err := request(ctx, client, latestURL)
	if err != nil {
		return info, asset{}, err
	}
	defer resp.Body.Close()
	var data struct {
		Tag               string `json:"tag_name"`
		Draft, Prerelease bool
		Assets            []asset
	}
	if json.NewDecoder(io.LimitReader(resp.Body, 1<<20)).Decode(&data) != nil || data.Draft || data.Prerelease || !stableTag.MatchString(data.Tag) {
		return info, asset{}, errInvalid
	}
	info.Latest = data.Tag
	if version.Compare("go"+data.Tag[1:], "go"+current[1:]) <= 0 {
		return info, asset{}, nil
	}
	expected := "https://github.com/" + repository + "/releases/download/" + data.Tag + "/" + assetName
	for _, a := range data.Assets {
		if a.Name != assetName || a.URL != expected || a.Size <= 0 || a.Size > 256<<20 {
			continue
		}
		digest, err := hex.DecodeString(strings.TrimPrefix(a.Digest, "sha256:"))
		if err != nil || len(digest) != sha256.Size || !strings.HasPrefix(a.Digest, "sha256:") {
			continue
		}
		info.Available = true
		info.Size = a.Size
		return info, a, nil
	}
	return UpdateInfo{}, asset{}, errInvalid
}

func (a *App) CheckUpdate() (UpdateInfo, error) {
	u := &a.updates
	if !u.mu.TryLock() {
		return UpdateInfo{}, errBusy
	}
	defer u.mu.Unlock()
	ctx, cancel := context.WithTimeout(a.ctx, 12*time.Second)
	defer cancel()
	info, target, err := latest(ctx, updateClient(), currentTag)
	if err == nil {
		u.target = target
	}
	return info, err
}

func (target asset) verify(path string) error {
	f, err := os.Open(path)
	if err != nil {
		return errVerify
	}
	defer f.Close()
	stat, err := f.Stat()
	if err != nil || !stat.Mode().IsRegular() || stat.Size() != target.Size {
		return errVerify
	}
	h := sha256.New()
	if _, err = io.Copy(h, io.LimitReader(f, target.Size+1)); err != nil || target.Digest != fmt.Sprintf("sha256:%x", h.Sum(nil)) {
		return errVerify
	}
	return nil
}

func (target asset) download(ctx context.Context, client *http.Client, dir string, progress func(int)) (string, error) {
	if target.URL == "" {
		return "", errInvalid
	}
	resp, err := request(ctx, client, target.URL)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	if resp.ContentLength >= 0 && resp.ContentLength != target.Size {
		return "", errVerify
	}
	file, err := os.CreateTemp(dir, ".literature-*.part")
	if err != nil {
		return "", errors.New("程序目录不可写，请将 EXE 移至可写目录或从 GitHub 手动下载")
	}
	path := file.Name()
	complete := false
	defer func() {
		file.Close()
		if !complete {
			os.Remove(path)
		}
	}()
	input := io.LimitReader(resp.Body, target.Size+1)
	var total int64
	for total < target.Size {
		n, err := io.CopyN(file, input, min(256<<10, target.Size-total))
		if err != nil {
			return "", errors.New("下载中断，请检查网络和磁盘空间后重试")
		}
		total += n
		progress(int(100 * total / target.Size))
	}
	if n, err := io.Copy(io.Discard, input); err != nil || n != 0 || file.Close() != nil || target.verify(path) != nil {
		return "", errVerify
	}
	complete = true
	return path, nil
}

func (a *App) DownloadUpdate() error {
	u := &a.updates
	if !u.mu.TryLock() {
		return errBusy
	}
	defer u.mu.Unlock()
	if u.staged != "" && u.target.verify(u.staged) == nil {
		return nil
	}
	ctx, cancel := context.WithTimeout(a.ctx, 5*time.Minute)
	a.mu.Lock()
	u.cancel = cancel
	a.mu.Unlock()
	defer func() { a.mu.Lock(); u.cancel = nil; a.mu.Unlock() }()
	defer cancel()
	path, err := u.target.download(ctx, updateClient(), filepath.Dir(a.executable), func(p int) { runtime.EventsEmit(a.ctx, "update-progress", p) })
	if err == nil {
		u.staged = path
	}
	return err
}

// Keep the original path for shortcuts and MCP. Windows permits renaming
// a running EXE. If the directory is locked, leave the current app running.
func (u *updater) install(exe string, start func(string) error) error {
	if u.staged == "" || u.target.URL == "" || u.target.verify(u.staged) != nil {
		return errVerify
	}
	backup := exe + "." + currentTag + ".bak"
	if _, err := os.Lstat(backup); !os.IsNotExist(err) {
		return errors.New("已有同名备份，请先移走 " + filepath.Base(backup))
	}
	if err := os.Rename(exe, backup); err != nil {
		return errors.New("无法备份当前版本，请关闭其他实例或手动更新")
	}
	rollback := func() error {
		if os.Rename(backup, exe) != nil {
			return errors.New("恢复失败，请将 " + filepath.Base(backup) + " 改回原文件名")
		}
		return errors.New("未能启动新版，已恢复原文件")
	}
	if os.Rename(u.staged, exe) != nil {
		return rollback()
	}
	if u.target.verify(exe) != nil || start(exe) != nil {
		if os.Rename(exe, u.staged) != nil {
			return errors.New("请从备份恢复原文件：" + filepath.Base(backup))
		}
		return rollback()
	}
	u.staged = ""
	return nil
}

func (a *App) RunUpdate() error {
	if a.pdfDirty.Load() {
		return errors.New("请先另存 PDF 批注或关闭文件，再重启更新")
	}
	u := &a.updates
	if !u.mu.TryLock() {
		return errBusy
	}
	defer u.mu.Unlock()
	err := u.install(a.executable, func(path string) error {
		cmd := exec.Command(path)
		cmd.Dir = filepath.Dir(path)
		return cmd.Start()
	})
	if err == nil {
		runtime.Quit(a.ctx)
	}
	return err
}

// A verified download is kept only for this session until the user confirms.
func (a *App) closeUpdate() {
	u := &a.updates
	a.mu.Lock()
	if u.cancel != nil {
		u.cancel()
	}
	a.mu.Unlock()
	u.mu.Lock()
	defer u.mu.Unlock()
	if u.staged != "" {
		os.Remove(u.staged)
	}
}
