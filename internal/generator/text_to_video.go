package generator

import (
	"context"
	"fmt"
	"log"

	"veo3-manager/internal/browser"
)

const labsVideoURL = "https://labs.google.com/fx/tools/video-fx"

// TextToVideoConfig holds configuration for text-to-video generation.
type TextToVideoConfig struct {
	Duration    string `json:"duration"`
	AspectRatio string `json:"aspectRatio"`
	Model       string `json:"model"`
	Quality     string `json:"quality"`
}

// GenerateTextToVideo runs the full text-to-video flow: open page, submit prompt, poll, download.
func GenerateTextToVideo(
	ctx context.Context,
	bm *browser.BrowserManager,
	prompt string,
	config TextToVideoConfig,
	outputDir string,
	taskID int64,
	progressCb func(string),
) ([]OutputFile, error) {
	if !bm.IsConnected() {
		return nil, fmt.Errorf("browser not connected")
	}

	notify := func(msg string) {
		log.Printf("[text2video] %s", msg)
		if progressCb != nil {
			progressCb(msg)
		}
	}

	notify("opening video generation page")
	page, err := bm.NewStealthPage(labsVideoURL)
	if err != nil {
		return nil, fmt.Errorf("failed to open video generation page: %w", err)
	}

	// Extract token if needed
	token, err := bm.ExtractToken(page)
	if err != nil {
		log.Printf("[text2video] token extraction skipped: %v", err)
	} else {
		log.Printf("[text2video] token extracted: %.20s...", token)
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
