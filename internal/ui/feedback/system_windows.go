package feedback

import "golang.org/x/sys/windows"

// osName names Windows, its version and its build, such as
// "Windows 11 build 26100". RtlGetVersion gives the real version, unlike
// GetVersionEx, which reports what the app's manifest declares support for.
func osName() string {
	v := windows.RtlGetVersion()
	return windowsName(v.MajorVersion, v.MinorVersion, v.BuildNumber)
}
