package filepane

import (
	"maps"
	"runtime"
	"slices"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/driver/desktop"
	"fyne.io/fyne/v2/lang"
	"fyne.io/fyne/v2/widget"
)

// showItemMenu shows the actions on the items selected at at, a position in
// the canvas, after a right-click on item id. As in Finder and Explorer, it
// selects the item alone first, unless it's selected already.
func (p *Pane) showItemMenu(id widget.ListItemID, at fyne.Position) {
	if id < 0 || id >= len(p.entries) {
		return
	}
	if !p.selected[id] {
		p.tapped(id, 0)
	} else {
		p.focusList()
	}
	p.showMenu(p.itemMenu(), at)
}

// showFolderMenu shows the actions on the folder shown at at, a position in
// the canvas, after a right-click where there's no item. As in Finder and
// Explorer, it clears the selection first.
func (p *Pane) showFolderMenu(at fyne.Position) {
	if p.dir == "" {
		return
	}
	p.focusList()
	clear(p.selected)
	p.anchor, p.cursor = -1, -1
	p.list.Refresh()
	p.updateActions()
	p.showMenu(p.folderMenu(), at)
}

// showMenuAtSelection shows the right-click menu from the keyboard: the
// actions on the items selected, below the first of them, or, with nothing
// selected, the actions on the folder shown, at the top of the list.
func (p *Pane) showMenuAtSelection() {
	if p.dir == "" {
		return
	}
	d := fyne.CurrentApp().Driver()
	if len(p.selected) == 0 {
		p.showFolderMenu(d.AbsolutePositionForObject(p.list))
		return
	}
	first := slices.Min(slices.Collect(maps.Keys(p.selected)))
	p.list.ScrollTo(first)
	at := d.AbsolutePositionForObject(p.list)
	for r := range p.rows {
		// A row the List keeps for later isn't in the window, which the
		// driver reports as its top left corner.
		if pos := d.AbsolutePositionForObject(r); r.id == first && r.Visible() && !pos.IsZero() {
			at = pos.AddXY(0, r.Size().Height)
			break
		}
	}
	p.focusList()
	p.showMenu(p.itemMenu(), at)
}

// isMenuKey says whether s opens the right-click menu: ⌃↩, as in Finder on
// macOS 15 and later, or Shift+F10 or the Menu key, as on Windows and Linux.
// Each works everywhere, since none does anything else here.
func isMenuKey(s fyne.KeyboardShortcut) bool {
	switch s.Key() {
	case fyne.KeyReturn, fyne.KeyEnter:
		return s.Mod() == fyne.KeyModifierControl
	case fyne.KeyF10:
		return s.Mod() == fyne.KeyModifierShift
	case desktop.KeyMenu:
		return s.Mod() == 0
	}
	return false
}

// itemMenu returns the actions on the items selected, and Open for a folder.
func (p *Pane) itemMenu() *fyne.Menu {
	var items []*fyne.MenuItem
	if e, ok := p.selectedItem(); ok && e.Dir() {
		items = append(items, fyne.NewMenuItem(lang.L("Open"), p.openSelected))
	}
	// No separators: with so few items, they'd split almost every one off.
	for _, a := range p.extra {
		items = append(items, a.menuItem())
	}
	items = append(items, p.rename.menuItem(), p.remove.menuItem())
	return fyne.NewMenu("", items...)
}

// folderMenu returns the actions on the folder shown.
func (p *Pane) folderMenu() *fyne.Menu {
	newFolder := buttonItem(lang.L("New folder"), p.newFolder)
	newFolder.Shortcut = newFolderKeys[0]
	return fyne.NewMenu("", newFolder, buttonItem(lang.L("Refresh"), p.refresh))
}

// action is something the right-click menu offers on the items selected:
// its label, what it does, the keys that do it too, if any, and whether it
// can't be done now, which UpdateActions decides, with enabled for the
// actions the pane's user adds.
type action struct {
	label    string
	run      func()
	keys     []fyne.KeyboardShortcut
	enabled  func(*Pane) bool
	disabled bool
}

// menuItem returns a menu item that does what a does, enabled as a is, and
// shows the first of its keys.
func (a *action) menuItem() *fyne.MenuItem {
	item := fyne.NewMenuItem(a.label, a.run)
	item.Disabled = a.disabled
	if len(a.keys) > 0 {
		item.Shortcut = a.keys[0]
	}
	return item
}

// CopyKeys copy the items selected to another pane: F5, as in Total
// Commander, Midnight Commander, WinSCP and ForkLift.
var CopyKeys = []fyne.KeyboardShortcut{&desktop.CustomShortcut{KeyName: fyne.KeyF5}}

// newFolderKeys create a folder in the folder shown: ⇧⌘N, as in Finder
// (Ctrl+Shift+N elsewhere, as in Explorer), and F7, as in the commanders
// CopyKeys follows.
var newFolderKeys = []fyne.KeyboardShortcut{
	&desktop.CustomShortcut{KeyName: fyne.KeyN, Modifier: fyne.KeyModifierShortcutDefault | fyne.KeyModifierShift},
	&desktop.CustomShortcut{KeyName: fyne.KeyF7},
}

// renameKeys rename the item selected: F2, as in Explorer and Linux's file
// managers. Finder's Return opens the item selected here, as in Explorer.
var renameKeys = []fyne.KeyboardShortcut{&desktop.CustomShortcut{KeyName: fyne.KeyF2}}

// deleteKeys returns the keys that delete the items selected: on macOS, the
// key labelled delete (⌫), forward delete (⌦) and Finder's ⌘⌫; elsewhere,
// Delete. Backspace isn't one there: in Explorer it goes back a folder.
func deleteKeys() []fyne.KeyboardShortcut {
	if runtime.GOOS == "darwin" {
		return []fyne.KeyboardShortcut{
			&desktop.CustomShortcut{KeyName: fyne.KeyBackspace},
			&desktop.CustomShortcut{KeyName: fyne.KeyDelete},
			&desktop.CustomShortcut{KeyName: fyne.KeyBackspace, Modifier: fyne.KeyModifierSuper},
		}
	}
	return []fyne.KeyboardShortcut{&desktop.CustomShortcut{KeyName: fyne.KeyDelete}}
}

// shortcut shows the right-click menu if s is a key that opens it, and
// otherwise does the action that s is one of the keys of, if it can be done
// now.
func (p *Pane) shortcut(s fyne.KeyboardShortcut) {
	switch {
	case isMenuKey(s):
		p.showMenuAtSelection()
		return
	case isOneOf(s, newFolderKeys):
		if !p.newFolder.Disabled() {
			p.askNewFolder()
		}
		return
	}
	for _, a := range append(slices.Clone(p.extra), p.rename, p.remove) {
		if isOneOf(s, a.keys) {
			if !a.disabled {
				a.run()
			}
			return
		}
	}
}

// isOneOf says whether s is one of keys.
func isOneOf(s fyne.KeyboardShortcut, keys []fyne.KeyboardShortcut) bool {
	for _, k := range keys {
		if k.Key() == s.Key() && k.Mod() == s.Mod() {
			return true
		}
	}
	return false
}

// buttonItem returns a menu item labelled label that does what b does,
// enabled as b is, so the menu and the buttons follow the same rules.
func buttonItem(label string, b *widget.Button) *fyne.MenuItem {
	item := fyne.NewMenuItem(label, b.OnTapped)
	item.Disabled = b.Disabled()
	return item
}

// showMenu shows menu at at, a position in the canvas.
func (p *Pane) showMenu(menu *fyne.Menu, at fyne.Position) {
	if c := fyne.CurrentApp().Driver().CanvasForObject(p); c != nil {
		widget.ShowPopUpMenuAtPosition(menu, c, at)
	}
}

// focusList gives the list the focus, as a tap on one of its items does, so
// the keyboard reaches it.
func (p *Pane) focusList() {
	if c := fyne.CurrentApp().Driver().CanvasForObject(p.list); c != nil {
		c.Focus(p.list)
	}
}
