// Package filepane is a pane of files, as in a file manager, of this device
// or of the MPC: a folder's files and folders, to open, select, rename, move
// and delete, and a copier that copies them between panes.
package filepane

import (
	"cmp"
	"errors"
	"maps"
	"slices"
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/driver/desktop"
	"fyne.io/fyne/v2/lang"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"

	"github.com/psrpinto/roger-companion/internal/files"
	"github.com/psrpinto/roger-companion/internal/ui/dialogs"
	"github.com/psrpinto/roger-companion/internal/ui/permissions"
)

// Pane shows a folder of this device or of the MPC, and renames, moves and
// deletes what's in it. It's only used on the UI goroutine, but for what its
// options say runs off it.
type Pane struct {
	widget.BaseWidget
	fs files.FS
	// where names where the files are in messages, such as "the MPC".
	where string
	// places returns the places the pane offers, and keeps to, or is nil
	// for a pane that goes anywhere. It's called off the UI goroutine.
	// noPlaces says the pane found none.
	places   func() []Place
	noPlaces string
	// startDir is the folder the pane starts in, if it's in one of the
	// places, or "" for the first place's top.
	startDir string
	// access, if set, is told how each listing went, and returns what to
	// say if the system didn't let the app list the folder: how to allow
	// it in the system's settings. It's called off the UI goroutine.
	access func(dir string, err error) string
	// onChange is called when the folder shown or the selection changes.
	onChange func()
	// do runs a function on the UI goroutine.
	do func(func())
	// The rest is only used on the UI goroutine.
	// hidden says whether hidden files show: those whose names start with
	// a dot, and those the system hides.
	hidden bool
	// roots are the places offered, as last found.
	roots []Place
	// dir is the folder shown, empty until the first one is listed.
	dir string
	// entries are dir's files and folders, as listed.
	entries []files.Entry
	// selected holds the items selected, by their index in entries. anchor
	// is the item a Shift-click selects from, or -1, and cursor the other
	// end, which Shift with an arrow key moves.
	selected       map[widget.ListItemID]bool
	anchor, cursor widget.ListItemID
	// loads counts the listings started, so only the last one shows.
	loads int
	// dragging holds the items dragged, or nil, and dragAt is where the
	// pointer was last, in the canvas. onDrag is told where they're
	// dragged, and onDrop where they're dropped.
	dragging []files.Entry
	dragAt   fyne.Position
	onDrag   func(items []files.Entry, at fyne.Position)
	onDrop   func(items []files.Entry, at fyne.Position)

	content fyne.CanvasObject
	// listing holds the list, and what shows over it.
	listing *fyne.Container
	list    *fileList
	// target outlines where what's dragged would go if dropped here, in
	// overlay, a layer over the pane.
	target  *canvas.Rectangle
	overlay *fyne.Container
	// rows are the rows the list has shown items in, some of which it
	// may not show any more.
	rows   map[*row]bool
	crumbs *breadcrumbs
	status *widget.Label
	// path shows the folder shown's path, and readOnly that it's in a
	// read-only place, in the status bar under the list.
	path, readOnly *widget.Label
	// refused says the system didn't let the app list dir. refusal then
	// shows why, and how to allow it, in place of the list.
	refused bool
	refusal *fyne.Container
	// refusalText says why the system refused, on the refusal.
	refusalText            *widget.Label
	up, refresh, newFolder *widget.Button
	// extra are the actions the pane's user adds, before Rename and Delete.
	extra          []*action
	rename, remove *action
}

// Options are what a pane shows, and how.
type Options struct {
	// Title is the pane's title, and Trailing, if set, shows at the end of
	// the title's row.
	Title    string
	Trailing fyne.CanvasObject
	// Where names where the files are in messages, such as "the MPC".
	Where string
	// Places, if set, returns the places the pane offers in a menu on the
	// first breadcrumb, and keeps to: it shows nothing outside them. It's
	// called off the UI goroutine. NoPlaces says the pane found none.
	Places   func() []Place
	NoPlaces string
	// Dir is the folder the pane starts in, if it's in one of the places;
	// otherwise, it starts at the top of the first.
	Dir string
	// Access, if set, is told how each listing went, and returns what to
	// say if the system didn't let the app list the folder: how to allow it
	// in the system's settings. It's called off the UI goroutine.
	Access func(dir string, err error) string
	// Hidden shows hidden files: those whose names start with a dot, and
	// those the system hides.
	Hidden bool
	// Actions are done on the items selected, from the right-click menu,
	// before Rename and Delete, and with their keys.
	Actions []Action
	// OnChange is called when the folder shown or the selection changes.
	OnChange func()
	// Do runs a function on the UI goroutine, as fyne.Do does, which it is
	// if nil: tests pass their own. The pane's copier uses it too.
	Do func(func())
}

// Action is something the right-click menu offers on the items selected.
type Action struct {
	Label string
	// Keys do it too, the first shown in the menu.
	Keys []fyne.KeyboardShortcut
	// Enabled says whether it can be done now, with the pane's selection.
	// Nil means whenever something is selected.
	Enabled func(*Pane) bool
	Run     func(*Pane)
}

// New returns a pane of f's files, as o says. Start lists its first folder.
func New(f files.FS, o Options) *Pane {
	p := &Pane{fs: f, where: o.Where, places: o.Places, noPlaces: o.NoPlaces, startDir: o.Dir, access: o.Access, hidden: o.Hidden, onChange: o.OnChange,
		do: o.Do, selected: map[widget.ListItemID]bool{}, anchor: -1, cursor: -1, rows: map[*row]bool{}}
	if p.do == nil {
		p.do = fyne.Do
	}
	p.ExtendBaseWidget(p)

	p.list = newFileList(func() int { return len(p.entries) },
		func() fyne.CanvasObject {
			r := newRow(p.tapped, p.open)
			r.drag, r.dragEnd = p.dragged, p.dragEnded
			r.menu = p.showItemMenu
			return r
		},
		func(id widget.ListItemID, o fyne.CanvasObject) {
			r := o.(*row)
			// Only rows shown are updated: the List also makes rows
			// just to measure them.
			p.rows[r] = true
			r.set(id, p.entries[id], p.selected[id])
		},
		p.openSelected, p.selectAll, p.step, p.showFolderMenu, p.shortcut)
	// Rows selected together make one block, which separators would cross.
	// Finder's and Explorer's lists have none either.
	p.list.HideSeparators = true

	p.crumbs = newBreadcrumbs(func(dir string) { p.Load(dir) })
	p.up = widget.NewButtonWithIcon("", theme.MoveUpIcon(), func() {
		if p.dir != "" {
			p.Load(p.fs.Parent(p.dir), p.fs.Base(p.dir))
		}
	})
	p.refresh = widget.NewButtonWithIcon("", theme.ViewRefreshIcon(), p.Reload)
	for _, b := range []*widget.Button{p.up, p.refresh} {
		b.Importance = widget.LowImportance
	}

	for _, a := range o.Actions {
		enabled := a.Enabled
		if enabled == nil {
			enabled = func(p *Pane) bool { return len(p.selected) > 0 }
		}
		p.extra = append(p.extra, &action{label: a.Label, keys: a.Keys, enabled: enabled, run: func() {
			if len(p.selected) > 0 {
				a.Run(p)
			}
		}})
	}
	// Fyne has no tooltips, so the only button without a label is New
	// folder, whose icon is common.
	p.newFolder = widget.NewButtonWithIcon("", theme.FolderNewIcon(), p.askNewFolder)
	p.newFolder.Importance = widget.LowImportance
	p.rename = &action{label: lang.L("Rename"), run: p.askRename, keys: renameKeys}
	p.remove = &action{label: lang.L("Delete"), run: p.askDelete, keys: deleteKeys()}

	p.status = widget.NewLabel("")
	p.status.Wrapping = fyne.TextWrapWord
	p.status.Importance = widget.DangerImportance
	p.status.Hide()
	p.path = widget.NewLabel("")
	p.path.Truncation = fyne.TextTruncateEllipsis
	p.readOnly = widget.NewLabel(lang.L("Read-only"))
	p.readOnly.Hide()
	p.refusalText = widget.NewLabel("")
	p.refusalText.Wrapping = fyne.TextWrapWord
	p.refusalText.Alignment = fyne.TextAlignCenter
	openSettings := widget.NewButton(lang.L("Open System Settings"), func() {
		permissions.OpenFolderSettings(fyne.CurrentApp())
	})
	margin := 4 * theme.Padding()
	p.refusal = container.New(layout.NewCustomPaddedLayout(0, 0, margin, margin),
		container.NewVBox(layout.NewSpacer(), p.refusalText, container.NewCenter(openSettings), layout.NewSpacer()))
	p.refusal.Hide()

	var heading fyne.CanvasObject = widget.NewLabelWithStyle(o.Title, fyne.TextAlignLeading, fyne.TextStyle{Bold: true})
	if o.Trailing != nil {
		heading = container.NewBorder(nil, nil, nil, o.Trailing, heading)
	}
	location := container.NewBorder(nil, nil, p.up, container.NewHBox(p.refresh, p.newFolder), p.crumbs)
	top := container.NewVBox(heading, location, header(), widget.NewSeparator())
	bar := container.NewBorder(nil, nil, nil, p.readOnly, p.path)
	p.target, p.overlay = newDropTarget()
	p.listing = container.NewStack(container.NewThemeOverride(p.list, rowsTheme{fyne.CurrentApp().Settings().Theme()}), p.refusal)
	p.content = container.NewBorder(top, container.NewVBox(p.status, widget.NewSeparator(), bar), nil, nil, p.listing)
	p.updateActions()
	return p
}

func (p *Pane) CreateRenderer() fyne.WidgetRenderer {
	return widget.NewSimpleRenderer(container.NewStack(p.content, p.overlay))
}

// Start lists the folder the files start in: the first place, if the pane
// has places.
func (p *Pane) Start() {
	if p.places != nil {
		p.refreshPlaces()
		return
	}
	go func() {
		home, err := p.fs.Home()
		p.do(func() {
			if err != nil {
				p.ShowStatus(describe(lang.L("Couldn't open {{.Place}}'s files.", map[string]any{"Place": p.where}), err))
				return
			}
			p.Load(home)
		})
	}()
}

// Load lists dir, then shows it with the items named selectNames selected,
// those there are. If it can't, the folder shown stays, and the status says
// why.
func (p *Pane) Load(dir string, selectNames ...string) {
	p.loadSaying(dir, "", selectNames...)
}

// loadSaying loads dir as load does, and then says status, a problem, unless
// it's empty.
func (p *Pane) loadSaying(dir, status string, selectNames ...string) {
	p.loads++
	load := p.loads
	go func() {
		entries, err := p.fs.ReadDir(dir)
		refused := ""
		if p.access != nil {
			refused = p.access(dir, err)
		}
		p.do(func() {
			if load != p.loads {
				return
			}
			if refused != "" {
				p.showRefusal(dir, refused)
				return
			}
			if err != nil {
				p.ShowStatus(describe(lang.L("Couldn't open {{.Name}}.", map[string]any{"Name": dir}), err))
				return
			}
			p.show(dir, entries, selectNames)
			if status != "" {
				p.ShowStatus(status)
			}
		})
	}()
}

// Reload lists the folder shown again, keeping the selection, and finds the
// places again, if the pane has places.
func (p *Pane) Reload() {
	if p.dir == "" || p.places != nil {
		p.Start()
		return
	}
	p.Load(p.dir, p.selectedNames()...)
}

// show shows entries, dir's files and folders, with the items named
// selectNames selected, those there are. Hidden files, whose names start with
// a dot or that the system hides, show only if hidden is true, and folders
// come first.
func (p *Pane) show(dir string, entries []files.Entry, selectNames []string) {
	if !p.hidden {
		entries = slices.DeleteFunc(entries, func(e files.Entry) bool { return e.Hidden || strings.HasPrefix(e.Name, ".") })
	}
	slices.SortFunc(entries, func(a, b files.Entry) int {
		if a.Dir() != b.Dir() {
			if a.Dir() {
				return -1
			}
			return 1
		}
		return cmp.Or(cmp.Compare(strings.ToLower(a.Name), strings.ToLower(b.Name)), cmp.Compare(a.Name, b.Name))
	})
	moved := dir != p.dir
	p.dir = dir
	p.entries = entries
	p.refused = false
	p.refusal.Hide()
	p.list.Show()
	p.setCrumbs()
	p.hideStatus()
	clear(p.selected)
	p.anchor = -1
	for i, e := range entries {
		if slices.Contains(selectNames, e.Name) {
			p.selected[i] = true
			if p.anchor < 0 {
				p.anchor = i
			}
		}
	}
	p.cursor = p.anchor
	p.list.Refresh()
	if moved {
		p.list.ScrollToTop()
	}
	if p.anchor >= 0 {
		p.list.ScrollTo(p.anchor)
	}
	p.updateActions()
}

// showRefusal shows dir, which the system didn't let the app list, with why
// in place of its files: text, which says how to allow it. Refresh tries
// again.
func (p *Pane) showRefusal(dir, text string) {
	p.dir = dir
	p.entries = nil
	p.refused = true
	p.setCrumbs()
	p.hideStatus()
	clear(p.selected)
	p.anchor, p.cursor = -1, -1
	p.list.Refresh()
	p.list.Hide()
	p.refusalText.SetText(text)
	p.refusal.Show()
	p.updateActions()
}

// setCrumbs shows the path to the folder shown in the breadcrumbs, with the
// places in a menu on the first if there's more than one, and in the status
// bar, which also says whether the folder is read-only.
func (p *Pane) setCrumbs() {
	if p.dir == "" {
		p.crumbs.set(nil, nil)
	} else {
		p.crumbs.set(p.crumbsOf(p.dir), p.placesMenu())
	}
	p.path.SetText(p.dir)
	p.readOnly.Hidden = p.ReadOnlyAt(p.dir) == nil
	p.readOnly.Refresh()
}

// crumbsOf returns the folders on the path to dir, from the top of its place,
// or of the files if the pane has no places.
func (p *Pane) crumbsOf(dir string) []crumb {
	top := ""
	var topName string
	if r := p.placeOf(dir); r != nil {
		top, topName = r.Path, r.Name
	}
	var crumbs []crumb
	for d := dir; ; d = p.fs.Parent(d) {
		if d == top {
			crumbs = append(crumbs, crumb{name: topName, path: d})
			break
		}
		if p.fs.Parent(d) == d {
			// The top of this device's files: the computer, named
			// after its drive where there's more than one (C:\).
			name := d
			if d == "/" {
				name = ""
			}
			crumbs = append(crumbs, crumb{name: name, icon: theme.ComputerIcon(), path: d})
			break
		}
		crumbs = append(crumbs, crumb{name: p.fs.Base(d), path: d})
	}
	slices.Reverse(crumbs)
	return crumbs
}

// open opens item id if it's a folder.
func (p *Pane) open(id widget.ListItemID) {
	if id < 0 || id >= len(p.entries) || !p.entries[id].Dir() {
		return
	}
	p.Load(p.fs.Join(p.dir, p.entries[id].Name))
}

// openSelected opens the item selected if it's the only one.
func (p *Pane) openSelected() {
	if len(p.selected) == 1 {
		for id := range p.selected {
			p.open(id)
		}
	}
}

// keyModifiers returns the modifier keys held down. Tests replace it.
var keyModifiers = func() fyne.KeyModifier {
	if d, ok := fyne.CurrentApp().Driver().(desktop.Driver); ok {
		return d.CurrentKeyModifiers()
	}
	return 0
}

// tapped selects item id, tapped with the modifier keys mods held down, as
// choose does, and gives the list the focus, as a List's own items do, so
// the keyboard reaches it.
func (p *Pane) tapped(id widget.ListItemID, mods fyne.KeyModifier) {
	p.focusList()
	p.choose(id, mods)
}

// choose selects item id as Finder and Explorer do with the modifier keys
// mods: on its own; with the shortcut key (⌘ on macOS, Ctrl elsewhere),
// adding it to the selection or taking it out; with Shift, the items from the
// anchor to it, added to the selection if the shortcut key is held too.
func (p *Pane) choose(id widget.ListItemID, mods fyne.KeyModifier) {
	if id < 0 || id >= len(p.entries) {
		return
	}
	add := mods&fyne.KeyModifierShortcutDefault != 0
	switch {
	case mods&fyne.KeyModifierShift != 0 && p.anchor >= 0:
		if !add {
			clear(p.selected)
		}
		for i := min(p.anchor, id); i <= max(p.anchor, id); i++ {
			p.selected[i] = true
		}
	case add:
		if p.selected[id] {
			delete(p.selected, id)
		} else {
			p.selected[id] = true
		}
		p.anchor = id
	default:
		clear(p.selected)
		p.selected[id] = true
		p.anchor = id
	}
	p.cursor = id
	p.list.Refresh()
	p.updateActions()
}

// step selects the item after the selection (delta 1, the Down arrow) or
// before it (-1, Up), as Finder does: with nothing selected, the first or the
// last item. With Shift held, it moves the end of the selection away from the
// anchor instead, so the selection grows or shrinks.
func (p *Pane) step(delta int) {
	n := len(p.entries)
	if n == 0 {
		return
	}
	mods := keyModifiers() & fyne.KeyModifierShift
	var id widget.ListItemID
	switch {
	case len(p.selected) == 0:
		id = 0
		if delta < 0 {
			id = n - 1
		}
		mods = 0
	case mods != 0 && p.cursor >= 0:
		id = p.cursor + delta
	case delta > 0:
		id = slices.Max(slices.Collect(maps.Keys(p.selected))) + 1
	default:
		id = slices.Min(slices.Collect(maps.Keys(p.selected))) - 1
	}
	id = min(max(id, 0), n-1)
	p.choose(id, mods)
	p.list.ScrollTo(id)
}

// selectAll selects every item.
func (p *Pane) selectAll() {
	for i := range p.entries {
		p.selected[i] = true
	}
	if p.anchor < 0 && len(p.entries) > 0 {
		p.anchor, p.cursor = 0, len(p.entries)-1
	}
	p.list.Refresh()
	p.updateActions()
}

// selectedItems returns the items selected, in the order they're listed.
func (p *Pane) selectedItems() []files.Entry {
	var items []files.Entry
	for i, e := range p.entries {
		if p.selected[i] {
			items = append(items, e)
		}
	}
	return items
}

// selectedItem returns the item selected, if there's only one.
func (p *Pane) selectedItem() (files.Entry, bool) {
	items := p.selectedItems()
	if len(items) != 1 {
		return files.Entry{}, false
	}
	return items[0], true
}

// selectedNames returns the names of the items selected.
func (p *Pane) selectedNames() []string {
	var names []string
	for _, e := range p.selectedItems() {
		names = append(names, e.Name)
	}
	return names
}

// selectedPaths returns the paths of the items selected.
func (p *Pane) selectedPaths() []string {
	var paths []string
	for _, name := range p.selectedNames() {
		paths = append(paths, p.fs.Join(p.dir, name))
	}
	return paths
}

// updateActions enables the actions that can be done, and says the folder
// shown or the selection may have changed.
func (p *Pane) updateActions() {
	p.UpdateActions()
	if p.onChange != nil {
		p.onChange()
	}
}

// UpdateActions enables the actions that can be done now. A pane does it
// whenever its folder or its selection changes; call it when what its
// actions depend on changes otherwise, such as another pane.
func (p *Pane) UpdateActions() {
	selected := len(p.selected)
	writable := p.writable()
	p.rename.disabled = selected != 1 || !writable
	p.remove.disabled = selected == 0 || !writable
	for _, a := range p.extra {
		a.disabled = !a.enabled(p)
	}
	enable(p.newFolder, writable)
	parent := p.fs.Parent(p.dir)
	enable(p.up, p.dir != "" && parent != p.dir && p.within(parent))
}

// enable enables b if enabled is true, and disables it otherwise.
func enable(b *widget.Button, enabled bool) {
	if enabled {
		b.Enable()
	} else {
		b.Disable()
	}
}

// ShowStatus says text, a problem, under the listing, until the next folder
// shows.
func (p *Pane) ShowStatus(text string) {
	p.status.SetText(text)
	p.status.Show()
}

func (p *Pane) hideStatus() {
	p.status.Hide()
}

// askNewFolder asks for a name, and creates a folder with it.
func (p *Pane) askNewFolder() {
	p.askName(lang.L("New folder"), lang.L("Create"), "", func(name string) {
		p.change(func() (string, error) {
			return lang.L("Couldn't create {{.Name}}.", map[string]any{"Name": name}), p.fs.Mkdir(p.fs.Join(p.dir, name))
		}, name)
	})
}

// askRename asks for a new name for the item selected, and renames it.
func (p *Pane) askRename() {
	e, ok := p.selectedItem()
	if !ok {
		return
	}
	p.askName(lang.L("Rename"), lang.L("Rename"), e.Name, func(name string) {
		if name == e.Name {
			return
		}
		p.change(func() (string, error) {
			return lang.L("Couldn't rename {{.Name}}.", map[string]any{"Name": e.Name}), p.fs.Rename(p.fs.Join(p.dir, e.Name), p.fs.Join(p.dir, name))
		}, name)
	})
}

// askDelete asks whether to delete the items selected, once, and deletes
// them, stopping at the first it can't.
func (p *Pane) askDelete() {
	items := p.selectedItems()
	if len(items) == 0 {
		return
	}
	title, message := p.deleteQuestion(items)
	askConfirm(windowOf(p), title, message, lang.L("Delete"), func() {
		dir := p.dir
		p.change(func() (string, error) {
			for _, e := range items {
				if err := p.fs.RemoveAll(p.fs.Join(dir, e.Name)); err != nil {
					return lang.L("Couldn't delete {{.Name}}.", map[string]any{"Name": e.Name}), err
				}
			}
			return "", nil
		})
	})
}

// deleteQuestion asks whether to delete items: its title, and its message.
func (p *Pane) deleteQuestion(items []files.Entry) (title, message string) {
	// A link to a folder is deleted, not what's in it.
	folders := slices.ContainsFunc(items, func(e files.Entry) bool { return e.Dir() && !e.Link })
	if len(items) == 1 {
		e := items[0]
		if folders {
			return lang.L("Delete folder?"), lang.L("{{.Name}} and everything in it will be deleted from {{.Place}}. This can't be undone.", map[string]any{"Name": e.Name, "Place": p.where})
		}
		return lang.L("Delete file?"), lang.L("{{.Name}} will be deleted from {{.Place}}. This can't be undone.", map[string]any{"Name": e.Name, "Place": p.where})
	}
	names := make([]string, len(items))
	for i, e := range items {
		names[i] = e.Name
	}
	list := nameList(names)
	if folders {
		return lang.L("Delete {{.Count}} items?", map[string]any{"Count": len(items)}),
			lang.L("These will be deleted from {{.Place}}, folders with everything in them: {{.Names}}. This can't be undone.", map[string]any{"Names": list, "Place": p.where})
	}
	return lang.L("Delete {{.Count}} files?", map[string]any{"Count": len(items)}),
		lang.L("These files will be deleted from {{.Place}}: {{.Names}}. This can't be undone.", map[string]any{"Names": list, "Place": p.where})
}

// askName asks for a name in a dialog titled title, filled with name, and
// calls done with it once the user confirms with the button labelled confirm,
// or presses Return.
func (p *Pane) askName(title, confirm, name string, done func(string)) {
	entry := newNameEntry()
	entry.SetText(name)
	problem := widget.NewLabel("")
	problem.Wrapping = fyne.TextWrapWord
	problem.Importance = widget.DangerImportance
	problem.Hide()
	ok := dialogs.NewButton(confirm, nil)
	d := newDialog(windowOf(p), title, container.NewVBox(entry, problem), ok)
	// An empty name only disables the button: saying "Type a name" before
	// the user typed anything would be a scold.
	// check shows whether text is a valid name, and says so.
	check := func(text string) bool {
		err := validName(text)
		if err != nil && strings.TrimSpace(text) != "" {
			problem.SetText(err.Error())
			problem.Show()
		} else {
			problem.Hide()
		}
		if err != nil {
			ok.Disable()
		} else {
			ok.Enable()
		}
		fitDialog(d)
		return err == nil
	}
	submit := func() {
		if check(entry.Text) {
			d.Hide()
			done(strings.TrimSpace(entry.Text))
		}
	}
	ok.OnTapped = submit
	entry.OnSubmitted = func(string) { submit() }
	entry.OnChanged = func(text string) { check(text) }
	entry.onEscape = d.Hide
	check(name)
	showDialog(d)
	if c := fyne.CurrentApp().Driver().CanvasForObject(p); c != nil {
		c.Focus(entry)
	}
}

// nameEntry is the entry of the dialog that asks for a name. It has the
// focus, so Esc reaches it rather than the window: it calls onEscape.
type nameEntry struct {
	widget.Entry
	onEscape func()
}

func newNameEntry() *nameEntry {
	e := &nameEntry{}
	e.ExtendBaseWidget(e)
	return e
}

func (e *nameEntry) TypedKey(k *fyne.KeyEvent) {
	if k.Name == fyne.KeyEscape {
		e.onEscape()
		return
	}
	e.Entry.TypedKey(k)
}

// validName checks a name typed for a file or folder.
func validName(name string) error {
	name = strings.TrimSpace(name)
	switch {
	case name == "":
		return errors.New(lang.L("Type a name."))
	case strings.ContainsAny(name, `/\`):
		return errors.New(lang.L("A name can't contain / or \\."))
	case name == "." || name == "..":
		return errors.New(lang.L("Choose another name."))
	}
	return nil
}

// change makes a change to the files with act, then lists the folder again,
// with the items named selectNames selected. If act fails, it returns what
// failed, which the status says with why.
func (p *Pane) change(act func() (failed string, err error), selectNames ...string) {
	dir := p.dir
	go func() {
		failed, err := act()
		p.do(func() {
			if dir != p.dir {
				return
			}
			status := ""
			if err != nil {
				status = describe(failed, err)
			}
			p.loadSaying(dir, status, selectNames...)
		})
	}()
}

// fileList is a list that opens the item selected on Return or Enter, selects
// every item on Select All (⌘A on macOS, Ctrl+A elsewhere), calls onMove with
// 1 or -1 on the Down and Up arrows, calls onMenu with where it was
// right-clicked where there's no item, and calls onShortcut with the other
// keys pressed, as shortcuts, with the modifiers held down, if any. The List's
// own keyboard handling
// (a highlight the arrows move, Space to select it) is left out: the arrows
// move the selection, as in Finder.
type fileList struct {
	widget.List
	onEnter, onSelectAll func()
	onMove               func(delta int)
	onMenu               func(at fyne.Position)
	onShortcut           func(fyne.KeyboardShortcut)
}

func newFileList(length func() int, create func() fyne.CanvasObject, update func(widget.ListItemID, fyne.CanvasObject), onEnter, onSelectAll func(), onMove func(int), onMenu func(fyne.Position), onShortcut func(fyne.KeyboardShortcut)) *fileList {
	l := &fileList{onEnter: onEnter, onSelectAll: onSelectAll, onMove: onMove, onMenu: onMenu, onShortcut: onShortcut}
	l.Length, l.CreateItem, l.UpdateItem = length, create, update
	l.ExtendBaseWidget(l)
	return l
}

func (l *fileList) TypedKey(e *fyne.KeyEvent) {
	switch e.Name {
	case fyne.KeyReturn, fyne.KeyEnter:
		l.onEnter()
	case fyne.KeyDown:
		l.onMove(1)
	case fyne.KeyUp:
		l.onMove(-1)
	case fyne.KeyEscape:
		// The window takes Esc only while nothing has the focus, so the
		// list passes it on: it still goes Back.
		if c := fyne.CurrentApp().Driver().CanvasForObject(l); c != nil {
			c.Unfocus()
			if f := c.OnTypedKey(); f != nil {
				f(e)
			}
		}
	default:
		// The window sends keys held with Shift alone as keys.
		l.onShortcut(&desktop.CustomShortcut{KeyName: e.Name, Modifier: keyModifiers()})
	}
}

// FocusGained and FocusLost leave out the List's own, which show the
// highlight its arrow keys move.
func (l *fileList) FocusGained() {}

func (l *fileList) FocusLost() {}

// TappedSecondary is a right-click (or Control-click on macOS) on the list
// where there's no item: the items take their own.
func (l *fileList) TappedSecondary(e *fyne.PointEvent) {
	l.onMenu(e.AbsolutePosition)
}

func (l *fileList) TypedShortcut(s fyne.Shortcut) {
	switch s := s.(type) {
	case *fyne.ShortcutSelectAll:
		l.onSelectAll()
	case fyne.KeyboardShortcut:
		l.onShortcut(s)
	}
}

// Dir returns the folder shown, or "" until the first is listed.
func (p *Pane) Dir() string {
	return p.dir
}

// FS returns the files the pane shows.
func (p *Pane) FS() files.FS {
	return p.fs
}

// Entries returns the folder shown's files and folders, as listed.
func (p *Pane) Entries() []files.Entry {
	return slices.Clone(p.entries)
}

// Selected returns the items selected, in the order they're listed.
func (p *Pane) Selected() []files.Entry {
	return p.selectedItems()
}

// SelectedPaths returns the paths of the items selected.
func (p *Pane) SelectedPaths() []string {
	return p.selectedPaths()
}

// SetHidden shows hidden files if hidden is true, from the next listing:
// those whose names start with a dot, and those the system hides.
func (p *Pane) SetHidden(hidden bool) {
	p.hidden = hidden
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
