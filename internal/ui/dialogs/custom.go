package dialogs

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/lang"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
)

// width is the width of the app's own dialogs, which fits most file names
// without wrapping or scrolling.
const width = 480

// New returns a dialog titled title that shows content above Cancel and
// action, in w. action is the primary button, in the accent, whatever it does,
// so every dialog's looks the same, and the keyboard reaches both buttons.
// The app's dialogs are its own rather than Fyne's confirm and form dialogs,
// which centre the text under a large watermark icon, put a label column and
// a validation tick around an entry, and set the buttons right under the
// content.
func New(w fyne.Window, title string, content fyne.CanvasObject, action *Button) *dialog.CustomDialog {
	action.Importance = widget.HighImportance
	spaced := container.New(layout.NewCustomPaddedLayout(0, 2*theme.Padding(), 0, 0), content)
	d := dialog.NewCustomWithoutButtons(title, spaced, w)
	SetButtons(d, NewButton(lang.L("Cancel"), d.Hide), action)
	return d
}

// ShowFitted shows d, made by New, as Show does. It's sized before it shows,
// since Fyne centres it at the size it shows at, and again after, once its
// wrapped text is laid out at that width.
func ShowFitted(d *dialog.CustomDialog) {
	Fit(d)
	Show(d)
	Fit(d)
}

// Fit sizes d, made by New, to its content, as after it changes. Wrapped text
// is as tall as the width it was last laid out at, so it sizes d twice.
func Fit(d *dialog.CustomDialog) {
	d.Resize(fyne.NewSize(width, d.MinSize().Height))
	d.Resize(fyne.NewSize(width, d.MinSize().Height))
}
