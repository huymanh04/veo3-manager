package generator

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"veo3-manager/internal/browser"

	"github.com/go-rod/rod"
	"github.com/go-rod/rod/lib/proto"
)

type FlowResult struct {
	VideoURLs []string
	FilePaths []string
}

type FlowConfig struct {
	AspectRatio string // "16:9" or "9:16"
	MediaType   string // "video" or "image"
	VideoCount  string // "x1", "x2", "x3", "x4"
	Model       string // "veo-3.1-fast" or "veo-3.1-quality"
	SubTab      string // "ingredients" (text2video, single image) or "frames" (start+end frame)
	Duration    string // "5s", "6s", "8s" — thời lượng video
	ImagePath   string // đường dẫn ảnh cho single image / start frame
	EndImage    string // đường dẫn ảnh end frame (cho start+end mode)
}

type FlowGenerator struct {
	browser   *rod.Browser
	outputDir string
	logCb     func(level, msg string)
}

func NewFlowGenerator(browser *rod.Browser, outputDir string, logCb func(level, msg string)) *FlowGenerator {
	return &FlowGenerator{browser: browser, outputDir: outputDir, logCb: logCb}
}

func (fg *FlowGenerator) log(msg string) {
	fg.logLevel("info", msg)
}

func (fg *FlowGenerator) logOK(msg string) {
	fg.logLevel("ok", msg)
}

func (fg *FlowGenerator) logErr(msg string) {
	fg.logLevel("error", msg)
}

func (fg *FlowGenerator) logWarn(msg string) {
	fg.logLevel("warn", msg)
}

func (fg *FlowGenerator) logLevel(level, msg string) {
	fmt.Printf("[Flow][%s] %s\n", level, msg)
	if fg.logCb != nil {
		fg.logCb(level, msg)
	}
}

// btnInfo holds position info for a button
type btnInfo struct {
	X, Y, W, H float64
	Index       int
}

// getConfigPanelButtons gets all visible buttons in config panel area (y 450-670)
// and groups them by row (y coordinate)
func getConfigPanelButtons(page *rod.Page) map[int][]btnInfo {
	rows := map[int][]btnInfo{}
	btns, _ := page.Elements("button")
	for i, btn := range btns {
		box, _ := btn.Shape()
		if box == nil || len(box.Quads) == 0 {
			continue
		}
		y := box.Quads[0][1]
		x := box.Quads[0][0]
		w := box.Quads[0][2] - box.Quads[0][0]
		h := box.Quads[0][5] - box.Quads[0][1]
		if y >= 450 && y <= 670 && w > 20 {
			// Round y to nearest 10 to group into rows
			rowKey := int(y/10) * 10
			rows[rowKey] = append(rows[rowKey], btnInfo{X: x, Y: y, W: w, H: h, Index: i})
		}
	}
	return rows
}

// clickNthButtonInRow clicks the nth button (0-based) in a row sorted by X position
func clickNthButtonInRow(page *rod.Page, row []btnInfo, n int) bool {
	if n >= len(row) {
		return false
	}
	sort.Slice(row, func(i, j int) bool { return row[i].X < row[j].X })
	btns, _ := page.Elements("button")
	if row[n].Index < len(btns) {
		browser.HumanClickElement(page, btns[row[n].Index])
		return true
	}
	return false
}

func (fg *FlowGenerator) GenerateVideo(prompt string, config FlowConfig, taskID int64) (*FlowResult, error) {
	if config.AspectRatio == "" {
		config.AspectRatio = "16:9"
	}
	if config.VideoCount == "" {
		config.VideoCount = "x1"
	}
	if config.Model == "" {
		config.Model = "veo-3.1-fast"
	}

	fg.log("Mở trang Flow...")
	// Dùng stealth page — Google detect bot automation, cần bypass
	page, err := browser.NewStealthPage(fg.browser, "https://labs.google/fx/tools/video-fx")
	if err != nil {
		return nil, fmt.Errorf("không mở được trang Flow: %w", err)
	}
	time.Sleep(4 * time.Second)
	rod.Try(func() { page.MustWaitStable() })

	info, _ := page.Info()
	if info != nil && strings.Contains(info.URL, "accounts.google.com") {
		page.MustClose()
		return nil, fmt.Errorf("chưa đăng nhập Google")
	}
	fg.log("URL: " + info.URL)

	// ═══ 1. Tạo dự án mới ═══
	fg.log("Tạo dự án mới...")
	page.MustEval(`() => {
		const btns = Array.from(document.querySelectorAll('button'));
		for (const b of btns) {
			const r = b.getBoundingClientRect();
			const t = b.textContent;
			if (r.width > 100 && r.height > 80 && r.y > 500 && r.y < 750 && t.includes('add_2')) {
				b.click(); return 'new_project';
			}
		}
		for (const b of btns) {
			const r = b.getBoundingClientRect();
			if (r.width > 80 && r.height > 30 && r.y > 600 && r.y < 750) {
				b.click(); return 'fallback';
			}
		}
		return 'none';
	}`)
	time.Sleep(6 * time.Second)
	rod.Try(func() { page.MustWaitStable() })

	// ═══ 2. Chờ ô prompt sẵn sàng ═══
	fg.log("Tìm ô prompt...")
	var el *rod.Element
	for attempt := 0; attempt < 5; attempt++ {
		var findErr error
		el, findErr = page.Timeout(5 * time.Second).Element("[data-slate-editor='true']")
		if findErr == nil {
			break
		}
		fg.log(fmt.Sprintf("  Retry %d/5...", attempt+1))
		time.Sleep(3 * time.Second)
	}
	if el == nil {
		fg.dumpPage(page, "no_slate")
		page.MustClose()
		return nil, fmt.Errorf("không tìm thấy ô prompt sau 5 lần thử")
	}

	// ═══ 3. Chọn config TRƯỚC khi nhập prompt ═══
	fg.log("Chọn config...")

	// Mở config dropdown — button có aria-haspopup="menu" chứa text "crop_"
	page.MustEval(`() => {
		const btns = document.querySelectorAll('button[aria-haspopup="menu"]');
		for (const b of btns) {
			if (b.textContent.includes('crop_')) { b.click(); return true; }
		}
		// Fallback: button lớn ở bottom bar
		const allBtns = document.querySelectorAll('button');
		for (const b of allBtns) {
			const r = b.getBoundingClientRect();
			if (r.y > 700 && r.width > 60) {
				const t = b.textContent || '';
				if (!t.includes('add_2') && !t.includes('arrow_forward')) {
					b.click(); return true;
				}
			}
		}
		return false;
	}`)
	time.Sleep(2 * time.Second)

	// Chọn Aspect Ratio — dùng role="tab" với data-state
	aspectMap := map[string]string{"16:9": "16:9", "9:16": "9:16", "1:1": "1:1"}
	targetAspect := aspectMap[config.AspectRatio]
	if targetAspect == "" {
		targetAspect = "16:9"
	}
	page.MustEval(fmt.Sprintf(`() => {
		// Tìm tab aspect ratio
		const tabs = document.querySelectorAll('[role="tab"]');
		for (const tab of tabs) {
			const text = tab.textContent.trim();
			if (text.includes('%s') || text.includes('crop_landscape') || text.includes('crop_portrait')) {
				// Match by aspect text
				if (text.includes('%s')) { tab.click(); return true; }
			}
		}
		return false;
	}`, targetAspect, targetAspect))
	time.Sleep(500 * time.Millisecond)

	// Chọn Video Count — dùng role="tab"
	page.MustEval(fmt.Sprintf(`() => {
		const tabs = document.querySelectorAll('[role="tab"]');
		for (const tab of tabs) {
			const text = tab.textContent.trim();
			if (text === '%s' || text === '%s'.replace('x', '')) {
				tab.click(); return true;
			}
		}
		return false;
	}`, config.VideoCount, config.VideoCount))
	time.Sleep(500 * time.Millisecond)

	// Chọn Model — mở sub-dropdown rồi click menuitem
	if config.Model == "veo-3.1-quality" {
		page.MustEval(`() => {
			// Click menuitem chứa "Quality"
			const items = document.querySelectorAll('[role="menuitem"]');
			for (const item of items) {
				if (item.textContent.includes('Quality')) { item.click(); return true; }
			}
			// Fallback: button chứa "Quality"
			const btns = document.querySelectorAll('button');
			for (const b of btns) {
				if (b.textContent.includes('Quality') && b.getBoundingClientRect().width > 50) {
					b.click(); return true;
				}
			}
			return false;
		}`)
	} else {
		page.MustEval(`() => {
			const items = document.querySelectorAll('[role="menuitem"]');
			for (const item of items) {
				if (item.textContent.includes('Fast') && !item.textContent.includes('Lower')) {
					item.click(); return true;
				}
			}
			return false;
		}`)
	}
	time.Sleep(1 * time.Second)

	// Chọn Duration — tìm tab/button chứa "5s", "6s", "8s"
	if config.Duration != "" {
		durationVal := strings.TrimSuffix(config.Duration, "s") // "5", "6", "8"
		page.MustEval(fmt.Sprintf(`() => {
			const tabs = document.querySelectorAll('[role="tab"]');
			for (const tab of tabs) {
				const text = tab.textContent.trim();
				if (text === '%ss' || text === '%s s' || text === '%s') {
					tab.click(); return 'tab';
				}
			}
			const btns = document.querySelectorAll('button');
			for (const b of btns) {
				const text = b.textContent.trim();
				if (text === '%ss' || text === '%s s' || text === '%s') {
					b.click(); return 'btn';
				}
			}
			return 'not_found';
		}`, durationVal, durationVal, durationVal, durationVal, durationVal, durationVal))
		time.Sleep(500 * time.Millisecond)
		fg.log(fmt.Sprintf("Duration: %s ✓", config.Duration))
	}

	// Đóng config panel — Escape
	proto.InputDispatchKeyEvent{Type: proto.InputDispatchKeyEventTypeRawKeyDown, Key: "Escape", Code: "Escape", WindowsVirtualKeyCode: 27}.Call(page)
	proto.InputDispatchKeyEvent{Type: proto.InputDispatchKeyEventTypeKeyUp, Key: "Escape", Code: "Escape", WindowsVirtualKeyCode: 27}.Call(page)
	time.Sleep(500 * time.Millisecond)
	// Click vùng trống
	proto.InputDispatchMouseEvent{Type: proto.InputDispatchMouseEventTypeMousePressed, X: 640, Y: 400, Button: proto.InputMouseButtonLeft, ClickCount: 1}.Call(page)
	proto.InputDispatchMouseEvent{Type: proto.InputDispatchMouseEventTypeMouseReleased, X: 640, Y: 400, Button: proto.InputMouseButtonLeft, ClickCount: 1}.Call(page)
	time.Sleep(500 * time.Millisecond)

	fg.log(fmt.Sprintf("Config: %s | %s | %s | %s ✓", config.AspectRatio, config.VideoCount, config.Model, config.Duration))

	// ═══ 4. Upload ảnh nếu có (Single Image / Start+End Frame) ═══
	if config.ImagePath != "" {
		fg.log("Upload ảnh: " + config.ImagePath)
		absImgPath, _ := filepath.Abs(config.ImagePath)

		// Bước 0: Click tab "Ingredients" / "Image" để hiện vùng upload
		fg.log("Tìm tab Ingredients / Image...")
		page.MustEval(`() => {
			const tabs = document.querySelectorAll('[role="tab"], button');
			for (const tab of tabs) {
				const text = (tab.textContent || '').toLowerCase();
				if (text.includes('ingredient') || text.includes('add_photo') || text.includes('photo_library')) {
					tab.click(); return 'clicked_tab';
				}
			}
			// Fallback: nút upload / add image
			const btns = Array.from(document.querySelectorAll('button'));
			for (const b of btns) {
				const r = b.getBoundingClientRect();
				const t = (b.textContent || '').toLowerCase();
				if (r.width > 30 && r.width < 300 && r.y > 100 && r.y < 600) {
					if (t.includes('upload') || t.includes('add image') || t.includes('add_photo')) {
						b.click(); return 'clicked_upload_btn';
					}
				}
			}
			return 'not_found';
		}`)
		time.Sleep(2 * time.Second)

		// Bước 1: Tìm input[type='file'] — thử nhiều selector
		fileInput, fileErr := page.Timeout(5 * time.Second).Element("input[type='file']")
		if fileErr != nil {
			fileInput, fileErr = page.Timeout(3 * time.Second).Element("input[type='file'][accept='image/*']")
		}
		if fileErr != nil {
			// Click nút upload để trigger file input ẩn
			fg.log("Không thấy file input, thử click nút upload...")
			page.MustEval(`() => {
				const els = Array.from(document.querySelectorAll('button, [role="button"], label'));
				for (const el of els) {
					const r = el.getBoundingClientRect();
					const t = (el.textContent || '').toLowerCase();
					const aria = (el.getAttribute('aria-label') || '').toLowerCase();
					if (r.width > 20 && r.y > 50 && r.y < 650) {
						if (t.includes('upload') || t.includes('add') || t.includes('browse') ||
							aria.includes('upload') || aria.includes('add image') || aria.includes('add photo') ||
							t.includes('file_upload') || t.includes('cloud_upload') || t.includes('add_photo')) {
							el.click(); return 'clicked';
						}
					}
				}
				// Fallback: click drop zone
				const zones = document.querySelectorAll('[class*="drop"], [class*="Drop"], [class*="upload"], [class*="Upload"]');
				if (zones.length > 0) { zones[0].click(); return 'clicked_zone'; }
				return 'not_found';
			}`)
			time.Sleep(2 * time.Second)
			fileInput, fileErr = page.Timeout(5 * time.Second).Element("input[type='file']")
			if fileErr != nil {
				fileInput, fileErr = page.Timeout(3 * time.Second).Element("input[type='file'][accept='image/*']")
			}
		}

		if fileErr == nil {
			if err := fileInput.SetFiles([]string{absImgPath}); err != nil {
				fg.logWarn(fmt.Sprintf("Upload ảnh lỗi: %v", err))
			} else {
				fg.log("Đang upload ảnh lên Google Flow...")
				time.Sleep(5 * time.Second)

				// Bước 2: Chọn ảnh vừa upload từ asset picker
				fg.log("Chọn ảnh vừa upload...")
				selectResult := page.MustEval(`() => {
					// Ảnh trong asset grid
					const imgs = document.querySelectorAll('[class*="asset"] img, [class*="Asset"] img, [class*="grid"] img, [class*="thumbnail"] img');
					if (imgs.length > 0) { imgs[0].click(); return 'clicked_img'; }
					// Div trong asset grid
					const items = document.querySelectorAll('[class*="asset-item"], [class*="AssetItem"], [class*="media-item"]');
					if (items.length > 0) { items[0].click(); return 'clicked_item'; }
					// Ảnh tự chọn sẵn sau upload
					const selected = document.querySelectorAll('[class*="selected"] img, [aria-selected="true"] img, [data-selected] img');
					if (selected.length > 0) { return 'already_selected'; }
					// Clickable element trong vùng asset
					const clickables = document.querySelectorAll('[role="button"], [role="option"], [tabindex="0"]');
					for (const el of clickables) {
						const r = el.getBoundingClientRect();
						if (r.y > 100 && r.y < 600 && r.width > 50 && r.height > 50) {
							el.click(); return 'clicked_clickable';
						}
					}
					return 'not_found';
				}`)
				time.Sleep(2 * time.Second)
				fg.logOK(fmt.Sprintf("Ảnh đã chọn! (%s)", selectResult.Str()))
				fg.dumpPage(page, "after_image_select")
			}
		} else {
			fg.logWarn("Không tìm thấy input[type='file'] sau nhiều lần thử")
			fg.dumpPage(page, "no_file_input")
		}
	}

	// ═══ 5. Nhập prompt SAU config + ảnh ═══
	fg.log("Nhập prompt: " + trunc(prompt, 60))
	// Re-find ô prompt (có thể bị DOM thay đổi sau config)
	el, _ = page.Timeout(5 * time.Second).Element("[data-slate-editor='true']")
	if el == nil {
		fg.dumpPage(page, "no_slate_after_config")
		page.MustClose()
		return nil, fmt.Errorf("không tìm thấy ô prompt sau config")
	}

	browser.HumanClickElement(page, el)
	browser.RandomDelay(400, 700)

	// Ctrl+A xóa text cũ
	proto.InputDispatchKeyEvent{Type: proto.InputDispatchKeyEventTypeRawKeyDown, Key: "a", Code: "KeyA", WindowsVirtualKeyCode: 65, Modifiers: 2}.Call(page)
	proto.InputDispatchKeyEvent{Type: proto.InputDispatchKeyEventTypeKeyUp, Key: "a", Code: "KeyA", WindowsVirtualKeyCode: 65}.Call(page)
	browser.RandomDelay(80, 150)
	proto.InputDispatchKeyEvent{Type: proto.InputDispatchKeyEventTypeRawKeyDown, Key: "Backspace", Code: "Backspace", WindowsVirtualKeyCode: 8}.Call(page)
	proto.InputDispatchKeyEvent{Type: proto.InputDispatchKeyEventTypeKeyUp, Key: "Backspace", Code: "Backspace", WindowsVirtualKeyCode: 8}.Call(page)
	browser.RandomDelay(200, 400)

	// Slate.js KHÔNG dùng keyboard events — phải dùng CDP Input.insertText
	proto.InputInsertText{Text: prompt}.Call(page)
	browser.RandomDelay(300, 600)

	v, _ := page.Eval(`() => document.querySelector('[data-slate-editor]')?.textContent || ''`)
	fg.log("Đã nhập: " + trunc(v.Value.String(), 60))

	// ═══ 5. Inject fetch interceptor ═══
	page.MustEval(`() => {
		window.__captured = [];
		const orig = window.fetch;
		window.fetch = async function(...a) {
			const url = typeof a[0]==='string' ? a[0] : (a[0]?.url||'');
			const opts = a[1]||{};
			let body=''; try{body=opts.body?String(opts.body).substring(0,5000):'';}catch(e){}
			const e={method:opts.method||'GET',url,req:body};
			try{const r=await orig.apply(this,a);const c=r.clone();try{e.res=(await c.text()).substring(0,5000);}catch(x){}e.status=r.status;window.__captured.push(e);return r;}
			catch(x){e.err=x.message;window.__captured.push(e);throw x;}
		};
		return true;
	}`)

	// ═══ 6. Click submit ngay (nút → bên phải nhất ở y > 700) ═══
	fg.log("Bấm nút Tạo (→)...")
	btns, _ := page.Elements("button")
	var submitBtn *rod.Element
	var maxX float64
	for _, btn := range btns {
		box, _ := btn.Shape()
		if box == nil || len(box.Quads) == 0 {
			continue
		}
		y := box.Quads[0][1]
		x := box.Quads[0][0]
		w := box.Quads[0][2] - box.Quads[0][0]
		if y > 700 && w < 60 && w > 15 && x > maxX {
			maxX = x
			submitBtn = btn
		}
	}
	if submitBtn != nil {
		browser.HumanClickElement(page, submitBtn)
		fg.log(fmt.Sprintf("  Clicked submit at x=%.0f", maxX))
	} else {
		fg.logWarn("Không tìm thấy nút submit!")
	}

	time.Sleep(2 * time.Second)
	fg.dumpPage(page, "after_submit")
	fg.log("Đã submit!")

	// ═══ 8. Poll kết quả (với auto-retry khi Failed) ═══
	fg.log("Đợi video (poll 10s, timeout 5 phút, auto-retry 3 lần)...")
	time.Sleep(5 * time.Second)

	result, err := fg.pollForResult(page, 5*time.Minute, 10*time.Second, 3)
	if err != nil {
		fg.dumpCaptured(page)
		fg.dumpPage(page, "poll_fail")
		page.MustClose()
		return nil, err
	}

	// ═══ 9. Download video — mở URL trong tab mới (cần cookies) → lấy redirect URL → HTTP download ═══
	fg.log(fmt.Sprintf("Tải %d video...", len(result.VideoURLs)))
	os.MkdirAll(fg.outputDir, 0755)

	for i, url := range result.VideoURLs {
		fg.log(fmt.Sprintf("URL[%d]: %s", i, url))
		fn := fmt.Sprintf("task_%d_%d.mp4", taskID, i)
		fp, _ := filepath.Abs(filepath.Join(fg.outputDir, fn))

		if strings.HasPrefix(url, "blob:") {
			fg.logWarn("URL là blob — bỏ qua")
			continue
		}

		// Mở URL trong tab mới (browser có cookies) → tự redirect → lấy final URL
		fg.log("Mở tab mới để lấy redirect URL...")
		dlPage, dlErr := fg.browser.Page(proto.TargetCreateTarget{URL: url})
		if dlErr != nil {
			fg.logWarn(fmt.Sprintf("Không mở được tab: %v", dlErr))
			continue
		}

		// Đợi redirect hoàn tất (tối đa 15s)
		time.Sleep(5 * time.Second)
		var finalURL string
		for wait := 0; wait < 3; wait++ {
			dlInfo, _ := dlPage.Info()
			if dlInfo != nil {
				finalURL = dlInfo.URL
				fg.log(fmt.Sprintf("Redirect URL: %s", trunc(finalURL, 100)))
				// Nếu URL đã đổi (không còn là URL gốc) → redirect xong
				if finalURL != url && finalURL != "about:blank" && strings.Contains(finalURL, "storage.googleapis.com") {
					break
				}
			}
			time.Sleep(3 * time.Second)
		}

		// Đóng tab download
		rod.Try(func() { dlPage.MustClose() })

		if finalURL == "" || finalURL == url || finalURL == "about:blank" {
			fg.logWarn("Không lấy được redirect URL")
			continue
		}

		// HTTP download từ signed GCS URL (không cần cookies)
		fg.log("Đang tải từ GCS...")
		resp, httpErr := http.Get(finalURL)
		if httpErr != nil {
			fg.logWarn(fmt.Sprintf("HTTP error: %v", httpErr))
			continue
		}
		defer resp.Body.Close()

		f, fErr := os.Create(fp)
		if fErr != nil {
			fg.logWarn(fmt.Sprintf("Tạo file error: %v", fErr))
			continue
		}
		n, _ := io.Copy(f, resp.Body)
		f.Close()

		if n > 100*1024 {
			result.FilePaths = append(result.FilePaths, fp)
			fg.logOK(fmt.Sprintf("Đã tải: %s (%.1f MB)", fn, float64(n)/(1024*1024)))
		} else {
			fg.logWarn(fmt.Sprintf("File nhỏ: %.1f KB — có thể URL sai", float64(n)/1024))
			// Giữ file để debug
			result.FilePaths = append(result.FilePaths, fp)
		}
	}

	fg.log("Hoàn thành!")
	page.MustClose()
	return result, nil
}

func (fg *FlowGenerator) pollForResult(page *rod.Page, timeout, interval time.Duration, maxRetries int) (*FlowResult, error) {
	deadline := time.Now().Add(timeout)
	attempt := 0
	retryCount := 0
	lastProgress := ""
	sawProgress := false // đã từng thấy progress % → phải đợi hết progress

	for time.Now().Before(deadline) {
		attempt++
		time.Sleep(interval)

		r, _ := page.Eval(`() => {
			const result = { videos: [], progress: '', status: 'unknown', captured: [] };

			// 1. Detect progress % (đang tạo video)
			// Tìm text dạng "39%", "100%" trên trang
			const allText = document.body?.innerText || '';
			const progressMatch = allText.match(/(\d{1,3})%/);
			if (progressMatch) {
				result.progress = progressMatch[1] + '%';
				result.status = 'generating';
			}

			// 2. Detect video elements (video đã tạo xong)
			document.querySelectorAll('video').forEach(v => {
				const src = v.src || v.currentSrc;
				if (src && src.startsWith('http')) result.videos.push(src);
				v.querySelectorAll('source').forEach(s => {
					if (s.src?.startsWith('http')) result.videos.push(s.src);
				});
			});

			// 3. Detect googleusercontent video/image URLs
			document.querySelectorAll('video[src*="googleusercontent"], source[src*="googleusercontent"]').forEach(el => {
				if (el.src?.startsWith('http')) result.videos.push(el.src);
			});

			// 4. Check captured fetch responses cho video URLs + status
			const caps = window.__captured || [];
			caps.forEach(e => {
				if (!e.res) return;
				// Check MEDIA_GENERATION_STATUS_SUCCESSFUL
				if (e.res.includes('MEDIA_GENERATION_STATUS_SUCCESSFUL')) {
					result.status = 'successful';
				}
				try {
					const walk = (o) => {
						if (typeof o === 'string' && o.startsWith('http') && (o.includes('.mp4') || o.includes('video') || o.includes('googleusercontent') || o.includes('storage.googleapis'))) {
							result.captured.push(o);
						}
						if (typeof o === 'object' && o) Object.values(o).forEach(walk);
					};
					walk(JSON.parse(e.res));
				} catch(ex) {}
			});

			// 5. Detect trạng thái lỗi — CHỈ khi KHÔNG có progress
			if (!result.progress) {
				// Tìm card lỗi cụ thể (không phải text chung trên trang)
				const errorCards = document.querySelectorAll('[class*="error"], [class*="Error"], [role="alert"]');
				errorCards.forEach(el => {
					const t = el.textContent || '';
					if (t.includes('Failed') || t.includes('Something went wrong')) {
						result.status = 'failed';
					}
				});
			}

			// 6. Loading indicators
			document.querySelectorAll('[role="progressbar"], [class*="spinner"], [class*="loading"]').forEach(() => {
				if (result.status === 'unknown') result.status = 'loading';
			});

			result.videos = [...new Set(result.videos)];
			result.captured = [...new Set(result.captured)];
			return JSON.stringify(result);
		}`)

		if r == nil {
			continue
		}

		type pollResult struct {
			Videos   []string `json:"videos"`
			Progress string   `json:"progress"`
			Status   string   `json:"status"`
			Captured []string `json:"captured"`
		}
		var d pollResult
		json.Unmarshal([]byte(r.Value.String()), &d)

		// Log progress
		if d.Progress != "" && d.Progress != lastProgress {
			fg.log(fmt.Sprintf("Đang tạo video... %s", d.Progress))
			lastProgress = d.Progress
			sawProgress = true
		} else if d.Progress == "" && attempt%3 == 0 {
			fg.log(fmt.Sprintf("Poll #%d: videos=%d captured=%d status=%s", attempt, len(d.Videos), len(d.Captured), d.Status))
		}

		// Đang tạo (có progress) → chờ tiếp
		if d.Progress != "" && d.Progress != "100%" {
			continue
		}

		// Vừa xong 100% → đợi thêm để video render hoàn tất
		if d.Progress == "100%" && lastProgress != "100%" {
			lastProgress = "100%"
			fg.log("Video 100% — đợi render hoàn tất...")
			time.Sleep(10 * time.Second)
			continue
		}

		// Video tìm thấy trên trang
		if len(d.Videos) > 0 {
			// Nếu đã từng thấy progress và giờ progress mất → video xong
			// Hoặc progress đã 100% → video xong
			if sawProgress && d.Progress == "" {
				fg.log("Progress biến mất + có video → video đã xong!")
				// Đợi thêm 5s cho video load hoàn tất
				time.Sleep(5 * time.Second)
			}
			fg.logOK(fmt.Sprintf("Tìm thấy %d video!", len(d.Videos)))
			return &FlowResult{VideoURLs: d.Videos}, nil
		}

		// Video URL từ captured fetch
		if len(d.Captured) > 0 && d.Progress == "" {
			fg.logOK(fmt.Sprintf("Tìm thấy %d video từ network!", len(d.Captured)))
			return &FlowResult{VideoURLs: d.Captured}, nil
		}

		// Đã từng thấy progress nhưng giờ mất, chưa có video → đợi thêm
		if sawProgress && d.Progress == "" && len(d.Videos) == 0 {
			// Chờ video element xuất hiện
			continue
		}

		// Đang loading → tiếp tục chờ
		if d.Status == "generating" || d.Status == "loading" {
			continue
		}

		// Lỗi từ Google → tìm nút retry trên trang và bấm
		if d.Status == "failed" {
			retryCount++
			if retryCount > maxRetries {
				fg.logWarn(fmt.Sprintf("Đã retry %d lần vẫn thất bại", maxRetries))
				return nil, fmt.Errorf("tạo video thất bại sau %d lần retry", maxRetries)
			}
			fg.logWarn(fmt.Sprintf("Google fail — bấm retry (%d/%d)...", retryCount, maxRetries))

			// Tìm và bấm nút retry trên trang
			page.Eval(`() => {
				// Tìm nút retry/refresh — thường là button nhỏ gần card lỗi
				const btns = Array.from(document.querySelectorAll('button'));
				// Cách 1: button có icon refresh/retry
				for (const b of btns) {
					const t = (b.textContent || '').toLowerCase();
					const r = b.getBoundingClientRect();
					if (r.width > 10 && r.width < 60 && r.height > 10 && r.height < 60 && r.y > 200 && r.y < 600) {
						if (t.includes('refresh') || t.includes('retry') || t.includes('replay') || t.includes('autorenew')) {
							b.click(); return 'retry_icon';
						}
					}
				}
				// Cách 2: button nhỏ đầu tiên gần vùng lỗi
				const smallBtns = btns.filter(b => {
					const r = b.getBoundingClientRect();
					return r.width > 15 && r.width < 50 && r.height > 15 && r.height < 50 && r.y > 200 && r.y < 600;
				}).sort((a, b) => a.getBoundingClientRect().x - b.getBoundingClientRect().x);
				if (smallBtns.length > 0) {
					smallBtns[0].click(); return 'retry_first_btn';
				}
				return 'no_retry_btn';
			}`)

			// Reset progress tracking
			lastProgress = ""
			time.Sleep(5 * time.Second)
			continue
		}
	}
	return nil, fmt.Errorf("timeout — video chưa xong sau %v", timeout)
}

func (fg *FlowGenerator) dumpCaptured(page *rod.Page) {
	r, _ := page.Eval(`() => JSON.stringify(window.__captured||[], null, 2)`)
	if r != nil {
		os.MkdirAll(fg.outputDir, 0755)
		os.WriteFile(filepath.Join(fg.outputDir, "captured_requests.json"), []byte(r.Value.String()), 0644)
	}
}

func (fg *FlowGenerator) dumpPage(page *rod.Page, name string) {
	os.MkdirAll(fg.outputDir, 0755)
	rod.Try(func() {
		data, _ := page.Screenshot(true, &proto.PageCaptureScreenshot{})
		os.WriteFile(filepath.Join(fg.outputDir, name+"_screenshot.png"), data, 0644)
		fg.log("Screenshot: " + name)
	})
}

// downloadFile tải video — dùng browser page để download (có cookies/auth).
// Tạo link download tạm trên trang rồi trigger click.
// (downloadFile removed — download inline trong GenerateVideo dùng page.Eval fetch)

func trunc(s string, max int) string {
	if len(s) <= max {
		return s
	}
	return s[:max] + "..."
}
