// Package browser is a file manager for the active MPC: this device's files
// and the MPC's side by side, as in WinSCP's Commander, to copy between them,
// and to rename and delete files on either.
package browser

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/lang"
	"fyne.io/fyne/v2/storage"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"

	"github.com/psrpinto/roger-companion/internal/files"
	"github.com/psrpinto/roger-companion/internal/mpc"
	"github.com/psrpinto/roger-companion/internal/ui/activity"
	"github.com/psrpinto/roger-companion/internal/ui/filepane"
	"github.com/psrpinto/roger-companion/internal/ui/permissions"
)

// do runs f on the UI goroutine. Tests replace it.
var do = fyne.Do

// Icon is the Browser's icon.
func Icon() fyne.Resource {
	return theme.FolderIcon()
}

// view shows this device's files and the MPC's side by side.
type view struct {
	widget.BaseWidget
	body *fyne.Container
	// source is where the copies show, in the app's activity.
	source *activity.Source
	// local and remote are the panes of this device's files and the MPC's,
	// nil until the MPC's files are open.
	local, remote *filepane.Pane
	copier        *filepane.Copier
	// placesOf returns the places of the MPC's files f, the whole system
	// included if system is true. Tests replace it.
	placesOf func(f files.FS, system bool) []filepane.Place
}

// New returns a view of the files on this device and on the MPC client is
// logged in to. It reaches the MPC's files until the login ends. Its copies
// show in source.
func New(client *mpc.Client, source *activity.Source) fyne.CanvasObject {
	v := &view{body: container.NewStack(), source: source, placesOf: mpcPlaces}
	v.ExtendBaseWidget(v)
	v.open(client)
	return v
}

func (v *view) CreateRenderer() fyne.WidgetRenderer {
	return widget.NewSimpleRenderer(v.body)
}

// open opens the MPC's files, then shows them next to this device's.
func (v *view) open(client *mpc.Client) {
	go func() {
		remote, err := client.Files()
		if err != nil {
			select {
			case <-client.Done():
				// The guide that covers the view says why the app isn't
				// connected any more.
			default:
				fyne.LogError("failed to open the MPC's files", err)
				do(func() { v.failed(client) })
			}
			return
		}
		do(func() { v.show(files.Local(), remote) })
	}()
}

// failed says the MPC's files couldn't be opened, with a button that tries
// again.
func (v *view) failed(client *mpc.Client) {
	message := widget.NewLabel(lang.L("Couldn't open the MPC's files."))
	again := widget.NewButton(lang.L("Try again"), func() {
		v.body.Objects = nil
		v.body.Refresh()
		v.open(client)
	})
	again.Importance = widget.HighImportance
	v.body.Objects = []fyne.CanvasObject{container.NewCenter(container.NewVBox(message, container.NewCenter(again)))}
	v.body.Refresh()
}

// show shows local, this device's files, next to remote, the MPC's.
func (v *view) show(local, remote files.FS) {
	v.copier = filepane.NewCopier(v.source)
	// copyTo returns the action that copies the items selected to the
	// folder *to shows, labelled label.
	copyTo := func(label string, to **filepane.Pane) filepane.Action {
		return filepane.Action{
			Label: label,
			Keys:  filepane.CopyKeys,
			Enabled: func(p *filepane.Pane) bool {
				return len(p.Selected()) > 0 && *to != nil && (*to).WritableAt((*to).Dir())
			},
			Run: func(p *filepane.Pane) { v.copier.Copy(p.FS(), p.SelectedPaths(), *to, (*to).Dir()) },
		}
	}
	// The panes update the view from their goroutines as the view does,
	// through do, which tests replace.
	uiDo := func(f func()) { do(f) }
	v.local = filepane.New(local, filepane.Options{
		Do:     uiDo,
		Title:  lang.L("This device"),
		Where:  lang.L("this device"),
		Access: permissions.FolderAccess,
		Actions: []filepane.Action{
			copyTo(lang.L("Copy to MPC"), &v.remote),
		},
		// The other pane copies here, so what it can do changes too.
		OnChange: func() {
			if v.remote != nil {
				v.remote.UpdateActions()
			}
		},
	})
	v.remote = filepane.New(remote, filepane.Options{
		Do:       uiDo,
		Title:    lang.L("MPC"),
		Where:    lang.L("the MPC"),
		Places:   func() []filepane.Place { return v.placesOf(remote, systemFiles()) },
		NoPlaces: lang.L("Couldn't find the MPC's storage."),
		Hidden:   systemFiles(),
		Actions: []filepane.Action{
			copyTo(lang.L("Copy to this device"), &v.local),
		},
		OnChange: func() { v.local.UpdateActions() },
	})
	group := filepane.NewGroup(v.copier, v.local, v.remote)
	split := container.NewHSplit(container.NewPadded(v.local), container.NewPadded(v.remote))
	v.body.Objects = []fyne.CanvasObject{split, group.Layer()}
	v.body.Refresh()
	v.local.Start()
	v.remote.Start()
}

// Shown lists the folders shown again, since the files may have changed
// while the view didn't show, and so may the system files setting. Call it
// when the view shows again.
func (v *view) Shown() {
	if v.local != nil {
		v.local.Reload()
		v.remote.SetHidden(systemFiles())
		v.remote.Reload()
	}
}

// Dropped copies the files and folders at uris, dropped from another app, to
// the folder the MPC's pane shows, as one copy.
func (v *view) Dropped(uris []fyne.URI) {
	if v.remote == nil {
		return
	}
	var paths []string
	for _, u := range uris {
		if u.Scheme() == storage.NewFileURI("/").Scheme() {
			paths = append(paths, u.Path())
		}
	}
	if len(paths) > 0 {
		v.copier.Drop(files.Local(), paths, v.remote, v.remote.Dir())
	}
}
