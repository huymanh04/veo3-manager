package browser

import (
	"encoding/json"
	"fmt"

	"github.com/go-rod/rod"
)

// ExtractToken evaluates JS on the page to extract auth/session tokens from __NEXT_DATA__.
func (bm *BrowserManager) ExtractToken(page *rod.Page) (string, error) {
	if page == nil {
		return "", fmt.Errorf("page is nil")
	}

	result, err := page.Eval(`() => {
		// Try __NEXT_DATA__ first
		if (window.__NEXT_DATA__) {
			return JSON.stringify(window.__NEXT_DATA__);
		}
		// Try extracting from script tags
		const scripts = document.querySelectorAll('script[id="__NEXT_DATA__"]');
		if (scripts.length > 0) {
			return scripts[0].textContent;
		}
		return null;
	}`)
	if err != nil {
		return "", fmt.Errorf("failed to evaluate token extraction JS: %w", err)
	}

	raw := result.Value.Str()
	if raw == "" {
		return "", fmt.Errorf("no __NEXT_DATA__ found on page")
	}

	// Parse to extract token fields
	var data map[string]interface{}
	if err := json.Unmarshal([]byte(raw), &data); err != nil {
		return "", fmt.Errorf("failed to parse __NEXT_DATA__: %w", err)
	}

	// Walk common token paths
	token := extractNestedToken(data)
	if token != "" {
		return token, nil
	}

	// Return the full JSON if no specific token path found
	return raw, nil
}

// extractNestedToken tries known paths in __NEXT_DATA__ for auth tokens.
func extractNestedToken(data map[string]interface{}) string {
	// Try props.pageProps.session.accessToken
	paths := [][]string{
		{"props", "pageProps", "session", "accessToken"},
		{"props", "pageProps", "token"},
		{"props", "pageProps", "csrfToken"},
		{"props", "pageProps", "session", "token"},
	}

	for _, path := range paths {
		val := walkMap(data, path)
		if val != "" {
			return val
		}
	}
	return ""
}

func walkMap(m map[string]interface{}, keys []string) string {
	current := interface{}(m)
	for _, key := range keys {
		cm, ok := current.(map[string]interface{})
		if !ok {
			return ""
		}
		current = cm[key]
		if current == nil {
			return ""
		}
	}
	if s, ok := current.(string); ok {
		return s
	}
	return ""
}
