package captcha

import (
	"fmt"

	"github.com/go-rod/rod"
)

// InjectToken injects a solved captcha token into the page.
func InjectToken(page *rod.Page, captchaType string, token string) error {
	switch captchaType {
	case "recaptcha_v2", "recaptcha_v3":
		return injectRecaptchaToken(page, token)
	case "hcaptcha":
		return injectHCaptchaToken(page, token)
	default:
		return fmt.Errorf("unsupported captcha type for injection: %s", captchaType)
	}
}

func injectRecaptchaToken(page *rod.Page, token string) error {
	_, err := page.Eval(fmt.Sprintf(`() => {
		// Set the g-recaptcha-response textarea value
		const textareas = document.querySelectorAll('textarea[name="g-recaptcha-response"]');
		textareas.forEach(ta => {
			ta.innerHTML = %q;
			ta.value = %q;
		});

		// Also set by ID if it exists
		const responseEl = document.getElementById('g-recaptcha-response');
		if (responseEl) {
			responseEl.innerHTML = %q;
			responseEl.value = %q;
		}

		// Try to call the reCAPTCHA callback
		if (typeof ___grecaptcha_cfg !== 'undefined') {
			const clients = ___grecaptcha_cfg.clients;
			if (clients) {
				Object.keys(clients).forEach(key => {
					const client = clients[key];
					// Walk the client object to find callback functions
					const findCallback = (obj) => {
						if (!obj || typeof obj !== 'object') return;
						Object.keys(obj).forEach(k => {
							if (typeof obj[k] === 'object' && obj[k] !== null) {
								if (typeof obj[k].callback === 'function') {
									obj[k].callback(%q);
								}
								findCallback(obj[k]);
							}
						});
					};
					findCallback(client);
				});
			}
		}

		// Try window callback
		if (typeof window.captchaCallback === 'function') {
			window.captchaCallback(%q);
		}
	}`, token, token, token, token, token, token))

	if err != nil {
		return fmt.Errorf("inject recaptcha token: %w", err)
	}
	return nil
}

func injectHCaptchaToken(page *rod.Page, token string) error {
	_, err := page.Eval(fmt.Sprintf(`() => {
		// Set h-captcha-response textareas
		const textareas = document.querySelectorAll('textarea[name="h-captcha-response"]');
		textareas.forEach(ta => {
			ta.innerHTML = %q;
			ta.value = %q;
		});

		// Also set g-recaptcha-response (hCaptcha sometimes uses this)
		const gTextareas = document.querySelectorAll('textarea[name="g-recaptcha-response"]');
		gTextareas.forEach(ta => {
			ta.innerHTML = %q;
			ta.value = %q;
		});

		// Try to find and call hCaptcha callback
		const hcaptchaIframe = document.querySelector('iframe[src*="hcaptcha"]');
		if (hcaptchaIframe) {
			const hcaptchaWidgetId = hcaptchaIframe.getAttribute('data-hcaptcha-widget-id');
			if (typeof hcaptcha !== 'undefined' && hcaptchaWidgetId) {
				try { hcaptcha.setResponse(hcaptchaWidgetId, %q); } catch(e) {}
			}
		}

		// Try window callback
		if (typeof window.hcaptchaCallback === 'function') {
			window.hcaptchaCallback(%q);
		}
		if (typeof window.onHCaptchaSuccess === 'function') {
			window.onHCaptchaSuccess(%q);
		}
	}`, token, token, token, token, token, token, token))

	if err != nil {
		return fmt.Errorf("inject hcaptcha token: %w", err)
	}
	return nil
}
