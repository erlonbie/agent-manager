package termux

import (
	"os"
	"path/filepath"
	"testing"
)

func stubSeams(t *testing.T, osName string, env map[string]string) {
	t.Helper()
	origGOOS, origGetenv, origStat := goos, getenv, stat
	t.Cleanup(func() {
		goos, getenv, stat = origGOOS, origGetenv, origStat
	})
	goos = osName
	getenv = func(key string) string { return env[key] }
}

func TestDetect(t *testing.T) {
	cases := []struct {
		name string
		goos string
		env  map[string]string
		want bool
	}{
		{name: "android goos", goos: "android", want: true},
		{name: "termux version env", goos: "linux", env: map[string]string{"TERMUX_VERSION": "0.118.3"}, want: true},
		{name: "termux prefix env", goos: "linux", env: map[string]string{"PREFIX": "/data/data/com.termux/files/usr"}, want: true},
		{name: "plain linux", goos: "linux", env: map[string]string{"PREFIX": "/usr/local"}, want: false},
		{name: "darwin", goos: "darwin", want: false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			stubSeams(t, tc.goos, tc.env)
			if got := Detect(); got != tc.want {
				t.Fatalf("Detect() = %v, want %v", got, tc.want)
			}
		})
	}
}

func TestTmuxSocketDirUsesPrefixVarRunWhenPresent(t *testing.T) {
	prefix := t.TempDir()
	varRun := filepath.Join(prefix, "var", "run")
	if err := os.MkdirAll(varRun, 0o700); err != nil {
		t.Fatal(err)
	}
	stubSeams(t, "android", map[string]string{"PREFIX": prefix})
	if got := TmuxSocketDir(); got != varRun {
		t.Fatalf("TmuxSocketDir() = %q, want %q", got, varRun)
	}
}

func TestTmuxSocketDirFallsBackToTempDirWithoutVarRun(t *testing.T) {
	stubSeams(t, "android", map[string]string{"PREFIX": filepath.Join(t.TempDir(), "missing")})
	if got, want := TmuxSocketDir(), os.TempDir(); got != want {
		t.Fatalf("TmuxSocketDir() = %q, want %q", got, want)
	}
}

func TestTmuxSocketDirIsEmptyOutsideTermux(t *testing.T) {
	stubSeams(t, "linux", nil)
	if got := TmuxSocketDir(); got != "" {
		t.Fatalf("TmuxSocketDir() = %q, want empty", got)
	}
}
