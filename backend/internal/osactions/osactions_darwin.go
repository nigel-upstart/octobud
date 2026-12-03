//go:build darwin

// Copyright (C) 2025 Austin Beattie
//
// This program is free software: you can redistribute it and/or modify
// it under the terms of the GNU Affero General Public License as
// published by the Free Software Foundation, either version 3 of the
// License, or (at your option) any later version.
//
// This program is distributed in the hope that it will be useful,
// but WITHOUT ANY WARRANTY; without even the implied warranty of
// MERCHANTABILITY or FITNESS FOR A GENERAL PURPOSE.  See the
// GNU Affero General Public License for more details.
//
// You should have received a copy of the GNU Affero General Public License
// along with this program.  If not, see <https://www.gnu.org/licenses/>.

package osactions

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"syscall"

	"github.com/octobud-hq/octobud/backend/internal/version"
)

// appPath is the path to the installed Octobud application on macOS.
const appPath = "/Applications/Octobud.app"

// service is the macOS implementation using AppleScript.
type service struct{}

// NewService creates a new OS actions service for macOS.
func NewService() Service {
	return &service{}
}

// RestartApp quits the current application and launches the installed app.
// The app's startup code will handle checking for existing tabs.
func (s *service) RestartApp(ctx context.Context) error {
	// Simple restart - the app will check for existing tabs on startup
	script := fmt.Sprintf(`tell application "Octobud"
	quit
end tell
delay 1
tell application "%s"
	activate
end tell`, appPath)

	// We intentionally use exec.Command (not CommandContext) because we need the restart
	// process to run independently of any context. Using CommandContext would cause the
	// process to be killed when the context is canceled, which happens when the HTTP
	// request completes. Since this process needs to survive past the HTTP response
	// (it quits and restarts the app), we must not tie it to any context.
	//
	// We wrap the osascript command in a shell that runs it in the background with
	// output redirected, ensuring it's fully detached from the parent process.
	// This way, even if the parent process (this Go binary) is killed by the "quit"
	// command, the osascript process will continue running.
	// Escape the script for shell execution - replace single quotes with a shell-safe escape sequence
	escapedScript := strings.ReplaceAll(script, "'", "'\"'\"'")
	shellCmd := fmt.Sprintf("osascript -e '%s' > /dev/null 2>&1 &", escapedScript)
	//nolint:gosec,noctx
	// G204: shellCmd is constructed from controlled input (hardcoded script template + appPath constant).
	// noctx: We intentionally avoid context here so the restart process isn't canceled.
	cmd := exec.Command("sh", "-c", shellCmd)

	// Create a new process group so the shell (and its children) survive parent termination
	cmd.SysProcAttr = &syscall.SysProcAttr{
		Setpgid: true,
	}

	// Redirect stdin to avoid any potential issues
	cmd.Stdin = nil

	if err := cmd.Start(); err != nil {
		return fmt.Errorf("failed to start restart script: %w", err)
	}

	// Don't wait for completion - let it run in background
	// The script will handle the quit and relaunch independently
	return nil
}

// ActivateBrowserTab attempts to find and activate a browser tab with the given URL.
// If navigateTo is provided and a tab is found, it will navigate that tab to navigateTo.
func (s *service) ActivateBrowserTab(
	ctx context.Context,
	browser string,
	url string,
	navigateTo string,
) (bool, error) {
	switch strings.ToLower(browser) {
	case "safari":
		return s.activateSafariTab(ctx, url, navigateTo)
	case "chrome":
		return s.activateChromeTab(ctx, url, navigateTo)
	default:
		return false, fmt.Errorf("unsupported browser: %s", browser)
	}
}

// activateSafariTab uses AppleScript to find and activate any Safari tab with the URL.
func (s *service) activateSafariTab(
	ctx context.Context,
	url,
	navigateTo string,
) (bool, error) {
	// Escape the URL for AppleScript
	escapedURL := strings.ReplaceAll(url, "\\", "\\\\")
	escapedURL = strings.ReplaceAll(escapedURL, "\"", "\\\"")

	var navigateScript string
	if navigateTo != "" {
		escapedNavigateTo := strings.ReplaceAll(navigateTo, "\\", "\\\\")
		escapedNavigateTo = strings.ReplaceAll(escapedNavigateTo, "\"", "\\\"")
		navigateScript = fmt.Sprintf(`
						set URL of t to "%s"`, escapedNavigateTo)
	} else {
		navigateScript = ""
	}

	// AppleScript to check Safari for existing tabs with URL and activate if found
	script := fmt.Sprintf(`
		tell application "System Events"
			if not (exists process "Safari") then
				return "false"
			end if
		end tell
		
		tell application "Safari"
			activate
			repeat with w in windows
				repeat with t in tabs of w
					if URL of t starts with "%s" then
						set current tab of w to t
						set index of w to 1%s
						return "true"
					end if
				end repeat
			end repeat
		end tell
		return "false"
	`, escapedURL, navigateScript)

	//nolint:gosec // G204: osascript is a standard macOS utility, the script variable is controlled
	cmd := exec.CommandContext(ctx, "osascript", "-e", script)
	output, err := cmd.Output()
	if err != nil {
		return false, fmt.Errorf("safari AppleScript error: %w", err)
	}

	result := strings.TrimSpace(string(output))
	return result == "true", nil
}

// activateChromeTab uses AppleScript to find and activate any Chrome tab with the URL.
func (s *service) activateChromeTab(
	ctx context.Context,
	url,
	navigateTo string,
) (bool, error) {
	// Escape the URL for AppleScript
	escapedURL := strings.ReplaceAll(url, "\\", "\\\\")
	escapedURL = strings.ReplaceAll(escapedURL, "\"", "\\\"")

	var navigateScript string
	if navigateTo != "" {
		escapedNavigateTo := strings.ReplaceAll(navigateTo, "\\", "\\\\")
		escapedNavigateTo = strings.ReplaceAll(escapedNavigateTo, "\"", "\\\"")
		navigateScript = fmt.Sprintf(`
						set URL of t to "%s"`, escapedNavigateTo)
	} else {
		navigateScript = ""
	}

	// AppleScript to check Chrome for existing tabs and activate if found
	// Note: We use a counter for tab index since "get index of t" doesn't work reliably in Chrome
	script := fmt.Sprintf(`
		tell application "System Events"
			if not (exists process "Google Chrome") then
				return "false"
			end if
		end tell
		
		tell application "Google Chrome"
			activate
			repeat with w in windows
				set tabIndex to 1
				repeat with t in tabs of w
					if URL of t starts with "%s" then
						set active tab index of w to tabIndex
						set index of w to 1%s
						return "true"
					end if
					set tabIndex to tabIndex + 1
				end repeat
			end repeat
		end tell
		return "false"
	`, escapedURL, navigateScript)

	//nolint:gosec // G204: osascript is a standard macOS utility, the script variable is controlled
	cmd := exec.CommandContext(ctx, "osascript", "-e", script)
	output, err := cmd.Output()
	if err != nil {
		return false, fmt.Errorf("chrome AppleScript error: %w", err)
	}

	result := strings.TrimSpace(string(output))
	return result == "true", nil
}

// GetInstalledAppVersion reads the running app bundle's installed version.
// Standalone builds must not compare themselves with an unrelated installed app.
func (s *service) GetInstalledAppVersion(ctx context.Context) (string, error) {
	executable, err := os.Executable()
	if err != nil {
		return "", fmt.Errorf("failed to locate running executable: %w", err)
	}
	plistPath := plistForExecutable(executable)
	if plistPath == "" {
		return version.Get(), nil
	}
	//nolint:gosec // G304: path is derived from the running executable, not user input.
	data, err := os.ReadFile(plistPath)
	if err != nil {
		return "", fmt.Errorf("failed to read Info.plist: %w", err)
	}

	// Parse plist XML to extract CFBundleShortVersionString
	version, err := parsePlistVersion(data)
	if err != nil {
		return "", fmt.Errorf("failed to parse plist: %w", err)
	}

	return version, nil
}

// plistForExecutable finds the plist only for a standard .app executable layout.
func plistForExecutable(executable string) string {
	macOSDir := filepath.Dir(executable)
	contentsDir := filepath.Dir(macOSDir)
	bundleDir := filepath.Dir(contentsDir)
	if filepath.Base(macOSDir) != "MacOS" || filepath.Base(contentsDir) != "Contents" ||
		filepath.Ext(bundleDir) != ".app" {
		return ""
	}
	return filepath.Join(contentsDir, "Info.plist")
}

// parsePlistVersion extracts CFBundleShortVersionString from plist XML
func parsePlistVersion(data []byte) (string, error) {
	// Simple regex approach to extract version
	// Pattern: <key>CFBundleShortVersionString</key><string>VERSION</string>
	re := regexp.MustCompile(`<key>CFBundleShortVersionString</key>\s*<string>([^<]+)</string>`)
	matches := re.FindSubmatch(data)
	if len(matches) < 2 {
		return "", fmt.Errorf("version not found in plist")
	}
	return string(matches[1]), nil
}
