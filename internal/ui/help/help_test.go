package help

import (
	"strings"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/test"
	"fyne.io/fyne/v2/widget"

	"github.com/psrpinto/roger/internal/ui/dialogs"
	"github.com/psrpinto/roger/internal/ui/popup"
)

// pages are a help with a code block tall enough to scroll in a small
// window.
var pages = []Page{
	{"First", "Some text."},
	{"Code", "Before.\n\n```\nfirst:\n" + strings.Repeat("  line\n", 40) + "```\n\nAfter."},
}

func show(t *testing.T, size fyne.Size) fyne.Window {
	t.Helper()
	test.NewTempApp(t)
	w := test.NewWindow(widget.NewLabel(""))
	t.Cleanup(w.Close)
	w.Resize(size)
	Show(w, "Tool", pages)
	return w
}

// The help scrolls with the pointer over a code block too, which Fyne's own
// code blocks, in a scroll of their own, kept to themselves.
func TestScrollsOverCode(t *testing.T) {
	w := show(t, fyne.NewSize(700, 450))
	c := w.Canvas()
	overlay := c.Overlays().Top()
	for _, o := range test.LaidOutObjects(overlay) {
		if tabs, ok := o.(*container.AppTabs); ok {
			tabs.SelectIndex(1)
		}
	}
	var outer *container.Scroll
	var code *widget.Label
	for _, o := range test.LaidOutObjects(overlay) {
		switch o := o.(type) {
		case *container.Scroll:
			if outer == nil {
				outer = o
			}
		case *widget.Label:
			if o.TextStyle.Monospace && strings.HasPrefix(o.Text, "first:") {
				code = o
			}
		}
	}
	if outer == nil || code == nil {
		t.Fatalf("help's scroll %v, code block %v", outer, code)
	}
	pos := fyne.CurrentApp().Driver().AbsolutePositionForObject(code).AddXY(10, 10)
	test.Scroll(c, pos, 0, -50)
	if outer.Offset.Y == 0 {
		t.Error("scrolling over a code block didn't scroll the help")
	}
}

// The help fills the window, but for its margins, as the window's size
// changes.
func TestFillsWindow(t *testing.T) {
	w := show(t, fyne.NewSize(900, 600))
	c := w.Canvas()
	card := func() *popup.Card {
		t.Helper()
		for _, o := range test.LaidOutObjects(c.Overlays().Top()) {
			if p, ok := o.(*popup.Card); ok {
				return p
			}
		}
		t.Fatal("no help dialog")
		return nil
	}
	for _, size := range []fyne.Size{fyne.NewSize(900, 600), fyne.NewSize(1100, 720)} {
		w.Resize(size)
		want := c.Size().SubtractWidthHeight(2*margin, 2*margin)
		if got := card().Size(); got != want {
			t.Errorf("in a window of %v, the help is %v, want %v", size, got, want)
		}
	}
}

// The × closes the help.
func TestClose(t *testing.T) {
	w := show(t, fyne.NewSize(900, 600))
	c := w.Canvas()
	for _, o := range test.LaidOutObjects(c.Overlays().Top()) {
		if b, ok := o.(*dialogs.Button); ok && b.Icon != nil {
			test.Tap(b)
		}
	}
	if c.Overlays().Top() != nil {
		t.Error("the × didn't close the help")
	}
}
