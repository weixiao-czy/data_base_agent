package main

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/weixiao-czy/data_base_agent/internal/litmap"
	"github.com/weixiao-czy/data_base_agent/internal/search"
)

func testApp(t *testing.T) *App {
	dir := t.TempDir()
	a := &App{ctx: t.Context(), root: dir, maps: filepath.Join(dir, "maps"), jobs: map[string]context.CancelFunc{}, slots: make(chan struct{}, 3)}
	if _, err := a.LoadSettings(); err != nil {
		t.Fatal(err)
	}
	return a
}

func TestSettingsAndCredentialIsolation(t *testing.T) {
	a := testApp(t)
	cfg := a.config
	cfg.Key = "test-value"
	view, err := a.SaveSettings(cfg, false, false)
	if err != nil || !view.HasKey || view.Values.Key != "" {
		t.Fatal("credentials exposed or not saved", err)
	}
	cfg = view.Values
	cfg.Base = "https://example.org"
	if _, err := a.SaveSettings(cfg, false, false); err == nil {
		t.Fatal("changed destination without new credentials")
	}
	if _, err := a.SaveSettings(cfg, true, false); err != nil {
		t.Fatal(err)
	}
	view, err = a.LoadSettings()
	if err != nil || view.HasKey {
		t.Fatal("clear did not persist", err)
	}
}
func TestHistory(t *testing.T) {
	a := testApp(t)
	if err := a.SaveConversation(`{"id":"../outside"}`); err == nil {
		t.Fatal("bad path accepted")
	}
	for _, id := range []string{"20261224_151514_2", "03587a49-c6cb-4188-8764-e45f4823516a"} {
		raw := `{"id":"` + id + `","messages":[],"title":"中文"}`
		if err := a.SaveConversation(raw); err != nil {
			t.Fatal(err)
		}
		items, err := a.History()
		if err != nil || len(items) != 1 || !json.Valid(items[0]) {
			t.Fatal(items, err)
		}
		if err = a.Archive(id); err != nil {
			t.Fatal(err)
		}
	}
	items, err := os.ReadDir(filepath.Join(a.root, "trash"))
	if err != nil || len(items) != 2 {
		t.Fatal("backup missing", err)
	}
}
func TestOfflineActionsAndMapImport(t *testing.T) {
	a := testApp(t)
	r := Request{ID: "test", Topic: "neural networks", Action: "restate"}
	reply, err := a.Run(r)
	if err != nil || reply.Question == nil {
		t.Fatal(err)
	}
	r.Focus = reply.Question.Options[0].Label
	r.Round = 1
	r.Action = "probe"
	if _, err = a.Run(r); err != nil {
		t.Fatal(err)
	}
	r.Action = "plan"
	if reply, err = a.Run(r); err != nil || reply.Card == nil {
		t.Fatal(err)
	}
	b := litmap.Builder{MaxQueries: 1, Search: func(context.Context, string, int) ([]search.Paper, error) {
		return []search.Paper{{Title: "test paper"}}, nil
	}}
	m, err := b.Build(t.Context(), r.Topic)
	if err != nil {
		t.Fatal(err)
	}
	doc, err := a.saveMap(m)
	if err != nil {
		t.Fatal(err)
	}
	for _, ext := range []string{".json", ".md", ".html"} {
		if _, err = os.Stat(strings.TrimSuffix(doc.Path, ".html") + ext); err != nil {
			t.Fatal(err)
		}
	}
	if err = os.WriteFile(doc.Path, []byte(doc.HTML+"<script>untrusted()</script>"), 0600); err != nil {
		t.Fatal(err)
	}
	got, err := a.OpenMap(doc.Path)
	if err != nil || got.Stats.TotalPapers != 1 || strings.Contains(got.HTML, "untrusted()") {
		t.Fatal("unsafe map import", err)
	}
	if _, err = a.OpenMap(filepath.Join(a.root, "config.json")); err == nil {
		t.Fatal("read unselected file")
	}
}
