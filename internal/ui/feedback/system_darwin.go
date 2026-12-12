package feedback

import "golang.org/x/sys/unix"

// osName names macOS and its version, such as "macOS 15.8.3".
func osName() string {
	version, err := unix.Sysctl("kern.osproductversion")
	if err != nil || version == "" {
		return "macOS"
	}
	return "macOS " + version
}
