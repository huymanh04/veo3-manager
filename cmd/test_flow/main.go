package main

import (
	"fmt"
	"os"
	"time"

	"github.com/go-rod/rod"
	"github.com/go-rod/rod/lib/launcher"
	"github.com/go-rod/rod/lib/proto"
)

func main() {
	chromePath := `C:\Program Files\Google\Chrome\Application\chrome.exe`
	profilePath := `E:\soucr\Veo3_Jun\veo3-manager\chrome-profile`

	fmt.Println("=== Mở Chrome ===")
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

	// Mở Flow
	page := browser.MustPage("https://labs.google/fx/tools/video-fx")
	page.MustWaitLoad()
	time.Sleep(5 * time.Second)
	rod.Try(func() { page.MustWaitStable() })
	fmt.Println("URL:", must(page.Info()).URL)

	// Click "Dự án mới" hoặc "Bắt đầu"
	fmt.Println("\n=== Click Dự án mới ===")
	page.MustEval(`() => {
		const btns = document.querySelectorAll('button, [role="button"]');
		for (const b of btns) {
			const t = b.textContent.trim();
			if (t.includes('Dự án mới') || t.includes('New project') || t.includes('Bắt đầu')) {
				b.click();
				return true;
			}
		}
		return false;
	}`)

	time.Sleep(5 * time.Second)
	rod.Try(func() { page.MustWaitStable() })
	fmt.Println("URL:", must(page.Info()).URL)

	// Scan lại
	fmt.Println("\n=== Scan inputs sau khi vào dự án ===")
	scanPage(page)

	// Screenshot
	rod.Try(func() {
		data, _ := page.Screenshot(true, &proto.PageCaptureScreenshot{})
		os.WriteFile("screenshot2.png", data, 0644)
		fmt.Println("Screenshot saved!")
	})

	html, _ := page.HTML()
	os.WriteFile("page_project.html", []byte(html), 0644)

	fmt.Println("\nBấm Enter để đóng...")
	fmt.Scanln()
	browser.Close()
}

func scanPage(page *rod.Page) {
	fmt.Println("--- Inputs ---")
	r, _ := page.Eval(`() => {
		const f = [];
		document.querySelectorAll('textarea, input, [contenteditable="true"], [role="textbox"]').forEach(el => {
			const r = el.getBoundingClientRect();
			const cls = (el.className||'').toString();
			if (cls.includes('recaptcha')) return; // skip recaptcha
			f.push(el.tagName + ' w=' + Math.round(r.width) + ' h=' + Math.round(r.height) + ' y=' + Math.round(r.y) + ' ph="' + (el.placeholder||el.getAttribute('aria-label')||'') + '" cls=' + cls.substring(0,60));
		});
		return f.join('\n');
	}`)
	fmt.Println(r.Value.String())

	fmt.Println("\n--- Buttons ---")
	r2, _ := page.Eval(`() => {
		const f = [];
		document.querySelectorAll('button, [role="button"]').forEach(el => {
			const r = el.getBoundingClientRect();
			if (r.width === 0) return;
			const t = el.textContent.trim().substring(0,50);
			if (t.length > 1) f.push('"' + t + '" y=' + Math.round(r.y) + ' w=' + Math.round(r.width));
		});
		return f.join('\n');
	}`)
	fmt.Println(r2.Value.String())

	// Tìm mọi editable element bằng cách khác
	fmt.Println("\n--- Deep scan editables ---")
	r3, _ := page.Eval(`() => {
		const f = [];
		document.querySelectorAll('*').forEach(el => {
			const r = el.getBoundingClientRect();
			if (r.width < 100 || r.height < 20) return;
			if (el.contentEditable === 'true' || el.getAttribute('role') === 'textbox' ||
				el.tagName === 'TEXTAREA' || (el.tagName === 'INPUT' && el.type !== 'hidden')) {
				const cls = (el.className||'').toString();
				if (cls.includes('recaptcha')) return;
				f.push(el.tagName + ' editable=' + el.contentEditable + ' w=' + Math.round(r.width) + ' h=' + Math.round(r.height) + ' cls=' + cls.substring(0,60));
			}
		});
		return f.join('\n');
	}`)
	fmt.Println(r3.Value.String())
}

func must(info *proto.TargetTargetInfo, _ error) *proto.TargetTargetInfo {
	return info
}
