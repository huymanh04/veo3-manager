package captcha

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"
)

const antiCaptchaBaseURL = "https://api.anti-captcha.com"

// AntiCaptchaClient implements CaptchaSolver using the Anti-Captcha API.
type AntiCaptchaClient struct {
	apiKey string
	client *http.Client
}

// NewAntiCaptchaClient creates a new Anti-Captcha client.
func NewAntiCaptchaClient(apiKey string) *AntiCaptchaClient {
	return &AntiCaptchaClient{
		apiKey: apiKey,
		client: &http.Client{Timeout: 30 * time.Second},
	}
}

func (c *AntiCaptchaClient) Name() string { return "Anti-Captcha" }

func (c *AntiCaptchaClient) Solve(ctx context.Context, task CaptchaTask) (string, error) {
	taskType, taskPayload := c.buildTask(task)

	body := map[string]interface{}{
		"clientKey": c.apiKey,
		"task": mergeMapsAC(map[string]interface{}{
			"type": taskType,
		}, taskPayload),
	}

	resp, err := c.post(ctx, antiCaptchaBaseURL+"/createTask", body)
	if err != nil {
		return "", fmt.Errorf("anticaptcha createTask: %w", err)
	}

	errorID, _ := resp["errorId"].(float64)
	if errorID != 0 {
		errDesc, _ := resp["errorDescription"].(string)
		return "", fmt.Errorf("anticaptcha createTask error: %s", errDesc)
	}

	taskID, ok := resp["taskId"].(float64)
	if !ok {
		return "", fmt.Errorf("anticaptcha: missing taskId in response")
	}

	// Poll for result
	pollBody := map[string]interface{}{
		"clientKey": c.apiKey,
		"taskId":    int64(taskID),
	}

	ticker := time.NewTicker(5 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return "", ctx.Err()
		case <-ticker.C:
			result, err := c.post(ctx, antiCaptchaBaseURL+"/getTaskResult", pollBody)
			if err != nil {
				return "", fmt.Errorf("anticaptcha getTaskResult: %w", err)
			}

			errorID, _ := result["errorId"].(float64)
			if errorID != 0 {
				errDesc, _ := result["errorDescription"].(string)
				return "", fmt.Errorf("anticaptcha getTaskResult error: %s", errDesc)
			}

			status, _ := result["status"].(string)
			if status == "ready" {
				solution, ok := result["solution"].(map[string]interface{})
				if !ok {
					return "", fmt.Errorf("anticaptcha: invalid solution format")
				}
				token, _ := solution["gRecaptchaResponse"].(string)
				if token == "" {
					token, _ = solution["token"].(string)
				}
				if token == "" {
					return "", fmt.Errorf("anticaptcha: empty token in solution")
				}
				return token, nil
			}
		}
	}
}

func (c *AntiCaptchaClient) GetBalance(ctx context.Context) (float64, error) {
	body := map[string]interface{}{
		"clientKey": c.apiKey,
	}
	resp, err := c.post(ctx, antiCaptchaBaseURL+"/getBalance", body)
	if err != nil {
		return 0, fmt.Errorf("anticaptcha getBalance: %w", err)
	}

	errorID, _ := resp["errorId"].(float64)
	if errorID != 0 {
		errDesc, _ := resp["errorDescription"].(string)
		return 0, fmt.Errorf("anticaptcha getBalance error: %s", errDesc)
	}

	balance, ok := resp["balance"].(float64)
	if !ok {
		return 0, fmt.Errorf("anticaptcha: invalid balance format")
	}
	return balance, nil
}

func (c *AntiCaptchaClient) buildTask(task CaptchaTask) (string, map[string]interface{}) {
	payload := map[string]interface{}{
		"websiteURL": task.PageURL,
		"websiteKey": task.SiteKey,
	}

	switch task.Type {
	case "recaptcha_v2":
		return "NoCaptchaTaskProxyless", payload
	case "recaptcha_v3":
		minScore := task.MinScore
		if minScore <= 0 {
			minScore = 0.7
		}
		payload["minScore"] = minScore
		if task.PageAction != "" {
			payload["pageAction"] = task.PageAction
		}
		return "RecaptchaV3TaskProxyless", payload
	case "hcaptcha":
		return "HCaptchaTaskProxyless", payload
	default:
		return "NoCaptchaTaskProxyless", payload
	}
}

func (c *AntiCaptchaClient) post(ctx context.Context, url string, body interface{}) (map[string]interface{}, error) {
	jsonBody, err := json.Marshal(body)
	if err != nil {
		return nil, fmt.Errorf("marshal request: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(jsonBody))
	if err != nil {
		return nil, fmt.Errorf("create request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := c.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("http request: %w", err)
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("read response: %w", err)
	}

	var result map[string]interface{}
	if err := json.Unmarshal(respBody, &result); err != nil {
		return nil, fmt.Errorf("unmarshal response: %w", err)
	}
	return result, nil
}

func mergeMapsAC(base, overlay map[string]interface{}) map[string]interface{} {
	for k, v := range overlay {
		base[k] = v
	}
	return base
}
