package main

import (
	"context"
	"embed"
	"io/fs"
	"log"
	"os"
	"path/filepath"
	"sync"
	"sync/atomic"

	"github.com/weixiao-czy/data_base_agent/internal/mcpserver"
	"github.com/weixiao-czy/data_base_agent/internal/pdfviewer"

	"github.com/wailsapp/wails/v2"
	"github.com/wailsapp/wails/v2/pkg/options"
	"github.com/wailsapp/wails/v2/pkg/options/assetserver"
	"github.com/wailsapp/wails/v2/pkg/options/windows"
)

// Only distribute the files used by the desktop UI.
//
//go:embed web/lens.js web/folio.svg web/fonts/*.woff2 web/fonts/*-LICENSE.txt
//go:embed web/index.html web/style.css web/workspace.css
//go:embed web/app.js web/motion.js web/render.js web/research.js web/turn.js web/visual.js web/workspace.js
//go:embed web/idea.js web/pdf.js web/reader.js web/pdf.css web/reader.css web/update.js
var frontend embed.FS

const windowClass = "LiteratureAgentDesktop"

var installTaskbarIcon func(context.Context)

type App struct {
	ctx                    context.Context
	root, maps, executable string
	mu                     sync.Mutex
	config                 Settings
	updates                updater
	pdfDirty               atomic.Bool
	jobs                   map[string]context.CancelFunc
	slots                  chan struct{}
}

func main() {
	// Dispatch before creating a WebView or reading any desktop configuration.
	if len(os.Args) > 1 && os.Args[1] == "--mcp" {
		mcpserver.Run(os.Args[2:])
		return
	}
	home, err := os.UserHomeDir()
	if err != nil {
		log.Fatal(err)
	}
	root := filepath.Join(home, ".databaseagent")
	exe, err := os.Executable()
	if err != nil {
		log.Fatal(err)
	}
	bin := filepath.Dir(exe)
	app := &App{root: root, executable: exe, maps: filepath.Join(bin, "output", "maps"), jobs: make(map[string]context.CancelFunc), slots: make(chan struct{}, 3)}
	assets, err := fs.Sub(frontend, "web")
	if err != nil {
		log.Fatal(err)
	}
	err = wails.Run(&options.App{
		Title: "文献检索 Agent", Width: 1240, Height: 844, MinWidth: 760, MinHeight: 570,
		AssetServer:   &assetserver.Options{Assets: assets, Handler: pdfviewer.Handler()},
		OnStartup:     func(ctx context.Context) { app.ctx = ctx },
		OnDomReady:    installTaskbarIcon,
		OnBeforeClose: app.beforeClose,
		OnShutdown:    func(context.Context) { app.Cancel(); app.closeUpdate() },
		Bind:          []any{app},
		Windows:       &windows.Options{WindowClassName: windowClass, Theme: windows.Light, WebviewUserDataPath: filepath.Join(root, "webview")},
	})
	if err != nil {
		log.Fatal(err)
	}
}
