package main

import (
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/weixiao-czy/data_base_agent/internal/search"
)

func TestLibraryLifecycle(t *testing.T) {
	a := testApp(t)
	if a.DataFolder() != a.root {
		t.Fatal("wrong data folder")
	}
	if books, err := a.Library(); err != nil || books == nil || len(books) != 0 {
		t.Fatal(books, err)
	}
	b, err := a.SaveBook(Book{Paper: search.Paper{Title: " 中文主题：文献检索 ", DOI: "10.1/ABC", URL: "javascript:alert(1)"}})
	if err != nil || b.Status != "unread" || b.Tags == nil || b.Paper.URL != "" || b.Paper.Title != "中文主题：文献检索" || !bookID.MatchString(b.ID) {
		t.Fatal(b, err)
	}
	if _, err = time.Parse(time.RFC3339Nano, b.AddedAt); err != nil {
		t.Fatal(err)
	}
	added := b.AddedAt
	b.AddedAt = "untrusted"
	b.Note = "第一行\n第二行"
	b.Status = "reading"
	b.Tags = []string{" RAG ", "方法", "rag", " "}
	edited, err := a.SaveBook(b)
	if err != nil || edited.AddedAt != added || !slices.Equal(edited.Tags, []string{"RAG", "方法"}) {
		t.Fatal(edited, err)
	}

	// Re-adding by DOI link, URL, or normalized title preserves annotations.
	for _, p := range []search.Paper{
		{Title: "Alternative", URL: "https://doi.org/10.1/abc", Abstract: "摘要"},
		{Title: "Another", URL: "https://doi.org/10.1/abc"},
		{Title: "中文主题 文献检索"},
	} {
		got, err := a.SaveBook(Book{Paper: p})
		if err != nil || got.ID != b.ID || got.Note != b.Note || got.Status != "reading" || got.Paper.Abstract != "摘要" || !slices.Equal(got.Tags, edited.Tags) {
			t.Fatal(got, err)
		}
	}
	other, err := a.SaveBook(Book{Paper: search.Paper{Title: "Other", URL: "https://example.com/1"}})
	if err != nil {
		t.Fatal(err)
	}
	duplicate, err := a.SaveBook(Book{Paper: search.Paper{Title: "Other Title", URL: "https://example.com/1"}})
	if err != nil || other.ID != duplicate.ID {
		t.Fatal(duplicate, err)
	}
	a = &App{root: a.root}
	books, err := a.Library()
	if err != nil || len(books) != 2 || books[0].ID != other.ID || books[1].Note != b.Note {
		t.Fatal(books, err)
	}
	if err = a.RemoveBook(b.ID); err != nil {
		t.Fatal(err)
	}
	if _, err = a.SaveBook(edited); !errors.Is(err, os.ErrNotExist) {
		t.Fatal("stale update", err)
	}
	files, err := filepath.Glob(filepath.Join(a.root, "trash", "library", "*", b.ID+".json"))
	if err != nil || len(files) != 1 {
		t.Fatal(files, err)
	}
	if err = os.Rename(files[0], filepath.Join(a.root, "library", b.ID+".json")); err != nil {
		t.Fatal(err)
	}
	books, err = a.Library()
	if err != nil || len(books) != 2 || books[1].Note != b.Note {
		t.Fatal("archive recovery failed", err)
	}
}

func TestLibraryRejectsInvalidWrites(t *testing.T) {
	a := testApp(t)
	p := search.Paper{Title: "Sample"}
	for _, input := range []Book{{}, {Paper: p, Status: "invalid"}, {Paper: p, ID: "../config"}, {Paper: p, ID: randomID()}} {
		if _, err := a.SaveBook(input); err == nil {
			t.Fatal("accepted", input)
		}
	}
	if err := a.RemoveBook("../config"); err == nil {
		t.Fatal("unsafe archive path")
	}
	valid, err := a.SaveBook(Book{Paper: p, Note: "keep"})
	if err != nil {
		t.Fatal(err)
	}
	valid.Note = strings.Repeat("x", maxBookBytes)
	if _, err = a.SaveBook(valid); err == nil {
		t.Fatal("oversized update accepted")
	}
	dir := filepath.Join(a.root, "library")
	invalidID := randomID()
	if err = os.WriteFile(filepath.Join(dir, invalidID+".json"), []byte("{"), 0600); err != nil {
		t.Fatal(err)
	}
	books, err := a.Library()
	if err != nil || len(books) != 1 || books[0].Note != "keep" {
		t.Fatal("read after failed write", err)
	}
	if _, err = a.SaveBook(Book{ID: invalidID, Paper: p}); err == nil {
		t.Fatal("corrupt record overwritten")
	}
	files, err := os.ReadDir(dir)
	if err != nil || len(files) != 2 {
		t.Fatal("unexpected files", files, err)
	}
}

func TestConcurrentLibraryAdds(t *testing.T) {
	a := testApp(t)
	var wg sync.WaitGroup
	for range 8 {
		wg.Go(func() {
			if _, err := a.SaveBook(Book{Paper: search.Paper{Title: "Sample"}}); err != nil {
				t.Error(err)
			}
		})
	}
	wg.Wait()
	if items, err := a.Library(); err != nil || len(items) != 1 {
		t.Fatal(items, err)
	}
}
