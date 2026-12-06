// Package expmkr is the expansion maker: it makes MPC Expansions from drum
// sample packs, in a workspace folder on this device. It doesn't need the
// MPC.
package expmkr

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/lang"
	"fyne.io/fyne/v2/storage"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"

	"github.com/psrpinto/roger-companion/internal/mpc"
	"github.com/psrpinto/roger-companion/internal/tools/expmkr/internal/workspace"
	"github.com/psrpinto/roger-companion/internal/ui/dialogs"
	"github.com/psrpinto/roger-companion/internal/ui/permissions"
)

// workspaceKey is the preference that holds the workspace folder last opened.
const workspaceKey = "expmkr.workspace"

var (
	// do runs f on the UI goroutine, and run runs f off it. Tests replace
	// them.
	do  = fyne.Do
	run = func(f func()) { go f() }
)

// Icon is the expansion maker's icon.
func Icon() fyne.Resource {
	return theme.MediaMusicIcon()
}

// view is the expansion maker: the step it's at, and the progress of the
// work under way over it.
type view struct {
	widget.BaseWidget
	body *fyne.Container
	// step shows the step the view is at.
	step     *fyne.Container
	progress *progress
	// ws is the workspace open, or nil.
	ws *workspace.Workspace
	// listed is set while the step shows the workspace's packs, which
	// Shown lists again.
	listed bool
	// busy is set while scanning or generating, when actions, the step's
	// buttons that would start something else, are disabled. pending are
	// those made for the next step.
	busy             bool
	actions, pending []*widget.Button
}

// New returns the expansion maker. It doesn't use the MPC, so client is
// ignored, and may be nil.
func New(*mpc.Client) fyne.CanvasObject {
	v := &view{step: container.NewStack(), progress: newProgress()}
	v.body = container.NewStack(v.step, v.progress.view)
	v.ExtendBaseWidget(v)
	if dir := fyne.CurrentApp().Preferences().String(workspaceKey); dir != "" {
		v.reopen(dir)
	} else {
		v.showIntro()
	}
	return v
}

func (v *view) CreateRenderer() fyne.WidgetRenderer {
	return widget.NewSimpleRenderer(v.body)
}

// Shown lists the workspace's packs again, since they may have changed while
// the view didn't show. Call it when the view shows again.
func (v *view) Shown() {
	if v.listed && !v.busy {
		v.open(v.ws.Dir)
	}
}

// reopen opens the workspace in dir, opened before, or asks for one if it
// isn't there any more.
func (v *view) reopen(dir string) {
	run(func() {
		// On macOS, the system may ask the user before the app first looks
		// in the folder, so it does that off the UI goroutine. If it
		// refuses, load says so.
		if _, err := os.Stat(dir); errors.Is(err, fs.ErrNotExist) {
			do(v.showIntro)
			return
		}
		v.load(dir)
	})
}

// open opens the workspace in dir, then shows its packs.
func (v *view) open(dir string) {
	run(func() { v.load(dir) })
}

// load opens the workspace in dir, creating what it lacks, then shows its
// packs. It runs off the UI goroutine: on macOS, the system may ask the user
// before the app reads the folder.
func (v *view) load(dir string) {
	ws, err := workspace.Open(dir)
	var packs []string
	if err == nil {
		packs, err = ws.Packs()
	}
	denied := permissions.FolderAccess(dir, err)
	do(func() {
		switch {
		case denied != "":
			v.showDenied(dir, denied)
		case err != nil:
			v.showProblem(dir, err)
		default:
			v.ws = ws
			fyne.CurrentApp().Preferences().SetString(workspaceKey, dir)
			v.showPacks(packs)
		}
	})
}

// choose asks for a workspace folder, and opens the one chosen.
func (v *view) choose() {
	w := windowOf(v)
	if w == nil {
		return
	}
	d := dialog.NewFolderOpen(func(uri fyne.ListableURI, err error) {
		if err != nil {
			fyne.LogError("failed to choose a folder", err)
			return
		}
		if uri != nil {
			v.open(uri.Path())
		}
	}, w)
	d.SetConfirmText(lang.L("Choose"))
	if v.ws != nil {
		if parent, err := storage.ListerForURI(storage.NewFileURI(filepath.Dir(v.ws.Dir))); err == nil {
			d.SetLocation(parent)
		}
	}
	d.Resize(fyne.NewSize(720, 480))
	dialogs.Show(d)
}

// setStep shows content, with header above it and buttons under it.
func (v *view) setStep(header, content fyne.CanvasObject, buttons ...fyne.CanvasObject) {
	v.listed = false
	v.actions, v.pending = v.pending, nil
	var bottom fyne.CanvasObject
	if len(buttons) > 0 {
		bottom = container.NewVBox(widget.NewSeparator(), container.NewHBox(buttons...))
	}
	v.step.Objects = []fyne.CanvasObject{container.NewPadded(container.NewBorder(header, bottom, nil, nil, content))}
	v.step.Refresh()
}

// action returns a button labelled text that calls tapped, for the next
// step, disabled while the view is busy.
func (v *view) action(text string, tapped func()) *widget.Button {
	b := widget.NewButton(text, tapped)
	v.pending = append(v.pending, b)
	if v.busy {
		b.Disable()
	}
	return b
}

// setBusy disables the actions while busy is set, and enables them after.
func (v *view) setBusy(busy bool) {
	v.busy = busy
	for _, b := range v.actions {
		if busy {
			b.Disable()
		} else {
			b.Enable()
		}
	}
}

// windowOf returns the window o shows in.
func windowOf(o fyne.CanvasObject) fyne.Window {
	c := fyne.CurrentApp().Driver().CanvasForObject(o)
	for _, w := range fyne.CurrentApp().Driver().AllWindows() {
		if w.Canvas() == c {
			return w
		}
	}
	return nil
}
