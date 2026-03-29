package generator

import (
	"context"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/go-rod/rod"
	"github.com/go-rod/rod/lib/proto"

	"veo3-manager/internal/browser"
)

const labsImageToVideoURL = "https://labs.google/fx/tools/flow"

// ImageToVideoConfig holds configuration for image-to-video generation.
type ImageToVideoConfig struct {
	Duration     string `json:"duration"`
	AspectRatio  string `json:"aspectRatio"`
	Model        string `json:"model"`
	Resolution   string `json:"resolution"`
	EndImagePath string `json:"endImagePath"`
	Quality     string `json:"quality"`
}

// GenerateImageToVideo uploads an image, submits a prompt, polls, and downloads the result.
func GenerateImageToVideo(
	ctx context.Context,
	bm *browser.BrowserManager,
	imagePath string,
	prompt string,
	config ImageToVideoConfig,
	outputDir string,
	taskID int64,
	progressCb func(string),
) ([]OutputFile, error) {
	if !bm.IsConnected() {
		return nil, fmt.Errorf("browser not connected")
	}

	// Verify image exists
	absImgPath, _ := filepath.Abs(imagePath)
	if _, err := os.Stat(absImgPath); err != nil {
		return nil, fmt.Errorf("image file not found: %s", absImgPath)
	}

	notify := func(msg string) {
		log.Printf("[img2video] %s", msg)
		if progressCb != nil {
			progressCb(msg)
		}
	}

	b := bm.GetBrowser()
	if b == nil {
		return nil, fmt.Errorf("browser not available")
	}

	// ═══ 1. Mở Google Flow ═══
	notify("Mở Google Flow...")
	page, err := browser.NewStealthPage(b, labsImageToVideoURL)
	if err != nil {
		return nil, fmt.Errorf("không mở được Flow: %w", err)
	}
	time.Sleep(4 * time.Second)
	rod.Try(func() { page.MustWaitStable() })

	info, _ := page.Info()
	if info != nil && strings.Contains(info.URL, "accounts.google.com") {
		page.MustClose()
		return nil, fmt.Errorf("chưa đăng nhập Google")
	}

	// ═══ 2. Tạo dự án mới ═══
	notify("Tạo dự án mới...")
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

	// ═══ 3. Mở config panel ═══
	// Helper: click element bằng mouse thật (không dùng JS .click())
	clickBySelector := func(jsCode string, desc string) {
		pos := page.MustEval(jsCode)
		if pos.Get("x").Num() > 0 {
			x := pos.Get("x").Num()
			y := pos.Get("y").Num()
			notify(fmt.Sprintf("  Click %s tại (%d, %d)", desc, int(x), int(y)))
			proto.InputDispatchMouseEvent{Type: proto.InputDispatchMouseEventTypeMousePressed, X: x, Y: y, Button: proto.InputMouseButtonLeft, ClickCount: 1}.Call(page)
			time.Sleep(50 * time.Millisecond)
			proto.InputDispatchMouseEvent{Type: proto.InputDispatchMouseEventTypeMouseReleased, X: x, Y: y, Button: proto.InputMouseButtonLeft, ClickCount: 1}.Call(page)
		} else {
			notify(fmt.Sprintf("  Không tìm thấy %s", desc))
		}
	}

	// ═══ 3. Mở config panel ═══
	notify("Mở config panel...")
	clickBySelector(`() => {
		const btns = Array.from(document.querySelectorAll('button'));
		for (const b of btns) {
			if (b.textContent.includes('crop_') && b.textContent.includes('x')) {
				const r = b.getBoundingClientRect();
				return {x: r.x + r.width/2, y: r.y + r.height/2};
			}
		}
		return {x:0, y:0};
	}`, "config button")
	time.Sleep(2 * time.Second)

	// ═══ 4. Chọn Video tab ═══
	notify("Chọn tab Video...")
	clickBySelector(`() => {
		const tabs = document.querySelectorAll('[role="tab"]');
		for (const tab of tabs) {
			if (tab.textContent.toLowerCase().includes('video')) {
				const r = tab.getBoundingClientRect();
				return {x: r.x + r.width/2, y: r.y + r.height/2};
			}
		}
		return {x:0, y:0};
	}`, "Video tab")
	time.Sleep(1 * time.Second)

	// ═══ 5. Chọn Frames sub-tab ═══
	notify("Chọn sub-tab Frames...")
	clickBySelector(`() => {
		const tabs = document.querySelectorAll('[role="tab"]');
		for (const tab of tabs) {
			if (tab.textContent.toLowerCase().includes('frame')) {
				const r = tab.getBoundingClientRect();
				return {x: r.x + r.width/2, y: r.y + r.height/2};
			}
		}
		return {x:0, y:0};
	}`, "Frames tab")
	time.Sleep(1 * time.Second)

	// ═══ 6. Chọn Aspect Ratio ═══
	aspectRatio := config.AspectRatio
	if aspectRatio == "" {
		aspectRatio = "16:9"
	}
	notify(fmt.Sprintf("Chọn aspect ratio: %s", aspectRatio))
	clickBySelector(fmt.Sprintf(`() => {
		const tabs = document.querySelectorAll('[role="tab"]');
		for (const tab of tabs) {
			if (tab.textContent.includes('%s')) {
				const r = tab.getBoundingClientRect();
				return {x: r.x + r.width/2, y: r.y + r.height/2};
			}
		}
		return {x:0, y:0};
	}`, aspectRatio), aspectRatio)
	time.Sleep(500 * time.Millisecond)

	// ═══ 7. Chọn Video Count ═══
	notify("Chọn x1...")
	clickBySelector(`() => {
		const tabs = document.querySelectorAll('[role="tab"]');
		for (const tab of tabs) {
			if (tab.textContent.trim() === 'x1') {
				const r = tab.getBoundingClientRect();
				return {x: r.x + r.width/2, y: r.y + r.height/2};
			}
		}
		return {x:0, y:0};
	}`, "x1")
	time.Sleep(500 * time.Millisecond)

	// ═══ 8. Chọn Model ═══
	modelKeyword := "Fast"
	if strings.Contains(config.Model, "quality") {
		modelKeyword = "Quality"
	} else if strings.Contains(config.Model, "lp") {
		modelKeyword = "Lower Priority"
	}
	notify(fmt.Sprintf("Chọn model: %s", modelKeyword))
	// Mở model dropdown
	clickBySelector(`() => {
		const btns = Array.from(document.querySelectorAll('button'));
		for (const b of btns) {
			if (b.textContent.includes('arrow_drop_down') && b.textContent.includes('Veo')) {
				const r = b.getBoundingClientRect();
				return {x: r.x + r.width/2, y: r.y + r.height/2};
			}
		}
		return {x:0, y:0};
	}`, "model dropdown")
	time.Sleep(1 * time.Second)
	// Click model option
	clickBySelector(fmt.Sprintf(`() => {
		const items = document.querySelectorAll('[role="menuitem"], [role="option"]');
		for (const item of items) {
			if (item.textContent.includes('%s')) {
				const r = item.getBoundingClientRect();
				return {x: r.x + r.width/2, y: r.y + r.height/2};
			}
		}
		if (items.length > 0) {
			const r = items[0].getBoundingClientRect();
			return {x: r.x + r.width/2, y: r.y + r.height/2};
		}
		return {x:0, y:0};
	}`, modelKeyword), modelKeyword)
	time.Sleep(500 * time.Millisecond)

	// ═══ 9. Đóng config panel — click vùng trống ═══
	notify("Đóng config panel...")
	proto.InputDispatchMouseEvent{Type: proto.InputDispatchMouseEventTypeMousePressed, X: 640, Y: 300, Button: proto.InputMouseButtonLeft, ClickCount: 1}.Call(page)
	proto.InputDispatchMouseEvent{Type: proto.InputDispatchMouseEventTypeMouseReleased, X: 640, Y: 300, Button: proto.InputMouseButtonLeft, ClickCount: 1}.Call(page)
	time.Sleep(1 * time.Second)

	// ═══ 10. Upload ảnh → click Start → chọn ảnh vào Start frame ═══

	// Bước 1: Upload file qua input[type='file']
	notify(fmt.Sprintf("Upload ảnh: %s", filepath.Base(absImgPath)))
	fileInputs, _ := page.Elements("input[type='file']")
	if len(fileInputs) == 0 {
		page.MustClose()
		return nil, fmt.Errorf("không tìm thấy input[type='file']")
	}
	if err := fileInputs[0].SetFiles([]string{absImgPath}); err != nil {
		page.MustClose()
		return nil, fmt.Errorf("không upload được ảnh: %w", err)
	}
	notify("Đợi upload lên Google Flow...")
	time.Sleep(10 * time.Second)

	// Bước 2: Click Start frame
	notify("Click Start frame...")
	startEl, startErr := page.Timeout(5 * time.Second).Element(`[aria-haspopup="dialog"]`)
	if startErr != nil {
		notify("⚠ Không tìm thấy Start element bằng selector, dùng mouse...")
		clickBySelector(`() => {
			const all = document.querySelectorAll('div, button, span');
			for (const el of all) {
				const t = Array.from(el.childNodes).filter(n => n.nodeType === 3).map(n => n.textContent.trim()).join('');
				if (t === 'Start') {
					const r = el.getBoundingClientRect();
					if (r.y > 600) return {x: r.x + r.width/2, y: r.y + r.height/2};
				}
			}
			return {x:0, y:0};
		}`, "Start")
	} else {
		startEl.MustClick()
		notify("Clicked Start ✓")
	}
	time.Sleep(3 * time.Second)

	// Screenshot: dialog mở
	fg2 := &FlowGenerator{browser: b, outputDir: outputDir}
	fg2.dumpPage(page, "start_dialog_open")

	// Bước 3: Đợi ảnh xuất hiện trong dialog
	notify("Đợi ảnh trong dialog...")
	for wait := 0; wait < 15; wait++ {
		time.Sleep(2 * time.Second)
		ready := page.MustEval(`() => {
			const list = document.querySelector('[data-testid="virtuoso-item-list"]');
			if (!list) return false;
			const img = list.querySelector('[data-index] img');
			return img && img.complete && img.naturalWidth > 0;
		}`).Bool()
		if ready {
			notify(fmt.Sprintf("Ảnh xuất hiện trong dialog (%ds) ✓", (wait+1)*2))
			break
		}
		notify(fmt.Sprintf("Đợi... (%ds)", (wait+1)*2))
	}

	// Bước 4: Click ảnh theo tên file (1 click duy nhất)
	imgFileName := filepath.Base(absImgPath)
	notify(fmt.Sprintf("Click ảnh '%s'...", imgFileName))

	// Tìm img có alt text khớp tên file
	imgEl, imgErr := page.Timeout(5 * time.Second).Element(
		fmt.Sprintf(`[data-testid="virtuoso-item-list"] img[alt="%s"]`, imgFileName),
	)
	if imgErr != nil {
		// Fallback: tìm item đầu tiên
		imgEl, imgErr = page.Timeout(3 * time.Second).Element(`[data-testid="virtuoso-item-list"] [data-index="0"] img`)
	}
	if imgErr != nil {
		notify("⚠ Không tìm thấy ảnh trong dialog")
	} else {
		imgEl.MustClick()
		time.Sleep(2 * time.Second)
		notify(fmt.Sprintf("Ảnh '%s' đã chọn vào Start frame ✓", imgFileName))
	}

	// ═══ 11. Upload End frame (nếu có) ═══
	if config.EndImagePath != "" {
		absEndPath, _ := filepath.Abs(config.EndImagePath)
		if _, statErr := os.Stat(absEndPath); statErr == nil {
			notify(fmt.Sprintf("Upload End frame: %s", filepath.Base(absEndPath)))

			// Upload file
			endFileInputs, _ := page.Elements("input[type='file']")
			if len(endFileInputs) > 0 {
				endFileInputs[0].SetFiles([]string{absEndPath})
				time.Sleep(10 * time.Second)
			}

			// Click End frame
			notify("Click End frame...")
			endEl, endErr := page.Timeout(5 * time.Second).Element(`[aria-haspopup="dialog"]`)
			if endErr == nil {
				// Tìm End element (thứ 2)
				allDialogTriggers, _ := page.Elements(`[aria-haspopup="dialog"]`)
				for _, trigger := range allDialogTriggers {
					text, _ := trigger.Text()
					if strings.TrimSpace(text) == "End" {
						endEl = trigger
						break
					}
				}
				endEl.MustClick()
				time.Sleep(3 * time.Second)
			}

			// Đợi ảnh End xuất hiện
			for wait := 0; wait < 15; wait++ {
				time.Sleep(2 * time.Second)
				ready := page.MustEval(`() => {
					const list = document.querySelector('[data-testid="virtuoso-item-list"]');
					if (!list) return false;
					const img = list.querySelector('[data-index] img');
					return img && img.complete && img.naturalWidth > 0;
				}`).Bool()
				if ready {
					notify(fmt.Sprintf("End frame xuất hiện (%ds) ✓", (wait+1)*2))
					break
				}
			}

			// Click ảnh End theo tên file
			endFileName := filepath.Base(absEndPath)
			endImgEl, endImgErr := page.Timeout(5 * time.Second).Element(
				fmt.Sprintf(`[data-testid="virtuoso-item-list"] img[alt="%s"]`, endFileName),
			)
			if endImgErr != nil {
				endImgEl, endImgErr = page.Timeout(3 * time.Second).Element(`[data-testid="virtuoso-item-list"] [data-index="0"] img`)
			}
			if endImgErr == nil {
				endImgEl.MustClick()
				time.Sleep(2 * time.Second)
				notify(fmt.Sprintf("End frame '%s' đã chọn ✓", endFileName))
			}
		}
	}

	// ═══ 12. Nhập prompt ═══
	notify("Nhập prompt...")
	var promptEl *rod.Element
	for attempt := 0; attempt < 5; attempt++ {
		promptEl, err = page.Timeout(5 * time.Second).Element("[data-slate-editor='true']")
		if err == nil {
			break
		}
		time.Sleep(2 * time.Second)
	}
	if promptEl == nil {
		promptEl, err = page.Timeout(5 * time.Second).Element("textarea")
		if err != nil {
			page.MustClose()
			return nil, fmt.Errorf("không tìm thấy ô prompt")
		}
	}
	promptEl.MustClick()
	time.Sleep(300 * time.Millisecond)
	page.MustEval(`() => {
		const el = document.querySelector('[data-slate-editor="true"]');
		if (el) { el.focus(); document.execCommand('selectAll', false, null); }
	}`)
	time.Sleep(200 * time.Millisecond)
	promptEl.MustInput(prompt)
	time.Sleep(500 * time.Millisecond)
	notify(fmt.Sprintf("Prompt: %s ✓", prompt))
	notify("Ảnh + Prompt đã sẵn sàng ✓")

	// ═══ 11. Bấm nút Generate/Create ═══
	notify("Bấm tạo video...")
	page.MustEval(`() => {
		const btns = Array.from(document.querySelectorAll('button'));
		for (const b of btns) {
			const t = (b.textContent || '').toLowerCase();
			const r = b.getBoundingClientRect();
			if ((t.includes('create') || t.includes('generate') || t.includes('arrow_forward')) && r.y > 700) {
				b.click(); return true;
			}
		}
		return false;
	}`)
	time.Sleep(3 * time.Second)

	// ═══ 12. Poll kết quả ═══
	notify("Đang chờ tạo video...")
	fg := NewFlowGenerator(b, outputDir, func(level, msg string) {
		notify(msg)
	})
	result, err := fg.pollAndDownload(page, taskID)
	if err != nil {
		page.MustClose()
		return nil, err
	}

	page.MustClose()

	// Convert to OutputFile format
	var outputs []OutputFile
	for _, fp := range result.FilePaths {
		outputs = append(outputs, OutputFile{
			FilePath:      fp,
			FileType:      "video",
			ThumbnailPath: "",
		})
	}

	notify(fmt.Sprintf("Hoàn thành! %d video", len(outputs)))
	return outputs, nil
}
