package feedback

import (
	"net/url"
	"strings"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/lang"
	"fyne.io/fyne/v2/test"
	"fyne.io/fyne/v2/widget"

	"github.com/psrpinto/roger/internal/ui/dialogs"
)

func TestNewURL(t *testing.T) {
	info := Info{Version: "0.1.0", System: "macOS 15.8.3 (arm64)", Model: "MPC X SE"}
	for _, c := range []struct {
		category Category
		// field is where the details go: a form's field, or the body.
		field, other string
	}{{Bug, "details", "body"}, {Idea, "details", "body"}, {Question, "body", "details"}} {
		u := newURL("owner/repo", c.category, info)
		if got, want := u.Scheme+"://"+u.Host+u.Path, "https://github.com/owner/repo/discussions/new"; got != want {
			t.Errorf("%s: address %s, want %s", c.category, got, want)
		}
		q := u.Query()
		if q.Get("category") != string(c.category) {
			t.Errorf("%s: category %q", c.category, q.Get("category"))
		}
		for _, want := range []string{"- Version: 0.1.0", "- System: macOS 15.8.3 (arm64)", "- MPC: MPC X SE"} {
			if !strings.Contains(q.Get(c.field), want) {
				t.Errorf("%s: %s %q lacks %q", c.category, c.field, q.Get(c.field), want)
			}
		}
		if q.Has(c.other) {
			t.Errorf("%s: has a %s too", c.category, c.other)
		}
	}
	if body := newURL("owner/repo", Question, info).Query().Get("body"); !strings.HasPrefix(body, "### Your question\n") {
		t.Errorf("question's body %q doesn't start with its heading", body)
	}

	// A model that isn't known is left out.
	info.Model = ""
	if details := newURL("owner/repo", Bug, info).Query().Get("details"); strings.Contains(details, "MPC:") {
		t.Errorf("details %q name a model", details)
	}
}

// openApp is a test app that remembers the addresses it opens.
type openApp struct {
	fyne.App
	opened []*url.URL
}

func (a *openApp) OpenURL(u *url.URL) error {
	a.opened = append(a.opened, u)
	return nil
}

// Each button opens a discussion in its category, with the model of the MPC
// active at the time.
func TestButtons(t *testing.T) {
	a := &openApp{App: test.NewTempApp(t)}
	model := "MPC One (Gen 2)"
	f := New(a, func() string { return model })
	view := f.View()
	w := test.NewWindow(view)
	t.Cleanup(w.Close)

	for i, c := range choices {
		test.Tap(findButton(t, view, lang.L(c.label)))
		if len(a.opened) != i+1 {
			t.Fatalf("%s opened %d addresses in all, want %d", c.label, len(a.opened), i+1)
		}
		q := a.opened[i].Query()
		if q.Get("category") != string(c.category) || !strings.Contains(q.Get("details")+q.Get("body"), "- MPC: "+model) {
			t.Errorf("%s opened %s", c.label, a.opened[i])
		}
		model = "MPC Live III"
	}
}

// The dialog shows the kinds' buttons, which Right reaches, and Esc closes
// it.
func TestShow(t *testing.T) {
	a := test.NewTempApp(t)
	w := test.NewWindow(widget.NewLabel(""))
	t.Cleanup(w.Close)
	w.Resize(fyne.NewSize(800, 600))
	New(a, nil).Show(w)
	c := w.Canvas()
	if c.Overlays().Top() == nil {
		t.Fatal("no dialog shown")
	}
	if !dialogs.TypedKey(c, &fyne.KeyEvent{Name: fyne.KeyRight}) {
		t.Fatal("Right went nowhere")
	}
	if b, ok := c.Focused().(*dialogs.Button); !ok || b.Text != lang.L("Report a bug") {
		t.Errorf("Right focused %v, want Report a bug", c.Focused())
	}
	c.Unfocus()
	if !dialogs.TypedKey(c, &fyne.KeyEvent{Name: fyne.KeyEscape}) || c.Overlays().Top() != nil {
		t.Error("Esc didn't close the dialog")
	}
}

// A kind's button in the dialog opens its discussion and closes the dialog.
func TestShowOpens(t *testing.T) {
	a := &openApp{App: test.NewTempApp(t)}
	w := test.NewWindow(widget.NewLabel(""))
	t.Cleanup(w.Close)
	w.Resize(fyne.NewSize(800, 600))
	New(a, nil).Show(w)
	c := w.Canvas()
	var idea *dialogs.Button
	for _, o := range test.LaidOutObjects(c.Overlays().Top()) {
		if b, ok := o.(*dialogs.Button); ok && b.Text == lang.L("Propose a feature") {
			idea = b
		}
	}
	if idea == nil {
		t.Fatal("no Propose a feature button")
	}
	test.Tap(idea)
	if len(a.opened) != 1 || a.opened[0].Query().Get("category") != string(Idea) {
		t.Errorf("opened %v, want an idea", a.opened)
	}
	if c.Overlays().Top() != nil {
		t.Error("the dialog stayed open")
	}
}

func findButton(t *testing.T, o fyne.CanvasObject, label string) *widget.Button {
	t.Helper()
	for _, o := range test.LaidOutObjects(o) {
		if b, ok := o.(*widget.Button); ok && b.Text == label {
			return b
		}
	}
	t.Fatalf("no %q button", label)
	return nil
}

// The × under the menu hides the line for good, and says where feedback can
// still be sent from.
func TestFooterDismissed(t *testing.T) {
	a := test.NewTempApp(t)
	w := test.NewWindow(widget.NewLabel(""))
	t.Cleanup(w.Close)
	w.Resize(fyne.NewSize(800, 600))
	f := New(a, nil)
	relaid := 0
	footer := f.Footer(w, func() {}, func() { relaid++ })
	w.SetContent(footer)
	if !footer.Visible() {
		t.Fatal("the footer is hidden before it's dismissed")
	}
	var dismiss *widget.Button
	for _, o := range test.LaidOutObjects(footer) {
		if b, ok := o.(*widget.Button); ok && b.Text == "" {
			dismiss = b
		}
	}
	if dismiss == nil {
		t.Fatal("no × on the footer")
	}
	test.Tap(dismiss)
	if footer.Visible() || relaid != 1 {
		t.Errorf("after ×, footer shown %v, laid out again %d times", footer.Visible(), relaid)
	}
	if c := w.Canvas(); c.Overlays().Top() == nil {
		t.Error("nothing says where feedback can still be sent from")
	}
	if f.Footer(w, func() {}, func() {}).Visible() {
		t.Error("the footer shows again once dismissed")
	}
}
