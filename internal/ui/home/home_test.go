package home

import (
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/storage"
	"fyne.io/fyne/v2/test"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"

	"github.com/psrpinto/roger/internal/mpc"
)

// fakeView is a tool's view, which counts the times it was told it shows,
// and the files dropped on it.
type fakeView struct {
	*widget.Label
	shown   int
	dropped int
}

func (v *fakeView) Shown() {
	v.shown++
}

func (v *fakeView) Dropped(uris []fyne.URI) {
	v.dropped += len(uris)
}

func TestOpen(t *testing.T) {
	test.NewTempApp(t)
	var made []*fakeView
	tools := []Tool{{Name: "Shell", Icon: theme.ComputerIcon(), New: func(*mpc.Client) fyne.CanvasObject {
		v := &fakeView{Label: widget.NewLabel("view")}
		made = append(made, v)
		return v
	}}}
	toolGuide := widget.NewLabel("guide")
	h := New(tools, widget.NewLabel(""), toolGuide, func(int) {})

	// Without a login, only the guide shows, and nothing is made.
	view := h.Open(0).(*fyne.Container)
	if len(made) != 0 || !shows(view, toolGuide) {
		t.Fatal("tool made without a login, or the guide not shown")
	}
	h.Shown()

	// A login makes the open tool's view, once, under the guide.
	h.SetClient(&mpc.Client{})
	if len(made) != 1 || !shows(view, made[0], toolGuide) {
		t.Fatalf("%d views made, want 1 shown under the guide", len(made))
	}
	h.Close()
	h.Open(0)
	h.Shown()
	if len(made) != 1 || made[0].shown != 1 {
		t.Fatalf("%d views made and the first told %d times it shows, want 1 and 1", len(made), made[0].shown)
	}

	// Once the login ends, the view stays, under the guide.
	h.SetClient(nil)
	if !shows(view, made[0], toolGuide) {
		t.Error("the view isn't kept once the login ended")
	}

	// The next login gets its own, made only when the tool opens.
	h.Close()
	h.SetClient(&mpc.Client{})
	if len(made) != 1 {
		t.Fatalf("%d views made while the tool was closed, want 1", len(made))
	}
	h.Open(0)
	if len(made) != 2 || !shows(view, made[1], toolGuide) {
		t.Fatalf("%d views made, want 2, the last shown", len(made))
	}
}

func TestOpenOffline(t *testing.T) {
	test.NewTempApp(t)
	var made []*fakeView
	tools := []Tool{{Name: "Maker", Icon: theme.ComputerIcon(), Offline: true, New: func(client *mpc.Client) fyne.CanvasObject {
		if client != nil {
			t.Error("a tool that doesn't need the MPC was given a login")
		}
		v := &fakeView{Label: widget.NewLabel("view")}
		made = append(made, v)
		return v
	}}}
	toolGuide := widget.NewLabel("guide")
	h := New(tools, widget.NewLabel(""), toolGuide, func(int) {})

	// Without a login, the view is made and shows without the guide.
	view := h.Open(0).(*fyne.Container)
	if len(made) != 1 || !shows(view, made[0]) {
		t.Fatalf("%d views made, want 1 shown without the guide", len(made))
	}

	// Logins come and go, and the view stays, never under the guide.
	h.SetClient(&mpc.Client{})
	h.SetClient(nil)
	h.Close()
	h.SetClient(&mpc.Client{})
	h.Open(0)
	if len(made) != 1 || !shows(view, made[0]) {
		t.Fatalf("%d views made, want the first kept and shown without the guide", len(made))
	}

	// Files dropped reach it while not connected.
	h.SetClient(nil)
	h.Dropped([]fyne.URI{storage.NewFileURI("/tmp/Kick.wav")})
	if made[0].dropped != 1 {
		t.Errorf("the tool got %d files, want 1", made[0].dropped)
	}
}

func TestDropped(t *testing.T) {
	test.NewTempApp(t)
	var view *fakeView
	tools := []Tool{{Name: "Browser", Icon: theme.FolderIcon(), New: func(*mpc.Client) fyne.CanvasObject {
		view = &fakeView{Label: widget.NewLabel("view")}
		return view
	}}}
	h := New(tools, widget.NewLabel(""), widget.NewLabel(""), func(int) {})
	uris := []fyne.URI{storage.NewFileURI("/tmp/Kick.wav")}

	h.SetClient(&mpc.Client{})
	h.Open(0)
	h.Dropped(uris)
	if view.dropped != 1 {
		t.Fatalf("the open tool got %d files, want 1", view.dropped)
	}
	// Not while the guide covers it, or once it's closed.
	h.SetClient(nil)
	h.Dropped(uris)
	h.Close()
	h.Dropped(uris)
	if view.dropped != 1 {
		t.Fatalf("the tool got %d files, want only the first", view.dropped)
	}
}

func TestMenuOpens(t *testing.T) {
	test.NewTempApp(t)
	tools := []Tool{{Name: "Shell", Icon: theme.ComputerIcon()}, {Name: "Other", Icon: theme.ComputerIcon()}}
	var opened []int
	h := New(tools, widget.NewLabel(""), widget.NewLabel(""), func(i int) { opened = append(opened, i) })
	w := test.NewWindow(h.Menu())
	defer w.Close()
	w.Resize(fyne.NewSize(800, 600))

	grid := findGrid(h.Menu())
	// A tile opens its tool each time it's chosen.
	grid.Select(1)
	grid.Select(1)
	grid.Select(0)
	if len(opened) != 3 || opened[0] != 1 || opened[1] != 1 || opened[2] != 0 {
		t.Fatalf("opened %v, want [1 1 0]", opened)
	}
}

// The menu shows the note, not an overlay, and marks the tools that need the
// MPC: in grey while connected, with a warning while not.
func TestMarks(t *testing.T) {
	test.NewTempApp(t)
	tools := []Tool{{Name: "Shell", Icon: theme.ComputerIcon()}, {Name: "Maker", Icon: theme.ComputerIcon(), Offline: true}}
	note := widget.NewLabel("note")
	h := New(tools, note, widget.NewLabel(""), func(int) {})
	w := test.NewWindow(h.Menu())
	defer w.Close()
	w.Resize(fyne.NewSize(800, 600))
	if _, ok := h.Menu().(*container.Scroll); !ok {
		t.Fatalf("the menu is a %T, want the grid's scroll with nothing over it", h.Menu())
	}
	if !contains(h.centre, note) {
		t.Fatal("the note isn't under the grid")
	}

	marks := func() (shell, maker *widget.Icon) {
		for _, o := range test.LaidOutObjects(h.Menu()) {
			if tl, ok := o.(*tile); ok {
				if tl.name.Text == "Shell" {
					shell = tl.mark
				} else {
					maker = tl.mark
				}
			}
		}
		return shell, maker
	}
	shell, maker := marks()
	if shell == nil || maker == nil {
		t.Fatal("tiles not found")
	}
	if maker.Visible() {
		t.Error("a tool that doesn't need the MPC is marked")
	}
	if !shell.Visible() || shell.Resource.Name() != theme.NewColoredResource(theme.ComputerIcon(), theme.ColorNamePlaceHolder).Name() {
		t.Errorf("connected, the mark is %v, want the grey computer", shell.Resource)
	}
	h.SetOffline(true)
	shell, maker = marks()
	if !shell.Visible() || shell.Resource.Name() != theme.NewPrimaryThemedResource(theme.WarningIcon()).Name() {
		t.Errorf("offline, the mark is %v, want the warning", shell.Resource)
	}
	if maker.Visible() {
		t.Error("a tool that doesn't need the MPC is marked offline")
	}
	h.SetOffline(false)
	if shell, _ = marks(); shell.Resource.Name() != theme.NewColoredResource(theme.ComputerIcon(), theme.ColorNamePlaceHolder).Name() {
		t.Errorf("connected again, the mark is %v, want the grey computer", shell.Resource)
	}
}

// shows reports whether c shows objects, bottom to top, and nothing else.
func shows(c *fyne.Container, objects ...fyne.CanvasObject) bool {
	if len(c.Objects) != len(objects) {
		return false
	}
	for i, o := range objects {
		if !contains(c.Objects[i], o) {
			return false
		}
	}
	return true
}

// contains reports whether o is tree or within it.
func contains(tree, o fyne.CanvasObject) bool {
	if tree == o {
		return true
	}
	if c, ok := tree.(*fyne.Container); ok {
		for _, child := range c.Objects {
			if contains(child, o) {
				return true
			}
		}
	}
	return false
}

// findGrid returns the grid in o's tree, or nil.
func findGrid(o fyne.CanvasObject) *widget.GridWrap {
	if g, ok := o.(*widget.GridWrap); ok {
		return g
	}
	if s, ok := o.(*container.Scroll); ok {
		return findGrid(s.Content)
	}
	if c, ok := o.(*fyne.Container); ok {
		for _, child := range c.Objects {
			if g := findGrid(child); g != nil {
				return g
			}
		}
	}
	return nil
}
