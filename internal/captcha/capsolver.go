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

const capsolverBaseURL = "https://api.capsolver.com"

// CapsolverClient implements CaptchaSolver using the Capsolver API.
type CapsolverClient struct {
	apiKey string
	client *http.Client
}

// NewCapsolverClient creates a new Capsolver client.
func NewCapsolverClient(apiKey string) *CapsolverClient {
	return &CapsolverClient{
		apiKey: apiKey,
		client: &http.Client{Timeout: 30 * time.Second},
	}
}

func (c *CapsolverClient) Name() string { return "Capsolver" }

func (c *CapsolverClient) Solve(ctx context.Context, task CaptchaTask) (string, error) {
	taskType, taskPayload := c.buildTask(task)

	body := map[string]interface{}{
		"clientKey": c.apiKey,
		"task": mergeMaps(map[string]interface{}{
			"type": taskType,
		}, taskPayload),
	}

	resp, err := c.post(ctx, capsolverBaseURL+"/createTask", body)
	if err != nil {
		return "", fmt.Errorf("capsolver createTask: %w", err)
	}

	errorID, _ := resp["errorId"].(float64)
	if errorID != 0 {
		errDesc, _ := resp["errorDescription"].(string)
		return "", fmt.Errorf("capsolver createTask error: %s", errDesc)
	}

	taskID, ok := resp["taskId"].(string)
	if !ok {
		return "", fmt.Errorf("capsolver: missing taskId in response")
	}

	// Poll for result
	pollBody := map[string]interface{}{
		"clientKey": c.apiKey,
		"taskId":    taskID,
	}

	ticker := time.NewTicker(5 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return "", ctx.Err()
		case <-ticker.C:
			result, err := c.post(ctx, capsolverBaseURL+"/getTaskResult", pollBody)
			if err != nil {
				return "", fmt.Errorf("capsolver getTaskResult: %w", err)
			}

			errorID, _ := result["errorId"].(float64)
			if errorID != 0 {
				errDesc, _ := result["errorDescription"].(string)
				return "", fmt.Errorf("capsolver getTaskResult error: %s", errDesc)
			}

			status, _ := result["status"].(string)
			if status == "ready" {
				solution, ok := result["solution"].(map[string]interface{})
				if !ok {
					return "", fmt.Errorf("capsolver: invalid solution format")
				}
				token, _ := solution["gRecaptchaResponse"].(string)
				if token == "" {
					token, _ = solution["token"].(string)
				}
				if token == "" {
					return "", fmt.Errorf("capsolver: empty token in solution")
				}
				return token, nil
			}
		}
	}
}

func (c *CapsolverClient) GetBalance(ctx context.Context) (float64, error) {
	body := map[string]interface{}{
		"clientKey": c.apiKey,
	}
	resp, err := c.post(ctx, capsolverBaseURL+"/getBalance", body)
	if err != nil {
		return 0, fmt.Errorf("capsolver getBalance: %w", err)
	}

	errorID, _ := resp["errorId"].(float64)
	if errorID != 0 {
		errDesc, _ := resp["errorDescription"].(string)
		return 0, fmt.Errorf("capsolver getBalance error: %s", errDesc)
	}

	balance, ok := resp["balance"].(float64)
	if !ok {
		return 0, fmt.Errorf("capsolver: invalid balance format")
	}
	return balance, nil
}

func (c *CapsolverClient) buildTask(task CaptchaTask) (string, map[string]interface{}) {
	payload := map[string]interface{}{
		"websiteURL": task.PageURL,
		"websiteKey": task.SiteKey,
	}

	switch task.Type {
	case "recaptcha_v2":
		return "ReCaptchaV2TaskProxyLess", payload
	case "recaptcha_v3":
		minScore := task.MinScore
		if minScore <= 0 {
			minScore = 0.7
		}
		payload["pageAction"] = task.PageAction
		payload["minScore"] = minScore
		if task.IsEnterprise {
			payload["isEnterprise"] = true
		}
		return "ReCaptchaV3TaskProxyLess", payload
	case "recaptcha_v3_veo3":
		payload["pageAction"] = task.PageAction
		payload["isEnterprise"] = true
		return "RecaptchaV3TokenTaskVeo3", payload
	case "hcaptcha":
		return "HCaptchaTaskProxyless", payload
	default:
		return "ReCaptchaV2TaskProxyLess", payload
	}
}

func (c *CapsolverClient) post(ctx context.Context, url string, body interface{}) (map[string]interface{}, error) {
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

func mergeMaps(base, overlay map[string]interface{}) map[string]interface{} {
	for k, v := range overlay {
		base[k] = v
	}
	return base
}
