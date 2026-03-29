package generator

import (
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/go-rod/rod"
	"github.com/go-rod/rod/lib/proto"
)

// OutputFile represents a downloaded media file.
type OutputFile struct {
	FilePath      string `json:"filePath"`
	FileType      string `json:"fileType"`
	ThumbnailPath string `json:"thumbnailPath"`
}

// DownloadOutput finds media elements on the page, downloads them, and saves to outputDir.
func DownloadOutput(page *rod.Page, browser *rod.Browser, outputDir string, taskID int64) ([]OutputFile, error) {
	if err := os.MkdirAll(outputDir, 0755); err != nil {
		return nil, fmt.Errorf("failed to create output directory: %w", err)
	}

	// Extract media URLs from the page
	urls, err := extractMediaURLs(page)
	if err != nil {
		return nil, fmt.Errorf("failed to extract media URLs: %w", err)
	}

	if len(urls) == 0 {
		return nil, fmt.Errorf("no media URLs found on page")
	}

	log.Printf("[downloader] found %d media URLs", len(urls))

	var outputs []OutputFile
	var openedPages []*rod.Page

	for i, mediaURL := range urls {
		// If URL is relative or needs resolution, open in new tab
		resolvedURL := mediaURL
		if !strings.HasPrefix(mediaURL, "http") {
			newPage, err := browser.Page(proto.TargetCreateTarget{URL: mediaURL})
			if err != nil {
				log.Printf("[downloader] failed to open media in new tab: %v", err)
				continue
			}
			openedPages = append(openedPages, newPage)

			info, err := newPage.Info()
			if err != nil {
				log.Printf("[downloader] failed to get page info: %v", err)
				continue
			}
			resolvedURL = info.URL
		}

		// Determine file extension
		ext := ".mp4"
		fileType := "video"
		if strings.Contains(resolvedURL, ".png") || strings.Contains(resolvedURL, "image/png") {
			ext = ".png"
			fileType = "image"
		} else if strings.Contains(resolvedURL, ".jpg") || strings.Contains(resolvedURL, "image/jpeg") {
			ext = ".jpg"
			fileType = "image"
		} else if strings.Contains(resolvedURL, ".webp") {
			ext = ".webp"
			fileType = "image"
		}

		filename := fmt.Sprintf("task_%d_%d%s", taskID, i, ext)
		filePath := filepath.Join(outputDir, filename)

		if err := downloadFile(resolvedURL, filePath); err != nil {
			log.Printf("[downloader] failed to download %s: %v", resolvedURL, err)
			continue
		}

		log.Printf("[downloader] saved %s", filePath)

		output := OutputFile{
			FilePath:      filePath,
			FileType:      fileType,
			ThumbnailPath: "", // Thumbnail generation can be added later
		}

		// For videos, try to extract a thumbnail frame
		if fileType == "video" {
			thumbPath := filepath.Join(outputDir, fmt.Sprintf("task_%d_%d_thumb.jpg", taskID, i))
			output.ThumbnailPath = thumbPath
		}

		outputs = append(outputs, output)
	}

	// Close extra tabs
	for _, p := range openedPages {
		_ = p.Close()
	}

	if len(outputs) == 0 {
		return nil, fmt.Errorf("failed to download any media files")
	}

	return outputs, nil
}

// extractMediaURLs finds video/image source URLs from the page.
func extractMediaURLs(page *rod.Page) ([]string, error) {
	result, err := page.Eval(`() => {
		const urls = [];

		// Video elements
		document.querySelectorAll('video source, video').forEach(el => {
			const src = el.src || el.getAttribute('src');
			if (src) urls.push(src);
		});

		// Image elements that might be generated output
		document.querySelectorAll('img[src*="storage.googleapis.com"], img[src*="lh3.googleusercontent.com"]').forEach(el => {
			if (el.src) urls.push(el.src);
		});

		// Links to media
		document.querySelectorAll('a[href*="storage.googleapis.com"]').forEach(el => {
			if (el.href) urls.push(el.href);
		});

		// Deduplicate
		return [...new Set(urls)];
	}`)
	if err != nil {
		return nil, fmt.Errorf("failed to extract media URLs: %w", err)
	}

	var urls []string
	for _, v := range result.Value.Arr() {
		if s := v.Str(); s != "" {
			urls = append(urls, s)
		}
	}
	return urls, nil
}

// downloadFile performs an HTTP GET and saves the response body to disk.
func downloadFile(url, destPath string) error {
	client := &http.Client{Timeout: 120 * time.Second}

	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return fmt.Errorf("failed to create request: %w", err)
	}

	req.Header.Set("User-Agent", "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/131.0.0.0 Safari/537.36")
	req.Header.Set("Referer", "https://labs.google.com/")

	resp, err := client.Do(req)
	if err != nil {
		return fmt.Errorf("HTTP request failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("HTTP %d: %s", resp.StatusCode, resp.Status)
	}

	f, err := os.Create(destPath)
	if err != nil {
		return fmt.Errorf("failed to create file: %w", err)
	}
	defer f.Close()

	if _, err := io.Copy(f, resp.Body); err != nil {
		return fmt.Errorf("failed to write file: %w", err)
	}

	return nil
}
