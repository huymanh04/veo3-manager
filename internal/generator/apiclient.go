package generator

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"time"
)

// APIClient calls Google Labs API directly via HTTP (no Chrome needed).
type APIClient struct {
	httpClient *http.Client
	cookies    string
	tokens     map[string]string
	headers    map[string]string
}

// NewAPIClient creates a client with captured cookies and tokens.
func NewAPIClient(cookies string, tokens map[string]string, capturedHeaders map[string]string) *APIClient {
	return &APIClient{
		httpClient: &http.Client{Timeout: 120 * time.Second},
		cookies:    cookies,
		tokens:     tokens,
		headers:    capturedHeaders,
	}
}

// GenerateVideoRequest is the request body for video generation.
type GenerateVideoRequest struct {
	Prompt      string `json:"prompt"`
	AspectRatio string `json:"aspectRatio,omitempty"`
	Duration    string `json:"duration,omitempty"`
	Model       string `json:"model,omitempty"`
	Quality     string `json:"quality,omitempty"`
}

// GenerateResponse holds the API response.
type GenerateResponse struct {
	GenerationID string `json:"generationId"`
	Status       string `json:"status"`
	Error        string `json:"error,omitempty"`
	Results      []struct {
		MediaURL     string `json:"mediaUrl"`
		ThumbnailURL string `json:"thumbnailUrl"`
		MediaType    string `json:"mediaType"`
	} `json:"results,omitempty"`
	RawJSON json.RawMessage `json:"-"`
}

// SubmitGeneration submits a generation request to Google Labs API.
// Returns the raw response so we can discover the actual API format.
func (c *APIClient) SubmitGeneration(endpoint string, body interface{}) ([]byte, error) {
	jsonBody, err := json.Marshal(body)
	if err != nil {
		return nil, fmt.Errorf("marshal error: %w", err)
	}

	req, err := http.NewRequest("POST", endpoint, bytes.NewReader(jsonBody))
	if err != nil {
		return nil, fmt.Errorf("create request error: %w", err)
	}

	// Set headers from capture
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Cookie", c.cookies)
	for k, v := range c.headers {
		req.Header.Set(k, v)
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("request error: %w", err)
	}
	defer resp.Body.Close()

	respBody, _ := io.ReadAll(resp.Body)

	if resp.StatusCode != 200 {
		return respBody, fmt.Errorf("API error %d: %s", resp.StatusCode, string(respBody))
	}

	return respBody, nil
}

// PollGeneration polls for generation status.
func (c *APIClient) PollGeneration(endpoint string, interval time.Duration, timeout time.Duration, progressCb func(string)) ([]byte, error) {
	deadline := time.Now().Add(timeout)
	attempt := 0

	for time.Now().Before(deadline) {
		attempt++
		if progressCb != nil {
			progressCb(fmt.Sprintf("Polling... (lần %d)", attempt))
		}

		req, err := http.NewRequest("GET", endpoint, nil)
		if err != nil {
			return nil, err
		}
		req.Header.Set("Cookie", c.cookies)
		for k, v := range c.headers {
			req.Header.Set(k, v)
		}

		resp, err := c.httpClient.Do(req)
		if err != nil {
			time.Sleep(interval)
			continue
		}

		body, _ := io.ReadAll(resp.Body)
		resp.Body.Close()

		// Check for completion status in response
		bodyStr := string(body)
		if containsAny(bodyStr, "MEDIA_GENERATION_STATUS_SUCCESSFUL", "COMPLETED", "completed", "SUCCESS") {
			if progressCb != nil {
				progressCb("Hoàn thành!")
			}
			return body, nil
		}
		if containsAny(bodyStr, "FAILED", "ERROR", "failed", "error") {
			return body, fmt.Errorf("generation failed: %s", truncate(bodyStr, 200))
		}

		time.Sleep(interval)
	}

	return nil, fmt.Errorf("timeout after %v", timeout)
}

// DownloadFile downloads a file from URL to local path.
func (c *APIClient) DownloadFile(url string, outputDir string, filename string) (string, error) {
	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return "", err
	}
	req.Header.Set("Cookie", c.cookies)

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	os.MkdirAll(outputDir, 0755)
	filePath := filepath.Join(outputDir, filename)

	f, err := os.Create(filePath)
	if err != nil {
		return "", err
	}
	defer f.Close()

	_, err = io.Copy(f, resp.Body)
	return filePath, err
}

// DiscoverAPI makes a test request to discover API format.
// Call this during capture phase to figure out the real endpoint structure.
func (c *APIClient) DiscoverAPI(baseURL string) (map[string]interface{}, error) {
	req, err := http.NewRequest("GET", baseURL, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Cookie", c.cookies)
	for k, v := range c.headers {
		req.Header.Set(k, v)
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	body, _ := io.ReadAll(resp.Body)
	var result map[string]interface{}
	json.Unmarshal(body, &result)
	return result, nil
}

func containsAny(s string, substrs ...string) bool {
	for _, sub := range substrs {
		if len(s) > 0 && len(sub) > 0 && bytes.Contains([]byte(s), []byte(sub)) {
			return true
		}
	}
	return false
}

func truncate(s string, max int) string {
	if len(s) <= max {
		return s
	}
	return s[:max] + "..."
}
