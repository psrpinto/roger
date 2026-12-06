package filepane

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/driver/desktop"
	"fyne.io/fyne/v2/lang"
	"fyne.io/fyne/v2/storage"
	"fyne.io/fyne/v2/test"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"

	"github.com/psrpinto/roger-companion/internal/files"
	"github.com/psrpinto/roger-companion/internal/ui/activity"
	"github.com/psrpinto/roger-companion/internal/ui/dialogs"
)

// rooted is this computer's files, starting in home.
type rooted struct {
	files.FS
	home string
}

func (r rooted) Home() (string, error) {
	return r.home, nil
}

// harness shows a view of two folders: local, as this device's files, and
// remote, as the MPC's.
type harness struct {
	t  *testing.T
	ui chan func()
	// done is closed once the test ends.
	done          chan struct{}
	w             fyne.Window
	v             *view
	local, remote string
	// drive is a drive plugged into the MPC.
	drive string
	// noPlaces says the MPC has no storage.
	noPlaces bool
}

// do runs a function on the UI goroutine of the test running, for the panes
// and the activity.
var do func(func())

// current is the harness of the test running, which runs the updates.
var current atomic.Pointer[harness]

// TestMain sends the updates to the test running. A test's own goroutines
// may outlive it, so do is set once, for all of them.
func TestMain(m *testing.M) {
	do = func(f func()) {
		if h := current.Load(); h != nil {
			select {
			case h.ui <- f:
			case <-h.done:
			}
		}
	}
	os.Exit(m.Run())
}

func newHarness(t *testing.T) *harness {
	test.NewTempApp(t)
	h := &harness{t: t, ui: make(chan func(), 64), done: make(chan struct{}), local: t.TempDir(), remote: t.TempDir(), drive: t.TempDir()}
	current.Store(h)
	t.Cleanup(func() {
		current.CompareAndSwap(h, nil)
		close(h.done)
	})
	// The MPC's internal storage is remote, and a drive is plugged in.
	h.v = &view{body: container.NewStack(), placesOf: func(_ files.FS, system bool) []Place {
		if h.noPlaces {
			return nil
		}
		places := []Place{{Name: "Internal storage", Path: h.remote}, {Name: "BACKUP", Path: h.drive}}
		if system {
			places = append(places, Place{Name: "Whole system", Path: "/"})
		}
		return places
	}}
	h.v.center = activity.New(do)
	h.v.ExtendBaseWidget(h.v)
	h.w = test.NewTempWindow(t, h.v)
	h.w.Resize(fyne.NewSize(1000, 600))
	return h
}

// view shows this device's files and the MPC's side by side, as the Browser
// does.
type view struct {
	widget.BaseWidget
	body          *fyne.Container
	center        *activity.Center
	local, remote *Pane
	copier        *Copier
	group         *Group
	// placesOf returns the places of the MPC's files, the whole system
	// included if system is true, which says the MPC's system files show.
	placesOf func(f files.FS, system bool) []Place
	system   bool
}

func (v *view) CreateRenderer() fyne.WidgetRenderer {
	return widget.NewSimpleRenderer(v.body)
}

// show shows local next to remote, as the Browser does.
func (v *view) show(local, remote files.FS) {
	v.copier = NewCopier(v.center.Source("Browser", theme.ColorNameForeground))
	copyTo := func(label string, to **Pane) Action {
		return Action{
			Label:   label,
			Keys:    CopyKeys,
			Enabled: func(p *Pane) bool { return len(p.Selected()) > 0 && *to != nil && (*to).WritableAt((*to).Dir()) },
			Run:     func(p *Pane) { v.copier.Copy(p.FS(), p.SelectedPaths(), *to, (*to).Dir()) },
		}
	}
	v.local = New(local, Options{Title: "This device", Where: lang.L("this device"), Do: do,
		Actions: []Action{copyTo(lang.L("Copy to MPC"), &v.remote)},
		OnChange: func() {
			if v.remote != nil {
				v.remote.UpdateActions()
			}
		},
	})
	v.remote = New(remote, Options{Title: "MPC", Where: lang.L("the MPC"), Do: do,
		Places:   func() []Place { return v.placesOf(remote, v.system) },
		NoPlaces: lang.L("Couldn't find the MPC's storage."),
		Hidden:   v.system,
		Actions:  []Action{copyTo(lang.L("Copy to this device"), &v.local)},
		OnChange: func() { v.local.UpdateActions() },
	})
	v.group = NewGroup(v.copier, v.local, v.remote)
	split := container.NewHSplit(container.NewPadded(v.local), container.NewPadded(v.remote))
	v.body.Objects = []fyne.CanvasObject{split, v.group.Layer()}
	v.body.Refresh()
	v.local.Start()
	v.remote.Start()
}

// Shown lists the folders shown again, as the Browser does.
func (v *view) Shown() {
	v.local.Reload()
	v.remote.SetHidden(v.system)
	v.remote.Reload()
}

// Dropped copies the files at uris to the folder the MPC's pane shows, as the
// Browser does.
func (v *view) Dropped(uris []fyne.URI) {
	var paths []string
	for _, u := range uris {
		paths = append(paths, u.Path())
	}
	v.copier.Drop(files.Local(), paths, v.remote, v.remote.Dir())
}

// copyAction returns the action that copies to the other pane.
func (p *Pane) copyAction() *action {
	return p.extra[0]
}

// lastTask returns the last task the copies reported.
func (h *harness) lastTask() *activity.Task {
	h.t.Helper()
	tasks := h.v.center.Tasks()
	if len(tasks) == 0 {
		h.t.Fatal("no task reported")
	}
	return tasks[len(tasks)-1]
}

// show shows the panes, once their folders are listed.
func (h *harness) show() {
	h.v.show(rooted{files.Local(), h.local}, rooted{files.Local(), h.remote})
	h.until(func() bool { return h.v.local.dir != "" && h.v.remote.dir != "" })
}

// until runs updates on the UI goroutine until cond is true.
func (h *harness) until(cond func() bool) {
	h.t.Helper()
	deadline := time.After(2 * time.Second)
	for !cond() {
		select {
		case f := <-h.ui:
			f()
		case <-deadline:
			h.t.Fatal("timed out")
		}
	}
}

// idle runs updates until the copies are done.
func (h *harness) idle() {
	h.t.Helper()
	h.until(func() bool { return !h.v.copier.Busy() })
}

func write(t *testing.T, dir, name, content string) {
	t.Helper()
	p := filepath.Join(dir, name)
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

func read(t *testing.T, dir, name string) string {
	t.Helper()
	b, err := os.ReadFile(filepath.Join(dir, name))
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

func names(p *Pane) []string {
	var names []string
	for _, e := range p.entries {
		names = append(names, e.Name)
	}
	return names
}

// selectName selects the item named name in p.
func selectName(t *testing.T, p *Pane, name string) {
	t.Helper()
	i := slices.Index(names(p), name)
	if i < 0 {
		t.Fatalf("%s isn't listed in %v", name, names(p))
	}
	p.choose(i, 0)
}

// overlayButton returns the button labelled text in the dialog shown.
func (h *harness) overlayButton(text string) *dialogs.Button {
	h.t.Helper()
	top := h.w.Canvas().Overlays().Top()
	if top == nil {
		h.t.Fatal("no dialog shown")
	}
	b := find(top, func(b *dialogs.Button) bool { return b.Text == text })
	if b == nil {
		h.t.Fatalf("no %q button in the dialog", text)
	}
	return b
}

// find returns the first object of type T in o for which match is true.
func find[T fyne.CanvasObject](o fyne.CanvasObject, match func(T) bool) T {
	var zero T
	if t, ok := o.(T); ok && match(t) {
		return t
	}
	var children []fyne.CanvasObject
	switch o := o.(type) {
	case *fyne.Container:
		children = o.Objects
	case fyne.Widget:
		children = test.WidgetRenderer(o).Objects()
	}
	for _, c := range children {
		if found := find(c, match); any(found) != any(zero) {
			return found
		}
	}
	return zero
}

func TestListing(t *testing.T) {
	h := newHarness(t)
	write(t, h.local, "b.wav", "b")
	write(t, h.local, "A.wav", "a")
	write(t, h.local, ".hidden", "")
	write(t, h.local, "Project/Kit.xpj", "kit")
	h.show()

	if got, want := names(h.v.local), []string{"Project", "A.wav", "b.wav"}; !slices.Equal(got, want) {
		t.Errorf("listed %v, want %v", got, want)
	}
	if h.v.local.copyAction().disabled == false {
		t.Error("Copy enabled with nothing selected")
	}

	// Opening a folder lists it; Up goes back, with the folder selected.
	selectName(t, h.v.local, "Project")
	h.v.local.list.TypedKey(&fyne.KeyEvent{Name: fyne.KeyReturn})
	h.until(func() bool { return h.v.local.dir == filepath.Join(h.local, "Project") })
	if got := names(h.v.local); !slices.Equal(got, []string{"Kit.xpj"}) {
		t.Errorf("listed %v in Project", got)
	}
	test.Tap(h.v.local.up)
	h.until(func() bool { return h.v.local.dir == h.local })
	if e, ok := h.v.local.selectedItem(); !ok || e.Name != "Project" {
		t.Errorf("selected %v after Up, want Project", e.Name)
	}
}

func TestOpenFails(t *testing.T) {
	h := newHarness(t)
	write(t, h.local, "Gone/a", "a")
	h.show()
	gone := filepath.Join(h.local, "Gone")
	if err := os.RemoveAll(gone); err != nil {
		t.Fatal(err)
	}
	p := h.v.local
	selectName(t, p, "Gone")
	p.list.TypedKey(&fyne.KeyEvent{Name: fyne.KeyReturn})
	h.until(func() bool { return p.status.Visible() })
	want := lang.L("Couldn't open {{.Name}}.", map[string]any{"Name": gone}) + " " + lang.L("It isn't there any more.")
	if p.status.Text != want || p.dir != h.local || p.crumbs.names()[len(p.crumbs.names())-1] != filepath.Base(h.local) {
		t.Errorf("status %q in %s (%v), want %q in %s", p.status.Text, p.dir, p.crumbs.names(), want, h.local)
	}
}

func TestOpenRefused(t *testing.T) {
	h := newHarness(t)
	write(t, h.local, "Documents/kit.xpj", "kit")
	h.show()
	documents := filepath.Join(h.local, "Documents")
	var refuse atomic.Bool
	refuse.Store(true)
	h.v.local.access = func(dir string, _ error) string {
		if dir == documents && refuse.Load() {
			return "Allow it in System Settings."
		}
		return ""
	}

	// The folder opens, with why it's empty in place of its files.
	selectName(t, h.v.local, "Documents")
	h.v.local.list.TypedKey(&fyne.KeyEvent{Name: fyne.KeyReturn})
	h.until(func() bool { return h.v.local.refused })
	p := h.v.local
	if p.dir != documents || !slices.Equal(p.crumbs.names()[len(p.crumbs.names())-2:], []string{filepath.Base(h.local), "Documents"}) || len(p.entries) != 0 {
		t.Errorf("in %s with %v, want %s, empty", p.dir, names(p), documents)
	}
	if !p.refusal.Visible() || p.list.Visible() || p.refusalText.Text != "Allow it in System Settings." {
		t.Errorf("refusal shown: %v, saying %q; list shown: %v", p.refusal.Visible(), p.refusalText.Text, p.list.Visible())
	}
	if !p.newFolder.Disabled() {
		t.Error("New folder enabled in a folder the app can't list")
	}

	// Once allowed, Refresh lists it.
	refuse.Store(false)
	test.Tap(p.refresh)
	h.until(func() bool { return !p.refused })
	if got := names(p); !slices.Equal(got, []string{"kit.xpj"}) || !p.list.Visible() || p.refusal.Visible() {
		t.Errorf("listed %v after Refresh; list shown: %v, refusal shown: %v", got, p.list.Visible(), p.refusal.Visible())
	}
}

func TestCopy(t *testing.T) {
	h := newHarness(t)
	write(t, h.local, "Project/Kit.xpj", "kit")
	write(t, h.remote, "Song.wav", "song")
	h.show()

	// Upload a folder: the MPC's pane lists it, selected.
	selectName(t, h.v.local, "Project")
	h.v.local.copyAction().run()
	h.idle()
	h.until(func() bool { e, ok := h.v.remote.selectedItem(); return ok && e.Name == "Project" })
	if got := read(t, h.remote, "Project/Kit.xpj"); got != "kit" {
		t.Errorf("Kit.xpj = %q", got)
	}

	// Download a file.
	selectName(t, h.v.remote, "Song.wav")
	h.v.remote.copyAction().run()
	h.idle()
	h.until(func() bool { return slices.Contains(names(h.v.local), "Song.wav") })
	for _, task := range h.v.center.Tasks() {
		if task.Shown() || task.State() != activity.Succeeded {
			t.Errorf("a quick copy showed %v, or ended %v", task.Shown(), task.State())
		}
	}
}

// held is rooted, but its copies wait for release before they write.
type held struct {
	rooted
	release chan struct{}
}

func (h held) Create(name string) (io.WriteCloser, error) {
	<-h.release
	return h.rooted.Create(name)
}

// TestCopyShowsInActivity checks that a copy is a task in the app's activity,
// with its progress and Cancel, while it goes on.
func TestCopyShowsInActivity(t *testing.T) {
	h := newHarness(t)
	write(t, h.local, "Song.wav", "song")
	release := make(chan struct{})
	h.v.show(rooted{files.Local(), h.local}, held{rooted{files.Local(), h.remote}, release})
	h.until(func() bool { return h.v.local.dir != "" && h.v.remote.dir != "" })

	selectName(t, h.v.local, "Song.wav")
	h.v.local.copyAction().run()
	h.until(func() bool { return len(h.v.center.Tasks()) > 0 })
	task := h.lastTask()
	if want := lang.L("Copying {{.Name}} to {{.Place}}", map[string]any{"Name": "Song.wav", "Place": lang.L("the MPC")}); task.Title() != want || task.State() != activity.Running {
		t.Errorf("task %q, %v; want %q, running", task.Title(), task.State(), want)
	}
	close(release)
	h.idle()
	if task.State() != activity.Succeeded || read(t, h.remote, "Song.wav") != "song" {
		t.Errorf("task %v once copied", task.State())
	}
}

// TestCopyCancelled checks that cancelling the task stops the copy, and those
// waiting.
func TestCopyCancelled(t *testing.T) {
	h := newHarness(t)
	write(t, h.local, "Song.wav", "song")
	write(t, h.local, "Kick.wav", "kick")
	release := make(chan struct{})
	h.v.show(rooted{files.Local(), h.local}, held{rooted{files.Local(), h.remote}, release})
	h.until(func() bool { return h.v.local.dir != "" && h.v.remote.dir != "" })

	selectName(t, h.v.local, "Song.wav")
	h.v.local.copyAction().run()
	h.until(func() bool { return h.v.copier.cancel != nil })
	selectName(t, h.v.local, "Kick.wav")
	h.v.local.copyAction().run()
	h.until(func() bool { return len(h.v.copier.waiting) == 1 })
	task := h.lastTask()
	if want := lang.L("{{.Count}} more waiting", map[string]any{"Count": 1}); !strings.HasSuffix(task.Detail(), want) {
		t.Errorf("detail %q, want it to say %q", task.Detail(), want)
	}
	task.Cancel()
	close(release)
	h.idle()
	if task.State() != activity.Cancelled || len(h.v.center.Tasks()) != 1 {
		t.Errorf("task %v, %d tasks; want it cancelled, and the copy waiting dropped", task.State(), len(h.v.center.Tasks()))
	}
}

func TestCopyReplaces(t *testing.T) {
	h := newHarness(t)
	write(t, h.local, "Kit.xpj", "new")
	write(t, h.remote, "Kit.xpj", "old")
	h.show()

	selectName(t, h.v.local, "Kit.xpj")
	h.v.local.copyAction().run()
	h.until(func() bool { return h.w.Canvas().Overlays().Top() != nil })
	test.Tap(h.overlayButton(lang.L("Replace")))
	h.idle()
	if got := read(t, h.remote, "Kit.xpj"); got != "new" {
		t.Errorf("Kit.xpj = %q, want it replaced", got)
	}
}

func TestCopyFails(t *testing.T) {
	h := newHarness(t)
	write(t, h.local, "Kit.xpj", "kit")
	h.show()
	selectName(t, h.v.local, "Kit.xpj")
	// The MPC's folder is gone by the time the copy starts.
	if err := os.RemoveAll(h.remote); err != nil {
		t.Fatal(err)
	}
	h.v.local.copyAction().run()
	h.until(func() bool { tasks := h.v.center.Tasks(); return len(tasks) > 0 && tasks[0].State() == activity.Failed })
	task := h.lastTask()
	want := lang.L("Couldn't copy {{.Name}} to {{.Place}}.", map[string]any{"Name": "Kit.xpj", "Place": lang.L("the MPC")}) + " " + lang.L("It isn't there any more.")
	if task.State() != activity.Failed || !task.Shown() || task.Message() != want {
		t.Errorf("task %v, shown %v, saying %q; want it failed, saying %q", task.State(), task.Shown(), task.Message(), want)
	}
}

func TestDropped(t *testing.T) {
	h := newHarness(t)
	write(t, h.local, "Kick.wav", "kick")
	h.show()
	h.v.Dropped([]fyne.URI{storage.NewFileURI(filepath.Join(h.local, "Kick.wav"))})
	h.idle()
	h.until(func() bool { return slices.Contains(names(h.v.remote), "Kick.wav") })
}

// TestDroppedTogether checks that items dropped together are copied as one,
// after one question about those already there.
func TestDroppedTogether(t *testing.T) {
	h := newHarness(t)
	write(t, h.local, "Kick.wav", "new")
	write(t, h.local, "Snare.wav", "snare")
	write(t, h.local, "Project/Kit.xpj", "kit")
	write(t, h.remote, "Kick.wav", "old")
	write(t, h.remote, "Project/Other.xpj", "other")
	h.show()

	var uris []fyne.URI
	for _, name := range []string{"Kick.wav", "Snare.wav", "Project"} {
		uris = append(uris, storage.NewFileURI(filepath.Join(h.local, name)))
	}
	h.v.Dropped(uris)
	h.until(func() bool { return h.w.Canvas().Overlays().Top() != nil })
	if n := len(h.w.Canvas().Overlays().List()); n != 1 {
		t.Fatalf("%d questions, want 1", n)
	}
	want := lang.L("These are already there: {{.Names}}. Files will be replaced. Folders will be merged: files in them with the same names as the ones copied will be replaced.", map[string]any{"Names": "Kick.wav, Project"})
	if find(h.w.Canvas().Overlays().Top(), func(l *widget.Label) bool { return l.Text == want }) == nil {
		t.Errorf("no question saying %q", want)
	}
	// The copy starts as Replace is tapped.
	test.Tap(h.overlayButton(lang.L("Replace")))
	if n := len(h.v.copier.waiting); h.v.copier.cancel == nil || n != 0 {
		t.Errorf("%d copies waiting, want one copy of all under way", n)
	}
	if want := lang.L("Copying {{.Name}} to {{.Place}}", map[string]any{"Name": lang.L("{{.Count}} items", map[string]any{"Count": 3}), "Place": lang.L("the MPC")}); h.lastTask().Title() != want {
		t.Errorf("title %q, want %q", h.lastTask().Title(), want)
	}
	h.idle()
	for name, want := range map[string]string{"Kick.wav": "new", "Snare.wav": "snare", "Project/Kit.xpj": "kit", "Project/Other.xpj": "other"} {
		if got := read(t, h.remote, name); got != want {
			t.Errorf("%s = %q, want %q", name, got, want)
		}
	}
}

// TestMultipleSelection checks that items are selected as in Finder and
// Explorer: a tap selects one, the shortcut key adds or takes out, Shift
// selects a range, and Select All selects everything.
func TestMultipleSelection(t *testing.T) {
	h := newHarness(t)
	for _, name := range []string{"a.wav", "b.wav", "c.wav", "d.wav"} {
		write(t, h.remote, name, name)
	}
	h.show()
	p := h.v.remote
	check := func(step string, want ...string) {
		t.Helper()
		if got := p.selectedNames(); !slices.Equal(got, want) {
			t.Errorf("%s: selected %v, want %v", step, got, want)
		}
	}

	p.choose(1, 0)
	p.choose(3, fyne.KeyModifierShift)
	check("Shift", "b.wav", "c.wav", "d.wav")
	if !p.rename.disabled || p.remove.disabled || p.copyAction().disabled {
		t.Error("with several selected, Rename isn't the only action disabled")
	}
	p.choose(2, fyne.KeyModifierShortcutDefault)
	check("taking one out", "b.wav", "d.wav")
	p.choose(0, fyne.KeyModifierShortcutDefault)
	check("adding one", "a.wav", "b.wav", "d.wav")
	p.choose(2, 0)
	check("a tap", "c.wav")
	if p.rename.disabled {
		t.Error("Rename disabled with one selected")
	}
	p.list.TypedShortcut(&fyne.ShortcutSelectAll{})
	check("Select All", "a.wav", "b.wav", "c.wav", "d.wav")

	// A modified tap on a row selects through the modifiers, and a second
	// one doesn't open it.
	defer func(f func() fyne.KeyModifier) { keyModifiers = f }(keyModifiers)
	keyModifiers = func() fyne.KeyModifier { return fyne.KeyModifierShortcutDefault }
	r := newRow(p.tapped, func(widget.ListItemID) { t.Error("a modified tap opened the item") })
	r.set(0, p.entries[0], true)
	test.Tap(r)
	test.Tap(r)
	check("two modified taps", "a.wav", "b.wav", "c.wav", "d.wav")

	// Refresh keeps the selection.
	p.choose(0, 0)
	p.choose(3, fyne.KeyModifierShortcutDefault)
	p.Reload()
	h.until(func() bool { return p.loads > 0 && len(p.selected) == 2 })
	check("Refresh", "a.wav", "d.wav")
}

// TestArrowKeys checks that the arrow keys move the selection as in Finder:
// past the selection's ends, and with Shift, moving the end away from the
// anchor.
func TestArrowKeys(t *testing.T) {
	h := newHarness(t)
	for _, name := range []string{"a.wav", "b.wav", "c.wav", "d.wav"} {
		write(t, h.remote, name, name)
	}
	h.show()
	p := h.v.remote
	defer func(f func() fyne.KeyModifier) { keyModifiers = f }(keyModifiers)
	var mods fyne.KeyModifier
	keyModifiers = func() fyne.KeyModifier { return mods }
	key := func(name fyne.KeyName, m fyne.KeyModifier, want ...string) {
		t.Helper()
		mods = m
		p.list.TypedKey(&fyne.KeyEvent{Name: name})
		if got := p.selectedNames(); !slices.Equal(got, want) {
			t.Errorf("after %s with %v: selected %v, want %v", name, m, got, want)
		}
	}

	key(fyne.KeyUp, 0, "d.wav")
	clear(p.selected)
	key(fyne.KeyDown, 0, "a.wav")
	key(fyne.KeyDown, 0, "b.wav")
	key(fyne.KeyDown, fyne.KeyModifierShift, "b.wav", "c.wav")
	key(fyne.KeyDown, fyne.KeyModifierShift, "b.wav", "c.wav", "d.wav")
	key(fyne.KeyDown, fyne.KeyModifierShift, "b.wav", "c.wav", "d.wav")
	key(fyne.KeyUp, fyne.KeyModifierShift, "b.wav", "c.wav")
	key(fyne.KeyUp, fyne.KeyModifierShift, "b.wav")
	key(fyne.KeyUp, fyne.KeyModifierShift, "a.wav", "b.wav")
	key(fyne.KeyDown, 0, "c.wav")
	key(fyne.KeyDown, 0, "d.wav")
	key(fyne.KeyDown, 0, "d.wav")

	// Past the ends of a selection with a gap in it.
	p.choose(1, 0)
	p.choose(3, fyne.KeyModifierShortcutDefault)
	key(fyne.KeyUp, 0, "a.wav")

	// Return opens the one item left after taking others out.
	if err := os.Mkdir(filepath.Join(h.remote, "e"), 0o755); err != nil {
		t.Fatal(err)
	}
	p.Reload()
	h.until(func() bool { return len(p.entries) == 5 })
	e := slices.IndexFunc(p.entries, func(e files.Entry) bool { return e.Name == "e" })
	p.choose(e, 0)
	p.choose((e+1)%5, fyne.KeyModifierShortcutDefault)
	p.choose((e+1)%5, fyne.KeyModifierShortcutDefault)
	p.list.TypedKey(&fyne.KeyEvent{Name: fyne.KeyReturn})
	h.until(func() bool { return p.fs.Base(p.dir) == "e" })
}

// TestCopyMultiple checks that the items selected are copied as one, and
// selected where they were copied to.
func TestCopyMultiple(t *testing.T) {
	h := newHarness(t)
	write(t, h.local, "Kick.wav", "kick")
	write(t, h.local, "Snare.wav", "snare")
	write(t, h.local, "Project/Kit.xpj", "kit")
	h.show()
	p := h.v.local
	selectName(t, p, "Project")
	p.choose(slices.Index(names(p), "Snare.wav"), fyne.KeyModifierShortcutDefault)
	p.copyAction().run()
	h.until(func() bool { return h.v.copier.task != nil })
	if want := lang.L("Copying {{.Name}} to {{.Place}}", map[string]any{"Name": lang.L("{{.Count}} items", map[string]any{"Count": 2}), "Place": lang.L("the MPC")}); h.lastTask().Title() != want {
		t.Errorf("title %q, want %q", h.lastTask().Title(), want)
	}
	h.idle()
	h.until(func() bool { return len(h.v.remote.selected) == 2 })
	if got := h.v.remote.selectedNames(); !slices.Equal(got, []string{"Project", "Snare.wav"}) {
		t.Errorf("selected %v after the copy", got)
	}
	if slices.Contains(names(h.v.remote), "Kick.wav") {
		t.Error("Kick.wav was copied, unselected")
	}
	if got := read(t, h.remote, "Project/Kit.xpj"); got != "kit" {
		t.Errorf("Kit.xpj = %q", got)
	}
}

// TestDeleteMultiple checks that the items selected are deleted after one
// question.
func TestDeleteMultiple(t *testing.T) {
	h := newHarness(t)
	write(t, h.remote, "Kick.wav", "kick")
	write(t, h.remote, "Snare.wav", "snare")
	write(t, h.remote, "Project/Kit.xpj", "kit")
	h.show()
	p := h.v.remote
	selectName(t, p, "Kick.wav")
	p.choose(slices.Index(names(p), "Project"), fyne.KeyModifierShift)
	p.remove.run()
	if n := len(h.w.Canvas().Overlays().List()); n != 1 {
		t.Fatalf("%d questions, want 1", n)
	}
	want := lang.L("These will be deleted from {{.Place}}, folders with everything in them: {{.Names}}. This can't be undone.", map[string]any{"Names": "Project, Kick.wav", "Place": lang.L("the MPC")})
	if find(h.w.Canvas().Overlays().Top(), func(l *widget.Label) bool { return l.Text == want }) == nil {
		t.Errorf("no question saying %q", want)
	}
	test.Tap(h.overlayButton(lang.L("Delete")))
	h.until(func() bool { return slices.Equal(names(p), []string{"Snare.wav"}) })
}

func TestReplaceQuestion(t *testing.T) {
	test.NewTempApp(t)
	file := func(name string) files.Entry { return files.Entry{Name: name} }
	var many []files.Entry
	for _, name := range []string{"1.wav", "2.wav", "3.wav", "4.wav", "5.wav", "6.wav", "7.wav"} {
		many = append(many, file(name))
	}
	title, message := replaceQuestion(many)
	if title != lang.L("Replace files?") {
		t.Errorf("title %q", title)
	}
	names := lang.L("{{.Names}} and {{.Count}} more", map[string]any{"Names": "1.wav, 2.wav, 3.wav, 4.wav, 5.wav", "Count": 2})
	if want := lang.L("These files are already there: {{.Names}}. They will be replaced.", map[string]any{"Names": names}); message != want {
		t.Errorf("message %q, want %q", message, want)
	}
}

func TestChanges(t *testing.T) {
	h := newHarness(t)
	write(t, h.remote, "Kit.xpj", "kit")
	h.show()
	p := h.v.remote

	// New folder: Create waits for a valid name, then it's listed,
	// selected.
	test.Tap(p.newFolder)
	entry := find(h.w.Canvas().Overlays().Top(), func(*nameEntry) bool { return true })
	if !h.overlayButton(lang.L("Create")).Disabled() {
		t.Error("Create enabled with no name")
	}
	entry.SetText("a/b")
	problem := find(h.w.Canvas().Overlays().Top(), func(l *widget.Label) bool { return l.Text == lang.L("A name can't contain / or \\.") })
	if problem == nil || !problem.Visible() || !h.overlayButton(lang.L("Create")).Disabled() {
		t.Error("an invalid name isn't refused")
	}
	entry.SetText("Samples")
	if problem.Visible() {
		t.Error("the problem still shows for a valid name")
	}
	test.Tap(h.overlayButton(lang.L("Create")))
	h.until(func() bool { e, ok := p.selectedItem(); return ok && e.Name == "Samples" })

	// Rename.
	selectName(t, p, "Kit.xpj")
	p.rename.run()
	entry = find(h.w.Canvas().Overlays().Top(), func(*nameEntry) bool { return true })
	if entry.Text != "Kit.xpj" {
		t.Errorf("rename starts with %q", entry.Text)
	}
	entry.SetText("Drums.xpj")
	test.Tap(h.overlayButton(lang.L("Rename")))
	h.until(func() bool { e, ok := p.selectedItem(); return ok && e.Name == "Drums.xpj" })

	// Renaming onto something that exists says so.
	p.rename.run()
	find(h.w.Canvas().Overlays().Top(), func(*nameEntry) bool { return true }).SetText("Samples")
	test.Tap(h.overlayButton(lang.L("Rename")))
	h.until(func() bool { return p.status.Visible() })
	want := lang.L("Couldn't rename {{.Name}}.", map[string]any{"Name": "Drums.xpj"}) + " " + lang.L("Something with that name is already there.")
	if p.status.Text != want {
		t.Errorf("status %q, want %q", p.status.Text, want)
	}

	// Delete, once confirmed.
	selectName(t, p, "Samples")
	p.remove.run()
	test.Tap(h.overlayButton(lang.L("Delete")))
	h.until(func() bool { return !slices.Contains(names(p), "Samples") })
	if _, err := os.Stat(filepath.Join(h.remote, "Samples")); !os.IsNotExist(err) {
		t.Errorf("Samples is still there: %v", err)
	}
}

// TestShortcuts checks that F2 renames the item selected, the delete keys
// delete those selected, F5 copies them to the other pane and ⇧⌘N and F7 ask
// for a new folder's name, only when they can, and that the right-click menu
// shows these keys.
func TestShortcuts(t *testing.T) {
	h := newHarness(t)
	write(t, h.remote, "Kick.wav", "kick")
	write(t, h.remote, "Snare.wav", "snare")
	h.show()
	p := h.v.remote
	// press sends s to the list as the window does: a key without a
	// modifier as a key, others as a shortcut.
	press := func(s fyne.KeyboardShortcut) {
		if s.Mod() == 0 {
			p.list.TypedKey(&fyne.KeyEvent{Name: s.Key()})
		} else {
			p.list.TypedShortcut(s)
		}
	}
	asked := func() string {
		top := h.w.Canvas().Overlays().Top()
		if top == nil {
			return ""
		}
		h.w.Canvas().Overlays().Remove(top)
		if find(top, func(*nameEntry) bool { return true }) != nil {
			return "rename"
		}
		return "delete"
	}

	selectName(t, p, "Kick.wav")
	press(renameKeys[0])
	if got := asked(); got != "rename" {
		t.Errorf("F2 with one item selected asked %q", got)
	}
	for _, k := range deleteKeys() {
		press(k)
		if got := asked(); got != "delete" {
			t.Errorf("%s asked %q", k.ShortcutName(), got)
		}
	}
	m := p.itemMenu()
	if m.Items[0].Shortcut != CopyKeys[0] || m.Items[1].Shortcut != renameKeys[0] || m.Items[2].Shortcut == nil || m.Items[2].Shortcut.ShortcutName() != deleteKeys()[0].ShortcutName() {
		t.Error("the menu doesn't show the shortcuts")
	}

	// Rename needs exactly one item; other keys do nothing.
	p.selectAll()
	press(renameKeys[0])
	press(&desktop.CustomShortcut{KeyName: fyne.KeyF3})
	if got := asked(); got != "" {
		t.Errorf("F2 with two items selected, or F3, asked %q", got)
	}
	press(deleteKeys()[0])
	if got := asked(); got != "delete" {
		t.Errorf("the delete key with two items selected asked %q", got)
	}

	press(CopyKeys[0])
	h.until(func() bool { return slices.Equal(names(h.v.local), []string{"Kick.wav", "Snare.wav"}) })

	for _, k := range newFolderKeys {
		press(k)
		if got := asked(); got != "rename" {
			t.Errorf("%s asked %q, want a name", k.ShortcutName(), got)
		}
	}
	if got := p.folderMenu().Items[0].Shortcut; got != newFolderKeys[0] {
		t.Errorf("the folder's menu shows %v for New folder", got)
	}
}

// TestMenuKeys checks that ⌃↩, Shift+F10 and the Menu key show the
// right-click menu: below the first item selected, keeping the selection,
// or, with nothing selected, the folder's.
func TestMenuKeys(t *testing.T) {
	h := newHarness(t)
	write(t, h.remote, "Kick.wav", "kick")
	write(t, h.remote, "Snare.wav", "snare")
	h.show()
	p := h.v.remote
	defer func(f func() fyne.KeyModifier) { keyModifiers = f }(keyModifiers)
	var mods fyne.KeyModifier
	keyModifiers = func() fyne.KeyModifier { return mods }
	// menu returns the menu shown, closing it, or nil.
	menu := func() *widget.PopUpMenu {
		top := h.w.Canvas().Overlays().Top()
		if top == nil {
			return nil
		}
		h.w.Canvas().Overlays().Remove(top)
		return find(top, func(*widget.PopUpMenu) bool { return true })
	}
	keys := map[string]func(){
		"⌃↩": func() {
			p.list.TypedShortcut(&desktop.CustomShortcut{KeyName: fyne.KeyReturn, Modifier: fyne.KeyModifierControl})
		},
		// The window sends a key held with Shift alone as a key.
		"Shift+F10": func() {
			mods = fyne.KeyModifierShift
			p.list.TypedKey(&fyne.KeyEvent{Name: fyne.KeyF10})
			mods = 0
		},
		"Menu": func() { p.list.TypedKey(&fyne.KeyEvent{Name: desktop.KeyMenu}) },
	}
	for name, press := range keys {
		p.selectAll()
		press()
		m := menu()
		if m == nil || len(m.Items) != 3 {
			t.Fatalf("%s: shown %v, want the menu of the items selected", name, m)
		}
		if got := p.selectedNames(); !slices.Equal(got, []string{"Kick.wav", "Snare.wav"}) {
			t.Errorf("%s: selected %v after", name, got)
		}
		var first *row
		for r := range p.rows {
			if r.id == 0 && r.Visible() {
				first = r
			}
		}
		rowPos := fyne.CurrentApp().Driver().AbsolutePositionForObject(first)
		if want := rowPos.Y + first.Size().Height; m.Position().Y != want {
			t.Errorf("%s: menu at y %v, want %v, below the first row", name, m.Position().Y, want)
		}

		clear(p.selected)
		press()
		if m := menu(); m == nil || len(m.Items) != 2 {
			t.Errorf("%s with nothing selected: shown %v, want the folder's menu", name, m)
		}
	}

	// Other keys held with Shift don't show it.
	mods = fyne.KeyModifierShift
	p.list.TypedKey(&fyne.KeyEvent{Name: fyne.KeyF9})
	mods = 0
	if m := menu(); m != nil {
		t.Error("Shift+F9 showed the menu")
	}
}

func TestEscCancels(t *testing.T) {
	h := newHarness(t)
	write(t, h.remote, "Kit.xpj", "kit")
	h.show()
	p := h.v.remote
	selectName(t, p, "Kit.xpj")

	// The name's entry has the focus, so it takes Esc itself.
	p.rename.run()
	entry := find(h.w.Canvas().Overlays().Top(), func(*nameEntry) bool { return true })
	entry.SetText("Drums.xpj")
	entry.TypedKey(&fyne.KeyEvent{Name: fyne.KeyEscape})
	if h.w.Canvas().Overlays().Top() != nil {
		t.Fatal("Esc didn't close the rename dialog")
	}

	// A confirmation's action has the focus, so it takes Esc itself.
	p.remove.run()
	h.w.Canvas().Focused().TypedKey(&fyne.KeyEvent{Name: fyne.KeyEscape})
	if h.w.Canvas().Overlays().Top() != nil {
		t.Fatal("Esc didn't close the delete dialog")
	}
	if _, err := os.Stat(filepath.Join(h.remote, "Kit.xpj")); err != nil {
		t.Errorf("Kit.xpj changed after Esc: %v", err)
	}
}

func TestDialogKeys(t *testing.T) {
	h := newHarness(t)
	write(t, h.remote, "Kit.xpj", "kit")
	h.show()
	p := h.v.remote
	selectName(t, p, "Kit.xpj")
	press := func(name fyne.KeyName) { h.w.Canvas().Focused().TypedKey(&fyne.KeyEvent{Name: name}) }
	focused := func() string {
		b, ok := h.w.Canvas().Focused().(*dialogs.Button)
		if !ok {
			t.Fatalf("%T has the focus, want a dialog button", h.w.Canvas().Focused())
		}
		return b.Text
	}

	// The action has the focus; Left and Right move it, stopping at the ends.
	p.remove.run()
	for _, step := range []struct {
		key  fyne.KeyName
		want string
	}{
		{"", lang.L("Delete")},
		{fyne.KeyRight, lang.L("Delete")},
		{fyne.KeyLeft, lang.L("Cancel")},
		{fyne.KeyLeft, lang.L("Cancel")},
		{fyne.KeyRight, lang.L("Delete")},
		{fyne.KeyLeft, lang.L("Cancel")},
	} {
		if step.key != "" {
			press(step.key)
		}
		if got := focused(); got != step.want {
			t.Fatalf("after %q, %s has the focus, want %s", step.key, got, step.want)
		}
	}

	// Return presses the one with the focus.
	press(fyne.KeyReturn)
	if h.w.Canvas().Overlays().Top() != nil {
		t.Fatal("Return on Cancel didn't close the dialog")
	}
	if _, err := os.Stat(filepath.Join(h.remote, "Kit.xpj")); err != nil {
		t.Fatalf("Kit.xpj changed after Cancel: %v", err)
	}
	p.remove.run()
	press(fyne.KeyReturn)
	h.until(func() bool { return !slices.Contains(names(p), "Kit.xpj") })
	if _, err := os.Stat(filepath.Join(h.remote, "Kit.xpj")); !os.IsNotExist(err) {
		t.Errorf("Return on Delete didn't delete Kit.xpj: %v", err)
	}
}

func TestRowOpensOnSecondTap(t *testing.T) {
	test.NewTempApp(t)
	var chosen, opened int
	r := newRow(func(widget.ListItemID, fyne.KeyModifier) { chosen++ }, func(widget.ListItemID) { opened++ })
	r.set(0, files.Entry{Name: "Project", Mode: os.ModeDir}, false)
	test.Tap(r)
	if chosen != 1 || opened != 0 {
		t.Fatalf("one tap chose %d times and opened %d times", chosen, opened)
	}
	test.Tap(r)
	if chosen != 2 || opened != 1 {
		t.Fatalf("a second tap chose %d times and opened %d times", chosen, opened)
	}
	// Showing another item starts over.
	r.set(1, files.Entry{Name: "Kit.xpj"}, false)
	test.Tap(r)
	if opened != 1 {
		t.Fatal("a tap on another item opened it")
	}
}

func TestValidName(t *testing.T) {
	for name, valid := range map[string]bool{"Kit.xpj": true, " ": false, "a/b": false, `a\b`: false, "..": false} {
		if got := validName(name) == nil; got != valid {
			t.Errorf("validName(%q) valid = %v, want %v", name, got, valid)
		}
	}
}

func TestFormatSize(t *testing.T) {
	for n, want := range map[int64]string{1: "1 byte", 999: "999 bytes", 1000: "1.0 KB", 12_345: "12 KB", 999_600: "1.0 MB", 4_200_000_000: "4.2 GB"} {
		if got := formatSize(n); got != want {
			t.Errorf("formatSize(%d) = %q, want %q", n, got, want)
		}
	}
}

// places returns the names of the places p's menu offers, and the one
// checked.
func places(p *Pane) (names []string, checked string) {
	if p.crumbs.menu == nil {
		return nil, ""
	}
	for _, item := range p.crumbs.menu.Items {
		names = append(names, item.Label)
		if item.Checked {
			checked = item.Label
		}
	}
	return names, checked
}

// choosePlace chooses the place named name in p's menu.
func choosePlace(t *testing.T, p *Pane, name string) {
	t.Helper()
	for _, item := range p.crumbs.menu.Items {
		if item.Label == name {
			item.Action()
			return
		}
	}
	t.Fatalf("no place %q", name)
}

func TestPlaces(t *testing.T) {
	h := newHarness(t)
	write(t, h.remote, "Project/Kit.xpj", "kit")
	write(t, h.remote, ".hidden", "")
	write(t, h.drive, "Backup.xpj", "backup")
	h.show()
	p := h.v.remote

	// The pane starts in the first place, without hidden files, and can't go
	// above it.
	if all, checked := places(p); p.dir != h.remote || !slices.Equal(all, []string{"Internal storage", "BACKUP"}) || checked != "Internal storage" {
		t.Fatalf("started in %s, places %v (%q)", p.dir, all, checked)
	}
	if got := names(p); !slices.Equal(got, []string{"Project"}) {
		t.Errorf("listed %v", got)
	}
	if !p.up.Disabled() {
		t.Error("Up enabled at the top of a place")
	}
	p.open(0)
	h.until(func() bool { return p.dir == filepath.Join(h.remote, "Project") })
	if _, checked := places(p); p.up.Disabled() || checked != "Internal storage" {
		t.Errorf("in a folder of a place: Up disabled %v, place %q", p.up.Disabled(), checked)
	}

	// The breadcrumbs start at the place, by its name, which shows the menu.
	if got := p.crumbs.names(); !slices.Equal(got, []string{"Internal storage", "Project"}) {
		t.Errorf("breadcrumbs %v in Project", got)
	}
	test.Tap(p.crumbs.items[0].(*widget.Button))
	if find(h.w.Canvas().Overlays().Top(), func(*widget.PopUpMenu) bool { return true }) == nil {
		t.Fatal("the place shows no menu")
	}
	h.w.Canvas().Overlays().Top().Hide()

	// The menu goes to another place.
	choosePlace(t, p, "BACKUP")
	h.until(func() bool { return p.dir == h.drive })
	if got := names(p); !slices.Equal(got, []string{"Backup.xpj"}) {
		t.Errorf("listed %v on the drive", got)
	}
	if got := p.crumbs.names(); !slices.Equal(got, []string{"BACKUP"}) {
		t.Errorf("breadcrumbs %v at the top of the drive", got)
	}

	// Choosing the place shown goes to its top.
	choosePlace(t, p, "Internal storage")
	h.until(func() bool { return p.dir == h.remote })
	p.open(0)
	h.until(func() bool { return p.dir == filepath.Join(h.remote, "Project") })
	choosePlace(t, p, "Internal storage")
	h.until(func() bool { return p.dir == h.remote })

	// With a single place, its crumb opens it, with no menu.
	h.v.placesOf = func(files.FS, bool) []Place { return []Place{{Name: "Internal storage", Path: h.remote}} }
	p.open(0)
	h.until(func() bool { return p.dir == filepath.Join(h.remote, "Project") })
	p.Reload()
	h.until(func() bool { return len(p.roots) == 1 && p.crumbs.menu == nil })
	test.Tap(p.crumbs.items[0].(*widget.Button))
	h.until(func() bool { return p.dir == h.remote })
}

func TestBreadcrumbs(t *testing.T) {
	h := newHarness(t)
	h.show()
	p := h.v.local

	// This device's start at the computer.
	if got := p.crumbs.crumbs[0]; got.path != filepath.VolumeName(h.local)+string(filepath.Separator) || got.icon == nil {
		t.Errorf("first crumb %+v", got)
	}

	// Too narrow for them all, the first ones fold into the … button,
	// which lists them; the folder shown stays.
	var opened string
	b := newBreadcrumbs(func(dir string) { opened = dir })
	b.set([]crumb{{name: "", icon: theme.ComputerIcon(), path: "/"}, {name: "Users", path: "/Users"}, {name: "someone", path: "/Users/someone"},
		{name: "Music", path: "/Users/someone/Music"}, {name: "Samples", path: "/Users/someone/Music/Samples"}}, nil)
	w := test.NewTempWindow(t, b)
	w.Resize(fyne.NewSize(1000, 60))
	if b.folded != 0 || b.more.Visible() {
		t.Errorf("%d folded with room for all", b.folded)
	}
	w.Resize(fyne.NewSize(b.MinSize().Width+120, 60))
	if b.folded == 0 || !b.more.Visible() || !b.current.Visible() || b.items[0].Visible() {
		t.Fatalf("%d folded when narrow; … shown: %v", b.folded, b.more.Visible())
	}
	test.Tap(b.more)
	menu := find(w.Canvas().Overlays().Top(), func(*widget.PopUpMenu) bool { return true })
	if menu == nil {
		t.Fatal("… shows no menu")
	}
	b.onOpen(b.crumbs[0].path)
	if opened != "/" {
		t.Errorf("opened %q", opened)
	}
	w.Canvas().Overlays().Top().Hide()

	// A places menu on the first crumb stays; the crumbs after it fold.
	b.set([]crumb{{name: "Internal storage", path: "/sdcard"}, {name: "Projects", path: "/sdcard/Projects"}, {name: "Drums", path: "/sdcard/Projects/Drums"},
		{name: "Kits", path: "/sdcard/Projects/Drums/Kits"}}, fyne.NewMenu("", fyne.NewMenuItem("Internal storage", nil)))
	w.Resize(fyne.NewSize(b.MinSize().Width+40, 60))
	if b.folded == 0 || !b.items[0].Visible() || !b.more.Visible() || b.items[1].Visible() {
		t.Fatalf("%d folded after the places menu; menu shown: %v", b.folded, b.items[0].Visible())
	}
	if got := b.foldedMenu().Items[0].Label; got != "Projects" {
		t.Errorf("… lists %q first", got)
	}
}

func TestSystemFiles(t *testing.T) {
	h := newHarness(t)
	write(t, h.remote, ".hidden", "")
	h.show()
	p := h.v.remote

	h.v.system = true
	h.v.Shown()
	h.until(func() bool { return slices.Contains(names(p), ".hidden") })
	if all, _ := places(p); p.up.Disabled() || !slices.Contains(all, "Whole system") {
		t.Fatalf("with system files: Up disabled %v, places %v", p.up.Disabled(), all)
	}
	test.Tap(p.up)
	h.until(func() bool { return p.dir == filepath.Dir(h.remote) })
	if _, checked := places(p); checked != "Whole system" {
		t.Errorf("place %q above the internal storage", checked)
	}

	// Turned off again, the pane goes back to the first place.
	h.v.system = false
	h.v.Shown()
	h.until(func() bool { return p.dir == h.remote && !slices.Contains(names(p), ".hidden") })
}

func TestNoPlaces(t *testing.T) {
	h := newHarness(t)
	h.noPlaces = true
	h.v.show(rooted{files.Local(), h.local}, rooted{files.Local(), h.remote})
	h.until(func() bool { return h.v.remote.status.Visible() })
	if h.v.remote.status.Text != lang.L("Couldn't find the MPC's storage.") || !h.v.remote.newFolder.Disabled() {
		t.Errorf("status %q, New folder disabled %v", h.v.remote.status.Text, h.v.remote.newFolder.Disabled())
	}
}

func TestReadOnlyPlace(t *testing.T) {
	h := newHarness(t)
	factory := t.TempDir()
	write(t, factory, "Sounds/Kick.wav", "kick")
	write(t, h.local, "Song.wav", "song")
	h.v.placesOf = func(files.FS, bool) []Place {
		return []Place{{Name: "Internal storage", Path: h.remote}, {Name: "Factory content", Path: factory, ReadOnly: true}}
	}
	h.show()
	p := h.v.remote
	selectName(t, h.v.local, "Song.wav")
	if h.v.local.copyAction().disabled {
		t.Fatal("Copy to MPC disabled with the internal storage shown")
	}
	if p.path.Text != h.remote || p.readOnly.Visible() {
		t.Errorf("status bar says %q, read-only %v, in the internal storage", p.path.Text, p.readOnly.Visible())
	}

	// In a read-only place, and in its folders, nothing changes it, and
	// nothing is copied there; copying from it still works.
	choosePlace(t, p, "Factory content")
	h.until(func() bool { return p.dir == factory })
	for _, dir := range []string{factory, filepath.Join(factory, "Sounds")} {
		if dir != factory {
			p.open(0)
			h.until(func() bool { return p.dir == dir })
		}
		selectName(t, p, names(p)[0])
		if !p.newFolder.Disabled() || !p.rename.disabled || !p.remove.disabled || !h.v.local.copyAction().disabled {
			t.Errorf("in %s: New folder %v, Rename %v, Delete %v, Copy to MPC %v enabled", dir,
				!p.newFolder.Disabled(), !p.rename.disabled, !p.remove.disabled, !h.v.local.copyAction().disabled)
		}
		if p.copyAction().disabled {
			t.Errorf("in %s: Copy to this device disabled", dir)
		}
		p.shortcut(deleteKeys()[0])
		if h.w.Canvas().Overlays().Top() != nil {
			t.Errorf("in %s: the delete key asked to delete", dir)
		}
		if p.path.Text != dir || !p.readOnly.Visible() {
			t.Errorf("in %s: status bar says %q, read-only %v", dir, p.path.Text, p.readOnly.Visible())
		}
	}
	h.v.Dropped([]fyne.URI{storage.NewFileURI(filepath.Join(h.local, "Song.wav"))})
	h.idle()
	if _, err := os.Stat(filepath.Join(factory, "Sounds", "Song.wav")); err == nil || !p.status.Visible() {
		t.Errorf("a drop copied to the read-only place, or said nothing (status shown: %v)", p.status.Visible())
	}
	p.hideStatus()
	r := h.dragTo(h.v.local, "Song.wav", p, true)
	if p.target.Visible() {
		t.Error("the read-only place shows it would take what's dragged")
	}
	r.DragEnd()
	h.idle()
	if _, err := os.Stat(filepath.Join(factory, "Sounds", "Song.wav")); err == nil || !p.status.Visible() {
		t.Errorf("a drag copied to the read-only place, or said nothing (status shown: %v)", p.status.Visible())
	}
	// Nothing moves within it either.
	p.hideStatus()
	h.dragAt(p, "Kick.wav", h.crumbAt(p, "Factory content"), false)
	if !p.status.Visible() {
		t.Error("a move in the read-only place said nothing")
	}
	if _, err := os.Stat(filepath.Join(factory, "Kick.wav")); err == nil {
		t.Error("a move in the read-only place moved")
	}
	p.copyAction().run()
	h.idle()
	h.until(func() bool { return slices.Contains(names(h.v.local), "Kick.wav") })
	if got := read(t, h.local, "Kick.wav"); got != "kick" {
		t.Errorf("copied %q from the read-only place", got)
	}
}

// dragTo drags the item named name in from over to's list, below its items,
// as the pointer would, and returns the row dragged. It drops it there unless
// held is true.
func (h *harness) dragTo(from *Pane, name string, to *Pane, held bool) *row {
	h.t.Helper()
	at := fyne.CurrentApp().Driver().AbsolutePositionForObject(to.listing).Add(fyne.NewPos(to.listing.Size().Width/2, to.listing.Size().Height-10))
	return h.dragAt(from, name, at, held)
}

// dragAt drags the item named name in from to at, a position in the canvas,
// and returns the row dragged. It drops it there unless held is true.
func (h *harness) dragAt(from *Pane, name string, at fyne.Position, held bool) *row {
	h.t.Helper()
	i := slices.Index(names(from), name)
	r := find(from.list, func(r *row) bool { return r.id == i && r.Visible() })
	if r == nil {
		h.t.Fatalf("no row of %s shown", name)
	}
	for _, step := range []fyne.Position{fyne.CurrentApp().Driver().AbsolutePositionForObject(r), at} {
		r.Dragged(&fyne.DragEvent{PointEvent: fyne.PointEvent{AbsolutePosition: step}})
	}
	if !held {
		r.DragEnd()
	}
	return r
}

// rowAt returns the middle of the row of the item named name in p, in the
// canvas.
func (h *harness) rowAt(p *Pane, name string) fyne.Position {
	h.t.Helper()
	i := slices.Index(names(p), name)
	r := find(p.list, func(r *row) bool { return r.id == i && r.Visible() })
	if r == nil {
		h.t.Fatalf("no row of %s shown", name)
	}
	return fyne.CurrentApp().Driver().AbsolutePositionForObject(r).Add(fyne.NewPos(r.Size().Width/2, r.Size().Height/2))
}

// crumbAt returns the middle of p's breadcrumb named name, in the canvas.
func (h *harness) crumbAt(p *Pane, name string) fyne.Position {
	h.t.Helper()
	i := slices.Index(p.crumbs.names(), name)
	if i < 0 || !p.crumbs.items[i].Visible() {
		h.t.Fatalf("no crumb %s shown in %v", name, p.crumbs.names())
	}
	o := p.crumbs.items[i]
	return fyne.CurrentApp().Driver().AbsolutePositionForObject(o).Add(fyne.NewPos(o.Size().Width/2, o.Size().Height/2))
}

// TestDrag checks that items dragged from one pane to the other are copied
// there, as the copy buttons copy them: an item not selected on its own,
// otherwise everything selected.
func TestDrag(t *testing.T) {
	h := newHarness(t)
	write(t, h.local, "Kick.wav", "kick")
	write(t, h.local, "Snare.wav", "snare")
	write(t, h.local, "Project/Kit.xpj", "kit")
	h.show()
	p := h.v.local

	// While dragged, the item shows next to the pointer, and the MPC's
	// pane shows it would take it.
	selectName(t, p, "Project")
	r := h.dragTo(p, "Kick.wav", h.v.remote, true)
	if got := p.selectedNames(); !slices.Equal(got, []string{"Kick.wav"}) {
		t.Errorf("dragging an item not selected selected %v", got)
	}
	if !h.v.group.drag.card.Visible() || h.v.group.drag.label.Text != "Kick.wav" {
		t.Errorf("drag card shown %v, saying %q", h.v.group.drag.card.Visible(), h.v.group.drag.label.Text)
	}
	if !h.v.remote.target.Visible() || p.target.Visible() {
		t.Errorf("drop target shown on the MPC's pane %v, on this device's %v", h.v.remote.target.Visible(), p.target.Visible())
	}
	r.DragEnd()
	if h.v.group.drag.card.Visible() || h.v.remote.target.Visible() {
		t.Error("the drag still shows after the drop")
	}
	h.idle()
	h.until(func() bool { return slices.Contains(names(h.v.remote), "Kick.wav") })

	// Dragging one of the items selected drags them all.
	selectName(t, p, "Project")
	p.choose(slices.Index(names(p), "Snare.wav"), fyne.KeyModifierShortcutDefault)
	h.dragTo(p, "Snare.wav", h.v.remote, false)
	h.idle()
	h.until(func() bool { return len(h.v.remote.selected) == 2 })
	if got := read(t, h.remote, "Project/Kit.xpj"); got != "kit" {
		t.Errorf("Kit.xpj = %q", got)
	}

	// Dropped on the pane it came from, nothing is copied.
	h.dragTo(h.v.remote, "Kick.wav", h.v.remote, false)
	if h.v.copier.Busy() {
		t.Error("a drop on the pane dragged from copied")
	}
	// And back: the MPC's items are dragged to this device.
	write(t, h.remote, "Song.wav", "song")
	h.v.remote.Reload()
	h.until(func() bool { return slices.Contains(names(h.v.remote), "Song.wav") })
	h.dragTo(h.v.remote, "Song.wav", p, false)
	h.idle()
	h.until(func() bool { return slices.Contains(names(p), "Song.wav") })
}

// TestDragWithin checks that items dragged within a pane are moved: into a
// folder listed, or up, into a breadcrumb's folder. Dropped on themselves, or
// on the folder they're in, they stay.
func TestDragWithin(t *testing.T) {
	h := newHarness(t)
	write(t, h.remote, "Kick.wav", "kick")
	write(t, h.remote, "Snare.wav", "snare")
	write(t, h.remote, "Sounds/Hat.wav", "hat")
	h.show()
	p := h.v.remote

	// Into a folder: it's outlined while the items are over it.
	selectName(t, p, "Kick.wav")
	p.choose(slices.Index(names(p), "Snare.wav"), fyne.KeyModifierShortcutDefault)
	r := h.dragAt(p, "Kick.wav", h.rowAt(p, "Sounds"), true)
	if !p.target.Visible() || h.v.local.target.Visible() {
		t.Errorf("drop target shown on the MPC's pane %v, on this device's %v", p.target.Visible(), h.v.local.target.Visible())
	}
	r.DragEnd()
	h.until(func() bool { return slices.Equal(names(p), []string{"Sounds"}) })
	for _, name := range []string{"Sounds/Kick.wav", "Sounds/Snare.wav"} {
		if _, err := os.Stat(filepath.Join(h.remote, name)); err != nil {
			t.Errorf("%s wasn't moved: %v", name, err)
		}
	}

	// A folder on itself, or an item on the folder it's in, stays.
	h.dragAt(p, "Sounds", h.rowAt(p, "Sounds"), false)
	h.dragTo(p, "Sounds", p, false)
	if p.target.Visible() || p.status.Visible() {
		t.Error("a drop where the item is did something")
	}

	// Up, onto the place's breadcrumb.
	p.open(0)
	h.until(func() bool { return p.dir == filepath.Join(h.remote, "Sounds") })
	h.dragAt(p, "Hat.wav", h.crumbAt(p, "Internal storage"), false)
	h.until(func() bool { return !slices.Contains(names(p), "Hat.wav") })
	if got := read(t, h.remote, "Hat.wav"); got != "hat" {
		t.Errorf("Hat.wav = %q after moving it up", got)
	}

	// Something with the name already there: nothing moves, and the
	// status says why.
	write(t, h.remote, "Kick.wav", "other")
	h.dragAt(p, "Kick.wav", h.crumbAt(p, "Internal storage"), false)
	h.until(func() bool { return p.status.Visible() })
	if got := read(t, h.remote, "Sounds/Kick.wav"); got != "kick" {
		t.Errorf("Sounds/Kick.wav = %q", got)
	}

	// Dragged to a folder in the other pane, items are copied into it.
	write(t, h.local, "Loops/Old.wav", "old")
	h.v.local.Reload()
	h.until(func() bool { return slices.Contains(names(h.v.local), "Loops") })
	h.dragAt(p, "Snare.wav", h.rowAt(h.v.local, "Loops"), false)
	h.idle()
	h.until(func() bool {
		_, err := os.Stat(filepath.Join(h.local, "Loops", "Snare.wav"))
		return err == nil
	})
}

// TestDragScrolled checks that a drop finds the folder under the pointer in
// a list scrolled down, and not a row the list no longer shows.
func TestDragScrolled(t *testing.T) {
	h := newHarness(t)
	for i := range 40 {
		if err := os.Mkdir(filepath.Join(h.remote, fmt.Sprintf("Folder %02d", i)), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	write(t, h.remote, "Kick.wav", "kick")
	h.show()
	p := h.v.remote
	p.list.ScrollToBottom()
	at := h.rowAt(p, "Folder 38")
	if id, _, _, ok := p.itemAt(at); !ok || p.entries[id].Name != "Folder 38" {
		t.Fatalf("found item %d (%v) under Folder 38", id, ok)
	}
	h.dragAt(p, "Kick.wav", at, false)
	h.until(func() bool { return !slices.Contains(names(p), "Kick.wav") })
	if got := read(t, h.remote, "Folder 38/Kick.wav"); got != "kick" {
		t.Errorf("Folder 38/Kick.wav = %q", got)
	}
}

// menuLabels checks that a menu shows, and returns the labels of menu, what
// it should show, and whether each is enabled, as "Label" or "(Label)".
func (h *harness) menuLabels(menu *fyne.Menu) []string {
	h.t.Helper()
	if find(h.w.Canvas().Overlays().Top(), func(*widget.PopUpMenu) bool { return true }) == nil {
		h.t.Fatal("no menu shown")
	}
	var labels []string
	for _, item := range menu.Items {
		switch {
		case item.IsSeparator:
			labels = append(labels, "—")
		case item.Disabled:
			labels = append(labels, "("+item.Label+")")
		default:
			labels = append(labels, item.Label)
		}
	}
	return labels
}

// TestMenu checks that a right-click on an item selects it, unless it's
// selected already, and offers what can be done with the items selected, and
// that one where there's no item clears the selection and offers what can be
// done in the folder.
func TestMenu(t *testing.T) {
	h := newHarness(t)
	write(t, h.remote, "Kick.wav", "kick")
	write(t, h.remote, "Snare.wav", "snare")
	write(t, h.remote, "Project/Kit.xpj", "kit")
	h.show()
	p := h.v.remote
	rowOf := func(name string) *row {
		t.Helper()
		i := slices.Index(names(p), name)
		r := find(p.list, func(r *row) bool { return r.id == i && r.Visible() })
		if r == nil {
			t.Fatalf("no row of %s shown", name)
		}
		return r
	}
	dismiss := func() {
		if top := h.w.Canvas().Overlays().Top(); top != nil {
			h.w.Canvas().Overlays().Remove(top)
		}
	}

	selectName(t, p, "Kick.wav")
	test.TapSecondary(rowOf("Project"))
	if got := p.selectedNames(); !slices.Equal(got, []string{"Project"}) {
		t.Errorf("a right-click on Project selected %v", got)
	}
	want := []string{lang.L("Open"), lang.L("Copy to this device"), lang.L("Rename"), lang.L("Delete")}
	if got := h.menuLabels(p.itemMenu()); !slices.Equal(got, want) {
		t.Errorf("menu of a folder %v, want %v", got, want)
	}
	dismiss()

	// On an item already selected, it keeps the selection; Rename needs one.
	p.choose(slices.Index(names(p), "Snare.wav"), fyne.KeyModifierShortcutDefault)
	test.TapSecondary(rowOf("Snare.wav"))
	if got := p.selectedNames(); !slices.Equal(got, []string{"Project", "Snare.wav"}) {
		t.Errorf("a right-click on a selected item left %v selected", got)
	}
	m := p.itemMenu()
	want = []string{lang.L("Copy to this device"), "(" + lang.L("Rename") + ")", lang.L("Delete")}
	if got := h.menuLabels(m); !slices.Equal(got, want) {
		t.Errorf("menu of two items %v, want %v", got, want)
	}
	// Its items do the actions.
	dismiss()
	m.Items[len(m.Items)-1].Action()
	question := lang.L("Delete {{.Count}} items?", map[string]any{"Count": 2})
	if find(h.w.Canvas().Overlays().Top(), func(l *widget.Label) bool { return l.Text == question }) == nil {
		t.Errorf("Delete in the menu didn't ask %q", question)
	}
	dismiss()

	test.TapSecondary(p.list)
	if len(p.selected) != 0 {
		t.Errorf("a right-click on the list left %v selected", p.selectedNames())
	}
	want = []string{lang.L("New folder"), lang.L("Refresh")}
	if got := h.menuLabels(p.folderMenu()); !slices.Equal(got, want) {
		t.Errorf("menu of the folder %v, want %v", got, want)
	}
}
