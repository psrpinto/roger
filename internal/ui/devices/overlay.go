package devices

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/driver/desktop"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"

	"github.com/psrpinto/roger/internal/ui/popup"
)

// overlay dims the view under it and shows content on a card in its middle,
// as a modal pop-up does, but over that view only, so the top bar stays
// usable. It takes the taps, scrolls and hovers meant for the view.
type overlay struct {
	widget.BaseWidget
	content fyne.CanvasObject
}

var (
	_ fyne.Tappable          = (*overlay)(nil)
	_ fyne.SecondaryTappable = (*overlay)(nil)
	_ fyne.Scrollable        = (*overlay)(nil)
	_ desktop.Hoverable      = (*overlay)(nil)
)

func newOverlay(content fyne.CanvasObject) *overlay {
	o := &overlay{content: content}
	o.ExtendBaseWidget(o)
	return o
}

func (*overlay) Tapped(*fyne.PointEvent)          {}
func (*overlay) TappedSecondary(*fyne.PointEvent) {}
func (*overlay) Scrolled(*fyne.ScrollEvent)       {}
func (*overlay) MouseIn(*desktop.MouseEvent)      {}
func (*overlay) MouseMoved(*desktop.MouseEvent)   {}
func (*overlay) MouseOut()                        {}

func (o *overlay) CreateRenderer() fyne.WidgetRenderer {
	backdrop := canvas.NewRectangle(nil)
	r := &overlayRenderer{
		WidgetRenderer: widget.NewSimpleRenderer(container.NewStack(backdrop, container.NewCenter(popup.NewCard(o.content)))),
		overlay:        o,
		backdrop:       backdrop,
	}
	r.applyTheme()
	return r
}

// overlayRenderer lays the overlay out as a simple renderer does, and applies
// the theme's colour to the backdrop on each refresh.
type overlayRenderer struct {
	fyne.WidgetRenderer
	overlay  *overlay
	backdrop *canvas.Rectangle
}

func (r *overlayRenderer) Refresh() {
	r.applyTheme()
	r.WidgetRenderer.Refresh()
}

// applyTheme dims the view as Fyne dims it under a modal pop-up.
func (r *overlayRenderer) applyTheme() {
	th := r.overlay.Theme()
	v := fyne.CurrentApp().Settings().ThemeVariant()
	r.backdrop.FillColor = th.Color(theme.ColorNameShadow, v)
	r.backdrop.Refresh()
}
