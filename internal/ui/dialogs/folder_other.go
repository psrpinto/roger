//go:build !darwin

package dialogs

import "fyne.io/fyne/v2"

// chooseNative shows the system's folder panel, where there's one the app
// uses. There's none on this system.
func chooseNative(fyne.Window, string, string, func(string)) bool {
	return false
}
