package browser

import (
	"os"
	"path/filepath"
	"slices"
	"sync/atomic"
	"testing"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/storage"
	"fyne.io/fyne/v2/test"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"

	"github.com/psrpinto/roger/internal/files"
	"github.com/psrpinto/roger/internal/ui/activity"
	"github.com/psrpinto/roger/internal/ui/filepane"
)

// The panes, their copies and their drags are checked in the filepane
// package. These check what the Browser adds: its places, its setting, drops
// on the window and the copy actions.

// rooted is this computer's files, starting in home.
type rooted struct {
	files.FS
	home string
}

func (r rooted) Home() (string, error) {
	return r.home, nil
}

// harness shows the Browser's view of two folders: local, as this device's
// files, and remote, as the MPC's internal storage.
type harness struct {
	t             *testing.T
	ui            chan func()
	done          chan struct{}
	w             fyne.Window
	v             *view
	center        *activity.Center
	local, remote string
}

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
	h := &harness{t: t, ui: make(chan func(), 64), done: make(chan struct{}), local: t.TempDir(), remote: t.TempDir()}
	current.Store(h)
	t.Cleanup(func() {
		current.CompareAndSwap(h, nil)
		close(h.done)
	})
	h.center = activity.New(do)
	h.v = &view{body: container.NewStack(), source: h.center.Source("Browser", theme.ColorNameForeground),
		placesOf: func(_ files.FS, system bool) []filepane.Place {
			places := []filepane.Place{{Name: "Internal storage", Path: h.remote}}
			if system {
				places = append(places, filepane.Place{Name: "Whole system", Path: "/"})
			}
			return places
		}}
	h.v.ExtendBaseWidget(h.v)
	h.w = test.NewTempWindow(t, h.v)
	h.w.Resize(fyne.NewSize(1000, 600))
	return h
}

// show shows the panes, once their folders are listed.
func (h *harness) show() {
	h.v.show(rooted{files.Local(), h.local}, rooted{files.Local(), h.remote})
	h.until(func() bool { return h.v.local.Dir() != "" && h.v.remote.Dir() != "" })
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

func names(p *filepane.Pane) []string {
	var names []string
	for _, e := range p.Entries() {
		names = append(names, e.Name)
	}
	return names
}

func write(t *testing.T, dir, name string) {
	t.Helper()
	if err := os.WriteFile(filepath.Join(dir, name), []byte(name), 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestDropped(t *testing.T) {
	h := newHarness(t)
	write(t, h.local, "Kick.wav")
	h.show()
	h.v.Dropped([]fyne.URI{storage.NewFileURI(filepath.Join(h.local, "Kick.wav"))})
	h.until(func() bool { return slices.Contains(names(h.v.remote), "Kick.wav") })
	if tasks := h.center.Tasks(); len(tasks) != 1 || tasks[0].Title() == "" {
		t.Errorf("%d tasks, want the copy", len(tasks))
	}
}

// TestCopyKey checks that F5 copies what's selected to the other pane.
func TestCopyKey(t *testing.T) {
	h := newHarness(t)
	write(t, h.local, "Kick.wav")
	h.show()
	h.v.local.Load(h.local, "Kick.wav")
	h.until(func() bool { return len(h.v.local.Selected()) == 1 })
	list := focusable(h.v.local)
	if list == nil {
		t.Fatal("no list in the pane")
	}
	list.TypedKey(&fyne.KeyEvent{Name: filepane.CopyKeys[0].Key()})
	h.until(func() bool { return slices.Contains(names(h.v.remote), "Kick.wav") })
}

// focusable returns the first object in o's tree that takes the keyboard:
// in a pane, its list.
func focusable(o fyne.CanvasObject) fyne.Focusable {
	if f, ok := o.(fyne.Focusable); ok {
		return f
	}
	var children []fyne.CanvasObject
	switch o := o.(type) {
	case *fyne.Container:
		children = o.Objects
	case fyne.Widget:
		children = test.WidgetRenderer(o).Objects()
	}
	for _, c := range children {
		if f := focusable(c); f != nil {
			return f
		}
	}
	return nil
}

func TestSystemFiles(t *testing.T) {
	h := newHarness(t)
	write(t, h.remote, ".hidden")
	h.show()
	if slices.Contains(names(h.v.remote), ".hidden") {
		t.Fatal("hidden files show by default")
	}
	fyne.CurrentApp().Preferences().SetBool(systemFilesKey, true)
	h.v.Shown()
	h.until(func() bool { return slices.Contains(names(h.v.remote), ".hidden") })
}

func TestSettings(t *testing.T) {
	a := test.NewTempApp(t)
	var check *widget.Check
	for _, o := range Settings(a).(*fyne.Container).Objects {
		if c, ok := o.(*widget.Check); ok {
			check = c
		}
	}
	if check == nil || check.Checked {
		t.Fatal("system files shown by default")
	}
	test.Tap(check)
	if !a.Preferences().Bool(systemFilesKey) {
		t.Error("checking it didn't turn system files on")
	}
}

func TestPlaces(t *testing.T) {
	test.NewTempApp(t)
	m := files.Mounts{
		Storage: "/storage", StorageReadOnly: true, Factory: "/synths",
		Drives: []files.Drive{{Name: "LOCKED", Path: "/media/LOCKED", ReadOnly: true}, {Name: "SAMPLES", Path: "/media/SAMPLES"}},
	}
	want := []filepane.Place{
		{Name: "Internal storage", Path: "/storage", ReadOnly: true},
		{Name: "Factory content", Path: "/synths", ReadOnly: true},
		{Name: "LOCKED", Path: "/media/LOCKED", ReadOnly: true},
		{Name: "SAMPLES", Path: "/media/SAMPLES"},
		{Name: "Whole system", Path: "/"},
	}
	if got := places(m, true); !slices.Equal(got, want) {
		t.Errorf("places = %+v, want %+v", got, want)
	}
	if got := places(files.Mounts{}, false); len(got) != 0 {
		t.Errorf("places without mounts = %+v, want none", got)
	}
}
