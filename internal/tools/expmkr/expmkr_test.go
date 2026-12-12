package expmkr

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/storage"
	"fyne.io/fyne/v2/test"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"

	"github.com/psrpinto/roger/internal/tools/expmkr/internal/config"
	"github.com/psrpinto/roger/internal/tools/expmkr/internal/workspace"
	"github.com/psrpinto/roger/internal/ui/activity"
)

// harness runs the view's updates on the test's goroutine: the work it runs
// off the UI goroutine runs at once, and what it sends back waits in ui.
type harness struct {
	t      *testing.T
	ui     chan func()
	center *activity.Center
	// desktop is where the intro suggests the workspace.
	desktop string
	m       *Maker
	v       *view
	w       fyne.Window
}

func newHarness(t *testing.T) *harness {
	t.Helper()
	test.NewTempApp(t)
	h := &harness{t: t, ui: make(chan func(), 256), desktop: filepath.Join(t.TempDir(), "Desktop", "App")}
	oldDo, oldRun, oldWait, oldDefault := do, run, wait, defaultDir
	do = func(f func()) { h.ui <- f }
	run = func(f func()) { f() }
	wait = func(_ time.Duration, f func()) { f() }
	defaultDir = func() string { return h.desktop }
	t.Cleanup(func() { do, run, wait, defaultDir = oldDo, oldRun, oldWait, oldDefault })
	h.center = activity.New(do)
	return h
}

// open makes the view, as the app does, and shows it in a window.
func (h *harness) open() *view {
	h.m = New(h.center.Source("Expansion maker", theme.ColorNameForeground))
	h.v = h.m.View(nil).(*view)
	h.w = test.NewTempWindow(h.t, h.v)
	h.w.Resize(fyne.NewSize(1000, 700))
	h.settle()
	return h.v
}

// until runs updates until cond is true.
func (h *harness) until(cond func() bool) {
	h.t.Helper()
	deadline := time.After(3 * time.Second)
	for !cond() {
		select {
		case f := <-h.ui:
			f()
		case <-deadline:
			h.t.Fatal("timed out")
		}
	}
}

// settle runs the updates waiting, and those they send, until none come for
// a moment.
func (h *harness) settle() {
	for {
		select {
		case f := <-h.ui:
			f()
		case <-time.After(50 * time.Millisecond):
			return
		}
	}
}

// listed waits until the workspace's pane lists dir, with the items named
// selected, and the panel has caught up.
func (h *harness) listed(dir string, selected ...string) {
	h.t.Helper()
	h.until(func() bool {
		if h.v.pane == nil || h.v.pane.Dir() != dir {
			return false
		}
		var names []string
		for _, e := range h.v.pane.Selected() {
			names = append(names, e.Name)
		}
		return slices.Equal(names, selected)
	})
	h.settle()
}

func TestIntroWithoutWorkspace(t *testing.T) {
	h := newHarness(t)
	v := h.open()
	if !hasText(v.body, "Set up a workspace") || button(v.body, "Create workspace on the Desktop") == nil || button(v.body, "Choose a folder…") == nil {
		t.Fatal("no workspace, but the intro doesn't show")
	}
	if !containsText(v.body, h.desktop) {
		t.Error("the intro doesn't say where on the Desktop")
	}
}

func TestCreateOnDesktop(t *testing.T) {
	h := newHarness(t)
	v := h.open()
	test.Tap(button(v.body, "Create workspace on the Desktop"))
	h.listed(filepath.Join(h.desktop, workspace.KitsDir))
	if got, _ := workspace.Inspect(h.desktop); got != workspace.Ready {
		t.Errorf("the Desktop folder is %v, want a workspace", got)
	}
	if fyne.CurrentApp().Preferences().String(workspaceKey) != h.desktop {
		t.Error("the workspace isn't remembered")
	}
	// Kits is empty, so the panel says how to add packs.
	test.Tap(button(v.panel.view, "Make example packs"))
	h.until(func() bool { return len(v.pane.Entries()) == 2 })
	h.settle()
	if !hasText(v.panel.view, "Select the packs to make expansions of.") {
		t.Error("with packs in Kits, the panel doesn't say to select some")
	}
	if !v.panel.make.Disabled() {
		t.Error("Make expansions is enabled with nothing previewed")
	}
}

func TestUseFolder(t *testing.T) {
	h := newHarness(t)
	v := h.open()

	// A folder with other files in it asks first.
	other := t.TempDir()
	if err := os.WriteFile(filepath.Join(other, "notes.txt"), nil, 0o644); err != nil {
		t.Fatal(err)
	}
	v.use(other)
	h.settle()
	if v.pane != nil || button(v.body, "Set up workspace") == nil {
		t.Fatal("a folder with other files in it was opened without asking")
	}
	test.Tap(button(v.body, "Set up workspace"))
	h.listed(filepath.Join(other, workspace.KitsDir))
	if _, err := os.Stat(filepath.Join(other, "notes.txt")); err != nil {
		t.Errorf("setting up changed what was there: %v", err)
	}

	// An empty one is set up at once.
	empty := t.TempDir()
	v.use(empty)
	h.listed(filepath.Join(empty, workspace.KitsDir))
}

func TestRemembered(t *testing.T) {
	h := newHarness(t)
	dir := t.TempDir()
	if _, err := workspace.Create(dir); err != nil {
		t.Fatal(err)
	}
	fyne.CurrentApp().Preferences().SetString(workspaceKey, dir)
	h.open()
	h.listed(filepath.Join(dir, workspace.KitsDir))

	// A workspace that lost its config asks to be set up again.
	if err := os.Remove(filepath.Join(dir, config.File)); err != nil {
		t.Fatal(err)
	}
	v := h.open()
	if v.pane != nil || button(v.body, "Set up workspace") == nil {
		t.Error("a workspace that lost its config opened")
	}

	// One that's gone shows the intro.
	fyne.CurrentApp().Preferences().SetString(workspaceKey, filepath.Join(dir, "gone"))
	v = h.open()
	if !hasText(v.body, "Set up a workspace") {
		t.Error("the workspace is gone, but the intro doesn't show")
	}
}

// examples returns a view of a workspace with the example packs, listing
// Kits.
func examples(t *testing.T) (*harness, *view, *workspace.Workspace) {
	h := newHarness(t)
	ws, err := workspace.Create(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	if err := ws.CreateExamples(); err != nil {
		t.Fatal(err)
	}
	fyne.CurrentApp().Preferences().SetString(workspaceKey, ws.Dir)
	v := h.open()
	h.listed(ws.Kits)
	return h, v, ws
}

func TestPanel(t *testing.T) {
	h, v, ws := examples(t)
	packs, err := ws.Packs()
	if err != nil || len(packs) != 2 {
		t.Fatalf("packs %v, %v", packs, err)
	}
	names := []string{filepath.Base(packs[0]), filepath.Base(packs[1])}

	// The packs selected in Kits.
	v.pane.Load(ws.Kits, names...)
	h.listed(ws.Kits, names...)
	if !slices.Equal(v.panel.packs, packs) || find[*pad](v.panel.view) == nil || !hasText(v.panel.view, "2 packs") {
		t.Fatalf("previewing %v, want both packs, with their pads", v.panel.packs)
	}

	// The pack the pane is in, however deep.
	kits, err := os.ReadDir(packs[0])
	if err != nil {
		t.Fatal(err)
	}
	deep := filepath.Join(packs[0], kits[0].Name())
	v.pane.Load(deep)
	h.listed(deep)
	if !slices.Equal(v.panel.packs, packs[:1]) || find[*pad](v.panel.view) == nil {
		t.Errorf("in %s, previewing %v, want its pack", deep, v.panel.packs)
	}

	// Elsewhere, how to choose packs.
	v.pane.Load(ws.Dir)
	h.listed(ws.Dir)
	if v.panel.packs != nil || button(v.panel.view, "Open Kits") == nil {
		t.Fatal("at the workspace's top, the panel doesn't offer Kits")
	}
	test.Tap(button(v.panel.view, "Open Kits"))
	h.listed(ws.Kits)
}

// TestStaleScan checks that only the last packs selected are read.
func TestStaleScan(t *testing.T) {
	h, v, ws := examples(t)
	var waiting []func()
	wait = func(_ time.Duration, f func()) { waiting = append(waiting, f) }
	packs, _ := ws.Packs()
	v.pane.Load(ws.Kits, filepath.Base(packs[0]))
	h.listed(ws.Kits, filepath.Base(packs[0]))
	v.pane.Load(ws.Kits, filepath.Base(packs[1]))
	h.listed(ws.Kits, filepath.Base(packs[1]))
	if len(waiting) != 2 {
		t.Fatalf("%d reads waiting, want 2", len(waiting))
	}
	waiting[0]()
	h.settle()
	if find[*pad](v.panel.view) != nil {
		t.Fatal("the first packs selected were previewed")
	}
	waiting[1]()
	h.settle()
	if find[*pad](v.panel.view) == nil || !hasText(v.panel.view, "ExampleGroupedPack") && !hasText(v.panel.view, "ExamplePack") {
		t.Error("the last pack selected isn't previewed")
	}
}

func TestMakeExpansions(t *testing.T) {
	h, v, ws := examples(t)
	packs, _ := ws.Packs()
	names := []string{filepath.Base(packs[0]), filepath.Base(packs[1])}
	v.pane.Load(ws.Kits, names...)
	h.listed(ws.Kits, names...)

	test.Tap(button(v.panel.view, "Make expansions"))
	h.settle()
	if _, err := os.Stat(filepath.Join(ws.Output, "ExamplePack", "Expansion.xml")); err != nil {
		t.Fatal("no expansion made:", err)
	}
	tasks := h.center.Tasks()
	if len(tasks) != 1 || tasks[0].State() != activity.Succeeded || !strings.HasPrefix(tasks[0].Message(), "Made 6 kits") {
		t.Fatalf("tasks %v, want one saying the kits were made", tasks)
	}
	if v.panel.make.Disabled() {
		t.Error("Make expansions stays disabled once done")
	}
}

func TestDropped(t *testing.T) {
	h, v, ws := examples(t)
	pack := filepath.Join(t.TempDir(), "New Pack")
	if err := os.MkdirAll(filepath.Join(pack, "Kit"), 0o755); err != nil {
		t.Fatal(err)
	}
	v.Dropped([]fyne.URI{storage.NewFileURI(pack)})
	h.until(func() bool {
		_, err := os.Stat(filepath.Join(ws.Kits, "New Pack", "Kit"))
		return err == nil
	})
	h.listed(ws.Kits, "New Pack")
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

// containsText reports whether a label in o's tree says text, among other
// things.
func containsText(o fyne.CanvasObject, text string) bool {
	found := false
	walk(o, func(o fyne.CanvasObject) {
		if l, ok := o.(*widget.Label); ok {
			found = found || strings.Contains(l.Text, text)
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
	case *container.Split:
		walk(o.Leading, f)
		walk(o.Trailing, f)
	}
}

func TestDividerRemembered(t *testing.T) {
	h, v, _ := examples(t)
	split := find[*container.Split](v.body)
	if split == nil || split.Offset != defaultDivider {
		t.Fatalf("split %v, want one at %v", split, defaultDivider)
	}

	// Dragging the divider sets the offset, and lays the sides out again.
	split.SetOffset(0.6)
	if got := fyne.CurrentApp().Preferences().Float(dividerKey); got != 0.6 {
		t.Fatalf("remembered %v, want 0.6", got)
	}

	v = h.open()
	if split := find[*container.Split](v.body); split == nil || split.Offset != 0.6 {
		t.Errorf("reopened at %v, want 0.6", split)
	}
}

func TestSettingsShowsWorkspace(t *testing.T) {
	h := newHarness(t)
	h.m = New(h.center.Source("Expansion maker", theme.ColorNameForeground))
	s := h.m.settings
	if !strings.HasPrefix(s.path.Text, "None yet") || s.change.Text != "Choose…" {
		t.Errorf("with no workspace, Settings says %q with %q", s.path.Text, s.change.Text)
	}

	// Before the view is made, it shows the workspace remembered.
	dir := t.TempDir()
	if _, err := workspace.Create(dir); err != nil {
		t.Fatal(err)
	}
	fyne.CurrentApp().Preferences().SetString(workspaceKey, dir)
	h.m = New(h.center.Source("Expansion maker", theme.ColorNameForeground))
	s = h.m.settings
	if s.path.Text != dir || s.change.Text != "Change…" || s.note.Visible() {
		t.Errorf("Settings says %q with %q, want %s with Change…", s.path.Text, s.change.Text, dir)
	}

	// Chosen in Settings before the tool opened, a workspace opens in the
	// view.
	other, err := workspace.Create(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	h.m.use(other.Dir)
	h.v = h.m.v
	h.listed(other.Kits)
	if s.path.Text != other.Dir || s.note.Visible() {
		t.Errorf("Settings says %q, want %s", s.path.Text, other.Dir)
	}
	if h.m.View(nil) != h.v {
		t.Error("opening the tool made another view")
	}

	// A folder with other files in it is set up in the tool, and Settings
	// says so meanwhile.
	notes := t.TempDir()
	if err := os.WriteFile(filepath.Join(notes, "notes.txt"), nil, 0o644); err != nil {
		t.Fatal(err)
	}
	h.m.use(notes)
	h.settle()
	if button(h.v.body, "Set up workspace") == nil {
		t.Fatal("the tool doesn't ask to set up the folder")
	}
	if s.path.Text != notes || !s.note.Visible() {
		t.Errorf("Settings says %q, note shown %v; want %s and the note", s.path.Text, s.note.Visible(), notes)
	}
}

func TestResetFromSettings(t *testing.T) {
	h, v, ws := examples(t)
	s := h.m.settings
	if s.reset.Disabled() {
		t.Fatal("Reset workspace… is disabled with a workspace open")
	}
	// A config of the user's, with one drum type.
	custom := "drum_types:\n  - name: Kick\n    tokens: [kick]\npad_layout:\n" + strings.Repeat("  - [Kick]\n", 16)
	if err := os.WriteFile(filepath.Join(ws.Dir, config.File), []byte(custom), 0o644); err != nil {
		t.Fatal(err)
	}
	v.resolve(ws.Dir, true)
	h.listed(ws.Kits)
	if n := len(v.ws.Config.DrumTypes); n != 1 {
		t.Fatalf("the user's config has %d drum types, want 1", n)
	}

	// Restoring the defaults opens the workspace again, with them.
	s.resetWorkspace(ws.Dir, workspace.Parts{Templates: true, Examples: true}, false)
	h.until(func() bool { return v.ws != nil && len(v.ws.Config.DrumTypes) > 1 })
	h.settle()
	if packs, _ := v.ws.Packs(); len(packs) != 0 {
		t.Errorf("packs left after removing the examples: %v", packs)
	}
	if s.reset.Disabled() {
		t.Error("Reset workspace… stays disabled after the reset")
	}

	// Forgetting it shows the intro, and Settings says there's none.
	s.resetWorkspace(ws.Dir, workspace.Parts{}, true)
	h.settle()
	if !hasText(v.body, "Set up a workspace") {
		t.Error("the workspace was forgotten, but the intro doesn't show")
	}
	if fyne.CurrentApp().Preferences().String(workspaceKey) != "" {
		t.Error("the workspace is still remembered")
	}
	if !s.reset.Disabled() || !strings.HasPrefix(s.path.Text, "None yet") {
		t.Errorf("with the workspace forgotten, Settings says %q, reset enabled %v", s.path.Text, !s.reset.Disabled())
	}
	if _, err := os.Stat(filepath.Join(ws.Dir, config.File)); err != nil {
		t.Errorf("forgetting the workspace changed its folder: %v", err)
	}
}
