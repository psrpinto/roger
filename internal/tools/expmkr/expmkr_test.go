package expmkr

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/test"
	"fyne.io/fyne/v2/widget"
)

// sync runs the view's work at once, on the test's goroutine. Progress never
// shows, since its timer would run on another.
func sync(t *testing.T) {
	t.Helper()
	oldDo, oldRun, oldDelay := do, run, showDelay
	do = func(f func()) { f() }
	run = func(f func()) { f() }
	showDelay = time.Hour
	t.Cleanup(func() { do, run, showDelay = oldDo, oldRun, oldDelay })
}

func TestIntroWithoutWorkspace(t *testing.T) {
	test.NewTempApp(t)
	sync(t)
	v := New(nil).(*view)
	if !hasText(v.step, "Choose a workspace") || button(v.step, "Choose folder…") == nil {
		t.Fatal("no workspace, but the intro doesn't show")
	}
}

func TestIntroWhenWorkspaceGone(t *testing.T) {
	a := test.NewTempApp(t)
	sync(t)
	a.Preferences().SetString(workspaceKey, filepath.Join(t.TempDir(), "gone"))
	v := New(nil).(*view)
	if !hasText(v.step, "Choose a workspace") {
		t.Fatal("the workspace is gone, but the intro doesn't show")
	}
}

func TestMakeExpansions(t *testing.T) {
	a := test.NewTempApp(t)
	sync(t)
	dir := t.TempDir()
	a.Preferences().SetString(workspaceKey, dir)
	v := New(nil).(*view)
	w := test.NewWindow(v)
	defer w.Close()

	if !hasText(v.step, "No packs yet") {
		t.Fatal("an empty workspace doesn't say it has no packs")
	}
	test.Tap(button(v.step, "Make example packs"))
	checks := find[*widget.CheckGroup](v.step)
	if checks == nil || len(checks.Selected) != 2 {
		t.Fatal("the example packs aren't listed, all chosen")
	}

	test.Tap(button(v.step, "Preview"))
	if !hasText(v.step, "Preview") || button(v.step, "Make expansions") == nil {
		t.Fatal("the preview doesn't show")
	}
	if find[*pad](v.step) == nil {
		t.Error("the preview shows no pads")
	}

	test.Tap(button(v.step, "Make expansions"))
	if _, err := os.Stat(filepath.Join(dir, "Output", "ExamplePack", "Expansion.xml")); err != nil {
		t.Fatal("no expansion made:", err)
	}
	if !v.progress.card.Visible() || !strings.HasPrefix(v.progress.message.Text, "Made 6 kits") {
		t.Errorf("result %q, shown %v; want the kits made, shown", v.progress.message.Text, v.progress.card.Visible())
	}
	if find[*widget.CheckGroup](v.step) == nil {
		t.Error("the packs don't show again after making their expansions")
	}
}

func TestBusyDisablesActions(t *testing.T) {
	a := test.NewTempApp(t)
	sync(t)
	a.Preferences().SetString(workspaceKey, t.TempDir())
	v := New(nil).(*view)
	examples := button(v.step, "Make example packs")
	v.setBusy(true)
	if !examples.Disabled() {
		t.Error("an action is enabled while busy")
	}
	v.setBusy(false)
	if examples.Disabled() {
		t.Error("an action stays disabled once not busy")
	}
}

// button returns the button labelled text in o's tree, or nil.
func button(o fyne.CanvasObject, text string) *widget.Button {
	var found *widget.Button
	walk(o, func(o fyne.CanvasObject) {
		if b, ok := o.(*widget.Button); ok && b.Text == text {
			found = b
		}
	})
	return found
}

// hasText reports whether a label or rich text in o's tree says text.
func hasText(o fyne.CanvasObject, text string) bool {
	found := false
	walk(o, func(o fyne.CanvasObject) {
		switch o := o.(type) {
		case *widget.Label:
			found = found || o.Text == text
		case *widget.RichText:
			found = found || o.String() == text
		}
	})
	return found
}

// find returns the first T in o's tree, or its zero value.
func find[T fyne.CanvasObject](o fyne.CanvasObject) T {
	var found T
	done := false
	walk(o, func(o fyne.CanvasObject) {
		if t, ok := o.(T); ok && !done {
			found, done = t, true
		}
	})
	return found
}

// walk calls f with o and everything in its tree.
func walk(o fyne.CanvasObject, f func(fyne.CanvasObject)) {
	f(o)
	switch o := o.(type) {
	case *fyne.Container:
		for _, c := range o.Objects {
			walk(c, f)
		}
	case *container.Scroll:
		walk(o.Content, f)
	}
}
