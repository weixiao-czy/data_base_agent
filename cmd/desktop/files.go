package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"time"

	"github.com/wailsapp/wails/v2/pkg/runtime"
	"github.com/weixiao-czy/data_base_agent/internal/litmap"
)

// Write a complete sibling before replacing an existing conversation or settings file.
func saveJSON(path string, value any) error {
	data, err := json.MarshalIndent(value, "", "  ")
	if err != nil {
		return err
	}
	dir := filepath.Dir(path)
	if err = os.MkdirAll(dir, 0700); err != nil {
		return err
	}
	f, err := os.CreateTemp(dir, ".save-*")
	if err != nil {
		return err
	}
	defer os.Remove(f.Name())
	_, err = f.Write(data)
	if closeErr := f.Close(); err == nil {
		err = closeErr
	}
	if err != nil {
		return err
	}
	return os.Rename(f.Name(), path)
}

var safeID = regexp.MustCompile("^[0-9a-fA-F_-]{8,64}$")

func (a *App) historyPath(id string) (string, error) {
	if !safeID.MatchString(id) {
		return "", errors.New("无效的对话编号")
	}
	return filepath.Join(a.root, "conversations", id+".json"), nil
}
func (a *App) History() ([]json.RawMessage, error) {
	files, err := filepath.Glob(filepath.Join(a.root, "conversations", "*.json"))
	if err != nil {
		return nil, err
	}
	result := []json.RawMessage{}
	for _, file := range files {
		data, err := os.ReadFile(file)
		if err != nil {
			continue
		}
		var item struct {
			ID string `json:"id"`
		}
		if json.Unmarshal(data, &item) == nil && safeID.MatchString(item.ID) && filepath.Base(file) == item.ID+".json" {
			result = append(result, data)
		}
	}
	return result, nil
}
func (a *App) SaveConversation(raw string) error {
	var item struct {
		ID string `json:"id"`
	}
	if err := json.Unmarshal([]byte(raw), &item); err != nil {
		return err
	}
	path, err := a.historyPath(item.ID)
	if err != nil {
		return err
	}
	return saveJSON(path, json.RawMessage(raw))
}
func (a *App) Archive(id string) error {
	path, err := a.historyPath(id)
	if err != nil {
		return err
	}
	trash := filepath.Join(a.root, "trash")
	if err = os.MkdirAll(trash, 0700); err != nil {
		return err
	}
	return os.Rename(path, filepath.Join(trash, fmt.Sprintf("%s-%d.json", id, time.Now().UnixNano())))
}
func (a *App) Export(ext, content string) (string, error) {
	if !slices.Contains([]string{"txt", "bib", "json", "yaml"}, ext) {
		return "", errors.New("文件类型无效")
	}
	name, err := runtime.SaveFileDialog(a.ctx, runtime.SaveDialogOptions{
		Title: "导出研究资料", DefaultFilename: "literature-" + time.Now().Format("20060102-150405") + "." + ext,
		Filters: []runtime.FileFilter{{DisplayName: strings.ToUpper(ext), Pattern: "*." + ext}},
	})
	if err != nil || name == "" {
		return "", err
	}
	if !strings.EqualFold(filepath.Ext(name), "."+ext) {
		return "", errors.New("请保留所选文件扩展名")
	}
	return name, os.WriteFile(name, []byte(content), 0600)
}

type Document struct {
	Topic string       `json:"topic"`
	HTML  string       `json:"html"`
	Path  string       `json:"path"`
	Stats litmap.Stats `json:"stats"`
}

func (a *App) saveMap(m *litmap.Map) (*Document, error) {
	if err := os.MkdirAll(a.maps, 0700); err != nil {
		return nil, err
	}
	name := regexp.MustCompile("[^a-zA-Z0-9一-龥_-]+").ReplaceAllString(m.Topic, "_")
	runes := []rune(name)
	base := filepath.Join(a.maps, string(runes[:min(len(runes), 36)])+"_"+time.Now().Format("20060102_150405.000000"))
	html := m.HTML()
	if err := saveJSON(base+".json", m); err != nil {
		return nil, err
	}
	if err := os.WriteFile(base+".md", []byte(m.Markdown()), 0600); err != nil {
		return nil, err
	}
	if err := os.WriteFile(base+".html", []byte(html), 0600); err != nil {
		return nil, err
	}
	return &Document{m.Topic, html, base + ".html", m.Stats}, nil
}

func (a *App) Recent() []string {
	entries, _ := os.ReadDir(a.maps)
	dates := map[string]time.Time{}
	paths := []string{}
	add := func(path string) {
		if _, ok := dates[path]; ok {
			return
		}
		if info, err := os.Stat(path); err == nil && info.Mode().IsRegular() {
			paths = append(paths, path)
			dates[path] = info.ModTime()
		}
	}
	for _, e := range entries {
		if strings.EqualFold(filepath.Ext(e.Name()), ".html") {
			add(filepath.Join(a.maps, e.Name()))
		}
	}
	var history []string
	data, _ := os.ReadFile(filepath.Join(a.root, "recent-maps.json"))
	if json.Unmarshal(data, &history) == nil {
		for _, p := range history {
			add(p)
		}
	}
	slices.SortFunc(paths, func(a, b string) int { return dates[b].Compare(dates[a]) })
	return paths[:min(12, len(paths))]
}

func (a *App) OpenMap(path string) (*Document, error) {
	var err error
	recent := a.Recent()
	if path == "" {
		dir := a.maps
		if len(recent) > 0 {
			dir = filepath.Dir(recent[0])
		}
		if _, err := os.Stat(dir); err != nil {
			dir = ""
		}
		path, err = runtime.OpenFileDialog(a.ctx, runtime.OpenDialogOptions{
			Title: "导入文献地图", DefaultDirectory: dir,
			Filters: []runtime.FileFilter{{DisplayName: "文献地图", Pattern: "*.html;*.htm;*.json"}},
		})
		if path == "" || err != nil {
			return nil, err
		}
	} else if !slices.Contains(recent, path) {
		return nil, errors.New("地图不可用，请重新导入")
	}
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	data, err := io.ReadAll(io.LimitReader(f, litmap.MaxFileSize+1))
	if err != nil {
		return nil, err
	}
	m, err := litmap.Parse(data)
	if err != nil {
		return nil, err
	}
	if !slices.Contains(recent, path) {
		if err := saveJSON(filepath.Join(a.root, "recent-maps.json"), append([]string{path}, recent...)); err != nil {
			return nil, err
		}
	}
	return &Document{m.Topic, m.HTML(), path, m.Stats}, nil
}
