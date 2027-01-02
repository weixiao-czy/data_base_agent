package pdfviewer

import (
	"net/http/httptest"
	"strings"
	"testing"
)

func TestOfflineViewer(t *testing.T) {
	h := Handler()
	for _, name := range []string{"build/pdf.mjs", "build/pdf.worker.mjs", "web/viewer.html", "web/locale/zh-CN/viewer.ftl", "web/wasm/openjpeg.wasm", "LICENSE"} {
		w := httptest.NewRecorder()
		h.ServeHTTP(w, httptest.NewRequest("GET", "/pdfjs/"+name, nil))
		if w.Code != 200 || w.Body.Len() == 0 {
			t.Fatal(name, w.Code)
		}
		if name == "web/viewer.html" && !strings.Contains(w.Body.String(), "connect-src 'self'") {
			t.Fatal("unrestricted connections")
		}
	}
	for _, path := range []string{"/config.json", "/pdfjs/../go.mod", "/pdfjs/build/pdf.sandbox.mjs", "/pdfjs/web/compressed.tracemonkey-pldi-09.pdf"} {
		w := httptest.NewRecorder()
		h.ServeHTTP(w, httptest.NewRequest("GET", path, nil))
		if w.Code != 404 {
			t.Fatal(path, w.Code)
		}
	}
}
