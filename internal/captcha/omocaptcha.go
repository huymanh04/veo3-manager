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

const omocaptchaBaseURL = "https://api.omocaptcha.com/v2"

// OmoCaptchaClient implements CaptchaSolver using omoCaptcha API.
type OmoCaptchaClient struct {
	apiKey string
	client *http.Client
}

func NewOmoCaptchaClient(apiKey string) *OmoCaptchaClient {
	return &OmoCaptchaClient{
		apiKey: apiKey,
		client: &http.Client{Timeout: 30 * time.Second},
	}
}

func (c *OmoCaptchaClient) Name() string { return "omoCaptcha" }

func (c *OmoCaptchaClient) Solve(ctx context.Context, task CaptchaTask) (string, error) {
	// Build task body theo đúng format omoCaptcha
	taskBody := map[string]interface{}{
		"websiteURL": task.PageURL,
		"websiteKey": task.SiteKey,
	}

	switch task.Type {
	case "recaptcha_v3_veo3":
		taskBody["type"] = "RecaptchaV3TokenTaskVeo3"
		taskBody["pageAction"] = task.PageAction
		taskBody["isEnterprise"] = true
	case "recaptcha_v3":
		taskBody["type"] = "ReCaptchaV3TaskProxyLess"
		taskBody["pageAction"] = task.PageAction
		if task.IsEnterprise {
			taskBody["isEnterprise"] = true
		}
		if task.MinScore > 0 {
			taskBody["minScore"] = task.MinScore
		}
	case "recaptcha_v2":
		taskBody["type"] = "ReCaptchaV2TaskProxyLess"
	case "hcaptcha":
		taskBody["type"] = "HCaptchaTaskProxyless"
	default:
		taskBody["type"] = task.Type
	}

	body := map[string]interface{}{
		"clientKey": c.apiKey,
		"task":      taskBody,
	}

	// createTask
	resp, err := c.post(ctx, omocaptchaBaseURL+"/createTask", body)
	if err != nil {
		return "", fmt.Errorf("omocaptcha createTask: %w", err)
	}

	errorID, _ := resp["errorId"].(float64)
	if errorID != 0 {
		errDesc, _ := resp["errorDescription"].(string)
		return "", fmt.Errorf("omocaptcha error: %s", errDesc)
	}

	taskID, _ := resp["taskId"].(string)
	if taskID == "" {
		// taskId có thể là number
		if tid, ok := resp["taskId"].(float64); ok {
			taskID = fmt.Sprintf("%.0f", tid)
		}
	}
	if taskID == "" {
		return "", fmt.Errorf("omocaptcha: no taskId in response")
	}

	// Poll getTaskResult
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
			result, err := c.post(ctx, omocaptchaBaseURL+"/getTaskResult", pollBody)
			if err != nil {
				continue
			}

			errorID, _ := result["errorId"].(float64)
			if errorID != 0 {
				errDesc, _ := result["errorDescription"].(string)
				return "", fmt.Errorf("omocaptcha poll error: %s", errDesc)
			}

			status, _ := result["status"].(string)
			if status == "ready" {
				solution, ok := result["solution"].(map[string]interface{})
				if !ok {
					return "", fmt.Errorf("omocaptcha: invalid solution")
				}
				token, _ := solution["gRecaptchaResponse"].(string)
				if token == "" {
					token, _ = solution["token"].(string)
				}
				if token == "" {
					return "", fmt.Errorf("omocaptcha: empty token")
				}
				return token, nil
			}
		}
	}
}

func (c *OmoCaptchaClient) GetBalance(ctx context.Context) (float64, error) {
	body := map[string]interface{}{
		"clientKey": c.apiKey,
	}
	resp, err := c.post(ctx, omocaptchaBaseURL+"/getBalance", body)
	if err != nil {
		return 0, fmt.Errorf("omocaptcha getBalance: %w", err)
	}

	errorID, _ := resp["errorId"].(float64)
	if errorID != 0 {
		errDesc, _ := resp["errorDescription"].(string)
		return 0, fmt.Errorf("omocaptcha: %s", errDesc)
	}

	// Thử nhiều field name cho balance
	if balance, ok := resp["balance"].(float64); ok {
		return balance, nil
	}
	// Có thể là string
	if balanceStr, ok := resp["balance"].(string); ok {
		var b float64
		fmt.Sscanf(balanceStr, "%f", &b)
		return b, nil
	}
	// Có thể nằm trong "data"
	if data, ok := resp["data"].(map[string]interface{}); ok {
		if balance, ok := data["balance"].(float64); ok {
			return balance, nil
		}
	}
	// Log response để debug
	respJSON, _ := json.Marshal(resp)
	return 0, fmt.Errorf("omocaptcha: không đọc được số dư, response: %s", string(respJSON))
}

func (c *OmoCaptchaClient) post(ctx context.Context, url string, body interface{}) (map[string]interface{}, error) {
	jsonBody, err := json.Marshal(body)
	if err != nil {
		return nil, err
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(jsonBody))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := c.client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	respBody, _ := io.ReadAll(resp.Body)

	var result map[string]interface{}
	json.Unmarshal(respBody, &result)
	return result, nil
}
