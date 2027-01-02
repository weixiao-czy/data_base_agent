// Package pdfviewer serves the bundled PDF.js reader on the app origin.
// No filesystem paths or user documents are exposed through this handler.
package pdfviewer

import (
	"archive/zip"
	"bytes"
	_ "embed"
	"io/fs"
	"net/http"
	"path"
	"strings"
)

//go:embed assets.zip
var assets []byte

func Handler() http.Handler {
	z, err := zip.NewReader(bytes.NewReader(assets), int64(len(assets)))
	if err != nil {
		panic(err)
	}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		name, ok := strings.CutPrefix(r.URL.Path, "/pdfjs/")
		if !ok || !fs.ValidPath(name) || (r.Method != "GET" && r.Method != "HEAD") {
			http.NotFound(w, r)
			return
		}
		data, err := fs.ReadFile(z, name)
		if err != nil {
			http.NotFound(w, r)
			return
		}
		switch path.Ext(name) {
		case ".mjs", ".js":
			w.Header().Set("Content-Type", "text/javascript; charset=utf-8")
		case ".css":
			w.Header().Set("Content-Type", "text/css")
		case ".wasm":
			w.Header().Set("Content-Type", "application/wasm")
		case ".svg":
			w.Header().Set("Content-Type", "image/svg+xml")
		case ".html":
			// Restrict PDF.js to local resources, even for user-supplied PDFs.
			data = bytes.ReplaceAll(data, []byte("connect-src *"), []byte("connect-src 'self'"))
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
		}
		w.Write(data)
	})
}
