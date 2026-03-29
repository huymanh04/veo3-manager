package browser

import (
	"fmt"
	"strings"
	"time"

	"github.com/go-rod/rod"
	"github.com/go-rod/rod/lib/proto"
)

// AutoLogin performs automated Google login.
func (bm *BrowserManager) AutoLogin(email, password string) error {
	b := bm.GetBrowser()
	if b == nil {
		return fmt.Errorf("browser not connected")
	}

	bm.setStatus("connecting")

	// Tạo page mới và navigate tới trang login
	page, err := b.Page(proto.TargetCreateTarget{URL: "about:blank"})
	if err != nil {
		return fmt.Errorf("không tạo được tab: %w", err)
	}
	fmt.Println("[auth] Tab created, navigating to Google login...")

	err = page.Navigate("https://accounts.google.com/signin/v2/identifier?flowName=GlifWebSignIn&flowEntry=ServiceLogin")
	if err != nil {
		return fmt.Errorf("không mở được trang login: %w", err)
	}

	// Đợi load xong
	err = page.WaitLoad()
	if err != nil {
		return fmt.Errorf("page load timeout: %w", err)
	}
	time.Sleep(3 * time.Second)

	// Check đã login chưa
	info, _ := page.Info()
	if info != nil && !strings.Contains(info.URL, "accounts.google.com") {
		bm.setStatus("connected")
		return nil
	}

	// ═══════════ BƯỚC 1: NHẬP EMAIL ═══════════
	fmt.Println("[auth] Đang tìm ô email #identifierId...")

	emailEl, err := page.Timeout(10 * time.Second).Element("#identifierId")
	if err != nil {
		return fmt.Errorf("không tìm thấy ô email: %w", err)
	}
	fmt.Println("[auth] Đã tìm thấy ô email, đang click...")

	err = emailEl.WaitVisible()
	if err != nil {
		return fmt.Errorf("ô email không visible: %w", err)
	}

	err = emailEl.Click(proto.InputMouseButtonLeft, 1)
	if err != nil {
		return fmt.Errorf("không click được ô email: %w", err)
	}
	time.Sleep(500 * time.Millisecond)

	// Gõ email bằng CDP keyboard char events
	fmt.Println("[auth] Đang gõ email...")
	for _, ch := range email {
		err = proto.InputDispatchKeyEvent{
			Type: proto.InputDispatchKeyEventTypeChar,
			Text: string(ch),
		}.Call(page)
		if err != nil {
			return fmt.Errorf("gõ email lỗi: %w", err)
		}
		time.Sleep(50 * time.Millisecond)
	}
	time.Sleep(500 * time.Millisecond)

	// Verify email đã nhập
	val, _ := emailEl.Eval(`() => this.value`)
	fmt.Printf("[auth] Email trong ô: '%s'\n", val.Value.String())

	// Bấm Enter để submit
	fmt.Println("[auth] Bấm Enter...")
	proto.InputDispatchKeyEvent{
		Type:                  proto.InputDispatchKeyEventTypeRawKeyDown,
		Key:                   "Enter",
		Code:                  "Enter",
		WindowsVirtualKeyCode: 13,
		NativeVirtualKeyCode:  13,
	}.Call(page)
	proto.InputDispatchKeyEvent{
		Type:                  proto.InputDispatchKeyEventTypeKeyUp,
		Key:                   "Enter",
		Code:                  "Enter",
		WindowsVirtualKeyCode: 13,
		NativeVirtualKeyCode:  13,
	}.Call(page)

	time.Sleep(4 * time.Second)
	rod.Try(func() { page.MustWaitStable() })
	time.Sleep(1 * time.Second)

	// ═══════════ BƯỚC 2: NHẬP PASSWORD ═══════════
	fmt.Println("[auth] Đang tìm ô password...")

	passEl, err := page.Timeout(10 * time.Second).Element("input[type='password']")
	if err != nil {
		return fmt.Errorf("không tìm thấy ô password: %w", err)
	}
	fmt.Println("[auth] Đã tìm thấy ô password, đang click...")

	err = passEl.WaitVisible()
	if err != nil {
		return fmt.Errorf("ô password không visible: %w", err)
	}

	err = passEl.Click(proto.InputMouseButtonLeft, 1)
	if err != nil {
		return fmt.Errorf("không click được ô password: %w", err)
	}
	time.Sleep(500 * time.Millisecond)

	// Gõ password
	fmt.Println("[auth] Đang gõ password...")
	for _, ch := range password {
		proto.InputDispatchKeyEvent{
			Type: proto.InputDispatchKeyEventTypeChar,
			Text: string(ch),
		}.Call(page)
		time.Sleep(50 * time.Millisecond)
	}
	time.Sleep(500 * time.Millisecond)

	// Bấm Enter
	fmt.Println("[auth] Bấm Enter...")
	proto.InputDispatchKeyEvent{
		Type:                  proto.InputDispatchKeyEventTypeRawKeyDown,
		Key:                   "Enter",
		Code:                  "Enter",
		WindowsVirtualKeyCode: 13,
		NativeVirtualKeyCode:  13,
	}.Call(page)
	proto.InputDispatchKeyEvent{
		Type:                  proto.InputDispatchKeyEventTypeKeyUp,
		Key:                   "Enter",
		Code:                  "Enter",
		WindowsVirtualKeyCode: 13,
		NativeVirtualKeyCode:  13,
	}.Call(page)

	// ═══════════ BƯỚC 3: KẾT QUẢ ═══════════
	time.Sleep(5 * time.Second)
	rod.Try(func() { page.MustWaitStable() })

	info, _ = page.Info()
	fmt.Printf("[auth] URL sau login: %s\n", info.URL)

	if info != nil {
		// Check lỗi
		errText := ""
		rod.Try(func() {
			errEl := page.Timeout(2*time.Second).MustElement("[aria-live='assertive']")
			errText, _ = errEl.Text()
		})
		if errText != "" && len(errText) > 3 {
			return fmt.Errorf("Google: %s", strings.TrimSpace(errText))
		}
		if strings.Contains(info.URL, "challenge") {
			bm.setStatus("connected")
			return fmt.Errorf("cần xác minh 2FA — hoàn tất trong trình duyệt")
		}
	}

	bm.setStatus("connected")
	fmt.Println("[auth] Đăng nhập xong, mở Google Labs...")
	page.Navigate("https://labs.google.com")
	rod.Try(func() { page.MustWaitStable() })
	return nil
}
