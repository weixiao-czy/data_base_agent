// Command pack builds the offline reader from the pinned Mozilla distribution.
// Run at the repository root with the official pdfjs-6.5.438-dist.zip as argument.
package main

import (
	"archive/zip"
	"bytes"
	"crypto/sha256"
	"fmt"
	"io"
	"log"
	"os"
	"strings"
)

const digest = "fcbe9ba21d9911843e3502adc178a7f549a524a4055f887bedc942e5490c6ba1"

func check(err error) {
	if err != nil {
		log.Fatal(err)
	}
}

func main() {
	if len(os.Args) != 2 {
		log.Fatal("usage: go run ./internal/pdfviewer/cmd/pack pdfjs-6.5.438-dist.zip")
	}
	src, err := os.ReadFile(os.Args[1])
	check(err)
	if fmt.Sprintf("%x", sha256.Sum256(src)) != digest {
		log.Fatal("Unexpected PDF.js distribution")
	}
	r, err := zip.NewReader(bytes.NewReader(src), int64(len(src)))
	check(err)
	var out bytes.Buffer
	w := zip.NewWriter(&out)
	for _, f := range r.File {
		n := f.Name
		if f.FileInfo().IsDir() || strings.HasSuffix(n, ".map") || strings.HasSuffix(n, ".pdf") ||
			strings.Contains(n, "debugger.") || strings.Contains(n, ".sandbox.") || strings.Contains(n, "quickjs-eval.") {
			continue
		}
		if strings.HasPrefix(n, "web/locale/") && !strings.HasPrefix(n, "web/locale/zh-CN/") && !strings.HasPrefix(n, "web/locale/en-US/") {
			continue
		}
		check(w.Copy(f))
	}
	f, err := w.Create("web/locale/locale.json")
	check(err)
	_, err = io.WriteString(f, "{\"en-us\":\"en-US/viewer.ftl\",\"zh-cn\":\"zh-CN/viewer.ftl\"}")
	check(err)
	check(w.Close())
	check(os.WriteFile("internal/pdfviewer/assets.zip", out.Bytes(), 0644))
}
