package browser

import (
	"bufio"
	"encoding/json"
	"fmt"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/go-rod/rod"
	"golang.org/x/sys/windows/registry"
)

// tryGetExistingCDP thử lấy WebSocket URL từ Chrome đang chạy qua HTTP endpoint.
// Chrome với --remote-debugging-port expose /json/version endpoint.
func tryGetExistingCDP(port int) string {
	client := &http.Client{Timeout: 2 * time.Second}
	resp, err := client.Get(fmt.Sprintf("http://127.0.0.1:%d/json/version", port))
	if err != nil {
		return ""
	}
	defer resp.Body.Close()

	var result struct {
		WebSocketDebuggerURL string `json:"webSocketDebuggerUrl"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return ""
	}
	return result.WebSocketDebuggerURL
}

// killChromeOnPort tìm và kill Chrome process đang dùng port CDP.
func killChromeOnPort(port int) {
	// Dùng netstat để tìm PID
	out, err := exec.Command("cmd", "/c", fmt.Sprintf("netstat -ano | findstr :%d | findstr LISTENING", port)).Output()
	if err != nil || len(out) == 0 {
		return
	}
	lines := strings.Split(strings.TrimSpace(string(out)), "\n")
	for _, line := range lines {
		fields := strings.Fields(line)
		if len(fields) >= 5 {
			pid := fields[len(fields)-1]
			fmt.Printf("[browser] Killing process on port %d (PID %s)\n", port, pid)
			exec.Command("taskkill", "/F", "/PID", pid).Run()
		}
	}
}

// FindChrome searches common Windows paths for Chrome and returns the first found.
func FindChrome() string {
	if p := findChromeRegistry(); p != "" {
		return p
	}
	localAppData := os.Getenv("LOCALAPPDATA")
	candidates := []string{
		`C:\Program Files\Google\Chrome\Application\chrome.exe`,
		`C:\Program Files (x86)\Google\Chrome\Application\chrome.exe`,
		filepath.Join(localAppData, `Google\Chrome\Application\chrome.exe`),
	}
	for _, p := range candidates {
		if _, err := os.Stat(p); err == nil {
			return p
		}
	}
	return ""
}

func findChromeRegistry() string {
	k, err := registry.OpenKey(registry.LOCAL_MACHINE,
		`SOFTWARE\Microsoft\Windows\CurrentVersion\App Paths\chrome.exe`,
		registry.QUERY_VALUE)
	if err != nil {
		return ""
	}
	defer k.Close()
	val, _, err := k.GetStringValue("")
	if err != nil {
		return ""
	}
	if _, err := os.Stat(val); err == nil {
		return val
	}
	return ""
}

// BrowserManager manages a Chrome instance via go-rod.
type BrowserManager struct {
	browser     *rod.Browser
	chromePath  string
	profilePath string
	cdpPort     string
	status      string
	statusCb    func(status string)
	mu          sync.Mutex
}

// NewBrowserManager creates a new BrowserManager.
func NewBrowserManager(chromePath, profilePath, cdpPort string, statusCb func(string)) *BrowserManager {
	return &BrowserManager{
		chromePath:  chromePath,
		profilePath: profilePath,
		cdpPort:     cdpPort,
		status:      "disconnected",
		statusCb:    statusCb,
	}
}

func (bm *BrowserManager) setStatus(s string) {
	bm.status = s
	if bm.statusCb != nil {
		bm.statusCb(s)
	}
}

// findFreePort tìm port trống cho CDP.
func findFreePort() (int, error) {
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return 0, err
	}
	defer l.Close()
	return l.Addr().(*net.TCPAddr).Port, nil
}

// Launch starts Chrome với anti-detect profile chuẩn.
//
// Cách hoạt động:
//  1. Tạo profile mới giống Chrome thật (Preferences, Local State đầy đủ) qua InitProfile
//  2. Launch Chrome bằng exec.Command — CHỈ 3 flag: debug port, user-data-dir, profile-directory
//  3. Connect rod qua CDP
//  4. KHÔNG thêm bất kỳ flag automation nào (disable-blink-features, no-first-run...)
//
// Hỗ trợ đa luồng: mỗi instance dùng profile riêng.
func (bm *BrowserManager) Launch() error {
	bm.mu.Lock()
	defer bm.mu.Unlock()

	bm.setStatus("connecting")

	chromePath := bm.chromePath
	if chromePath == "" {
		chromePath = FindChrome()
	}
	if chromePath == "" {
		bm.setStatus("disconnected")
		return fmt.Errorf("không tìm thấy Chrome")
	}

	profilePath := bm.profilePath
	if profilePath == "" {
		profilePath = "./chrome-profile"
		bm.profilePath = profilePath
	}
	absProfile, err := filepath.Abs(profilePath)
	if err == nil {
		profilePath = absProfile
	}
	os.MkdirAll(profilePath, 0755)

	// ═══ Tạo profile chuẩn anti-detect nếu chưa có ═══
	prefsFile := filepath.Join(profilePath, "Default", "Preferences")
	if _, err := os.Stat(prefsFile); os.IsNotExist(err) {
		fmt.Println("[browser] Tạo anti-detect profile...")
		if err := InitProfile(profilePath); err != nil {
			fmt.Printf("[browser] InitProfile warning: %v\n", err)
		}
	}

	// ═══ Port CDP ═══
	port := 0
	if bm.cdpPort != "" {
		port, _ = strconv.Atoi(bm.cdpPort)
	}
	if port == 0 {
		p, err := findFreePort()
		if err != nil {
			bm.setStatus("disconnected")
			return fmt.Errorf("không tìm được port trống: %w", err)
		}
		port = p
	}

	// ═══ Thử connect vào Chrome đang chạy trước ═══
	// Nếu Chrome đã chạy với cùng profile, instance mới sẽ không tạo CDP mới.
	// Thử connect trực tiếp qua HTTP endpoint trước.
	if existingWS := tryGetExistingCDP(port); existingWS != "" {
		fmt.Printf("[browser] Tìm thấy Chrome đang chạy trên port %d, reconnect...\n", port)
		browser := rod.New().ControlURL(existingWS)
		if err := browser.Connect(); err == nil {
			bm.browser = browser
			bm.setStatus("connected")
			fmt.Printf("[browser] Reconnected: %s\n", existingWS)
			return nil
		}
		fmt.Println("[browser] Reconnect thất bại, kill Chrome cũ và launch mới...")
	}

	// ═══ Kill Chrome cũ dùng cùng profile (nếu có) ═══
	killChromeOnPort(port)
	time.Sleep(1 * time.Second)

	// ═══ Launch Chrome — flag tối thiểu, KHÔNG dùng flag automation nào ═══
	// QUAN TRỌNG: --disable-blink-features=AutomationControlled là flag nổi tiếng
	// mà Google detect được. Thay vào đó dùng CDP command sau khi connect.
	args := []string{
		fmt.Sprintf("--remote-debugging-port=%d", port),
		fmt.Sprintf("--user-data-dir=%s", profilePath),
		"--profile-directory=Default",
	}

	fmt.Printf("[browser] Chrome: %s\n", chromePath)
	fmt.Printf("[browser] Profile: %s\n", profilePath)
	fmt.Printf("[browser] CDP port: %d\n", port)

	cmd := exec.Command(chromePath, args...)
	stderr, err := cmd.StderrPipe()
	if err != nil {
		bm.setStatus("disconnected")
		return fmt.Errorf("stderr pipe: %w", err)
	}

	if err := cmd.Start(); err != nil {
		bm.setStatus("disconnected")
		return fmt.Errorf("không launch được Chrome: %w", err)
	}

	// Đọc CDP WebSocket URL từ stderr
	wsURL := ""
	scanner := bufio.NewScanner(stderr)
	deadline := time.After(15 * time.Second)
	done := make(chan struct{})
	go func() {
		for scanner.Scan() {
			line := scanner.Text()
			if strings.Contains(line, "DevTools listening on") {
				wsURL = strings.TrimPrefix(line, "DevTools listening on ")
				wsURL = strings.TrimSpace(wsURL)
				close(done)
				return
			}
		}
		close(done)
	}()

	select {
	case <-done:
	case <-deadline:
		// Stderr timeout — thử lấy WS URL qua HTTP fallback
		fmt.Println("[browser] Stderr timeout, thử HTTP fallback...")
		wsURL = tryGetExistingCDP(port)
		if wsURL == "" {
			cmd.Process.Kill()
			bm.setStatus("disconnected")
			return fmt.Errorf("timeout chờ Chrome CDP — hãy tắt Chrome đang mở rồi thử lại")
		}
	}

	if wsURL == "" {
		cmd.Process.Kill()
		bm.setStatus("disconnected")
		return fmt.Errorf("không đọc được CDP URL")
	}

	fmt.Printf("[browser] Connected: %s\n", wsURL)

	browser := rod.New().ControlURL(wsURL)
	if err := browser.Connect(); err != nil {
		cmd.Process.Kill()
		bm.setStatus("disconnected")
		return fmt.Errorf("không connect được rod: %w", err)
	}

	// ═══ Remove cdc_ variables & disable webdriver via CDP ═══
	// go-rod inject "cdc_" prefixed vars vào mọi page — Google detect pattern này
	// Dùng Page.addScriptToEvaluateOnNewDocument để xóa trước mọi script
	pages, _ := browser.Pages()
	for _, p := range pages {
		p.EvalOnNewDocument(`() => {
			// Xóa cdc_ variables (go-rod inject)
			for (const key of Object.keys(document)) {
				if (key.startsWith('cdc_') || key.startsWith('$cdc_')) {
					delete document[key];
				}
			}
			// Đảm bảo webdriver = undefined
			Object.defineProperty(navigator, 'webdriver', { get: () => undefined });
			delete Object.getPrototypeOf(navigator).webdriver;
		}`)
	}

	bm.browser = browser
	bm.setStatus("connected")
	return nil
}

// Close shuts down the browser.
func (bm *BrowserManager) Close() error {
	bm.mu.Lock()
	defer bm.mu.Unlock()

	if bm.browser != nil {
		err := bm.browser.Close()
		bm.browser = nil
		bm.setStatus("disconnected")
		return err
	}
	return nil
}

// Reconnect closes the browser and re-launches it.
func (bm *BrowserManager) Reconnect() error {
	if err := bm.Close(); err != nil {
		return fmt.Errorf("failed to close browser for reconnect: %w", err)
	}
	return bm.Launch()
}

// GetBrowser returns the underlying rod.Browser.
func (bm *BrowserManager) GetBrowser() *rod.Browser {
	bm.mu.Lock()
	defer bm.mu.Unlock()
	return bm.browser
}

// GetStatus returns the current connection status.
func (bm *BrowserManager) GetStatus() string {
	bm.mu.Lock()
	defer bm.mu.Unlock()
	return bm.status
}

// IsConnected returns true if the browser is connected.
func (bm *BrowserManager) IsConnected() bool {
	bm.mu.Lock()
	defer bm.mu.Unlock()
	return bm.status == "connected"
}

// NewStealthPage creates a new page with anti-detect and navigates to the URL.
// Dùng antiDetectFull thay vì go-rod/stealth (đã bị Google fingerprint).
func (bm *BrowserManager) NewStealthPage(url string) (*rod.Page, error) {
	bm.mu.Lock()
	b := bm.browser
	bm.mu.Unlock()

	if b == nil {
		return nil, fmt.Errorf("browser not connected")
	}

	return NewStealthPage(b, url)
}
