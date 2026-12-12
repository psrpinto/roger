package filepane

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/widget"

	"github.com/psrpinto/roger/internal/ui/dialogs"
)

// askConfirm asks, in w, whether to do what message describes, in a dialog
// titled title, and calls act once the user clicks the button labelled
// action. That button has the focus, so Return
// presses it, as in Finder's and Explorer's confirmations.
func askConfirm(w fyne.Window, title, message, action string, act func()) {
	text := widget.NewLabel(message)
	text.Wrapping = fyne.TextWrapWord
	button := dialogs.NewButton(action, nil)
	d := dialogs.New(w, title, text, button)
	button.OnTapped = func() {
		d.Hide()
		act()
	}
	dialogs.ShowFitted(d)
	w.Canvas().Focus(button)
}
