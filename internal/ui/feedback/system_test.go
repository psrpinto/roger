package feedback

import (
	"runtime"
	"strings"
	"testing"
)

func TestWindowsName(t *testing.T) {
	for _, c := range []struct {
		major, minor, build uint32
		want                string
	}{
		{10, 0, 26100, "Windows 11 build 26100"},
		{10, 0, 22000, "Windows 11 build 22000"},
		{10, 0, 19045, "Windows 10 build 19045"},
		{6, 3, 9600, "Windows 6.3 build 9600"},
	} {
		if got := windowsName(c.major, c.minor, c.build); got != c.want {
			t.Errorf("windowsName(%d, %d, %d) = %q, want %q", c.major, c.minor, c.build, got, c.want)
		}
	}
}

func TestLinuxName(t *testing.T) {
	for osRelease, want := range map[string]string{
		"NAME=\"Ubuntu\"\nVERSION_ID=\"24.04\"\nPRETTY_NAME=\"Ubuntu 24.04.1 LTS\"\n": "Ubuntu 24.04.1 LTS",
		"NAME='Arch Linux'\nVERSION_ID=rolling\n":                                     "Arch Linux rolling",
		"NAME=Alpine\n": "Alpine",
		"":              "Linux",
	} {
		if got := linuxName(osRelease); got != want {
			t.Errorf("linuxName(%q) = %q, want %q", osRelease, got, want)
		}
	}
}

// The system says which one it is, and its architecture.
func TestSystem(t *testing.T) {
	got := system("arm64")
	prefix := map[string]string{"darwin": "macOS ", "windows": "Windows "}[runtime.GOOS]
	if !strings.HasPrefix(got, prefix) || !strings.HasSuffix(got, " (arm64)") {
		t.Errorf("system = %q, want %q… (arm64)", got, prefix)
	}
	t.Log(got)
}
