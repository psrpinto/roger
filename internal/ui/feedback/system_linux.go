package feedback

import "os"

// osName names the Linux distribution, such as "Ubuntu 24.04.1 LTS", from
// os-release (freedesktop.org), in /etc or else /usr/lib.
func osName() string {
	for _, path := range []string{"/etc/os-release", "/usr/lib/os-release"} {
		if b, err := os.ReadFile(path); err == nil {
			return linuxName(string(b))
		}
	}
	return "Linux"
}
