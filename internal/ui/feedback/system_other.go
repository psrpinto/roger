//go:build !darwin && !windows && !linux

package feedback

import "runtime"

// osName names the system by Go's name for it, on systems the app isn't
// built for.
func osName() string {
	return runtime.GOOS
}
