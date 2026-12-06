package filepane

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/lang"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"

	"github.com/psrpinto/roger-companion/internal/ui/dialogs"
)

// dialogWidth is the width of the Browser's dialogs, which fits most file
// names without wrapping or scrolling.
const dialogWidth = 480

// newDialog returns a dialog titled title that shows content above Cancel and
// action, in w. action is the primary button, in the accent, whatever it does,
// so every dialog's looks the same. The keyboard reaches both buttons (dialogs.Button). The
// Browser's dialogs are its own rather than Fyne's confirm
// and form dialogs, which centre the text under a large watermark icon, put a
// label column and a validation tick around an entry, and set the buttons
// right under the content.
func newDialog(w fyne.Window, title string, content fyne.CanvasObject, action *dialogs.Button) *dialog.CustomDialog {
	action.Importance = widget.HighImportance
	spaced := container.New(layout.NewCustomPaddedLayout(0, 2*theme.Padding(), 0, 0), content)
	d := dialog.NewCustomWithoutButtons(title, spaced, w)
	dialogs.SetButtons(d, dialogs.NewButton(lang.L("Cancel"), d.Hide), action)
	return d
}

// showDialog shows d, made by newDialog, so that Esc dismisses it. It's sized
// before it shows, since Fyne centres it at the size it shows at, and again
// after, once its wrapped text is laid out at that width.
func showDialog(d *dialog.CustomDialog) {
	fitDialog(d)
	dialogs.Show(d)
	fitDialog(d)
}

// fitDialog sizes d to its content. Wrapped text is as tall as the width it
// was last laid out at, so it sizes d twice.
func fitDialog(d *dialog.CustomDialog) {
	d.Resize(fyne.NewSize(dialogWidth, d.MinSize().Height))
	d.Resize(fyne.NewSize(dialogWidth, d.MinSize().Height))
}

// askConfirm asks, in w, whether to do what message describes, in a dialog
// titled title, and calls act once the user clicks the button labelled
// action. That button has the focus, so Return
// presses it, as in Finder's and Explorer's confirmations.
func askConfirm(w fyne.Window, title, message, action string, act func()) {
	text := widget.NewLabel(message)
	text.Wrapping = fyne.TextWrapWord
	button := dialogs.NewButton(action, nil)
	d := newDialog(w, title, text, button)
	button.OnTapped = func() {
		d.Hide()
		act()
	}
	showDialog(d)
	w.Canvas().Focus(button)
}
