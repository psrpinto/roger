// Package home is the home view, a menu of the tools like the MPC's own
// Menu, and the tools it opens.
package home

import (
	"image/color"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/driver/desktop"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"

	"github.com/psrpinto/roger/internal/mpc"
	"github.com/psrpinto/roger/internal/ui/help"
)

const (
	// tileWidth and tileHeight are a tile's size, and iconSize its icon's.
	tileWidth, tileHeight = 136, 112
	iconSize              = 40
	// columns is the most tiles in a row.
	columns = 4
)

// Tool is a part of the app the menu opens, such as the shell.
type Tool struct {
	Name string
	Icon fyne.Resource
	// Color is the theme colour its icon is drawn in.
	Color fyne.ThemeColorName
	// New returns the tool's view for a login to the active device. It's
	// made the first time the tool opens during the login, and kept until
	// the login ends.
	New func(*mpc.Client) fyne.CanvasObject
	// Offline is set for a tool that doesn't need the MPC. Its view is made
	// with a nil client the first time it opens, kept for as long as the
	// app runs, and never covered by the guide.
	Offline bool
	// Settings is the tool's section of Settings, or nil if it has no
	// settings.
	Settings fyne.CanvasObject
	// Help is the tool's help, a page per tab, or nil if it has none.
	Help []help.Page
}

// shower is a tool's view that's told when it shows again.
type shower interface {
	Shown()
}

// dropper is a tool's view that takes files dropped on the window.
type dropper interface {
	Dropped([]fyne.URI)
}

// Home is the menu of the tools, and the tool it opened.
type Home struct {
	tools []Tool
	menu  fyne.CanvasObject
	grid  *widget.GridWrap
	// centre holds the grid and the note under it, in the middle of the
	// menu.
	centre *fyne.Container
	// offline is set while the app isn't connected to the active device.
	offline bool
	// tool shows the open tool, under guide.
	tool  *fyne.Container
	guide fyne.CanvasObject
	// The rest is only used on the UI goroutine.
	// client is the login to the active device, or nil.
	client *mpc.Client
	// views are the tools' views for the last login, made as they open.
	// They stay, under the guide, once it ends, until the next login.
	views []fyne.CanvasObject
	// open is the tool shown, or -1.
	open int
}

// New returns the home view. note says under the menu why the app isn't
// connected, while it isn't, footer is at the bottom of the view, and
// toolGuide, an overlay stacked over an open tool that needs the MPC, says
// how to get connected. onOpen opens tool i: it shows Open(i).
func New(tools []Tool, note, footer, toolGuide fyne.CanvasObject, onOpen func(i int)) *Home {
	h := &Home{tools: tools, tool: container.NewStack(), open: -1, views: make([]fyne.CanvasObject, len(tools))}
	grid := widget.NewGridWrap(
		func() int { return len(tools) },
		newTile,
		func(i widget.GridWrapItemID, o fyne.CanvasObject) {
			t := o.(*tile)
			h.renderTile(t, tools[i])
		},
	)
	h.grid = grid
	// Tiles open their tool, and stay unselected, so they open it again. A
	// faded tile's blocker takes clicks, but not the grid's keys.
	grid.OnSelected = func(i widget.GridWrapItemID) {
		grid.UnselectAll()
		if h.Available(i) {
			onOpen(i)
		}
	}
	// The tiles fill the grid from the left, so the grid is only as wide as
	// the tiles in a row, and as tall as its rows, in the middle of the view.
	// The half pixel keeps the grid's own count of
	// its columns from rounding down, and the extra pixel keeps it from
	// clipping the last row's border.
	across := float32(min(len(tools), columns))
	rows := float32((len(tools) + columns - 1) / columns)
	pad := theme.Padding()
	tiles := sized(grid, across*(tileWidth+pad)-pad+0.5, rows*(tileHeight+pad)-pad+1)
	// The note is as wide as the grid, and wraps.
	gap := canvas.NewRectangle(color.Transparent)
	gap.SetMinSize(fyne.NewSize(0, 2*theme.Padding()))
	h.centre = container.NewCenter(container.NewVBox(tiles, gap, note))
	h.menu = container.NewBorder(nil, container.NewPadded(footer), nil, nil, container.NewVScroll(container.NewPadded(h.centre)))
	h.guide = toolGuide
	return h
}

// sized returns o, at least width wide and height tall.
func sized(o fyne.CanvasObject, width, height float32) fyne.CanvasObject {
	size := canvas.NewRectangle(color.Transparent)
	size.SetMinSize(fyne.NewSize(width, height))
	return container.NewStack(size, o)
}

// renderTile shows tool on t: its icon in its colour, above its name, both
// faded while it needs the MPC and the app isn't connected to it, when it
// doesn't open.
func (h *Home) renderTile(t *tile, tool Tool) {
	t.name.SetText(tool.Name)
	if h.offline && !tool.Offline {
		t.icon.SetResource(theme.NewColoredResource(tool.Icon, theme.ColorNameDisabled))
		t.name.Importance = widget.LowImportance
		t.blocker.Show()
	} else {
		t.icon.SetResource(theme.NewColoredResource(tool.Icon, tool.Color))
		t.name.Importance = widget.MediumImportance
		t.blocker.Hide()
	}
	t.name.Refresh()
}

// Available reports whether tool i can be opened from the menu: it doesn't
// need the MPC, or the app is connected to it.
func (h *Home) Available(i int) bool {
	return !h.offline || h.tools[i].Offline
}

// SetOffline fades the tools that need the MPC, which then don't open, while
// offline is set, i.e. while the app isn't connected to the active device. A
// tool open stays open. Call it
// each time the note may have changed: it lays the menu out again, since
// showing, hiding or changing the note doesn't.
func (h *Home) SetOffline(offline bool) {
	if offline != h.offline {
		h.offline = offline
		h.grid.Refresh()
	}
	h.centre.Refresh()
}

// tile is a tool in the menu: its icon, in its colour, above its name, in a
// border. The border isn't filled, so the menu's hover and focus highlights
// show in it.
type tile struct {
	widget.BaseWidget
	icon *widget.Icon
	name *widget.Label
	// blocker covers a faded tile, so the grid neither highlights nor opens
	// it.
	blocker *blocker
}

func newTile() fyne.CanvasObject {
	t := &tile{icon: widget.NewIcon(nil), name: widget.NewLabelWithStyle("", fyne.TextAlignCenter, fyne.TextStyle{}), blocker: newBlocker()}
	t.ExtendBaseWidget(t)
	return t
}

func (t *tile) CreateRenderer() fyne.WidgetRenderer {
	size := canvas.NewRectangle(color.Transparent)
	size.SetMinSize(fyne.NewSize(tileWidth, tileHeight))
	border := canvas.NewRectangle(color.Transparent)
	// The border is inset, so the grid's scroller doesn't clip its stroke.
	inset := container.New(layout.NewCustomPaddedLayout(1, 1, 1, 1), border)
	icon := container.NewCenter(container.NewGridWrap(fyne.NewSquareSize(iconSize), t.icon))
	content := container.NewVBox(layout.NewSpacer(), icon, t.name, layout.NewSpacer())
	r := &tileRenderer{WidgetRenderer: widget.NewSimpleRenderer(container.NewStack(size, inset, content, t.blocker)), tile: t, border: border}
	r.applyTheme()
	return r
}

// tileRenderer lays the tile out as a simple renderer does, and applies the
// theme's colours to its border on each refresh.
type tileRenderer struct {
	fyne.WidgetRenderer
	tile   *tile
	border *canvas.Rectangle
}

func (r *tileRenderer) Refresh() {
	r.applyTheme()
	r.WidgetRenderer.Refresh()
}

func (r *tileRenderer) applyTheme() {
	th := r.tile.Theme()
	v := fyne.CurrentApp().Settings().ThemeVariant()
	r.border.StrokeColor = th.Color(theme.ColorNameSeparator, v)
	r.border.StrokeWidth = 1
	r.border.CornerRadius = th.Size(theme.SizeNameSelectionRadius)
	r.border.Refresh()
}

// Menu returns the menu of the tools.
func (h *Home) Menu() fyne.CanvasObject {
	return h.menu
}

// Open returns the view of tool i: its view while the app is connected, and
// the guide otherwise. It stays tool i's until Close.
func (h *Home) Open(i int) fyne.CanvasObject {
	h.open = i
	h.render()
	return h.tool
}

// Shown tells the open tool's view that it shows. Call it once the view Open
// returned shows.
func (h *Home) Shown() {
	if h.open < 0 {
		return
	}
	if s, ok := h.views[h.open].(shower); ok {
		s.Shown()
	}
}

// Dropped gives uris, dropped on the window, to the open tool's view, if it
// takes them and the app is connected or the tool doesn't need it.
func (h *Home) Dropped(uris []fyne.URI) {
	if h.open < 0 || (h.client == nil && !h.tools[h.open].Offline) {
		return
	}
	if d, ok := h.views[h.open].(dropper); ok {
		d.Dropped(uris)
	}
}

// Close tells the home view that the open tool doesn't show any more.
func (h *Home) Close() {
	h.open = -1
}

// SetClient sets the login to the active device, or nil once it ends. A new
// login drops the views of the tools that need the MPC, made for the last
// one; until then, they stay.
func (h *Home) SetClient(client *mpc.Client) {
	if client == h.client {
		return
	}
	h.client = client
	if client != nil {
		for i, tool := range h.tools {
			if !tool.Offline {
				h.views[i] = nil
			}
		}
	}
	h.render()
}

// render shows the open tool's view, made for the login if it wasn't, under
// the guide, or on its own for a tool that doesn't need the MPC.
func (h *Home) render() {
	if h.open < 0 {
		h.tool.Objects = nil
		return
	}
	tool := h.tools[h.open]
	if tool.Offline {
		if h.views[h.open] == nil {
			h.views[h.open] = tool.New(nil)
		}
		h.tool.Objects = []fyne.CanvasObject{h.views[h.open]}
		h.tool.Refresh()
		return
	}
	if h.client != nil && h.views[h.open] == nil {
		h.views[h.open] = tool.New(h.client)
	}
	h.tool.Objects = []fyne.CanvasObject{h.guide}
	if view := h.views[h.open]; view != nil {
		h.tool.Objects = []fyne.CanvasObject{view, h.guide}
	}
	h.tool.Refresh()
}

// blocker takes the clicks and hovers meant for what it covers. Fyne gives
// them to the deepest object that takes them, so the grid's item under it
// gets none: it isn't highlighted, and doesn't select.
type blocker struct {
	widget.BaseWidget
}

var (
	_ fyne.Tappable          = (*blocker)(nil)
	_ fyne.SecondaryTappable = (*blocker)(nil)
	_ desktop.Hoverable      = (*blocker)(nil)
)

func newBlocker() *blocker {
	b := &blocker{}
	b.ExtendBaseWidget(b)
	return b
}

func (*blocker) Tapped(*fyne.PointEvent)          {}
func (*blocker) TappedSecondary(*fyne.PointEvent) {}
func (*blocker) MouseIn(*desktop.MouseEvent)      {}
func (*blocker) MouseMoved(*desktop.MouseEvent)   {}
func (*blocker) MouseOut()                        {}

func (b *blocker) CreateRenderer() fyne.WidgetRenderer {
	return widget.NewSimpleRenderer(canvas.NewRectangle(color.Transparent))
}
