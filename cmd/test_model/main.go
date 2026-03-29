package main

import (
	"fmt"
	"os"
	"sort"
	"time"

	"github.com/go-rod/rod"
	"github.com/go-rod/rod/lib/launcher"
	"github.com/go-rod/rod/lib/proto"
)

func main() {
	chromePath := `C:\Program Files\Google\Chrome\Application\chrome.exe`
	profilePath := `E:\soucr\Veo3_Jun\veo3-manager\chrome-profile`

	fmt.Println("=== DEBUG: Model dropdown + Config ===")
	controlURL, _ := launcher.New().
		Bin(chromePath).Headless(false).Leakless(false).
		UserDataDir(profilePath).
		Set("remote-debugging-port", "9222").
		Set("disable-blink-features", "AutomationControlled").
		Set("no-first-run", "").Set("no-default-browser-check", "").
		Launch()

	browser := rod.New().ControlURL(controlURL)
	browser.MustConnect()

	page := browser.MustPage("https://labs.google/fx/tools/video-fx")
	page.MustWaitLoad()
	time.Sleep(4 * time.Second)
	rod.Try(func() { page.MustWaitStable() })

	// Tạo dự án
	fmt.Println("1. Tạo dự án...")
	page.MustEval(`() => { for (const b of document.querySelectorAll('button')) { if (b.textContent.includes('add_2')) { const r = b.getBoundingClientRect(); if (r.width > 100 || r.y > 500) { b.click(); return; } } } }`)
	time.Sleep(6 * time.Second)
	rod.Try(func() { page.MustWaitStable() })

	// Nhập prompt
	fmt.Println("2. Nhập prompt...")
	el, _ := page.Element("[data-slate-editor]")
	if el != nil {
		el.MustClick()
		time.Sleep(300 * time.Millisecond)
		proto.InputInsertText{Text: "A sunset over ocean"}.Call(page)
		time.Sleep(500 * time.Millisecond)
	}

	// Click model button ở bottom
	fmt.Println("3. Click model button...")
	btns, _ := page.Elements("button")
	for _, btn := range btns {
		box, _ := btn.Shape()
		if box == nil || len(box.Quads) == 0 { continue }
		y := box.Quads[0][1]
		w := box.Quads[0][2] - box.Quads[0][0]
		text, _ := btn.Text()
		if y > 700 && w > 60 && !contains(text, "add_2") && !contains(text, "arrow_forward") {
			fmt.Printf("  Click: y=%.0f w=%.0f\n", y, w)
			btn.MustClick()
			break
		}
	}
	time.Sleep(3 * time.Second)

	// Chọn Video (button thứ 2 hàng 1)
	fmt.Println("4. Config panel — chọn Video...")
	rows := getRows(page)
	keys := sortedKeys(rows)
	fmt.Printf("  Rows: %v\n", keys)
	if len(keys) >= 5 {
		clickNth(page, rows[keys[0]], 1) // Video
		time.Sleep(1 * time.Second)

		// Re-scan
		rows = getRows(page)
		keys = sortedKeys(rows)
		fmt.Printf("  Rows after Video: %v\n", keys)

		if len(keys) >= 5 {
			clickNth(page, rows[keys[1]], 1) // Ingredients
			time.Sleep(500 * time.Millisecond)

			clickNth(page, rows[keys[2]], 1) // 16:9
			time.Sleep(500 * time.Millisecond)

			clickNth(page, rows[keys[3]], 0) // x1
			time.Sleep(500 * time.Millisecond)

			ss(page, "before_model_dropdown.png")

			// Click model dropdown (row 5)
			fmt.Println("\n5. Click model dropdown...")
			clickNth(page, rows[keys[4]], 0)
			time.Sleep(3 * time.Second)

			ss(page, "after_model_dropdown.png")

			// DUMP TOÀN BỘ PAGE - tìm dropdown items
			fmt.Println("\n6. Full dump tìm dropdown items...")
			r, _ := page.Eval(`() => {
				const items = [];
				const all = document.querySelectorAll('*');
				for (const el of all) {
					const r = el.getBoundingClientRect();
					if (r.width < 30 || r.height < 10 || r.height > 80) continue;
					const t = el.textContent.trim();
					if (t.length < 2 || t.length > 100) continue;
					const tl = t.toLowerCase();
					if (tl.includes('veo') || tl.includes('fast') || tl.includes('quality') || tl.includes('model')) {
						const style = window.getComputedStyle(el);
						items.push({
							text: t,
							tag: el.tagName,
							y: Math.round(r.y),
							x: Math.round(r.x),
							w: Math.round(r.width),
							h: Math.round(r.height),
							z: style.zIndex,
							pos: style.position,
							display: style.display,
							pointer: style.pointerEvents,
							cursor: style.cursor,
							parent: el.parentElement ? el.parentElement.tagName + '.' + (el.parentElement.className||'').toString().substring(0,30) : '',
						});
					}
				}
				// Deduplicate
				const seen = new Set();
				return JSON.stringify(items.filter(i => { const k = i.text + i.y; if (seen.has(k)) return false; seen.add(k); return true; }), null, 2);
			}`)
			fmt.Println(r.Value.String())

			// Cũng tìm bằng outerHTML
			fmt.Println("\n7. Tìm outerHTML của model dropdown...")
			r2, _ := page.Eval(`() => {
				// Tìm button chứa "Veo" hoặc "arrow_drop"
				const btns = document.querySelectorAll('button');
				for (const b of btns) {
					const t = b.textContent;
					if (t.includes('Veo') || t.includes('arrow_drop')) {
						const r = b.getBoundingClientRect();
						if (r.y > 600 && r.y < 700) {
							// Lấy parent container
							let p = b.parentElement;
							for (let i = 0; i < 3 && p; i++) p = p.parentElement;
							return p ? p.outerHTML.substring(0, 2000) : b.outerHTML;
						}
					}
				}
				return 'not found';
			}`)
			fmt.Println(r2.Value.String()[:min(800, len(r2.Value.String()))])
		}
	}

	fmt.Println("\n20s rồi đóng...")
	time.Sleep(20 * time.Second)
	browser.Close()
}

type btnInfo struct { X, Y, W, H float64; Index int }

func getRows(page *rod.Page) map[int][]btnInfo {
	rows := map[int][]btnInfo{}
	btns, _ := page.Elements("button")
	for i, btn := range btns {
		box, _ := btn.Shape()
		if box == nil || len(box.Quads) == 0 { continue }
		y := box.Quads[0][1]; x := box.Quads[0][0]
		w := box.Quads[0][2] - box.Quads[0][0]
		h := box.Quads[0][5] - box.Quads[0][1]
		if y >= 450 && y <= 670 && w > 20 {
			k := int(y/10) * 10
			rows[k] = append(rows[k], btnInfo{x, y, w, h, i})
		}
	}
	return rows
}

func clickNth(page *rod.Page, row []btnInfo, n int) {
	if n >= len(row) { return }
	sort.Slice(row, func(i, j int) bool { return row[i].X < row[j].X })
	btns, _ := page.Elements("button")
	if row[n].Index < len(btns) { btns[row[n].Index].MustClick() }
}

func sortedKeys(m map[int][]btnInfo) []int {
	keys := []int{}
	for k := range m { keys = append(keys, k) }
	sort.Ints(keys)
	return keys
}

func ss(page *rod.Page, name string) {
	rod.Try(func() {
		data, _ := page.Screenshot(true, &proto.PageCaptureScreenshot{})
		os.WriteFile(name, data, 0644)
		fmt.Println("  Screenshot:", name)
	})
}

func contains(s, sub string) bool {
	for i := 0; i <= len(s)-len(sub); i++ { if s[i:i+len(sub)] == sub { return true } }
	return false
}

func min(a, b int) int { if a < b { return a }; return b }
