package generator

import (
	"context"
	"fmt"
	"log"
	"strings"
	"time"

	"github.com/go-rod/rod"
)

const (
	DefaultPollTimeout  = 5 * time.Minute
	DefaultPollInterval = 10 * time.Second
	StatusSuccessful    = "MEDIA_GENERATION_STATUS_SUCCESSFUL"
)

// PollStatus polls the page for generation completion status.
// It returns "success" on successful generation or an error with details.
func PollStatus(ctx context.Context, page *rod.Page, timeout, interval time.Duration, progressCb func(string)) (string, error) {
	if timeout == 0 {
		timeout = DefaultPollTimeout
	}
	if interval == 0 {
		interval = DefaultPollInterval
	}

	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()

	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return "", fmt.Errorf("polling timed out after %v: %w", timeout, ctx.Err())
		case <-ticker.C:
			status, err := checkPageStatus(page)
			if err != nil {
				log.Printf("[poller] error checking status: %v", err)
				if progressCb != nil {
					progressCb(fmt.Sprintf("error: %v", err))
				}
				continue
			}

			log.Printf("[poller] status: %s", status)
			if progressCb != nil {
				progressCb(status)
			}

			if strings.Contains(status, StatusSuccessful) {
				return "success", nil
			}

			if strings.Contains(status, "FAILED") || strings.Contains(status, "ERROR") {
				return "", fmt.Errorf("generation failed: %s", status)
			}
		}
	}
}

// checkPageStatus evaluates JS to extract the current generation status from the page.
func checkPageStatus(page *rod.Page) (string, error) {
	result, err := page.Eval(`() => {
		// Check for status in page content
		const body = document.body ? document.body.innerText : '';

		// Look for known status indicators
		if (body.includes('MEDIA_GENERATION_STATUS_SUCCESSFUL')) {
			return 'MEDIA_GENERATION_STATUS_SUCCESSFUL';
		}
		if (body.includes('MEDIA_GENERATION_STATUS_FAILED')) {
			return 'MEDIA_GENERATION_STATUS_FAILED';
		}

		// Check for progress indicators
		const progressEls = document.querySelectorAll('[role="progressbar"], .progress, [data-progress]');
		if (progressEls.length > 0) {
			const el = progressEls[0];
			const val = el.getAttribute('aria-valuenow') || el.getAttribute('data-progress') || '';
			return 'in_progress:' + val;
		}

		// Check for any status text in common containers
		const statusEls = document.querySelectorAll('[data-status], .status, .generation-status');
		if (statusEls.length > 0) {
			return statusEls[0].textContent.trim();
		}

		return 'pending';
	}`)
	if err != nil {
		return "", fmt.Errorf("failed to evaluate status JS: %w", err)
	}

	return result.Value.Str(), nil
}
