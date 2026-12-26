package main

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/weixiao-czy/data_base_agent/internal/search"
)

func TestAnalyzeCancellation(t *testing.T) {
	a := testApp(t)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		a.CancelJob("reading")
		w.WriteHeader(503)
	}))
	defer server.Close()
	a.config.Key = "test-only"
	a.config.Base = server.URL
	papers := []search.Paper{{Title: "Test", Abstract: "Example abstract"}}
	if _, err := a.Analyze(papers, "", true); !errors.Is(err, context.Canceled) {
		t.Fatalf("unexpected error after cancellation: %v", err)
	}
	got, err := a.Analyze(papers, "", false)
	if err != nil || got.Mode != "local" || len(a.jobs) != 0 {
		t.Fatal(got, err)
	}
}
