package feedback

import (
	"bufio"
	"fmt"
	"strings"
)

// system names the system the app runs on, with its version where it can be
// read, and the architecture goarch, such as "macOS 15.8.3 (arm64)".
func system(goarch string) string {
	return osName() + " (" + goarch + ")"
}

// windowsName names the Windows whose version is major.minor, and its build:
// Windows 11 still says it's 10.0, from build 22000 on.
func windowsName(major, minor, build uint32) string {
	name := fmt.Sprintf("Windows %d.%d", major, minor)
	switch {
	case major == 10 && minor == 0 && build >= 22000:
		name = "Windows 11"
	case major == 10 && minor == 0:
		name = "Windows 10"
	}
	return fmt.Sprintf("%s build %d", name, build)
}

// linuxName names the distribution an os-release file describes, by its
// PRETTY_NAME, else its NAME and VERSION_ID, else "Linux".
func linuxName(osRelease string) string {
	fields := map[string]string{}
	scanner := bufio.NewScanner(strings.NewReader(osRelease))
	for scanner.Scan() {
		key, value, ok := strings.Cut(strings.TrimSpace(scanner.Text()), "=")
		if ok {
			fields[key] = strings.Trim(value, `"'`)
		}
	}
	if name := fields["PRETTY_NAME"]; name != "" {
		return name
	}
	if name := strings.TrimSpace(fields["NAME"] + " " + fields["VERSION_ID"]); name != "" {
		return name
	}
	return "Linux"
}
