package dialogs

import (
	"path/filepath"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/storage"
)

// ChooseFolder asks, in w, for a folder, starting in start if it isn't empty,
// and calls chosen with the one chosen, on the UI goroutine. confirm labels
// the button that chooses it. On macOS it's the system's folder panel: Fyne's
// dialog lists Desktop, Documents and Downloads as it opens, which makes
// macOS ask for access to each before the user has chosen anything.
func ChooseFolder(w fyne.Window, start, confirm string, chosen func(dir string)) {
	if w == nil {
		return
	}
	if chooseNative(w, start, confirm, chosen) {
		return
	}
	d := dialog.NewFolderOpen(func(uri fyne.ListableURI, err error) {
		if err != nil {
			fyne.LogError("failed to choose a folder", err)
			return
		}
		if uri != nil {
			chosen(uri.Path())
		}
	}, w)
	d.SetConfirmText(confirm)
	if start != "" {
		if dir, err := storage.ListerForURI(storage.NewFileURI(filepath.Clean(start))); err == nil {
			d.SetLocation(dir)
		}
	}
	d.Resize(fyne.NewSize(720, 480))
	Show(d)
}
