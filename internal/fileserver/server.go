package fileserver

import (
	"mime"
	"net/http"
	"path/filepath"
	"strings"
)

func NewHandler(basePath string) http.Handler {
	absBase, err := filepath.Abs(basePath)
	if err != nil {
		absBase = basePath
	}

	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Strip the /localfile/ prefix
		reqPath := strings.TrimPrefix(r.URL.Path, "/localfile/")
		if reqPath == "" {
			http.Error(w, "not found", http.StatusNotFound)
			return
		}

		// Prevent path traversal
		cleaned := filepath.Clean(reqPath)
		if strings.Contains(cleaned, "..") {
			http.Error(w, "forbidden", http.StatusForbidden)
			return
		}

		fullPath := filepath.Join(absBase, cleaned)

		// Verify the resolved path is still under basePath
		absFullPath, err := filepath.Abs(fullPath)
		if err != nil || !strings.HasPrefix(absFullPath, absBase) {
			http.Error(w, "forbidden", http.StatusForbidden)
			return
		}

		// Set content type based on extension
		ext := strings.ToLower(filepath.Ext(fullPath))
		contentType := ""
		switch ext {
		case ".mp4":
			contentType = "video/mp4"
		case ".webm":
			contentType = "video/webm"
		case ".png":
			contentType = "image/png"
		case ".jpg", ".jpeg":
			contentType = "image/jpeg"
		case ".gif":
			contentType = "image/gif"
		case ".webp":
			contentType = "image/webp"
		default:
			contentType = mime.TypeByExtension(ext)
		}
		if contentType != "" {
			w.Header().Set("Content-Type", contentType)
		}

		http.ServeFile(w, r, absFullPath)
	})
}
