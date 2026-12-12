// Package expmkr is the expansion maker: it makes MPC Expansions from drum
// sample packs, in a workspace folder on this device. It doesn't need the
// MPC.
package expmkr

import (
	"os"
	"path/filepath"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/lang"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/storage"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"

	"github.com/psrpinto/roger/internal/files"
	"github.com/psrpinto/roger/internal/mpc"
	"github.com/psrpinto/roger/internal/tools/expmkr/internal/workspace"
	"github.com/psrpinto/roger/internal/ui/activity"
	"github.com/psrpinto/roger/internal/ui/dialogs"
	"github.com/psrpinto/roger/internal/ui/filepane"
	"github.com/psrpinto/roger/internal/ui/permissions"
)

// workspaceKey is the preference that holds the workspace folder last opened,
// and dividerKey where the divider between the workspace's pane and the
// preview was left, as the split's offset.
const (
	workspaceKey = "expmkr.workspace"
	dividerKey   = "expmkr.divider"
)

// defaultDivider is the divider's offset until it's moved: the preview gets
// most of the width, so a kit's pads and samples fit side by side.
const defaultDivider = 0.35

var (
	// do runs f on the UI goroutine, and run runs f off it. Tests replace
	// them.
	do  = fyne.Do
	run = func(f func()) { go f() }
	// defaultDir returns the folder the guide suggests for the workspace:
	// one named after the app, on the Desktop. Tests replace it.
	defaultDir = func() string {
		home, err := os.UserHomeDir()
		if err != nil {
			return ""
		}
		return filepath.Join(home, "Desktop", fyne.CurrentApp().Metadata().Name)
	}
)

// Icon is the expansion maker's icon.
func Icon() fyne.Resource {
	return theme.MediaMusicIcon()
}

// Maker is the expansion maker: its view, made the first time it opens or
// a workspace is chosen in Settings, and its section of Settings. It's only
// used on the UI goroutine.
type Maker struct {
	// source is where the work shows, in the app's activity.
	source   *activity.Source
	v        *view
	settings *settingsSection
}

// New returns the expansion maker, whose work shows in source.
func New(source *activity.Source) *Maker {
	m := &Maker{source: source}
	m.settings = newSettingsSection(m)
	return m
}

// View returns the expansion maker's view, made the first time. It opens
// the workspace used last, or says how to set one up. It doesn't use the
// MPC, so client is ignored, and may be nil.
func (m *Maker) View(_ *mpc.Client) fyne.CanvasObject {
	if m.v == nil {
		m.makeView()
		if dir := fyne.CurrentApp().Preferences().String(workspaceKey); dir != "" {
			m.v.resolve(dir, true)
		} else {
			m.v.showIntro()
		}
	}
	return m.v
}

// Settings returns the expansion maker's section of Settings.
func (m *Maker) Settings() fyne.CanvasObject {
	return m.settings.view
}

// makeView makes the view, showing nothing until it's told what to show.
func (m *Maker) makeView() {
	m.v = &view{body: container.NewStack(), source: m.source, changed: m.settings.update}
	m.v.ExtendBaseWidget(m.v)
}

// use opens the workspace in dir, chosen in Settings, in the view, making it
// first if it hasn't been. If dir needs setting up, the view asks.
func (m *Maker) use(dir string) {
	if m.v == nil {
		m.makeView()
	}
	m.v.use(dir)
}

// view is the expansion maker: the workspace's files next to a preview of
// the expansions the packs selected make, or, until there's a workspace, how
// to set one up. It's only used on the UI goroutine.
type view struct {
	widget.BaseWidget
	body *fyne.Container
	// source is where the work shows, in the app's activity.
	source *activity.Source
	// changed is called whenever what the view shows changes, which
	// Settings follows.
	changed func()
	// ws is the workspace open, and pane shows its files, or both are nil.
	ws     *workspace.Workspace
	pane   *filepane.Pane
	copier *filepane.Copier
	panel  *panel
	// pending is the folder a page of the guide shows for, such as one to
	// set up, or empty.
	pending string
}

func (v *view) CreateRenderer() fyne.WidgetRenderer {
	return widget.NewSimpleRenderer(v.body)
}

// Shown lists the workspace's files again, and previews the packs again,
// since they may have changed while the view didn't show. Call it when the
// view shows again.
func (v *view) Shown() {
	if v.pane != nil {
		v.panel.invalidate()
		v.pane.Reload()
	}
}

// Dropped copies the files and folders at uris, dropped from another app, to
// the workspace's folder shown, such as packs to Kits, as one copy.
func (v *view) Dropped(uris []fyne.URI) {
	if v.pane == nil || v.pane.Dir() == "" {
		return
	}
	var paths []string
	for _, u := range uris {
		if u.Scheme() == storage.NewFileURI("/").Scheme() {
			paths = append(paths, u.Path())
		}
	}
	if len(paths) > 0 {
		v.copier.Drop(files.Local(), paths, v.pane, v.pane.Dir())
	}
}

// use opens the workspace in dir. A folder that isn't there, or is empty, is
// made a workspace first; one with other files in it asks first.
func (v *view) use(dir string) {
	v.resolve(dir, false)
}

// resolve opens the workspace in dir, as use does. If remembered is set, dir
// is the workspace opened last: if it isn't a workspace any more, it asks to
// set it up again, and if it's gone, it shows the intro.
func (v *view) resolve(dir string, remembered bool) {
	// On macOS, the system may ask the user before the app first looks in
	// the folder, so it does that off the UI goroutine. If it refuses, the
	// view says so.
	run(func() {
		state, err := workspace.Inspect(dir)
		var ws *workspace.Workspace
		if err == nil {
			switch {
			case state == workspace.Ready:
				ws, err = workspace.Open(dir)
			case !remembered && (state == workspace.Missing || state == workspace.Empty):
				ws, err = workspace.Create(dir)
			}
		}
		denied := ""
		// A folder that isn't there says nothing about access to the one
		// it would be in.
		if state != workspace.Missing || err != nil || ws != nil {
			denied = permissions.FolderAccess(dir, err)
		}
		do(func() {
			switch {
			case denied != "":
				v.showDenied(dir, denied)
			case err != nil:
				v.showProblem(dir, err)
			case ws != nil:
				v.showWorkspace(ws)
			case state == workspace.Missing:
				v.showIntro()
			default:
				v.showSetUp(dir)
			}
		})
	})
}

// setUp makes dir a workspace, and opens it.
func (v *view) setUp(dir string) {
	run(func() {
		ws, err := workspace.Create(dir)
		denied := permissions.FolderAccess(dir, err)
		do(func() {
			switch {
			case denied != "":
				v.showDenied(dir, denied)
			case err != nil:
				v.showProblem(dir, err)
			default:
				v.showWorkspace(ws)
			}
		})
	})
}

// choose asks for a workspace folder, and uses the one chosen.
func (v *view) choose() {
	dir := ""
	if v.ws != nil {
		dir = v.ws.Dir
	}
	chooseFolder(windowOf(v), dir, v.use)
}

// chooseFolder asks, in w, for a workspace folder, starting next to current,
// the workspace open, if any, and calls chosen with the one chosen.
func chooseFolder(w fyne.Window, current string, chosen func(dir string)) {
	if w == nil {
		return
	}
	d := dialog.NewFolderOpen(func(uri fyne.ListableURI, err error) {
		if err != nil {
			fyne.LogError("failed to choose a folder", err)
			return
		}
		if uri != nil {
			chosen(uri.Path())
		}
	}, w)
	d.SetConfirmText(lang.L("Choose"))
	if current != "" {
		if parent, err := storage.ListerForURI(storage.NewFileURI(filepath.Dir(current))); err == nil {
			d.SetLocation(parent)
		}
	}
	d.Resize(fyne.NewSize(720, 480))
	dialogs.Show(d)
}

// showWorkspace shows ws's files, starting in its Kits, next to the preview
// of the packs selected, and remembers it.
func (v *view) showWorkspace(ws *workspace.Workspace) {
	fyne.CurrentApp().Preferences().SetString(workspaceKey, ws.Dir)
	v.ws = ws
	v.panel = newPanel(v)
	change := widget.NewButton(lang.L("Change…"), v.choose)
	change.Importance = widget.LowImportance
	v.pane = nil
	pane := filepane.New(files.Local(), filepane.Options{
		Do:       func(f func()) { do(f) },
		Title:    lang.L("Workspace"),
		Trailing: change,
		Where:    lang.L("the workspace"),
		// The pane keeps to the workspace.
		Places: func() []filepane.Place {
			return []filepane.Place{{Name: filepath.Base(ws.Dir), Path: ws.Dir}}
		},
		Dir:    ws.Kits,
		Access: permissions.FolderAccess,
		OnChange: func() {
			if v.pane != nil {
				v.panel.update(v.pane)
			}
		},
	})
	v.pane = pane
	v.copier = filepane.NewCopier(v.source)
	group := filepane.NewGroup(v.copier, pane)
	saver := &dividerSaver{}
	split := container.NewHSplit(container.New(saver, pane), container.NewPadded(v.panel.view))
	saver.split = split
	split.Offset = fyne.CurrentApp().Preferences().FloatWithFallback(dividerKey, defaultDivider)
	v.body.Objects = []fyne.CanvasObject{split, group.Layer()}
	v.body.Refresh()
	pane.Start()
	v.changed()
}

// dividerSaver lays out the workspace's pane, padded, and remembers where
// the divider was left each time: Fyne's Split says nothing when its divider
// is dragged, but lays its sides out again.
type dividerSaver struct {
	split *container.Split
}

func (d *dividerSaver) MinSize(objects []fyne.CanvasObject) fyne.Size {
	return layout.NewPaddedLayout().MinSize(objects)
}

func (d *dividerSaver) Layout(objects []fyne.CanvasObject, size fyne.Size) {
	layout.NewPaddedLayout().Layout(objects, size)
	prefs := fyne.CurrentApp().Preferences()
	if d.split != nil && prefs.FloatWithFallback(dividerKey, defaultDivider) != d.split.Offset {
		prefs.SetFloat(dividerKey, d.split.Offset)
	}
}

// leave stops showing the workspace, for a page of the guide.
func (v *view) leave() {
	v.ws, v.pane, v.copier, v.panel = nil, nil, nil, nil
	v.pending = ""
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
