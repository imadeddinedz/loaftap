// Package platform handles cross-OS HTTP defaults, browser discovery, and
// headless Chromium process lifecycle across Linux, macOS, Windows, and Android.
package platform

import (
	"bufio"
	"context"
	"crypto/tls"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"
	"sync"
	"time"
)

var wsListenRe = regexp.MustCompile(`DevTools listening on (ws://[^\s]+)`)

// BrowserProcess manages a spawned headless Chromium/Chrome process and temp profile.
type BrowserProcess struct {
	WSURL        string
	DebugHTTPURL string
	Version      string
	BinaryPath   string
	UserDataDir  string

	cmd       *exec.Cmd
	closeOnce sync.Once
}

// HTTPClient returns a pure-Go HTTP client tuned cleanly for page & source-map fetches.
func HTTPClient() *http.Client {
	return &http.Client{
		Timeout: 20 * time.Second,
		Transport: &http.Transport{
			Proxy: http.ProxyFromEnvironment,
			DialContext: (&net.Dialer{
				Timeout:   8 * time.Second,
				KeepAlive: 15 * time.Second,
			}).DialContext,
			TLSHandshakeTimeout: 8 * time.Second,
			TLSClientConfig:     &tls.Config{MinVersion: tls.VersionTLS12},
			MaxIdleConns:        16,
		},
	}
}

// FindBrowser locates an installed Chromium, Google Chrome, or Edge binary.
func FindBrowser(explicit string) (string, error) {
	if explicit != "" {
		if info, err := os.Stat(explicit); err == nil && !info.IsDir() {
			return explicit, nil
		}
		if lp, err := exec.LookPath(explicit); err == nil {
			return lp, nil
		}
		return "", fmt.Errorf("explicit browser path not found: %s", explicit)
	}

	if envPath := strings.TrimSpace(os.Getenv("CHROME_PATH")); envPath != "" {
		if info, err := os.Stat(envPath); err == nil && !info.IsDir() {
			return envPath, nil
		}
		if lp, err := exec.LookPath(envPath); err == nil {
			return lp, nil
		}
	}

	var candidates []string
	switch runtime.GOOS {
	case "android":
		if home, err := os.UserHomeDir(); err == nil && home != "" {
			candidates = append(candidates,
				filepath.Join(home, "runtime", "bin", "chrome"),
				filepath.Join(home, "usr", "bin", "chromium"),
				filepath.Join(home, "usr", "bin", "chromium-browser"),
			)
		}
		if prefix := strings.TrimSpace(os.Getenv("PREFIX")); prefix != "" {
			candidates = append(candidates,
				filepath.Join(prefix, "bin", "chromium"),
				filepath.Join(prefix, "bin", "chromium-browser"),
			)
		}
		candidates = append(candidates,
			"/data/data/com.termux/files/usr/bin/chromium",
			"/data/data/com.termux/files/usr/bin/chromium-browser",
		)
	case "darwin":
		candidates = []string{
			"/Applications/Google Chrome.app/Contents/MacOS/Google Chrome",
			"/Applications/Chromium.app/Contents/MacOS/Chromium",
			"/Applications/Microsoft Edge.app/Contents/MacOS/Microsoft Edge",
		}
	case "windows":
		candidates = []string{
			filepath.Join(os.Getenv("PROGRAMFILES"), "Google", "Chrome", "Application", "chrome.exe"),
			filepath.Join(os.Getenv("PROGRAMFILES(X86)"), "Google", "Chrome", "Application", "chrome.exe"),
			filepath.Join(os.Getenv("LOCALAPPDATA"), "Google", "Chrome", "Application", "chrome.exe"),
			filepath.Join(os.Getenv("PROGRAMFILES(X86)"), "Microsoft", "Edge", "Application", "msedge.exe"),
		}
	default:
		candidates = []string{
			"/usr/bin/google-chrome",
			"/usr/bin/google-chrome-stable",
			"/usr/bin/chromium",
			"/usr/bin/chromium-browser",
			"/snap/bin/chromium",
		}
	}

	for _, c := range candidates {
		if c == "" {
			continue
		}
		if info, err := os.Stat(c); err == nil && !info.IsDir() {
			return c, nil
		}
	}

	for _, bin := range []string{"google-chrome", "google-chrome-stable", "chromium", "chromium-browser", "chrome", "msedge"} {
		if lp, err := exec.LookPath(bin); err == nil {
			return lp, nil
		}
	}

	return "", errors.New("no Chrome/Chromium binary found (set --browser or CHROME_PATH)")
}

// LaunchBrowser spawns an isolated headless browser with remote debugging enabled.
func LaunchBrowser(ctx context.Context, explicitPath string, width, height int, mobile bool) (*BrowserProcess, error) {
	bin, err := FindBrowser(explicitPath)
	if err != nil {
		return nil, err
	}
	if width <= 0 {
		if mobile {
			width = 390
		} else {
			width = 1280
		}
	}
	if height <= 0 {
		if mobile {
			height = 844
		} else {
			height = 800
		}
	}

	profileDir, err := os.MkdirTemp("", "loaftap-chrome-*")
	if err != nil {
		return nil, fmt.Errorf("create temp profile dir: %w", err)
	}

	args := []string{
		"--headless=new",
		"--remote-debugging-port=0",
		fmt.Sprintf("--user-data-dir=%s", profileDir),
		fmt.Sprintf("--window-size=%d,%d", width, height),
		"--no-first-run",
		"--no-default-browser-check",
		"--disable-background-networking",
		"--disable-background-timer-throttling",
		"--disable-renderer-backgrounding",
		"--disable-backgrounding-occluded-windows",
		"--disable-client-side-phishing-detection",
		"--disable-default-apps",
		"--disable-extensions",
		"--disable-sync",
		"--metrics-recording-only",
		"--mute-audio",
		"--no-sandbox",
		"--disable-gpu",
		"--disable-dev-shm-usage",
		"about:blank",
	}

	cmd := exec.Command(bin, args...)
	stderr, err := cmd.StderrPipe()
	if err != nil {
		_ = os.RemoveAll(profileDir)
		return nil, fmt.Errorf("stderr pipe: %w", err)
	}
	cmd.Stdout = io.Discard

	if err := cmd.Start(); err != nil {
		_ = os.RemoveAll(profileDir)
		return nil, fmt.Errorf("launch browser %s: %w", bin, err)
	}

	bp := &BrowserProcess{
		BinaryPath:  bin,
		UserDataDir: profileDir,
		cmd:         cmd,
	}

	wsCh := make(chan string, 1)
	errTail := make([]string, 0, 8)
	go func() {
		sc := bufio.NewScanner(stderr)
		for sc.Scan() {
			line := sc.Text()
			if m := wsListenRe.FindStringSubmatch(line); len(m) == 2 {
				select {
				case wsCh <- m[1]:
				default:
				}
			}
			if len(errTail) < 8 {
				errTail = append(errTail, line)
			}
		}
	}()

	waitCtx, cancel := context.WithTimeout(ctx, 18*time.Second)
	defer cancel()

	// Poll DevToolsActivePort as backup if wrapper swallowed stderr
	ticker := time.NewTicker(80 * time.Millisecond)
	defer ticker.Stop()

	activePortFile := filepath.Join(profileDir, "DevToolsActivePort")
	var wsURL string
	for wsURL == "" {
		select {
		case wsURL = <-wsCh:
		case <-ticker.C:
			if raw, rerr := os.ReadFile(activePortFile); rerr == nil {
				parts := strings.Split(strings.TrimSpace(string(raw)), "\n")
				if len(parts) >= 2 && parts[0] != "" && parts[1] != "" {
					wsURL = fmt.Sprintf("ws://127.0.0.1:%s%s", strings.TrimSpace(parts[0]), strings.TrimSpace(parts[1]))
				}
			}
		case <-waitCtx.Done():
			_ = bp.Close()
			return nil, fmt.Errorf("timed out waiting for Chromium CDP endpoint (%v): %s", waitCtx.Err(), strings.Join(errTail, " | "))
		}
	}

	bp.WSURL = wsURL
	if idx := strings.Index(wsURL, "/devtools/"); idx > 0 {
		bp.DebugHTTPURL = "http://" + strings.TrimPrefix(wsURL[:idx], "ws://")
	}

	// Best-effort /json/version fetch
	if bp.DebugHTTPURL != "" {
		reqCtx, reqCancel := context.WithTimeout(ctx, 3*time.Second)
		defer reqCancel()
		if req, rerr := http.NewRequestWithContext(reqCtx, http.MethodGet, bp.DebugHTTPURL+"/json/version", nil); rerr == nil {
			if resp, derr := HTTPClient().Do(req); derr == nil {
				defer resp.Body.Close()
				var ver struct {
					Browser string `json:"Browser"`
				}
				if json.NewDecoder(resp.Body).Decode(&ver) == nil {
					bp.Version = ver.Browser
				}
			}
		}
	}

	return bp, nil
}

// Close terminates the Chromium process and cleans up the temporary user-data-dir.
func (b *BrowserProcess) Close() error {
	var retErr error
	b.closeOnce.Do(func() {
		if b.cmd != nil && b.cmd.Process != nil {
			_ = b.cmd.Process.Kill()
			_ = b.cmd.Wait()
		}
		if b.UserDataDir != "" {
			if err := os.RemoveAll(b.UserDataDir); err != nil {
				retErr = err
			}
		}
	})
	return retErr
}
