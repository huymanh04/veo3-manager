package captcha

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
)

const twoCaptchaBaseURL = "http://2captcha.com"

// TwoCaptchaClient implements CaptchaSolver using the 2Captcha API.
type TwoCaptchaClient struct {
	apiKey string
	client *http.Client
}

// NewTwoCaptchaClient creates a new 2Captcha client.
func NewTwoCaptchaClient(apiKey string) *TwoCaptchaClient {
	return &TwoCaptchaClient{
		apiKey: apiKey,
		client: &http.Client{Timeout: 30 * time.Second},
	}
}

func (c *TwoCaptchaClient) Name() string { return "2Captcha" }

func (c *TwoCaptchaClient) Solve(ctx context.Context, task CaptchaTask) (string, error) {
	// Submit captcha
	params := url.Values{
		"key":       {c.apiKey},
		"pageurl":   {task.PageURL},
		"googlekey": {task.SiteKey},
		"json":      {"0"},
	}

	switch task.Type {
	case "recaptcha_v2":
		params.Set("method", "userrecaptcha")
	case "recaptcha_v3":
		params.Set("method", "userrecaptcha")
		params.Set("version", "v3")
		minScore := task.MinScore
		if minScore <= 0 {
			minScore = 0.7
		}
		params.Set("min_score", strconv.FormatFloat(minScore, 'f', 1, 64))
		if task.PageAction != "" {
			params.Set("action", task.PageAction)
		}
	case "hcaptcha":
		params.Set("method", "hcaptcha")
		params.Del("googlekey")
		params.Set("sitekey", task.SiteKey)
	default:
		return "", fmt.Errorf("2captcha: unsupported captcha type: %s", task.Type)
	}

	submitURL := twoCaptchaBaseURL + "/in.php?" + params.Encode()
	body, err := c.get(ctx, submitURL)
	if err != nil {
		return "", fmt.Errorf("2captcha submit: %w", err)
	}

	if !strings.HasPrefix(body, "OK|") {
		return "", fmt.Errorf("2captcha submit error: %s", body)
	}

	captchaID := strings.TrimPrefix(body, "OK|")

	// Poll for result
	pollURL := fmt.Sprintf("%s/res.php?key=%s&action=get&id=%s&json=0",
		twoCaptchaBaseURL, c.apiKey, captchaID)

	ticker := time.NewTicker(5 * time.Second)
	defer ticker.Stop()

	// Initial wait before first poll
	select {
	case <-ctx.Done():
		return "", ctx.Err()
	case <-time.After(10 * time.Second):
	}

	for {
		select {
		case <-ctx.Done():
			return "", ctx.Err()
		case <-ticker.C:
			result, err := c.get(ctx, pollURL)
			if err != nil {
				return "", fmt.Errorf("2captcha poll: %w", err)
			}

			if result == "CAPCHA_NOT_READY" {
				continue
			}

			if strings.HasPrefix(result, "OK|") {
				return strings.TrimPrefix(result, "OK|"), nil
			}

			return "", fmt.Errorf("2captcha error: %s", result)
		}
	}
}

func (c *TwoCaptchaClient) GetBalance(ctx context.Context) (float64, error) {
	balanceURL := fmt.Sprintf("%s/res.php?key=%s&action=getbalance&json=0",
		twoCaptchaBaseURL, c.apiKey)

	body, err := c.get(ctx, balanceURL)
	if err != nil {
		return 0, fmt.Errorf("2captcha getBalance: %w", err)
	}

	balance, err := strconv.ParseFloat(strings.TrimSpace(body), 64)
	if err != nil {
		return 0, fmt.Errorf("2captcha: invalid balance response: %s", body)
	}
	return balance, nil
}

func (c *TwoCaptchaClient) get(ctx context.Context, rawURL string) (string, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, rawURL, nil)
	if err != nil {
		return "", fmt.Errorf("create request: %w", err)
	}

	resp, err := c.client.Do(req)
	if err != nil {
		return "", fmt.Errorf("http request: %w", err)
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", fmt.Errorf("read response: %w", err)
	}

	return string(respBody), nil
}
