package filepane

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
)

// crumb is a folder on the path a pane shows.
type crumb struct {
	name string
	// icon, if set, shows before the name: the first crumb's, for the top
	// of this device's files.
	icon fyne.Resource
	path string
}

// breadcrumbs shows the path of the folder a pane shows: a button for each
// folder above it, which opens it, then the folder itself. The first crumb
// can be a menu instead, of the places a pane offers. When they don't fit,
// the crumbs after the first fold into a … button that lists them in a menu;
// the first ones too, unless the first is the places menu, which stays.
type breadcrumbs struct {
	widget.BaseWidget
	onOpen func(path string)
	// The rest is only used on the UI goroutine.
	crumbs []crumb
	// menu, if set, is shown by the first crumb.
	menu *fyne.Menu
	// more lists the folded crumbs: `folded` of them, after the first if
	// it's the places menu.
	more   *widget.Button
	folded int
	// items show the crumbs, one each: a button for those above the folder
	// shown, then current, unless the first is also the folder shown and
	// the places menu.
	items   []fyne.CanvasObject
	current *widget.Label
	// seps go between the items shown, as many as needed.
	seps []*widget.Label
	box  *fyne.Container
}

// newBreadcrumbs returns breadcrumbs that call onOpen with a crumb's path when
// it's clicked.
func newBreadcrumbs(onOpen func(path string)) *breadcrumbs {
	b := &breadcrumbs{onOpen: onOpen}
	b.ExtendBaseWidget(b)
	b.more = widget.NewButton("…", func() { b.showMenu(b.more, b.foldedMenu()) })
	b.more.Importance = widget.LowImportance
	b.current = widget.NewLabelWithStyle("", fyne.TextAlignLeading, fyne.TextStyle{Bold: true})
	b.current.Truncation = fyne.TextTruncateEllipsis
	b.box = container.New(&crumbsLayout{b})
	b.set(nil, nil)
	return b
}

func (b *breadcrumbs) CreateRenderer() fyne.WidgetRenderer {
	return widget.NewSimpleRenderer(b.box)
}

// set shows crumbs, the last of them the folder shown. If menu isn't nil, the
// first crumb shows it instead of opening its folder.
func (b *breadcrumbs) set(crumbs []crumb, menu *fyne.Menu) {
	b.crumbs, b.menu = crumbs, menu
	b.items, b.seps = nil, nil
	b.current.SetText("")
	for i, c := range crumbs {
		b.seps = append(b.seps, newSep())
		switch {
		case i == 0 && menu != nil:
			button := widget.NewButtonWithIcon(c.name, theme.MenuDropDownIcon(), nil)
			button.IconPlacement = widget.ButtonIconTrailingText
			button.Importance = widget.LowImportance
			button.OnTapped = func() { b.showMenu(button, menu) }
			b.items = append(b.items, button)
		case i == len(crumbs)-1:
			b.current.SetText(c.name)
			b.items = append(b.items, b.current)
		default:
			button := widget.NewButtonWithIcon(c.name, c.icon, func() { b.onOpen(c.path) })
			button.Importance = widget.LowImportance
			b.items = append(b.items, button)
		}
	}
	objects := []fyne.CanvasObject{b.more, b.current}
	for _, s := range b.seps {
		objects = append(objects, s)
	}
	for _, o := range b.items {
		if o != b.current {
			objects = append(objects, o)
		}
	}
	b.box.Objects = objects
	b.box.Refresh()
}

// crumbAt returns the folder of the crumb at at, a position in the canvas,
// and where the crumb is, if one is shown there.
func (b *breadcrumbs) crumbAt(at fyne.Position) (path string, pos fyne.Position, size fyne.Size, ok bool) {
	d := fyne.CurrentApp().Driver()
	for i, o := range b.items {
		if !o.Visible() {
			continue
		}
		if p, s := d.AbsolutePositionForObject(o), o.Size(); inside(at, p, s) {
			return b.crumbs[i].path, p, s, true
		}
	}
	return "", pos, size, false
}

// names returns the crumbs' names.
func (b *breadcrumbs) names() []string {
	names := make([]string, len(b.crumbs))
	for i, c := range b.crumbs {
		names[i] = c.name
	}
	return names
}

// pinned returns how many crumbs at the start never fold: the places menu.
func (b *breadcrumbs) pinned() int {
	if b.menu != nil && len(b.crumbs) > 0 {
		return 1
	}
	return 0
}

// foldedMenu returns a menu of the folded crumbs.
func (b *breadcrumbs) foldedMenu() *fyne.Menu {
	start := b.pinned()
	items := make([]*fyne.MenuItem, b.folded)
	for i, c := range b.crumbs[start : start+b.folded] {
		items[i] = fyne.NewMenuItem(c.name, func() { b.onOpen(c.path) })
		items[i].Icon = c.icon
	}
	return fyne.NewMenu("", items...)
}

// showMenu shows menu under button.
func (b *breadcrumbs) showMenu(button *widget.Button, menu *fyne.Menu) {
	c := fyne.CurrentApp().Driver().CanvasForObject(button)
	if c == nil {
		return
	}
	pos := fyne.CurrentApp().Driver().AbsolutePositionForObject(button).AddXY(0, button.Size().Height)
	widget.ShowPopUpMenuAtPosition(menu, c, pos)
}

func newSep() *widget.Label {
	sep := widget.NewLabel("›")
	sep.Importance = widget.LowImportance
	return sep
}

// crumbsLayout lays out breadcrumbs in a row, folding crumbs into the …
// button when they don't all fit.
type crumbsLayout struct {
	b *breadcrumbs
}

func (l *crumbsLayout) Layout(_ []fyne.CanvasObject, size fyne.Size) {
	b := l.b
	n := len(b.items)
	if n == 0 {
		for _, o := range b.box.Objects {
			show(o, false)
		}
		return
	}
	pinned := b.pinned()
	sepWidth := b.seps[0].MinSize().Width
	widthOf := func(o fyne.CanvasObject) float32 {
		if o == b.current {
			// Its full width, which its truncated label's minimum isn't.
			return fyne.MeasureText(b.current.Text, theme.TextSize(), b.current.TextStyle).Width + 2*theme.InnerPadding()
		}
		return o.MinSize().Width
	}
	// shown returns the objects shown with folded crumbs folded.
	shown := func(folded int) []fyne.CanvasObject {
		objects := append([]fyne.CanvasObject{}, b.items[:pinned]...)
		if folded > 0 {
			objects = append(objects, b.more)
		}
		return append(objects, b.items[pinned+folded:]...)
	}
	width := func(objects []fyne.CanvasObject) float32 {
		w := sepWidth * float32(len(objects)-1)
		for _, o := range objects {
			w += widthOf(o)
		}
		return w
	}
	// Fold as few as fit; the folder shown always stays, truncated if it
	// has to be.
	b.folded = 0
	for b.folded < n-1-pinned && width(shown(b.folded)) > size.Width {
		b.folded++
	}

	objects := shown(b.folded)
	visible := map[fyne.CanvasObject]bool{}
	for i, o := range objects {
		visible[o] = true
		if i > 0 {
			visible[b.seps[i-1]] = true
		}
	}
	for _, o := range b.box.Objects {
		show(o, visible[o])
	}
	x := float32(0)
	place := func(o fyne.CanvasObject, w float32) {
		h := o.MinSize().Height
		o.Move(fyne.NewPos(x, (size.Height-h)/2))
		o.Resize(fyne.NewSize(w, h))
		x += w
	}
	for i, o := range objects {
		if i > 0 {
			place(b.seps[i-1], sepWidth)
		}
		w := widthOf(o)
		if o == b.current {
			w = max(0, size.Width-x)
		}
		place(o, w)
	}
}

func (l *crumbsLayout) MinSize([]fyne.CanvasObject) fyne.Size {
	b := l.b
	h := max(b.more.MinSize().Height, b.current.MinSize().Height)
	sep := newSep().MinSize().Width
	w := b.more.MinSize().Width + sep + b.current.MinSize().Width
	if b.pinned() > 0 {
		w += b.items[0].MinSize().Width + sep
	}
	return fyne.NewSize(w, h)
}

// show shows or hides o, only when that changes it.
func show(o fyne.CanvasObject, visible bool) {
	if visible && !o.Visible() {
		o.Show()
	} else if !visible && o.Visible() {
		o.Hide()
	}
}
