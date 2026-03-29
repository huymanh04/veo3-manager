package captcha

import (
	"context"
	"fmt"
)

// CaptchaTask describes a captcha challenge to be solved.
type CaptchaTask struct {
	Type         string  `json:"type"`          // "recaptcha_v2" | "recaptcha_v3" | "recaptcha_v3_veo3" | "hcaptcha"
	SiteKey      string  `json:"site_key"`
	PageURL      string  `json:"page_url"`
	MinScore     float64 `json:"min_score"`     // v3 only, default 0.7
	PageAction   string  `json:"page_action"`   // v3 only
	IsEnterprise bool    `json:"is_enterprise"` // reCAPTCHA Enterprise
}

// CaptchaSolver is the interface for all captcha solving services.
type CaptchaSolver interface {
	// Solve submits a captcha task and returns the solution token.
	Solve(ctx context.Context, task CaptchaTask) (string, error)
	// GetBalance returns the account balance in USD.
	GetBalance(ctx context.Context) (float64, error)
	// Name returns the human-readable service name.
	Name() string
}

// NewSolver creates a CaptchaSolver for the given service.
// Supported services: "capsolver", "2captcha", "anticaptcha".
func NewSolver(service string, apiKey string) (CaptchaSolver, error) {
	if apiKey == "" {
		return nil, fmt.Errorf("API key is required")
	}

	switch service {
	case "omocaptcha":
		return NewOmoCaptchaClient(apiKey), nil
	case "capsolver":
		return NewCapsolverClient(apiKey), nil
	case "2captcha":
		return NewTwoCaptchaClient(apiKey), nil
	case "anticaptcha":
		return NewAntiCaptchaClient(apiKey), nil
	default:
		return nil, fmt.Errorf("unsupported captcha service: %s", service)
	}
}
