package browser

import (
	"fmt"
	"math/rand"
	"time"

	"github.com/go-rod/rod"
	"github.com/go-rod/rod/lib/proto"
)

// WarmupBrowser "làm nóng" browser profile để tăng trust score reCAPTCHA.
// Google đánh giá dựa trên cookie lịch sử, hành vi duyệt web, và thời gian hoạt động.
// Chạy 1 lần khi tạo profile mới, hoặc mỗi phiên làm việc.
func WarmupBrowser(page *rod.Page, logCb func(string)) error {
	log := func(msg string) {
		fmt.Println("[warmup] " + msg)
		if logCb != nil {
			logCb(msg)
		}
	}

	// ═══ 1. Duyệt Google Search — tạo cookie Google tin cậy ═══
	log("Duyệt Google Search...")
	if err := page.Navigate("https://www.google.com"); err != nil {
		return err
	}
	page.MustWaitLoad()
	time.Sleep(2 * time.Second)

	// Gõ tìm kiếm giả — dùng query tự nhiên, KHÔNG liên quan tới AI video
	// (Google correlate search pattern với labs access → detect automation)
	searchQueries := []string{
		"best restaurants near me",
		"weather today",
		"how to cook pasta carbonara",
		"latest tech news 2025",
		"what time is it in new york",
		"javascript array methods",
		"top movies this week",
	}
	query := searchQueries[rand.Intn(len(searchQueries))]
	el, err := page.Timeout(5 * time.Second).Element("textarea[name='q'], input[name='q']")
	if err == nil {
		HumanClickElement(page, el)
		RandomDelay(300, 600)
		HumanType(page, query)
		RandomDelay(500, 1000)
		// Enter
		proto.InputDispatchKeyEvent{Type: proto.InputDispatchKeyEventTypeRawKeyDown, Key: "Enter", Code: "Enter", WindowsVirtualKeyCode: 13}.Call(page)
		proto.InputDispatchKeyEvent{Type: proto.InputDispatchKeyEventTypeKeyUp, Key: "Enter", Code: "Enter", WindowsVirtualKeyCode: 13}.Call(page)
		time.Sleep(3 * time.Second)

		// Scroll kết quả — tăng engagement score
		simulateReading(page)
	}

	// ═══ 2. Duyệt YouTube — cùng hệ Google, tăng cookie trust ═══
	log("Duyệt YouTube...")
	page.Navigate("https://www.youtube.com")
	page.MustWaitLoad()
	time.Sleep(3 * time.Second)
	simulateReading(page)

	// ═══ 3. Duyệt Google Account — xác nhận session ═══
	log("Kiểm tra Google Account...")
	page.Navigate("https://myaccount.google.com")
	page.MustWaitLoad()
	time.Sleep(2 * time.Second)
	simulateReading(page)

	// ═══ 4. Vào Google Labs homepage — warm cookie cho domain labs.google ═══
	log("Duyệt Google Labs...")
	page.Navigate("https://labs.google")
	page.MustWaitLoad()
	time.Sleep(3 * time.Second)
	simulateReading(page)

	// ═══ 5. Vào trang FX tools — load reCAPTCHA script lần đầu ═══
	log("Load trang Video FX lần đầu...")
	page.Navigate("https://labs.google/fx/tools/flow")
	page.MustWaitLoad()
	time.Sleep(4 * time.Second)

	// Scroll và tương tác để reCAPTCHA thu thập behavior data
	simulateHumanBrowsing(page)

	log("Warmup hoàn tất — browser đã được 'làm nóng'")
	return nil
}

// simulateReading giả lập đọc trang: scroll từ từ, di chuột random
func simulateReading(page *rod.Page) {
	// Scroll xuống từ từ
	scrollSteps := 3 + rand.Intn(3)
	for i := 0; i < scrollSteps; i++ {
		scrollY := 150 + rand.Intn(250)
		page.Eval(fmt.Sprintf(`() => window.scrollBy(0, %d)`, scrollY))
		RandomDelay(400, 1200)

		// Di chuột random
		x := 200 + rand.Float64()*800
		y := 200 + rand.Float64()*400
		proto.InputDispatchMouseEvent{
			Type: proto.InputDispatchMouseEventTypeMouseMoved,
			X:    x, Y: y,
		}.Call(page)
		RandomDelay(200, 500)
	}
}

// simulateHumanBrowsing giả lập hành vi duyệt web phức tạp hơn trên trang chính
func simulateHumanBrowsing(page *rod.Page) {
	// 1. Scroll xuống đáy rồi lên lại
	page.Eval(`() => window.scrollTo({top: document.body.scrollHeight, behavior: 'smooth'})`)
	RandomDelay(1500, 2500)
	page.Eval(`() => window.scrollTo({top: 0, behavior: 'smooth'})`)
	RandomDelay(1000, 1500)

	// 2. Di chuột qua nhiều vùng (reCAPTCHA track mouse trajectory)
	points := [][2]float64{
		{300, 200}, {600, 350}, {900, 250}, {500, 500},
		{200, 400}, {700, 300}, {400, 150}, {800, 450},
	}
	for _, p := range points {
		jitterX := (rand.Float64() - 0.5) * 50
		jitterY := (rand.Float64() - 0.5) * 50
		HumanClick(page, p[0]+jitterX, p[1]+jitterY)
		RandomDelay(300, 800)
	}

	// 3. Focus/blur events — giả lập người dùng chuyển tab
	page.Eval(`() => {
		window.dispatchEvent(new Event('blur'));
		setTimeout(() => window.dispatchEvent(new Event('focus')), 500);
	}`)
	RandomDelay(800, 1200)

	// 4. Resize nhẹ (giống người dùng thật điều chỉnh cửa sổ)
	page.Eval(`() => {
		window.dispatchEvent(new Event('resize'));
	}`)
	RandomDelay(300, 500)
}
