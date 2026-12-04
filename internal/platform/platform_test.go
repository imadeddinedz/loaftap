package platform

import (
	"os"
	"path/filepath"
	"testing"
)

func TestFindBrowserHonorsExplicitAndEnv(t *testing.T) {
	tmp := filepath.Join(t.TempDir(), "fake-chrome")
	if err := os.WriteFile(tmp, []byte("#!/bin/sh\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	got, err := FindBrowser(tmp)
	if err != nil || got != tmp {
		t.Fatalf("FindBrowser(%q) = (%q, %v)", tmp, got, err)
	}

	if _, err := FindBrowser("/nonexistent/chrome-binary-999"); err == nil {
		t.Fatal("expected error for invalid explicit browser path")
	}

	t.Setenv("CHROME_PATH", tmp)
	gotEnv, err := FindBrowser("")
	if err != nil || gotEnv != tmp {
		t.Fatalf("FindBrowser env fallback = (%q, %v)", gotEnv, err)
	}
}

func TestHTTPClientConfigured(t *testing.T) {
	c := HTTPClient()
	if c == nil || c.Timeout <= 0 {
		t.Fatalf("expected configured HTTPClient, got %+v", c)
	}
}
