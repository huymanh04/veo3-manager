package captcha

import (
	"github.com/go-rod/rod"
)

// DetectCaptcha checks the given page for known CAPTCHA challenges.
// Returns nil if no captcha is detected.
func DetectCaptcha(page *rod.Page) (*CaptchaTask, error) {
	// JavaScript to detect reCAPTCHA and hCaptcha on the page
	result, err := page.Eval(`() => {
		// Check for reCAPTCHA v2/v3
		const recaptchaFrame = document.querySelector('iframe[src*="recaptcha"]');
		const recaptchaDiv = document.querySelector('[data-sitekey]');
		const recaptchaV3 = document.querySelector('script[src*="recaptcha/api.js?render="]');

		// Check for hCaptcha
		const hcaptchaFrame = document.querySelector('iframe[src*="hcaptcha"]');
		const hcaptchaDiv = document.querySelector('.h-captcha[data-sitekey]');

		if (hcaptchaDiv || hcaptchaFrame) {
			let siteKey = '';
			if (hcaptchaDiv) {
				siteKey = hcaptchaDiv.getAttribute('data-sitekey') || '';
			}
			if (!siteKey && hcaptchaFrame) {
				const src = hcaptchaFrame.getAttribute('src') || '';
				const match = src.match(/sitekey=([^&]+)/);
				if (match) siteKey = match[1];
			}
			return { type: 'hcaptcha', siteKey: siteKey };
		}

		if (recaptchaV3) {
			const src = recaptchaV3.getAttribute('src') || '';
			const match = src.match(/render=([^&]+)/);
			let siteKey = match ? match[1] : '';
			if (siteKey === 'explicit') siteKey = '';
			if (!siteKey && recaptchaDiv) {
				siteKey = recaptchaDiv.getAttribute('data-sitekey') || '';
			}
			return { type: 'recaptcha_v3', siteKey: siteKey };
		}

		if (recaptchaFrame || recaptchaDiv) {
			let siteKey = '';
			if (recaptchaDiv) {
				siteKey = recaptchaDiv.getAttribute('data-sitekey') || '';
			}
			if (!siteKey && recaptchaFrame) {
				const src = recaptchaFrame.getAttribute('src') || '';
				const match = src.match(/k=([^&]+)/);
				if (match) siteKey = match[1];
			}
			return { type: 'recaptcha_v2', siteKey: siteKey };
		}

		return null;
	}`)
	if err != nil {
		return nil, nil // Page eval failed, assume no captcha
	}

	if result.Value.Nil() {
		return nil, nil
	}

	captchaType := result.Value.Get("type").Str()
	siteKey := result.Value.Get("siteKey").Str()

	if captchaType == "" || siteKey == "" {
		return nil, nil
	}

	pageURL := page.MustInfo().URL

	task := &CaptchaTask{
		Type:    captchaType,
		SiteKey: siteKey,
		PageURL: pageURL,
	}

	if captchaType == "recaptcha_v3" {
		task.MinScore = 0.7
	}

	return task, nil
}
