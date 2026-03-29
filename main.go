package main

import (
	"embed"
	"net/http"
	"os"
	"path/filepath"
	"strings"

	"github.com/wailsapp/wails/v2"
	"github.com/wailsapp/wails/v2/pkg/options"
	"github.com/wailsapp/wails/v2/pkg/options/assetserver"
	"github.com/wailsapp/wails/v2/pkg/options/windows"
)

//go:embed all:frontend/dist
var assets embed.FS

// newLocalFileHandler serves local video/image files via /localfile/ URL prefix.
// WebView cannot access filesystem directly — this handler bridges the gap.
func newLocalFileHandler() http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Only handle /localfile/ requests
		if !strings.HasPrefix(r.URL.Path, "/localfile/") {
			// Not our request — return 404 so Wails serves from assets
			http.NotFound(w, r)
			return
		}

		filePath := strings.TrimPrefix(r.URL.Path, "/localfile/")
		if filePath == "" {
			http.NotFound(w, r)
			return
		}

		// URL decode
		filePath = strings.ReplaceAll(filePath, "%20", " ")

		// Security: prevent path traversal
		cleaned := filepath.Clean(filePath)
		if strings.Contains(cleaned, "..") {
			http.Error(w, "forbidden", http.StatusForbidden)
			return
		}

		// Try absolute path first, then relative to output dir
		absPath := cleaned
		if !filepath.IsAbs(absPath) {
			absPath = filepath.Join("output", cleaned)
		}

		if _, err := os.Stat(absPath); os.IsNotExist(err) {
			http.NotFound(w, r)
			return
		}

		// Set CORS headers for WebView
		w.Header().Set("Access-Control-Allow-Origin", "*")

		http.ServeFile(w, r, absPath)
	})
}

func main() {
	app := NewApp()

	err := wails.Run(&options.App{
		Title:     "Veo3 Manager",
		Width:     1400,
		Height:    900,
		MinWidth:  1024,
		MinHeight: 680,
		AssetServer: &assetserver.Options{
			Assets:  assets,
			Handler: newLocalFileHandler(),
		},
		BackgroundColour: &options.RGBA{R: 13, G: 17, B: 23, A: 255},
		Frameless:        true,
		OnStartup:        app.startup,
		OnShutdown:       app.shutdown,
		Bind: []interface{}{
			app,
		},
		Windows: &windows.Options{
			WebviewIsTransparent: false,
			WindowIsTranslucent:  false,
			DisableWindowIcon:    false,
		},
	})

	if err != nil {
		println("Error:", err.Error())
	}
}
