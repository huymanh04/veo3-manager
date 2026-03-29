package main

import (
	"encoding/json"
	"fmt"
	"os"
	"time"

	"github.com/go-rod/rod"
	"github.com/go-rod/rod/lib/launcher"
)

func main() {
	chromePath := `C:\Program Files\Google\Chrome\Application\chrome.exe`
	profilePath := `E:\soucr\Veo3_Jun\veo3-manager\chrome-profile`

	fmt.Println("=== AUTO CAPTURE — Tự thao tác + bắt network ===")

	controlURL, _ := launcher.New().
		Bin(chromePath).Headless(false).Leakless(false).
		UserDataDir(profilePath).
		Set("remote-debugging-port", "9222").
		Set("disable-blink-features", "AutomationControlled").
		Set("no-first-run", "").Set("no-default-browser-check", "").
		Launch()

	browser := rod.New().ControlURL(controlURL)
	browser.MustConnect()
	fmt.Println("Chrome OK!")

	// Bước 1: Mở Flow
	fmt.Println("\n=== Bước 1: Mở Flow ===")
	page := browser.MustPage("https://labs.google/fx/tools/video-fx")
	page.MustWaitLoad()
	time.Sleep(4 * time.Second)
	rod.Try(func() { page.MustWaitStable() })

	info, _ := page.Info()
	fmt.Println("URL:", info.URL)

	// Bước 2: Click "Dự án mới"
	fmt.Println("\n=== Bước 2: Click Dự án mới ===")
	r, _ := page.Eval(`() => {
		const btns = document.querySelectorAll('button, [role="button"]');
		for (const b of btns) {
			const t = b.textContent.trim();
			if (t.includes('Dự án mới') || t.includes('New project') || t.includes('Bắt đầu') || t.includes('Get Started')) {
				b.click();
				return 'clicked: ' + t.substring(0, 30);
			}
		}
		return 'no button found';
	}`)
	fmt.Println("Result:", r.Value.String())

	time.Sleep(5 * time.Second)
	rod.Try(func() { page.MustWaitStable() })

	// Kiểm tra URL đã thay đổi chưa
	info, _ = page.Info()
	fmt.Println("URL sau click:", info.URL)

	// Kiểm tra page có bị reload không — inject marker rồi check
	page.MustEval(`() => { window.__marker = 'alive'; return true; }`)
	time.Sleep(1 * time.Second)
	markerCheck, _ := page.Eval(`() => window.__marker || 'dead'`)
	fmt.Println("Marker check:", markerCheck.Value.String())

	// Nếu navigate sang URL mới, lấy page mới
	pages, _ := browser.Pages()
	fmt.Printf("Số tabs: %d\n", len(pages))
	for i, p := range pages {
		inf, _ := p.Info()
		if inf != nil {
			fmt.Printf("  Tab %d: %s\n", i, inf.URL)
		}
	}

	// Dùng page hiện tại (có thể SPA đã navigate)
	// Inject interceptor NGAY SAU KHI vào dự án
	fmt.Println("\n=== Bước 3: Inject interceptor ===")
	page.MustEval(`() => {
		window.__captured = [];
		const origFetch = window.fetch;
		window.fetch = async function(...args) {
			const req = args[0];
			const opts = args[1] || {};
			const url = typeof req === 'string' ? req : (req.url || '');
			const method = opts.method || 'GET';
			let body = '';
			try { body = opts.body ? (typeof opts.body === 'string' ? opts.body : JSON.stringify(opts.body)) : ''; } catch(e) {}
			const entry = { t: Date.now(), type: 'fetch', method, url: url.substring(0, 500), req: body.substring(0, 3000) };
			try {
				const resp = await origFetch.apply(this, args);
				const clone = resp.clone();
				try { entry.res = (await clone.text()).substring(0, 3000); } catch(e) {}
				entry.status = resp.status;
				window.__captured.push(entry);
				return resp;
			} catch(e) { entry.err = e.message; window.__captured.push(entry); throw e; }
		};
		const origOpen = XMLHttpRequest.prototype.open;
		const origSend = XMLHttpRequest.prototype.send;
		XMLHttpRequest.prototype.open = function(m, u) { this._m = m; this._u = u; return origOpen.apply(this, arguments); };
		XMLHttpRequest.prototype.send = function(b) {
			const entry = { t: Date.now(), type: 'xhr', method: this._m, url: (this._u||'').substring(0, 500), req: b ? String(b).substring(0, 3000) : '' };
			this.addEventListener('load', function() { entry.status = this.status; entry.res = this.responseText.substring(0, 3000); window.__captured.push(entry); });
			return origSend.apply(this, arguments);
		};
		return 'interceptor OK';
	}`)
	fmt.Println("Interceptor injected sau khi vào dự án!")

	// Bước 4: Scan page — tìm ô prompt + buttons + dropdown/config
	fmt.Println("\n=== Bước 4: Scan page dự án ===")
	scan, _ := page.Eval(`() => {
		const result = { inputs: [], buttons: [], selects: [], divs: [] };

		// Inputs
		document.querySelectorAll('textarea, input, [contenteditable="true"], [role="textbox"]').forEach(el => {
			const r = el.getBoundingClientRect();
			const cls = (el.className||'').toString();
			if (cls.includes('recaptcha')) return;
			result.inputs.push({ tag: el.tagName, w: Math.round(r.width), h: Math.round(r.height), y: Math.round(r.y), editable: el.contentEditable, ph: el.placeholder || el.getAttribute('aria-label') || '', cls: cls.substring(0, 80) });
		});

		// Buttons
		document.querySelectorAll('button, [role="button"]').forEach(el => {
			const r = el.getBoundingClientRect();
			if (r.width === 0) return;
			const t = el.textContent.trim();
			if (t.length > 0) result.buttons.push({ text: t.substring(0, 60), y: Math.round(r.y), w: Math.round(r.width), h: Math.round(r.height) });
		});

		// Dropdowns / select-like elements
		document.querySelectorAll('select, [role="listbox"], [role="combobox"], [role="menu"], [aria-haspopup]').forEach(el => {
			const r = el.getBoundingClientRect();
			result.selects.push({ tag: el.tagName, role: el.getAttribute('role'), text: el.textContent.trim().substring(0, 60), y: Math.round(r.y), w: Math.round(r.width) });
		});

		// Divs that look like config/settings (near bottom)
		document.querySelectorAll('[class*="setting"], [class*="config"], [class*="option"], [class*="toolbar"], [class*="control"]').forEach(el => {
			const r = el.getBoundingClientRect();
			if (r.width > 50 && r.height > 20) {
				result.divs.push({ cls: (el.className||'').toString().substring(0, 80), text: el.textContent.trim().substring(0, 80), y: Math.round(r.y), w: Math.round(r.width) });
			}
		});

		return JSON.stringify(result, null, 2);
	}`)
	fmt.Println(scan.Value.String())

	// Bước 5: Tìm prompt input và thử nhập
	fmt.Println("\n=== Bước 5: Nhập prompt test ===")
	testPrompt := "A cat walking on the moon"

	// Click prompt area
	page.Eval(`() => {
		const el = document.querySelector('[contenteditable="true"]');
		if (el) { el.focus(); el.click(); el.textContent = ''; return 'focused'; }
		return 'not found';
	}`)
	time.Sleep(500 * time.Millisecond)

	// Type
	for _, ch := range testPrompt {
		page.Eval(fmt.Sprintf(`() => {
			const el = document.querySelector('[contenteditable="true"]');
			if (el) {
				el.focus();
				document.execCommand('insertText', false, '%s');
			}
		}`, string(ch)))
		time.Sleep(20 * time.Millisecond)
	}
	time.Sleep(500 * time.Millisecond)

	// Verify
	v, _ := page.Eval(`() => {
		const el = document.querySelector('[contenteditable="true"]');
		return el ? el.textContent : 'NOT FOUND';
	}`)
	fmt.Println("Prompt value:", v.Value.String())

	// Bước 6: Tìm nút Tạo/Create ở dưới cùng
	fmt.Println("\n=== Bước 6: Tìm nút submit ===")
	submitInfo, _ := page.Eval(`() => {
		const btns = document.querySelectorAll('button, [role="button"]');
		const candidates = [];
		for (const b of btns) {
			const r = b.getBoundingClientRect();
			const t = b.textContent.trim();
			if (r.y > 600 && r.width > 0 && r.height > 0) {
				candidates.push({ text: t.substring(0, 40), y: Math.round(r.y), x: Math.round(r.x), w: Math.round(r.width) });
			}
		}
		return JSON.stringify(candidates, null, 2);
	}`)
	fmt.Println("Submit candidates:", submitInfo.Value.String())

	// Đợi 30s rồi check captured
	fmt.Println("\n=== Đợi 30s rồi check captured ===")
	time.Sleep(30 * time.Second)

	captured, _ := page.Eval(`() => JSON.stringify(window.__captured || [])`)
	capturedStr := captured.Value.String()
	fmt.Printf("Captured: %d bytes\n", len(capturedStr))

	var entries []map[string]interface{}
	json.Unmarshal([]byte(capturedStr), &entries)
	fmt.Printf("Entries: %d\n", len(entries))
	for _, e := range entries {
		method, _ := e["method"].(string)
		url, _ := e["url"].(string)
		typ, _ := e["type"].(string)
		fmt.Printf("  %s %s %s\n", typ, method, trunc(url, 100))
		if req, ok := e["req"].(string); ok && req != "" {
			fmt.Printf("    req: %s\n", trunc(req, 300))
		}
		if res, ok := e["res"].(string); ok && res != "" {
			fmt.Printf("    res: %s\n", trunc(res, 300))
		}
	}

	// Lưu
	os.WriteFile("captured_v3.json", []byte(capturedStr), 0644)
	os.WriteFile("page_project_scan.json", []byte(scan.Value.String()), 0644)

	fmt.Println("\n=== Lưu xong. Đóng sau 10s ===")
	time.Sleep(10 * time.Second)
	browser.Close()
}

func trunc(s string, max int) string {
	if len(s) <= max {
		return s
	}
	return s[:max] + "..."
}
