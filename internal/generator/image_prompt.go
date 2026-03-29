package generator

import (
	"context"
	"fmt"
	"log"

	"veo3-manager/internal/browser"
)

const labsImageURL = "https://labs.google.com/fx/tools/image-fx"

// ImagePromptConfig holds configuration for image-from-prompt generation.
type ImagePromptConfig struct {
	AspectRatio string `json:"aspectRatio"`
	Model       string `json:"model"`
	Variants    int    `json:"variants"`
	Resolution  string `json:"resolution"`
}

// GenerateImageFromPrompt runs the full image generation flow: open page, submit prompt, poll, download.
func GenerateImageFromPrompt(
	ctx context.Context,
	bm *browser.BrowserManager,
	prompt string,
	config ImagePromptConfig,
	outputDir string,
	taskID int64,
	progressCb func(string),
) ([]OutputFile, error) {
	if !bm.IsConnected() {
		return nil, fmt.Errorf("browser not connected")
	}

	notify := func(msg string) {
		log.Printf("[image_prompt] %s", msg)
		if progressCb != nil {
			progressCb(msg)
		}
	}

	notify("opening image generation page")
	page, err := bm.NewStealthPage(labsImageURL)
	if err != nil {
		return nil, fmt.Errorf("failed to open image generation page: %w", err)
	}

	// Extract token if needed
	token, err := bm.ExtractToken(page)
	if err != nil {
		log.Printf("[image_prompt] token extraction skipped: %v", err)
	} else {
		log.Printf("[image_prompt] token extracted: %.20s...", token)
	}

	notify("submitting prompt")
	if err := SubmitPrompt(page, prompt); err != nil {
		return nil, fmt.Errorf("failed to submit prompt: %w", err)
	}

	notify("polling for generation status")
	status, err := PollStatus(ctx, page, DefaultPollTimeout, DefaultPollInterval, func(s string) {
		notify(fmt.Sprintf("status: %s", s))
	})
	if err != nil {
		return nil, fmt.Errorf("generation failed: %w", err)
	}

	notify(fmt.Sprintf("generation complete: %s", status))

	notify("downloading output")
	outputs, err := DownloadOutput(page, bm.GetBrowser(), outputDir, taskID)
	if err != nil {
		return nil, fmt.Errorf("failed to download output: %w", err)
	}

	notify(fmt.Sprintf("downloaded %d files", len(outputs)))
	return outputs, nil
}
