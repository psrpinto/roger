// Package browser is a file manager for the active MPC: this device's files
// and the MPC's side by side, as in WinSCP's Commander, to copy between them,
// and to rename and delete files on either.
package browser

import (
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/lang"
	"fyne.io/fyne/v2/storage"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"

	"github.com/psrpinto/roger-companion/internal/files"
	"github.com/psrpinto/roger-companion/internal/mpc"
	"github.com/psrpinto/roger-companion/internal/ui/permissions"
)

// do runs f on the UI goroutine. Tests replace it.
var do = fyne.Do

// Icon is the Browser's icon.
func Icon() fyne.Resource {
	return theme.FolderIcon()
}

// view shows this device's files and the MPC's side by side, and the copies
// between them over the MPC's.
type view struct {
	widget.BaseWidget
	body *fyne.Container
	// local and remote are the panes of this device's files and the MPC's,
	// nil until the MPC's files are open.
	local, remote *pane
	queue         *queue
	// drag shows what's dragged from one pane to the other.
	drag *dragCard
	// placesOf returns the places of the MPC's files f, the whole system
	// included if system is true. Tests replace it.
	placesOf func(f files.FS, system bool) []place
}

// New returns a view of the files on this device and on the MPC client is
// logged in to. It reaches the MPC's files until the login ends.
func New(client *mpc.Client) fyne.CanvasObject {
	v := &view{body: container.NewStack(), placesOf: mpcPlaces}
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
	v.queue = newQueue()
	v.local = newPane(local, lang.L("This device"), lang.L("this device"), lang.L("Copy to MPC"), nil)
	v.remote = newPane(remote, lang.L("MPC"), lang.L("the MPC"), lang.L("Copy to this device"),
		func() []place { return v.placesOf(remote, systemFiles()) })
	v.remote.hidden = systemFiles()
	v.local.access = permissions.FolderAccess
	v.local.other, v.remote.other = v.remote, v.local
	v.local.onCopy = func(paths []string) { v.copy(v.local, paths, v.remote, v.remote.dir) }
	v.remote.onCopy = func(paths []string) { v.copy(v.remote, paths, v.local, v.local.dir) }
	v.drag = newDragCard()
	for _, p := range []*pane{v.local, v.remote} {
		p.onDrag = func(items []files.Entry, at fyne.Position) { v.dragged(p, items, at) }
		p.onDrop = func(items []files.Entry, at fyne.Position) { v.dropped(p, items, at) }
	}
	// The copies show over the MPC's files, above its status bar.
	v.remote.listing.Add(v.queue.view)
	split := container.NewHSplit(container.NewPadded(v.local), container.NewPadded(v.remote))
	v.body.Objects = []fyne.CanvasObject{split, v.drag.layer}
	v.body.Refresh()
	v.local.start()
	v.remote.start()
}

// Shown lists the folders shown again, since the files may have changed
// while the view didn't show, and so may the system files setting. Call it
// when the view shows again.
func (v *view) Shown() {
	if v.local != nil {
		v.local.reload()
		v.remote.hidden = systemFiles()
		v.remote.reload()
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
		v.drop(v.local, paths, v.remote, v.remote.dir)
	}
}

// drop copies the items at paths in from, dropped on to, to dir, a folder
// in it, or says why it can't if it's read-only.
func (v *view) drop(from *pane, paths []string, to *pane, dir string) {
	if r := to.readOnlyAt(dir); r != nil {
		to.showStatus(lang.L("Can't copy to {{.Place}}: it's read-only.", map[string]any{"Place": r.name}))
		return
	}
	v.copy(from, paths, to, dir)
}

// copy copies the items at paths in from to dir, a folder in to, as one
// copy. If something there has the name of one of them, it asks whether to
// replace them first, once.
func (v *view) copy(from *pane, paths []string, to *pane, dir string) {
	if !to.writableAt(dir) {
		return
	}
	j := job{from: from, paths: paths, to: to, dir: dir}
	go func() {
		clashes := clashing(from.fs, paths, to.fs, j.dir)
		do(func() {
			if len(clashes) == 0 {
				// Nothing has their names, or the copy says why it can't.
				v.queue.add(j)
				return
			}
			title, message := replaceQuestion(clashes)
			askConfirm(windowOf(v), title, message, lang.L("Replace"), func() { v.queue.add(j) })
		})
	}()
}

// clashing returns the items in dir, in dst, with the names of the items at
// paths, in src, in their order. It lists dir once for several items, since
// on the MPC each look is a round trip. If it can't look, it returns none:
// the copy then says why it can't copy.
func clashing(src files.FS, paths []string, dst files.FS, dir string) []files.Entry {
	if len(paths) == 1 {
		if e, err := dst.Stat(dst.Join(dir, src.Base(paths[0]))); err == nil {
			return []files.Entry{e}
		}
		return nil
	}
	entries, err := dst.ReadDir(dir)
	if err != nil {
		return nil
	}
	there := make(map[string]files.Entry, len(entries))
	for _, e := range entries {
		there[e.Name] = e
	}
	var clashes []files.Entry
	for _, p := range paths {
		if e, ok := there[src.Base(p)]; ok {
			clashes = append(clashes, e)
		}
	}
	return clashes
}

// mostNamed is how many names a question lists at most.
const mostNamed = 5

// nameList lists names for a question: the first mostNamed, then how many
// more.
func nameList(names []string) string {
	if len(names) <= mostNamed {
		return strings.Join(names, ", ")
	}
	return lang.L("{{.Names}} and {{.Count}} more", map[string]any{"Names": strings.Join(names[:mostNamed], ", "), "Count": len(names) - mostNamed})
}

// replaceQuestion asks whether to replace clashes, the items with the names
// of those copied: its title, and its message.
func replaceQuestion(clashes []files.Entry) (title, message string) {
	if len(clashes) == 1 {
		name := clashes[0].Name
		if clashes[0].Dir() {
			return lang.L("Replace folder?"), lang.L("There's already a folder named {{.Name}} there. Files in it with the same names as the ones copied will be replaced.", map[string]any{"Name": name})
		}
		return lang.L("Replace file?"), lang.L("There's already a file named {{.Name}} there. It will be replaced.", map[string]any{"Name": name})
	}
	names := make([]string, len(clashes))
	folders := false
	for i, e := range clashes {
		folders = folders || e.Dir()
		names[i] = e.Name
	}
	list := nameList(names)
	if !folders {
		return lang.L("Replace files?"), lang.L("These files are already there: {{.Names}}. They will be replaced.", map[string]any{"Names": list})
	}
	return lang.L("Replace items?"), lang.L("These are already there: {{.Names}}. Files will be replaced. Folders will be merged: files in them with the same names as the ones copied will be replaced.", map[string]any{"Names": list})
}
