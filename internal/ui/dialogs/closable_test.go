package dialogs

import (
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"
	"fyne.io/fyne/v2/widget"
)

// A closable dialog closes from its ×, from a click outside it and from Esc,
// but not from a click on it, and says so each time.
func TestClosable(t *testing.T) {
	test.NewTempApp(t)
	w := test.NewTempWindow(t, widget.NewLabel(""))
	w.Resize(fyne.NewSize(800, 600))
	c := w.Canvas()
	closed := 0
	show := func() *Closable {
		t.Helper()
		d := NewClosable(w, "Title", widget.NewLabel("Content"))
		d.SetOnClosed(func() { closed++ })
		Show(d)
		if c.Overlays().Top() == nil {
			t.Fatal("no dialog shown")
		}
		return d
	}
	assertClosed := func(how string, want int) {
		t.Helper()
		if c.Overlays().Top() != nil || closed != want {
			t.Errorf("%s: dialog shown %v, closed %d times, want closed %d", how, c.Overlays().Top() != nil, closed, want)
		}
	}

	d := show()
	test.Tap(d.CloseButton())
	assertClosed("×", 1)

	d = show()
	// A click on the card stays with it.
	test.TapCanvas(c, d.root.card.Position().AddXY(5, 5))
	if c.Overlays().Top() == nil {
		t.Fatal("a click on the dialog closed it")
	}
	test.TapCanvas(c, fyne.NewPos(5, 5))
	assertClosed("click outside", 2)

	show()
	if !DismissTop() {
		t.Error("no dialog to dismiss")
	}
	assertClosed("Esc", 3)
}
