package filepane

import (
	"strings"

	"fyne.io/fyne/v2"
)

// Place is a folder a pane offers in a menu on its first breadcrumb, such as
// a drive, and keeps to.
type Place struct {
	Name, Path string
	// ReadOnly says the pane changes nothing in it: it doesn't create,
	// rename, delete or copy files there.
	ReadOnly bool
}

// within says whether dir is in one of the places, or anywhere for a pane
// without places. It goes by the path, so a link can lead outside.
func (p *Pane) within(dir string) bool {
	if p.places == nil {
		return true
	}
	return p.placeOf(dir) != nil
}

// writable says whether the pane can change the folder it shows: it shows
// one, the system let the app list it, and it isn't in a read-only place.
func (p *Pane) writable() bool {
	return p.WritableAt(p.dir)
}

// WritableAt says whether files can be changed in dir, a folder the pane
// shows or one in or above it.
func (p *Pane) WritableAt(dir string) bool {
	return dir != "" && !p.refused && p.ReadOnlyAt(dir) == nil
}

// ReadOnlyAt returns the read-only place dir is in, the innermost place
// counting, or nil.
func (p *Pane) ReadOnlyAt(dir string) *Place {
	if r := p.placeOf(dir); r != nil && r.ReadOnly {
		return r
	}
	return nil
}

// placeOf returns the place dir is in, the innermost if there are several,
// or nil.
func (p *Pane) placeOf(dir string) *Place {
	var found *Place
	for i, r := range p.roots {
		if dir == r.Path || r.Path == "/" || strings.HasPrefix(dir, r.Path+"/") {
			if found == nil || len(r.Path) > len(found.Path) {
				found = &p.roots[i]
			}
		}
	}
	return found
}

// refreshPlaces finds the places again, then lists the folder shown again,
// or the first place if the folder isn't in one any more.
func (p *Pane) refreshPlaces() {
	go func() {
		places := p.places()
		p.do(func() {
			p.roots = places
			switch {
			case len(places) == 0:
				p.dir = ""
				p.entries = nil
				p.list.Refresh()
				p.setCrumbs()
				p.updateActions()
				p.ShowStatus(p.noPlaces)
			case p.dir != "" && p.within(p.dir):
				p.Load(p.dir, p.selectedNames()...)
			case p.dir == "" && p.startDir != "" && p.within(p.startDir):
				p.Load(p.startDir)
			default:
				p.Load(places[0].Path)
			}
		})
	}()
}

// placesMenu returns a menu of the places, with the folder shown's checked,
// or nil if there's only one, or none.
func (p *Pane) placesMenu() *fyne.Menu {
	if len(p.roots) < 2 {
		return nil
	}
	current := p.placeOf(p.dir)
	items := make([]*fyne.MenuItem, len(p.roots))
	for i, r := range p.roots {
		items[i] = fyne.NewMenuItem(r.Name, func() { p.Load(r.Path) })
		items[i].Checked = current != nil && current.Path == r.Path
	}
	return fyne.NewMenu("", items...)
}
