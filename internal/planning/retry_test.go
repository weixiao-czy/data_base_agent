package planning

import (
	"context"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"time"
)

func TestTransientRetry(t *testing.T) {
	var calls atomic.Int32
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if calls.Add(1) == 1 {
			w.WriteHeader(503)
			return
		}
		w.Write([]byte(`{"choices":[{"message":{"content":"ok"}}]}`))
	}))
	defer s.Close()
	c := Client{BaseURL: s.URL, APIKey: "test-only"}
	if out, err := c.Chat(t.Context(), "", ""); err != nil || out != "ok" || calls.Load() != 2 {
		t.Fatalf("%q %v", out, err)
	}
	calls.Store(0)
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	c.Progress = func(string) { cancel() }
	if _, err := c.Chat(ctx, "", ""); err != context.Canceled || calls.Load() != 1 {
		t.Fatal(err)
	}
	calls.Store(0)
	c.Progress = nil
	c.Timeout = 40 * time.Millisecond
	if _, err := c.Chat(t.Context(), "", ""); err == nil || calls.Load() > 1 {
		t.Fatal(err)
	}
}
