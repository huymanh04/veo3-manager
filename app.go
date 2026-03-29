package main

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"veo3-manager/internal/browser"
	"veo3-manager/internal/captcha"
	"veo3-manager/internal/database"
	"veo3-manager/internal/generator"
	projectpkg "veo3-manager/internal/project"
	"veo3-manager/internal/queue"

	"github.com/go-rod/rod"
	"github.com/go-rod/rod/lib/proto"

	"github.com/wailsapp/wails/v2/pkg/runtime"
)

// App struct
type App struct {
	ctx        context.Context
	db         *database.DB
	browser    *browser.BrowserManager
	queue      *queue.Queue
	apiCapture *browser.APICapture
}

// NewApp creates a new App application struct
func NewApp() *App {
	return &App{}
}

// startup is called when the app starts
func (a *App) startup(ctx context.Context) {
	a.ctx = ctx

	// Init database
	exePath, _ := os.Executable()
	dbPath := filepath.Join(filepath.Dir(exePath), "veo3.db")
	// For dev mode, use current dir
	if _, err := os.Stat(dbPath); os.IsNotExist(err) {
		dbPath = "veo3.db"
	}

	db, err := database.NewDB(dbPath)
	if err != nil {
		runtime.LogError(ctx, fmt.Sprintf("Failed to init database: %v", err))
		return
	}
	a.db = db

	// Xóa nhật ký phiên trước — log chỉ lưu trong phiên hiện tại
	a.db.ClearLogs()

	// Init browser manager with callbacks
	chromePath, _ := a.db.GetSetting("chrome_path")
	profilePath, _ := a.db.GetSetting("profile_path")
	cdpPort, _ := a.db.GetSetting("cdp_port")

	// Auto-create default profile path if empty
	if profilePath == "" {
		profilePath = filepath.Join(filepath.Dir(dbPath), "chrome-profile")
		a.db.SetSetting("profile_path", profilePath)
	}
	os.MkdirAll(profilePath, 0755)

	// Auto-detect Chrome if not configured
	if chromePath == "" {
		chromePath = browser.FindChrome()
		if chromePath != "" {
			a.db.SetSetting("chrome_path", chromePath)
		}
	}

	a.browser = browser.NewBrowserManager(chromePath, profilePath, cdpPort, func(status string) {
		runtime.EventsEmit(ctx, "browser:status", map[string]string{"status": status})
	})

	// KHÔNG auto-launch Chrome — user bấm "Kết nối" trong cài đặt
	go func() {
		if false {
		}
	}()

	// Init queue
	outputPath, _ := a.db.GetSetting("output_path")
	if outputPath == "" {
		outputPath = filepath.Join(filepath.Dir(dbPath), "output")
	}
	os.MkdirAll(outputPath, 0755)

	a.queue = queue.NewQueue(a.db, a.browser, outputPath)
	a.queue.SetCallbacks(
		func(taskID int64, status string) {
			runtime.EventsEmit(ctx, "task:update", map[string]interface{}{"taskId": taskID, "status": status})
		},
		func(taskID int64, step string, message string) {
			runtime.EventsEmit(ctx, "task:progress", map[string]interface{}{"taskId": taskID, "step": step, "message": message})
		},
		func(taskID *int64, level string, message string) {
			// Save to DB
			if a.db != nil {
				a.db.AddLog(taskID, level, message)
			}
			runtime.EventsEmit(ctx, "log:update", map[string]interface{}{"taskId": taskID, "level": level, "message": message})
		},
		func(status queue.QueueStatus) {
			runtime.EventsEmit(ctx, "queue:status", map[string]string{"status": string(status)})
		},
	)
}

// shutdown is called when the app exits
func (a *App) shutdown(ctx context.Context) {
	if a.queue != nil {
		a.queue.Stop()
	}
	if a.browser != nil {
		a.browser.Close()
	}
	if a.db != nil {
		a.db.Close()
	}
}

// ═══════════════════════════════════════
// BROWSER
// ═══════════════════════════════════════

func (a *App) FindChrome() string {
	return browser.FindChrome()
}

func (a *App) LaunchBrowser() error {
	chromePath, _ := a.db.GetSetting("chrome_path")
	profilePath, _ := a.db.GetSetting("profile_path")
	cdpPort, _ := a.db.GetSetting("cdp_port")

	a.browser = browser.NewBrowserManager(chromePath, profilePath, cdpPort, func(status string) {
		runtime.EventsEmit(a.ctx, "browser:status", map[string]string{"status": status})
	})
	return a.browser.Launch()
}

func (a *App) DeleteProfile() error {
	// 1. Đóng browser trước (nếu đang chạy)
	if a.browser != nil {
		a.browser.Close()
	}

	// 2. Lấy profile path
	profilePath, _ := a.db.GetSetting("profile_path")
	if profilePath == "" {
		return fmt.Errorf("chưa cấu hình profile path")
	}

	// 3. Xóa toàn bộ folder profile
	if _, err := os.Stat(profilePath); os.IsNotExist(err) {
		return fmt.Errorf("folder profile không tồn tại: %s", profilePath)
	}

	if err := os.RemoveAll(profilePath); err != nil {
		return fmt.Errorf("không xóa được profile: %w", err)
	}

	return nil
}

func (a *App) CloseBrowser() error {
	if a.browser != nil {
		return a.browser.Close()
	}
	return nil
}

// WarmupBrowser "làm nóng" browser để tăng trust score reCAPTCHA.
// Duyệt Google Search, YouTube, Labs trước khi generate — giúp bypass captcha không cần solver.
func (a *App) WarmupBrowser() error {
	if a.browser == nil || !a.browser.IsConnected() {
		return fmt.Errorf("browser chưa kết nối")
	}
	b := a.browser.GetBrowser()
	if b == nil {
		return fmt.Errorf("browser nil")
	}
	page, err := browser.NewStealthPage(b, "")
	if err != nil {
		return fmt.Errorf("không tạo được page: %w", err)
	}
	defer page.MustClose()

	return browser.WarmupBrowser(page, func(msg string) {
		runtime.EventsEmit(a.ctx, "log", map[string]string{"level": "info", "message": "[warmup] " + msg})
	})
}

func (a *App) CheckConnection() string {
	if a.browser != nil && a.browser.IsConnected() {
		return "connected"
	}
	return "disconnected"
}

func (a *App) AutoLogin() error {
	email, _ := a.db.GetSetting("gmail_email")
	password, _ := a.db.GetSetting("gmail_password")
	runtime.LogInfo(a.ctx, fmt.Sprintf("[AutoLogin] email='%s' password_len=%d", email, len(password)))

	if email == "" || password == "" {
		return fmt.Errorf("Vui lòng nhập email và mật khẩu Gmail trước")
	}

	// Tự launch browser nếu chưa kết nối
	if !a.browser.IsConnected() {
		runtime.LogInfo(a.ctx, "[AutoLogin] Browser chưa kết nối, đang launch...")
		if err := a.browser.Launch(); err != nil {
			runtime.LogError(a.ctx, fmt.Sprintf("[AutoLogin] Launch failed: %v", err))
			return fmt.Errorf("Không thể khởi động trình duyệt: %v", err)
		}
		runtime.LogInfo(a.ctx, "[AutoLogin] Browser launched OK")
	} else {
		runtime.LogInfo(a.ctx, "[AutoLogin] Browser đã kết nối sẵn")
	}

	runtime.LogInfo(a.ctx, "[AutoLogin] Bắt đầu đăng nhập...")
	err := a.browser.AutoLogin(email, password)
	if err != nil {
		runtime.LogError(a.ctx, fmt.Sprintf("[AutoLogin] Lỗi: %v", err))
	} else {
		runtime.LogInfo(a.ctx, "[AutoLogin] Thành công!")
	}
	return err
}

// ═══════════════════════════════════════
// TASKS
// ═══════════════════════════════════════

type TaskInput struct {
	Type       string `json:"type"`
	Prompt     string `json:"prompt"`
	Model      string `json:"model"`
	ConfigJSON string `json:"configJson"`
}

func (a *App) CreateTasks(projectID int64, inputs []TaskInput) ([]database.Task, error) {
	var tasks []database.Task
	for _, input := range inputs {
		t, err := a.db.CreateTask(projectID, input.Type, input.Prompt, input.Model, input.ConfigJSON)
		if err != nil {
			return nil, err
		}
		tasks = append(tasks, t)
	}
	return tasks, nil
}

func (a *App) GetTasks(projectID int64, status string, search string, limit int, offset int) ([]database.Task, error) {
	filter := database.TaskFilter{Limit: limit, Offset: offset}
	if projectID > 0 {
		filter.ProjectID = &projectID
	}
	if status != "" {
		filter.Status = &status
	}
	if search != "" {
		filter.Search = &search
	}
	return a.db.GetTasks(filter)
}

func (a *App) GetTask(id int64) (database.Task, error) {
	return a.db.GetTask(id)
}

func (a *App) DeleteTasks(ids []int64) error {
	return a.db.DeleteTasks(ids)
}

func (a *App) RetryTasks(ids []int64) error {
	for _, id := range ids {
		if err := a.db.UpdateTaskStatus(id, "pending"); err != nil {
			return err
		}
	}
	return nil
}

// ═══════════════════════════════════════
// QUEUE
// ═══════════════════════════════════════

func (a *App) StartQueue() error {
	threadsStr, _ := a.db.GetSetting("threads")
	threads, _ := strconv.Atoi(threadsStr)
	if threads < 1 {
		threads = 1
	}
	return a.queue.Start(threads)
}

func (a *App) PauseQueue() error {
	return a.queue.Pause()
}

func (a *App) ResumeQueue() error {
	return a.queue.Resume()
}

func (a *App) StopQueue() error {
	return a.queue.Stop()
}

func (a *App) GetQueueStatus() string {
	return string(a.queue.GetStatus())
}

func (a *App) GetQueueProgress() map[string]int {
	total, completed, failed := a.queue.GetProgress()
	return map[string]int{"total": total, "completed": completed, "failed": failed}
}

// ═══════════════════════════════════════
// SETTINGS
// ═══════════════════════════════════════

func (a *App) GetSettings() (map[string]string, error) {
	if a.db == nil {
		return map[string]string{}, nil
	}
	return a.db.GetAllSettings()
}

func (a *App) SaveSettings(settings map[string]string) error {
	return a.db.SetSettings(settings)
}

func (a *App) GetSetting(key string) string {
	val, _ := a.db.GetSetting(key)
	return val
}

// ═══════════════════════════════════════
// PROJECTS
// ═══════════════════════════════════════

func (a *App) CreateProject(name string, projType string, configJSON string) (database.Project, error) {
	return a.db.CreateProject(name, projType, configJSON)
}

func (a *App) GetProjects() ([]database.Project, error) {
	return a.db.GetProjects()
}

func (a *App) SaveProjectToFile() (string, error) {
	filePath, err := runtime.SaveFileDialog(a.ctx, runtime.SaveDialogOptions{
		Title:           "Lưu Dự Án",
		DefaultFilename: "project.json",
		Filters: []runtime.FileFilter{
			{DisplayName: "JSON Files", Pattern: "*.json"},
		},
	})
	if err != nil || filePath == "" {
		return "", err
	}
	// Get first project or create default
	projects, _ := a.db.GetProjects()
	if len(projects) == 0 {
		return "", fmt.Errorf("no projects to save")
	}
	err = projectpkg.ExportToFile(a.db, projects[0].ID, filePath)
	return filePath, err
}

func (a *App) LoadProjectFromFile() (database.Project, error) {
	filePath, err := runtime.OpenFileDialog(a.ctx, runtime.OpenDialogOptions{
		Title: "Mở Dự Án",
		Filters: []runtime.FileFilter{
			{DisplayName: "JSON Files", Pattern: "*.json"},
		},
	})
	if err != nil || filePath == "" {
		return database.Project{}, err
	}
	proj, err := projectpkg.ImportFromFile(a.db, filePath)
	if err != nil {
		return database.Project{}, err
	}
	return *proj, nil
}

// ═══════════════════════════════════════
// FILES & DIALOGS
// ═══════════════════════════════════════

func (a *App) SelectFolder() (string, error) {
	return runtime.OpenDirectoryDialog(a.ctx, runtime.OpenDialogOptions{
		Title: "Chọn thư mục",
	})
}

func (a *App) SelectFiles(title string) ([]string, error) {
	filePath, err := runtime.OpenFileDialog(a.ctx, runtime.OpenDialogOptions{
		Title: title,
		Filters: []runtime.FileFilter{
			{DisplayName: "Images", Pattern: "*.png;*.jpg;*.jpeg;*.webp"},
		},
	})
	if err != nil || filePath == "" {
		return nil, err
	}
	return []string{filePath}, nil
}

func (a *App) SelectMultipleFiles(title string) ([]string, error) {
	return runtime.OpenMultipleFilesDialog(a.ctx, runtime.OpenDialogOptions{
		Title: title,
		Filters: []runtime.FileFilter{
			{DisplayName: "Images", Pattern: "*.png;*.jpg;*.jpeg;*.webp"},
		},
	})
}

func (a *App) OpenOutputFolder() error {
	outputPath, _ := a.db.GetSetting("output_path")
	if outputPath == "" {
		outputPath = "output"
	}
	runtime.BrowserOpenURL(a.ctx, outputPath)
	return nil
}

// ═══════════════════════════════════════
// DASHBOARD
// ═══════════════════════════════════════

func (a *App) GetDashboardStats() (database.DashboardStats, error) {
	if a.db == nil {
		return database.DashboardStats{}, nil
	}
	return a.db.GetDashboardStats()
}

func (a *App) GetRecentTasks(limit int) ([]database.Task, error) {
	if a.db == nil {
		return []database.Task{}, nil
	}
	return a.db.GetRecentTasks(limit)
}

// ═══════════════════════════════════════
// LOGS
// ═══════════════════════════════════════

func (a *App) GetLogs(limit int) ([]database.LogEntry, error) {
	if a.db == nil {
		return []database.LogEntry{}, nil
	}
	return a.db.GetLogs(nil, limit)
}

func (a *App) ClearLogs() error {
	if a.db == nil {
		return nil
	}
	return a.db.ClearLogs()
}

// ═══════════════════════════════════════
// CAPTCHA
// ═══════════════════════════════════════

func (a *App) CheckCaptchaBalance() (float64, error) {
	service, _ := a.db.GetSetting("captcha_service")
	apiKey, _ := a.db.GetSetting("captcha_api_key")
	if service == "" || apiKey == "" {
		return 0, fmt.Errorf("captcha service not configured")
	}
	solver, err := captcha.NewSolver(service, apiKey)
	if err != nil {
		return 0, err
	}
	return solver.GetBalance(context.Background())
}

func (a *App) SolveCaptchaManually(token string) error {
	// This would be called from the frontend CaptchaModal
	// The token is injected into the active page
	_ = token
	runtime.EventsEmit(a.ctx, "captcha:manual_solved", map[string]string{"token": token})
	return nil
}

// ═══════════════════════════════════════
// API CAPTURE — Bắt API từ Chrome
// ═══════════════════════════════════════

// OpenLabsPage mở Google Labs trong Chrome để user login bằng tay,
// sau đó bắt cookies/tokens cho HTTP client.
func (a *App) OpenLabsPage() error {
	if !a.browser.IsConnected() {
		if err := a.browser.Launch(); err != nil {
			return fmt.Errorf("không thể mở Chrome: %v", err)
		}
	}
	b := a.browser.GetBrowser()
	if b == nil {
		return fmt.Errorf("browser not available")
	}

	// Mở Google Labs
	page, err := b.Page(proto.TargetCreateTarget{URL: "https://labs.google.com"})
	if err != nil {
		return fmt.Errorf("không thể mở tab: %v", err)
	}
	_ = page
	runtime.EventsEmit(a.ctx, "browser:status", map[string]string{"status": "connected"})
	return nil
}

// CaptureAPI bắt cookies + tokens từ trang Google Labs đang mở.
// Gọi SAU KHI user đã login xong trong Chrome.
func (a *App) CaptureAPI() (map[string]interface{}, error) {
	b := a.browser.GetBrowser()
	if b == nil {
		return nil, fmt.Errorf("Chrome chưa mở")
	}

	// Tìm tab Google Labs
	pages, err := b.Pages()
	if err != nil {
		return nil, fmt.Errorf("không lấy được danh sách tab: %v", err)
	}

	var labsPage *rod.Page
	for _, p := range pages {
		info, _ := p.Info()
		if info != nil && (strings.Contains(info.URL, "labs.google.com") || strings.Contains(info.URL, "aisandbox")) {
			labsPage = p
			break
		}
	}
	if labsPage == nil {
		return nil, fmt.Errorf("không tìm thấy tab Google Labs — hãy mở labs.google.com trước")
	}

	// Bắt API
	a.apiCapture = browser.NewAPICapture()
	if err := a.apiCapture.CaptureFromPage(labsPage); err != nil {
		return nil, fmt.Errorf("capture lỗi: %v", err)
	}

	// Lưu cookies vào settings
	cookieStr := a.apiCapture.GetCookieString()
	a.db.SetSetting("api_cookies", cookieStr)

	tokens := a.apiCapture.GetTokens()
	tokensJSON, _ := json.Marshal(tokens)
	a.db.SetSetting("api_tokens", string(tokensJSON))

	runtime.LogInfo(a.ctx, fmt.Sprintf("[CaptureAPI] Cookies: %d chars, Tokens: %d", len(cookieStr), len(tokens)))
	runtime.EventsEmit(a.ctx, "log:update", map[string]interface{}{
		"level":   "ok",
		"message": fmt.Sprintf("Đã bắt %d cookies, %d tokens từ Google Labs", len(a.apiCapture.GetCookies()), len(tokens)),
	})

	return map[string]interface{}{
		"cookies":    len(cookieStr),
		"tokens":     len(tokens),
		"cookieStr":  truncateStr(cookieStr, 100),
		"monitoring": true,
	}, nil
}

// ConnectAndCapture kết nối Chrome → mở Google Flow → capture WebSocket/Network data.
// Gọi từ UI khi user bấm "Kết nối Chrome".
func (a *App) ConnectAndCapture() (map[string]interface{}, error) {
	// 1. Launch Chrome nếu chưa kết nối
	if !a.browser.IsConnected() {
		runtime.LogInfo(a.ctx, "[ConnectAndCapture] Đang mở Chrome...")
		if err := a.browser.Launch(); err != nil {
			return nil, fmt.Errorf("không mở được Chrome: %v", err)
		}
	}

	b := a.browser.GetBrowser()
	if b == nil {
		return nil, fmt.Errorf("browser nil")
	}

	// 2. Mở trang Google Flow
	runtime.LogInfo(a.ctx, "[ConnectAndCapture] Mở Google Flow...")
	page, err := browser.NewCleanPage(b, "https://labs.google/fx/tools/flow")
	if err != nil {
		return nil, fmt.Errorf("không mở được Flow: %v", err)
	}

	// 3. Capture cookies + tokens
	a.apiCapture = browser.NewAPICapture()
	if err := a.apiCapture.CaptureFromPage(page); err != nil {
		runtime.LogWarning(a.ctx, fmt.Sprintf("[ConnectAndCapture] Capture warning: %v", err))
	}

	// 4. Capture WebSocket frames qua CDP
	runtime.LogInfo(a.ctx, "[ConnectAndCapture] Bắt đầu capture WebSocket...")
	wsData := []map[string]string{}

	// Lấy thông tin page
	pageInfo, _ := page.Info()
	pageURL := ""
	if pageInfo != nil {
		pageURL = pageInfo.URL
	}

	// Lấy cookies
	cookieStr := a.apiCapture.GetCookieString()
	tokens := a.apiCapture.GetTokens()
	tokensJSON, _ := json.Marshal(tokens)

	// Lưu vào DB
	a.db.SetSetting("api_cookies", cookieStr)
	a.db.SetSetting("api_tokens", string(tokensJSON))

	// Lấy CDP endpoint info
	cdpURL := ""
	pages, _ := b.Pages()
	if len(pages) > 0 {
		// Browser CDP URL
		cdpPort, _ := a.db.GetSetting("cdp_port")
		if cdpPort == "" {
			cdpPort = "9222"
		}
		cdpURL = fmt.Sprintf("ws://127.0.0.1:%s/devtools/browser/", cdpPort)
	}

	result := map[string]interface{}{
		"status":    "connected",
		"pageURL":   pageURL,
		"cdpURL":    cdpURL,
		"cookies":   len(a.apiCapture.GetCookies()),
		"tokens":    tokens,
		"cookieStr": cookieStr,
		"wsFrames":  wsData,
	}

	runtime.EventsEmit(a.ctx, "browser:status", map[string]string{"status": "connected"})
	runtime.LogInfo(a.ctx, fmt.Sprintf("[ConnectAndCapture] OK: %s, %d cookies", pageURL, len(a.apiCapture.GetCookies())))

	return result, nil
}

// GetCapturedRequests trả về danh sách API requests đã bắt được.
func (a *App) GetCapturedRequests() []browser.CapturedAPI {
	if a.apiCapture == nil {
		return nil
	}
	return a.apiCapture.GetCapturedRequests()
}

// GetWSFrames trả về WebSocket frames đã capture.
func (a *App) GetWSFrames() []browser.WSFrame {
	if a.apiCapture == nil {
		return nil
	}
	return a.apiCapture.GetWSFrames()
}

func truncateStr(s string, max int) string {
	if len(s) <= max {
		return s
	}
	return s[:max] + "..."
}

// ═══════════════════════════════════════
// UTILITY
// ═══════════════════════════════════════

// GenerateVideo tạo video từ prompt bằng Google Labs Flow.
func (a *App) GenerateVideo(prompt string, taskID int64, aspectRatio string, videoCount string, model string, duration string, resolution string, imagePath string) (map[string]interface{}, error) {
	// Tự mở Chrome nếu chưa mở
	if !a.browser.IsConnected() {
		runtime.LogInfo(a.ctx, "[GenerateVideo] Chrome chưa mở, đang tự launch...")
		if err := a.browser.Launch(); err != nil {
			return nil, fmt.Errorf("không mở được Chrome: %v", err)
		}
	}
	b := a.browser.GetBrowser()
	if b == nil {
		return nil, fmt.Errorf("Chrome chưa mở")
	}

	outputPath, _ := a.db.GetSetting("output_path")
	if outputPath == "" {
		outputPath = "output"
	}

	fg := generator.NewFlowGenerator(b, outputPath, func(level, msg string) {
		// Ghi vào DB
		a.db.AddLog(&taskID, level, msg)
		// Gửi event cho frontend
		runtime.EventsEmit(a.ctx, "log:update", map[string]interface{}{
			"taskId":  taskID,
			"level":   level,
			"message": msg,
		})
	})

	if aspectRatio == "" {
		aspectRatio = "16:9"
	}
	if videoCount == "" {
		videoCount = "x1"
	}
	if model == "" {
		model = "veo-3.1-fast"
	}
	if duration == "" {
		duration = "8s"
	}
	if resolution == "" {
		resolution = "720p"
	}
	config := generator.FlowConfig{
		MediaType:   "video",
		AspectRatio: aspectRatio,
		VideoCount:  videoCount,
		Model:       model,
		Duration:    duration,
		Resolution:  resolution,
		SubTab:      "ingredients",
		ImagePath:   imagePath,
	}
	result, err := fg.GenerateVideo(prompt, config, taskID)
	if err != nil {
		a.db.UpdateTaskStatus(taskID, "error")
		runtime.EventsEmit(a.ctx, "task:update", map[string]interface{}{"taskId": taskID, "status": "error"})
		return nil, err
	}

	for _, fp := range result.FilePaths {
		a.db.CreateOutput(taskID, fp, "video", "")
	}
	a.db.UpdateTaskStatus(taskID, "success")
	runtime.EventsEmit(a.ctx, "task:update", map[string]interface{}{"taskId": taskID, "status": "success"})

	return map[string]interface{}{
		"videos": len(result.FilePaths),
		"paths":  result.FilePaths,
	}, nil
}

// GenerateCharacterVideo tạo video với nhiều nhân vật (Video + Ingredients mode).
// imagePaths: danh sách đường dẫn ảnh nhân vật, charNames: tên tương ứng
func (a *App) GenerateCharacterVideo(prompt string, taskID int64, aspectRatio string, videoCount string, model string, imagePaths []string, charNames []string) (map[string]interface{}, error) {
	if !a.browser.IsConnected() {
		if err := a.browser.Launch(); err != nil {
			return nil, fmt.Errorf("không mở được Chrome: %v", err)
		}
	}
	b := a.browser.GetBrowser()
	if b == nil {
		return nil, fmt.Errorf("Chrome chưa mở")
	}

	outputPath, _ := a.db.GetSetting("output_path")
	if outputPath == "" {
		outputPath = "output"
	}

	fg := generator.NewFlowGenerator(b, outputPath, func(level, msg string) {
		a.db.AddLog(&taskID, level, msg)
		runtime.EventsEmit(a.ctx, "log:update", map[string]interface{}{
			"taskId": taskID, "level": level, "message": msg,
		})
	})

	if aspectRatio == "" {
		aspectRatio = "16:9"
	}
	if videoCount == "" {
		videoCount = "x1"
	}
	if model == "" {
		model = "veo-3.1-fast"
	}
	config := generator.FlowConfig{
		MediaType:   "video",
		AspectRatio: aspectRatio,
		VideoCount:  videoCount,
		Model:       model,
		SubTab:      "ingredients",
	}

	// Gọi GenerateVideo với config Ingredients + upload nhiều ảnh
	result, err := fg.GenerateWithCharacters(prompt, config, taskID, imagePaths, charNames)
	if err != nil {
		a.db.UpdateTaskStatus(taskID, "error")
		runtime.EventsEmit(a.ctx, "task:update", map[string]interface{}{"taskId": taskID, "status": "error"})
		return nil, err
	}

	for _, fp := range result.FilePaths {
		a.db.CreateOutput(taskID, fp, "video", "")
	}
	a.db.UpdateTaskStatus(taskID, "success")
	runtime.EventsEmit(a.ctx, "task:update", map[string]interface{}{"taskId": taskID, "status": "success"})

	return map[string]interface{}{
		"videos": len(result.FilePaths),
		"paths":  result.FilePaths,
	}, nil
}

// GenerateImage tạo ảnh từ prompt bằng Google Flow (mode Image).
func (a *App) GenerateImage(prompt string, taskID int64, aspectRatio string, imageCount string, model string, refImagePath string) (map[string]interface{}, error) {
	if !a.browser.IsConnected() {
		if err := a.browser.Launch(); err != nil {
			return nil, fmt.Errorf("không mở được Chrome: %v", err)
		}
	}
	b := a.browser.GetBrowser()
	if b == nil {
		return nil, fmt.Errorf("Chrome chưa mở")
	}

	outputPath, _ := a.db.GetSetting("output_path")
	if outputPath == "" {
		outputPath = "output"
	}

	fg := generator.NewFlowGenerator(b, outputPath, func(level, msg string) {
		a.db.AddLog(&taskID, level, msg)
		runtime.EventsEmit(a.ctx, "log:update", map[string]interface{}{
			"taskId": taskID, "level": level, "message": msg,
		})
	})

	if aspectRatio == "" {
		aspectRatio = "1:1"
	}
	if imageCount == "" {
		imageCount = "x1"
	}
	if model == "" {
		model = "nano-banana-pro"
	}
	config := generator.FlowConfig{
		MediaType:   "image",
		AspectRatio: aspectRatio,
		VideoCount:  imageCount,
		Model:       model,
		SubTab:      "",
		ImagePath:   refImagePath,
	}
	result, err := fg.GenerateVideo(prompt, config, taskID)
	if err != nil {
		a.db.UpdateTaskStatus(taskID, "error")
		runtime.EventsEmit(a.ctx, "task:update", map[string]interface{}{"taskId": taskID, "status": "error"})
		return nil, err
	}

	for _, fp := range result.FilePaths {
		a.db.CreateOutput(taskID, fp, "image", "")
	}
	a.db.UpdateTaskStatus(taskID, "success")
	runtime.EventsEmit(a.ctx, "task:update", map[string]interface{}{"taskId": taskID, "status": "success"})

	return map[string]interface{}{
		"images": len(result.FilePaths),
		"paths":  result.FilePaths,
	}, nil
}

// GenerateImageToVideo tạo video từ ảnh + prompt.
func (a *App) GenerateImageToVideo(imagePath string, prompt string, taskID int64, duration string, aspectRatio string, model string, resolution string, endImagePath string) (map[string]interface{}, error) {
	if !a.browser.IsConnected() {
		if err := a.browser.Launch(); err != nil {
			return nil, fmt.Errorf("không mở được Chrome: %v", err)
		}
	}

	outputPath, _ := a.db.GetSetting("output_path")
	if outputPath == "" {
		outputPath = "output"
	}

	config := generator.ImageToVideoConfig{
		Duration:     duration,
		AspectRatio:  aspectRatio,
		Model:        model,
		EndImagePath: endImagePath,
	}

	outputs, err := generator.GenerateImageToVideo(
		context.Background(),
		a.browser,
		imagePath,
		prompt,
		config,
		outputPath,
		taskID,
		func(msg string) {
			a.db.AddLog(&taskID, "info", msg)
			runtime.EventsEmit(a.ctx, "log:update", map[string]interface{}{
				"taskId": taskID, "level": "info", "message": msg,
			})
		},
	)
	if err != nil {
		a.db.UpdateTaskStatus(taskID, "error")
		return nil, err
	}

	for _, out := range outputs {
		a.db.CreateOutput(taskID, out.FilePath, out.FileType, out.ThumbnailPath)
	}
	a.db.UpdateTaskStatus(taskID, "success")

	return map[string]interface{}{
		"videos":    len(outputs),
		"filePaths": func() []string { var p []string; for _, o := range outputs { p = append(p, o.FilePath) }; return p }(),
	}, nil
}

func (a *App) GetAppInfo() map[string]string {
	chromePath := browser.FindChrome()
	return map[string]string{
		"version":    "0.1.0",
		"chromePath": chromePath,
	}
}

// parseJSON helper for config parsing
func parseJSON(s string) map[string]interface{} {
	var m map[string]interface{}
	json.Unmarshal([]byte(s), &m)
	return m
}
