package browser

import (
	"encoding/json"
	"fmt"
	"math/rand"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"time"
)

// InitProfile tạo Chrome profile mới giống Chrome thật vừa cài xong.
// Google chặn profile trống hoàn toàn (không có Preferences) vì chỉ automation mới tạo ra.
// Chrome thật luôn có Preferences + Local State ngay lần đầu mở.
// Hàm này tạo đúng các file đó để Google không nghi ngờ.
func InitProfile(profilePath string) error {
	defaultDir := filepath.Join(profilePath, "Default")
	os.MkdirAll(defaultDir, 0755)

	// ═══ 1. Local State — file ở root user-data-dir ═══
	localStatePath := filepath.Join(profilePath, "Local State")
	if _, err := os.Stat(localStatePath); os.IsNotExist(err) {
		localState := buildLocalState()
		data, _ := json.MarshalIndent(localState, "", "  ")
		os.WriteFile(localStatePath, data, 0644)
		fmt.Println("[profile] Created Local State")
	}

	// ═══ 2. Preferences — file quan trọng nhất ═══
	prefsPath := filepath.Join(defaultDir, "Preferences")
	if _, err := os.Stat(prefsPath); os.IsNotExist(err) {
		prefs := buildPreferences()
		data, _ := json.MarshalIndent(prefs, "", "  ")
		os.WriteFile(prefsPath, data, 0644)
		fmt.Println("[profile] Created Preferences")
	}

	// ═══ 3. Secure Preferences ═══
	secPrefsPath := filepath.Join(defaultDir, "Secure Preferences")
	if _, err := os.Stat(secPrefsPath); os.IsNotExist(err) {
		secPrefs := map[string]interface{}{
			"protection": map[string]interface{}{
				"macs": map[string]interface{}{},
			},
		}
		data, _ := json.MarshalIndent(secPrefs, "", "  ")
		os.WriteFile(secPrefsPath, data, 0644)
	}

	// ═══ 4. First Run sentinel — ngăn Chrome hiện welcome page ═══
	firstRunPath := filepath.Join(profilePath, "First Run")
	if _, err := os.Stat(firstRunPath); os.IsNotExist(err) {
		os.WriteFile(firstRunPath, []byte{}, 0644)
	}

	return nil
}

func buildLocalState() map[string]interface{} {
	now := time.Now()
	// Chrome internal time = microseconds since Windows epoch (1601-01-01)
	// Approximation: Unix timestamp * 1000000 + offset
	chromeTime := (now.Unix() + 11644473600) * 1000000

	return map[string]interface{}{
		"browser": map[string]interface{}{
			"enabled_labs_experiments": []interface{}{},
			"has_seen_welcome_page":   true,
		},
		"data_use_measurement": map[string]interface{}{
			"data_used": map[string]interface{}{
				"services":   map[string]interface{}{"background": 0, "foreground": 0},
				"user":       map[string]interface{}{"background": 0, "foreground": 0},
			},
		},
		"intl": map[string]interface{}{
			"app_locale": "vi",
		},
		"profile": map[string]interface{}{
			"created_by_version": detectChromeVersion(),
			"info_cache": map[string]interface{}{
				"Default": map[string]interface{}{
					"active_time":             chromeTime,
					"avatar_icon":             "chrome://theme/IDR_PROFILE_AVATAR_0",
					"background_apps":         false,
					"force_signin_profile_locked": false,
					"gaia_given_name":         "",
					"gaia_id":                 "",
					"gaia_name":               "",
					"hosted_domain":           "",
					"is_consented_primary_account": false,
					"is_ephemeral":            false,
					"is_using_default_avatar": true,
					"is_using_default_name":   true,
					"managed_user_id":         "",
					"metrics_bucket_index":    1,
					"name":                    "Person 1",
					"shortcut_name":           "",
					"user_name":               "",
				},
			},
			"last_active_profiles": []string{"Default"},
			"last_used":            "Default",
			"profiles_created":     1,
			"profiles_order":       []string{"Default"},
		},
		"uninstall_metrics": map[string]interface{}{
			"installation_date2": fmt.Sprintf("%d", now.AddDate(0, -3, 0).Unix()),
		},
		"user_experience_metrics": map[string]interface{}{
			"client_id2":    generateClientID(),
			"low_entropy_source3": rand.Intn(8000),
			"pseudo_low_entropy_source": rand.Intn(8000),
			"stability": map[string]interface{}{
				"exited_cleanly":        true,
				"stats_update_time":     fmt.Sprintf("%d", chromeTime),
				"stats_buildtime":       fmt.Sprintf("%d", now.AddDate(0, 0, -7).Unix()),
				"launch_count":          rand.Intn(50) + 10,
				"page_load_count":       rand.Intn(500) + 50,
				"renderer_launch_count": rand.Intn(200) + 20,
			},
		},
	}
}

func buildPreferences() map[string]interface{} {
	now := time.Now()
	installDateStr := fmt.Sprintf("%d", now.AddDate(0, -3, -rand.Intn(30)).Unix())

	// Timezone và locale thật từ hệ thống
	_, offset := now.Zone()
	timezoneOffsetMinutes := offset / 60

	return map[string]interface{}{
		"autofill": map[string]interface{}{
			"credit_card_enabled": true,
			"profile_enabled":    true,
		},
		"bookmark_bar": map[string]interface{}{
			"show_on_all_tabs": true,
		},
		"browser": map[string]interface{}{
			"check_default_browser":   false,
			"clear_lso_data_enabled":  false,
			"custom_chrome_frame":     false,
			"has_seen_welcome_page":   true,
			"should_reset_check_default_browser": false,
			"show_home_button":        false,
			"window_placement": map[string]interface{}{
				"bottom":    900 + rand.Intn(100),
				"left":      rand.Intn(100),
				"maximized": true,
				"right":     1800 + rand.Intn(120),
				"top":       rand.Intn(50),
				"work_area_bottom": 1040 + rand.Intn(40),
				"work_area_left":   0,
				"work_area_right":  1920,
				"work_area_top":    0,
			},
		},
		"countryid_at_install": 18766, // VN
		"default_search_provider_data": map[string]interface{}{
			"template_url_data": map[string]interface{}{
				"keyword":                "google.com",
				"short_name":             "Google",
				"url":                    "https://www.google.com/search?q={searchTerms}",
			},
		},
		"distribution": map[string]interface{}{
			"import_bookmarks":    false,
			"import_history":      false,
			"import_search_engine": false,
			"make_chrome_default_for_user": false,
			"skip_first_run_ui":   true,
		},
		"download": map[string]interface{}{
			"directory_upgrade":  true,
			"prompt_for_download": false,
		},
		"extensions": map[string]interface{}{
			"alerts": map[string]interface{}{
				"initialized": true,
			},
			"chrome_url_overrides": map[string]interface{}{},
			"last_chrome_version":  detectChromeVersion(),
		},
		"intl": map[string]interface{}{
			"accept_languages":    "vi-VN,vi,en-US,en",
			"selected_languages":  "vi-VN,vi,en-US,en",
		},
		"media": map[string]interface{}{
			"engagement": map[string]interface{}{},
		},
		"net": map[string]interface{}{
			"network_prediction_options": 2,
		},
		"ntp": map[string]interface{}{
			"num_personal_suggestions": 1,
		},
		"plugins": map[string]interface{}{
			"always_open_pdf_externally": false,
		},
		"privacy_sandbox": map[string]interface{}{
			"apis_enabled_v2": false,
		},
		"profile": map[string]interface{}{
			"avatar_index":                  0,
			"content_settings": map[string]interface{}{
				"enable_quiet_permission_ui_enabling_method": map[string]interface{}{
					"notifications": 1,
				},
				"exceptions": map[string]interface{}{},
			},
			"creation_time":                 installDateStr,
			"default_content_setting_values": map[string]interface{}{
				"cookies":         1,
				"images":          1,
				"javascript":      1,
				"notifications":   2,
				"popups":          2,
				"sound":           1,
			},
			"exit_type":                     "Normal",
			"exited_cleanly":                true,
			"name":                          "Person 1",
			"password_manager_enabled":      true,
		},
		"safebrowsing": map[string]interface{}{
			"enabled":  true,
			"enhanced": false,
		},
		"savefile": map[string]interface{}{
			"default_directory": filepath.Join(os.Getenv("USERPROFILE"), "Downloads"),
		},
		"search": map[string]interface{}{
			"suggest_enabled": true,
		},
		"session": map[string]interface{}{
			"restore_on_startup": 1,
		},
		"signin": map[string]interface{}{
			"allowed":                  true,
			"allowed_on_next_startup":  true,
		},
		"spellcheck": map[string]interface{}{
			"dictionaries": []string{"en-US"},
			"use_spelling_auto_correct_enabled": false,
		},
		"translate": map[string]interface{}{
			"enabled": true,
		},
		"translate_blocked_languages": []string{"vi", "en"},
		"webkit": map[string]interface{}{
			"webprefs": map[string]interface{}{
				"default_fixed_font_size": 13,
				"default_font_size":       16,
				"minimum_font_size":       0,
				"minimum_logical_font_size": 6,
			},
		},
		// Timezone — để Google thấy consistent
		"profile.managed_user_id": "",
		"timezone_resolver_update": map[string]interface{}{
			"offset_minutes": timezoneOffsetMinutes,
		},
	}
}

// detectChromeVersion lấy version Chrome thật từ binary.
// Profile phải match version thật — nếu không Google phát hiện inconsistency.
func detectChromeVersion() string {
	chromePath := FindChrome()
	if chromePath == "" {
		return "137.0.7151.41" // fallback
	}
	// Chạy chrome --version
	out, err := exec.Command(chromePath, "--version").Output()
	if err == nil {
		re := regexp.MustCompile(`(\d+\.\d+\.\d+\.\d+)`)
		match := re.FindString(strings.TrimSpace(string(out)))
		if match != "" {
			return match
		}
	}
	// Fallback: lấy từ registry
	return "137.0.7151.41"
}

func generateClientID() string {
	const hex = "0123456789abcdef"
	// Format: xxxxxxxx-xxxx-xxxx-xxxx-xxxxxxxxxxxx
	parts := []int{8, 4, 4, 4, 12}
	result := ""
	for i, length := range parts {
		if i > 0 {
			result += "-"
		}
		for j := 0; j < length; j++ {
			result += string(hex[rand.Intn(16)])
		}
	}
	return result
}
