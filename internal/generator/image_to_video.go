package generator

import (
	"context"
	"fmt"
	"log"
	"os"
	"time"

	"github.com/go-rod/rod"
	"github.com/go-rod/rod/lib/proto"

	"veo3-manager/internal/browser"
)

const labsImageToVideoURL = "https://labs.google.com/fx/tools/video-fx"

// ImageToVideoConfig holds configuration for image-to-video generation.
type ImageToVideoConfig struct {
	Duration    string `json:"duration"`
	AspectRatio string `json:"aspectRatio"`
	Model       string `json:"model"`
	Quality     string `json:"quality"`
}

// GenerateImageToVideo uploads an image, submits a prompt, polls, and downloads the result.
func GenerateImageToVideo(
	ctx context.Context,
	bm *browser.BrowserManager,
	imagePath string,
	prompt string,
	config ImageToVideoConfig,
	outputDir string,
	taskID int64,
	progressCb func(string),
) ([]OutputFile, error) {
	if !bm.IsConnected() {
		return nil, fmt.Errorf("browser not connected")
	}

	// Verify image exists
	if _, err := os.Stat(imagePath); err != nil {
		return nil, fmt.Errorf("image file not found: %w", err)
	}

	notify := func(msg string) {
		log.Printf("[img2video] %s", msg)
		if progressCb != nil {
			progressCb(msg)
		}
	}

	notify("opening video generation page")
	page, err := bm.NewStealthPage(labsImageToVideoURL)
	if err != nil {
		return nil, fmt.Errorf("failed to open page: %w", err)
	}

	// Upload the image
	notify("uploading image")
	if err := uploadImage(page, imagePath); err != nil {
		return nil, fmt.Errorf("failed to upload image: %w", err)
	}

	// Submit prompt
	notify("submitting prompt")
	if err := SubmitPrompt(page, prompt); err != nil {
		return nil, fmt.Errorf("failed to submit prompt: %w", err)
	}

	// Poll for completion
	notify("polling for generation status")
	status, err := PollStatus(ctx, page, DefaultPollTimeout, DefaultPollInterval, func(s string) {
		notify(fmt.Sprintf("status: %s", s))
	})
	if err != nil {
		return nil, fmt.Errorf("generation failed: %w", err)
	}

	notify(fmt.Sprintf("generation complete: %s", status))

	// Download outputs
	notify("downloading output")
	outputs, err := DownloadOutput(page, bm.GetBrowser(), outputDir, taskID)
	if err != nil {
		return nil, fmt.Errorf("failed to download output: %w", err)
	}

	notify(fmt.Sprintf("downloaded %d files", len(outputs)))
	return outputs, nil
}

// uploadImage finds the file input on the page and sets the image file.
func uploadImage(page *rod.Page, imagePath string) error {
	// Try to find a file input element
	fileInput, err := page.Timeout(10 * time.Second).Element("input[type='file']")
	if err != nil {
		// If no file input, try clicking an upload button to reveal one
		uploadBtn, btnErr := page.Element("[data-upload], .upload-button, button[aria-label*='upload' i]")
		if btnErr != nil {
			return fmt.Errorf("no file input or upload button found: %w", err)
		}
		if err := uploadBtn.Click(proto.InputMouseButtonLeft, 1); err != nil {
			return fmt.Errorf("failed to click upload button: %w", err)
		}
		time.Sleep(1 * time.Second)

		fileInput, err = page.Timeout(5 * time.Second).Element("input[type='file']")
		if err != nil {
			return fmt.Errorf("file input not found after clicking upload: %w", err)
		}
	}

	// Set the file on the input element
	if err := fileInput.SetFiles([]string{imagePath}); err != nil {
		return fmt.Errorf("failed to set file: %w", err)
	}

	// Wait for upload to process
	time.Sleep(2 * time.Second)

	log.Printf("[img2video] image uploaded: %s", imagePath)
	return nil
}
