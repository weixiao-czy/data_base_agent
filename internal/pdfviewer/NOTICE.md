# Mozilla PDF.js 6.5.438

Copyright Mozilla Foundation and contributors. Distributed under the Apache License 2.0.
See [upstream](https://github.com/mozilla/pdf.js/tree/v6.5.438) and [LICENSE](LICENSE).
The archive retains the upstream CMap, ICC, font and WebAssembly license files.
The application uses its own styles and integration. It ships Chinese and English locale
resources with a reduced locale index. The sample PDF, debugger, source maps and document
scripting engine are excluded. The application restricts connections in the viewer CSP.

The checked-in archive is a runtime dependency. No download or Node build is needed to build
the desktop application. To reproduce it, download the
[official distribution](https://github.com/mozilla/pdf.js/releases/download/v6.5.438/pdfjs-6.5.438-dist.zip)
and run the following at the repository root. The packer checks the official SHA-256 first.

    go run ./internal/pdfviewer/cmd/pack pdfjs-6.5.438-dist.zip
