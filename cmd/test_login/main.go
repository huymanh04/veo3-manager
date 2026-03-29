package main

import (
	"fmt"
	"os"
	"veo3-manager/internal/browser"
	"veo3-manager/internal/database"
)

func main() {
	// Open DB to read saved settings
	db, err := database.NewDB("../../veo3.db")
	if err != nil {
		fmt.Println("DB error:", err)
		os.Exit(1)
	}
	defer db.Close()

	email, _ := db.GetSetting("gmail_email")
	password, _ := db.GetSetting("gmail_password")
	chromePath, _ := db.GetSetting("chrome_path")
	profilePath, _ := db.GetSetting("profile_path")

	fmt.Printf("Chrome: %s\n", chromePath)
	fmt.Printf("Profile: %s\n", profilePath)
	fmt.Printf("Email: %s\n", email)
	fmt.Printf("Password len: %d\n", len(password))

	if email == "" || password == "" {
		fmt.Println("\n=== Email/password chưa được lưu trong DB! ===")
		fmt.Println("Hãy nhập trong app Settings và bấm 'Lưu cấu hình' trước.")
		os.Exit(1)
	}

	if chromePath == "" {
		chromePath = browser.FindChrome()
		fmt.Printf("Auto-detected Chrome: %s\n", chromePath)
	}

	fmt.Println("\n=== Launching browser... ===")
	bm := browser.NewBrowserManager(chromePath, profilePath, "", func(status string) {
		fmt.Printf("[Status] %s\n", status)
	})

	if err := bm.Launch(); err != nil {
		fmt.Println("Launch error:", err)
		os.Exit(1)
	}
	fmt.Println("Browser launched OK")

	fmt.Println("\n=== Starting auto-login... ===")
	if err := bm.AutoLogin(email, password); err != nil {
		fmt.Println("Login error:", err)
	} else {
		fmt.Println("Login completed!")
	}

	fmt.Println("\nPress Enter to close browser...")
	fmt.Scanln()
	bm.Close()
}
