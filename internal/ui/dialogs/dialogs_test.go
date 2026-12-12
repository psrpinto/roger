package dialogs

import (
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/test"
	"fyne.io/fyne/v2/widget"
)

func TestDismissTop(t *testing.T) {
	test.NewTempApp(t)
	w := test.NewTempWindow(t, widget.NewLabel(""))
	answered := 0
	first := dialog.NewConfirm("First", "", func(ok bool) {
		if ok {
			t.Error("Esc confirmed the first dialog")
		}
		answered++
	}, w)
	Show(first)
	Show(dialog.NewInformation("Second", "", w))

	if !DismissTop() || w.Canvas().Overlays().List() == nil || len(w.Canvas().Overlays().List()) != 1 {
		t.Fatal("the second dialog isn't the only one dismissed")
	}
	if !DismissTop() || answered != 1 || w.Canvas().Overlays().Top() != nil {
		t.Fatal("the first dialog isn't dismissed as cancelled")
	}
	if DismissTop() {
		t.Error("DismissTop reports a dialog with none open")
	}
}

// TestTypedKey checks the keys the window passes on while nothing has the
// focus: Left and Right reach the dialog's buttons from either end.
func TestTypedKey(t *testing.T) {
	test.NewTempApp(t)
	w := test.NewTempWindow(t, widget.NewLabel(""))
	c := w.Canvas()
	if TypedKey(c, &fyne.KeyEvent{Name: fyne.KeyLeft}) {
		t.Error("TypedKey handled a key with no dialog open")
	}

	d := dialog.NewCustomWithoutButtons("Delete?", widget.NewLabel(""), w)
	cancel, del := NewButton("Cancel", d.Hide), NewButton("Delete", nil)
	SetButtons(d, cancel, del)
	Show(d)
	if !TypedKey(c, &fyne.KeyEvent{Name: fyne.KeyLeft}) || c.Focused() != del {
		t.Errorf("Left focused %v, want Delete", c.Focused())
	}
	c.Unfocus()
	if !TypedKey(c, &fyne.KeyEvent{Name: fyne.KeyRight}) || c.Focused() != cancel {
		t.Errorf("Right focused %v, want Cancel", c.Focused())
	}
	c.Unfocus()
	if TypedKey(c, &fyne.KeyEvent{Name: fyne.KeyReturn}) {
		t.Error("Return pressed a button with none focused")
	}
	if !TypedKey(c, &fyne.KeyEvent{Name: fyne.KeyEscape}) || c.Overlays().Top() != nil {
		t.Error("Esc didn't dismiss the dialog")
	}
	if len(rows) != 0 {
		t.Error("the closed dialog's buttons are still kept")
	}
}

// Linked buttons in a dialog's content reach each other and its own button
// with the arrow keys, Up and Down as Left and Right.
func TestLink(t *testing.T) {
	test.NewTempApp(t)
	w := test.NewTempWindow(t, widget.NewLabel(""))
	c := w.Canvas()
	first, second := NewButton("First", nil), NewButton("Second", nil)
	d := dialog.NewCustomWithoutButtons("Choose", container.NewVBox(first, second), w)
	closeButton := NewButton("Close", d.Hide)
	SetButtons(d, closeButton)
	Link(d, first, second, closeButton)
	Show(d)
	c.Focus(first)
	for _, step := range []struct {
		key  fyne.KeyName
		want *Button
	}{{fyne.KeyDown, second}, {fyne.KeyRight, closeButton}, {fyne.KeyDown, closeButton}, {fyne.KeyUp, second}, {fyne.KeyLeft, first}} {
		c.Focused().TypedKey(&fyne.KeyEvent{Name: step.key})
		if c.Focused() != step.want {
			t.Errorf("%s focused %v, want %s", step.key, c.Focused(), step.want.Text)
		}
	}
}
