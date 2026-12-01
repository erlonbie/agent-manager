package clipboard

import (
	"errors"
	"os"
	"strings"
	"testing"
)

func TestCopyCommandOnAndroidUsesTermuxClipboardSet(t *testing.T) {
	defer restore()()
	goos = "android"
	getenv = func(string) string { return "" }
	lookPath = func(name string) (string, error) {
		if name == "termux-clipboard-set" {
			return "/data/data/com.termux/files/usr/bin/termux-clipboard-set", nil
		}
		return "", errors.New("not found")
	}
	name, args, ok := copyCommand()
	if !ok || name != "termux-clipboard-set" || len(args) != 0 {
		t.Fatalf("copyCommand() = %q %v %v, want termux-clipboard-set", name, args, ok)
	}
}

func TestCopyCommandOnAndroidFallsBackToOSC52WithoutTermuxAPI(t *testing.T) {
	defer restore()()
	goos = "android"
	getenv = func(string) string { return "" }
	lookPath = func(string) (string, error) { return "", errors.New("not found") }
	if name, _, ok := copyCommand(); ok {
		t.Fatalf("copyCommand() = %q, want no command (OSC 52 fallback)", name)
	}
}

func TestSaveImageOnAndroidRequiresDisplay(t *testing.T) {
	defer restore()()
	goos = "android"
	getenv = func(string) string { return "" }
	if _, err := SaveImage(); err == nil || !strings.Contains(err.Error(), "display server") {
		t.Fatalf("SaveImage() err = %v, want display server hint", err)
	}
}

func TestSaveImageOnAndroidPreservesOperationalErrors(t *testing.T) {
	defer restore()()
	goos = "android"
	getenv = func(key string) string {
		if key == "DISPLAY" {
			return ":0"
		}
		return ""
	}
	lookPath = func(name string) (string, error) {
		if name == "xclip" {
			return "/usr/bin/xclip", nil
		}
		return "", errors.New("not found")
	}
	// Point TMPDIR at a regular file so pastesDir creation fails operationally.
	blocker := t.TempDir() + "/not-a-dir"
	if err := os.WriteFile(blocker, []byte("x"), 0o600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("TMPDIR", blocker)
	_, err := SaveImage()
	if err == nil || errors.Is(err, ErrNoImage) {
		t.Fatalf("SaveImage() err = %v, want operational error rather than ErrNoImage", err)
	}
}
