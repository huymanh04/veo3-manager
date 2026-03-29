package browser

import (
	"encoding/json"
	"fmt"
	"strings"
	"sync"
	"time"

	"github.com/go-rod/rod"
	"github.com/go-rod/rod/lib/proto"
)

// CapturedAPI holds intercepted API request details.
type CapturedAPI struct {
	URL     string            `json:"url"`
	Method  string            `json:"method"`
	Headers map[string]string `json:"headers"`
	Body    string            `json:"body"`
}

// WSFrame holds a captured WebSocket frame.
type WSFrame struct {
	URL       string `json:"url"`
	Direction string `json:"direction"` // "sent" or "received"
	Opcode    int    `json:"opcode"`
	Data      string `json:"data"`
	Time      string `json:"time"`
}

// APICapture monitors network requests on Google Labs pages.
type APICapture struct {
	mu       sync.Mutex
	requests []CapturedAPI
	cookies  []*proto.NetworkCookie
	tokens   map[string]string
	wsFrames []WSFrame
}

// NewAPICapture creates a new API capture instance.
func NewAPICapture() *APICapture {
	return &APICapture{
		tokens: make(map[string]string),
	}
}

// CaptureFromPage starts capturing network requests from a Google Labs page.
// Call this AFTER the user is logged in and on labs.google.com.
func (ac *APICapture) CaptureFromPage(page *rod.Page) error {
	// 1. Lấy cookies
	cookies, err := page.Cookies([]string{"https://labs.google.com", "https://aisandbox-pa.googleapis.com"})
	if err != nil {
		return fmt.Errorf("cannot get cookies: %w", err)
	}
	ac.mu.Lock()
	ac.cookies = cookies
	ac.mu.Unlock()
	fmt.Printf("[capture] Got %d cookies\n", len(cookies))

	// 2. Lấy token từ __NEXT_DATA__
	result, err := page.Eval(`() => {
		try {
			const nd = window.__NEXT_DATA__;
			if (nd) return JSON.stringify(nd);
		} catch(e) {}
		return '{}';
	}`)
	if err == nil {
		var nextData map[string]interface{}
		json.Unmarshal([]byte(result.Value.String()), &nextData)
		ac.extractTokens(nextData)
	}

	// 3. Lấy tất cả auth-related items từ localStorage/sessionStorage
	storageResult, _ := page.Eval(`() => {
		const data = {};
		for (let i = 0; i < localStorage.length; i++) {
			const key = localStorage.key(i);
			if (key.toLowerCase().includes('token') || key.toLowerCase().includes('auth') || key.toLowerCase().includes('session')) {
				data[key] = localStorage.getItem(key);
			}
		}
		for (let i = 0; i < sessionStorage.length; i++) {
			const key = sessionStorage.key(i);
			if (key.toLowerCase().includes('token') || key.toLowerCase().includes('auth') || key.toLowerCase().includes('session')) {
				data[key] = sessionStorage.getItem(key);
			}
		}
		return JSON.stringify(data);
	}`)
	if storageResult != nil {
		var storage map[string]string
		json.Unmarshal([]byte(storageResult.Value.String()), &storage)
		ac.mu.Lock()
		for k, v := range storage {
			ac.tokens[k] = v
		}
		ac.mu.Unlock()
		fmt.Printf("[capture] Got %d storage tokens\n", len(storage))
	}

	// 4. Bật Network monitoring qua CDP
	err = proto.NetworkEnable{}.Call(page)
	if err != nil {
		return fmt.Errorf("cannot enable network monitoring: %w", err)
	}

	// Listen cho WebSocket frames
	go page.EachEvent(
		func(e *proto.NetworkWebSocketCreated) {
			fmt.Printf("[ws] WebSocket created: %s\n", e.URL)
		},
		func(e *proto.NetworkWebSocketFrameSent) {
			frame := WSFrame{
				Direction: "sent",
				Opcode:    int(e.Response.Opcode),
				Data:      e.Response.PayloadData,
				Time:      fmt.Sprintf("%v", time.Now().Format("15:04:05")),
			}
			ac.mu.Lock()
			ac.wsFrames = append(ac.wsFrames, frame)
			ac.mu.Unlock()
			fmt.Printf("[ws] → Sent: %d bytes\n", len(e.Response.PayloadData))
		},
		func(e *proto.NetworkWebSocketFrameReceived) {
			frame := WSFrame{
				Direction: "received",
				Opcode:    int(e.Response.Opcode),
				Data:      e.Response.PayloadData,
				Time:      fmt.Sprintf("%v", time.Now().Format("15:04:05")),
			}
			ac.mu.Lock()
			ac.wsFrames = append(ac.wsFrames, frame)
			ac.mu.Unlock()
			dataPreview := e.Response.PayloadData
			if len(dataPreview) > 200 {
				dataPreview = dataPreview[:200] + "..."
			}
			fmt.Printf("[ws] ← Recv: %d bytes: %s\n", len(e.Response.PayloadData), dataPreview)
		},
	)()

	// Listen cho mỗi request
	go page.EachEvent(func(e *proto.NetworkRequestWillBeSent) {
		url := e.Request.URL
		// Chỉ capture requests tới API endpoints quan trọng
		if strings.Contains(url, "aisandbox-pa.googleapis.com") ||
			strings.Contains(url, "labs.google.com/api") ||
			strings.Contains(url, "/videos") ||
			strings.Contains(url, "/images") ||
			strings.Contains(url, "/generate") {

			headers := make(map[string]string)
			// Headers is gson.JSON — unmarshal to map
			raw, _ := json.Marshal(e.Request.Headers)
			json.Unmarshal(raw, &headers)

			captured := CapturedAPI{
				URL:     url,
				Method:  e.Request.Method,
				Headers: headers,
				Body:    e.Request.PostData,
			}

			ac.mu.Lock()
			ac.requests = append(ac.requests, captured)
			ac.mu.Unlock()

			fmt.Printf("[capture] %s %s (body: %d bytes)\n", e.Request.Method, url, len(e.Request.PostData))
		}
	})()

	return nil
}

// GetCookieString returns cookies as a single string for HTTP requests.
func (ac *APICapture) GetCookieString() string {
	ac.mu.Lock()
	defer ac.mu.Unlock()

	var parts []string
	for _, c := range ac.cookies {
		parts = append(parts, fmt.Sprintf("%s=%s", c.Name, c.Value))
	}
	return strings.Join(parts, "; ")
}

// GetCookies returns raw cookies.
func (ac *APICapture) GetCookies() []*proto.NetworkCookie {
	ac.mu.Lock()
	defer ac.mu.Unlock()
	return ac.cookies
}

// GetTokens returns extracted tokens.
func (ac *APICapture) GetTokens() map[string]string {
	ac.mu.Lock()
	defer ac.mu.Unlock()
	result := make(map[string]string)
	for k, v := range ac.tokens {
		result[k] = v
	}
	return result
}

// GetCapturedRequests returns all captured API requests.
func (ac *APICapture) GetCapturedRequests() []CapturedAPI {
	ac.mu.Lock()
	defer ac.mu.Unlock()
	result := make([]CapturedAPI, len(ac.requests))
	copy(result, ac.requests)
	return result
}

// GetWSFrames returns captured WebSocket frames.
func (ac *APICapture) GetWSFrames() []WSFrame {
	ac.mu.Lock()
	defer ac.mu.Unlock()
	result := make([]WSFrame, len(ac.wsFrames))
	copy(result, ac.wsFrames)
	return result
}

// extractTokens walks a JSON map looking for token-like values.
func (ac *APICapture) extractTokens(data map[string]interface{}) {
	ac.mu.Lock()
	defer ac.mu.Unlock()

	var walk func(prefix string, v interface{})
	walk = func(prefix string, v interface{}) {
		switch val := v.(type) {
		case map[string]interface{}:
			for k, v2 := range val {
				walk(prefix+"."+k, v2)
			}
		case string:
			key := strings.ToLower(prefix)
			if strings.Contains(key, "token") || strings.Contains(key, "auth") ||
				strings.Contains(key, "session") || strings.Contains(key, "key") ||
				strings.Contains(key, "credential") {
				ac.tokens[prefix] = val
				fmt.Printf("[capture] Found token: %s (len=%d)\n", prefix, len(val))
			}
		}
	}
	walk("__NEXT_DATA__", data)
}
