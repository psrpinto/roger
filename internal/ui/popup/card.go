// Package popup shows content over a view, styled as Fyne's pop-ups.
package popup

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/driver/desktop"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
)

// Card shows content on a card styled as Fyne's pop-ups. It takes the taps,
// scrolls and hovers meant for what's under it.
type Card struct {
	widget.BaseWidget
	content fyne.CanvasObject
}

var (
	_ fyne.Tappable          = (*Card)(nil)
	_ fyne.SecondaryTappable = (*Card)(nil)
	_ fyne.Scrollable        = (*Card)(nil)
	_ desktop.Hoverable      = (*Card)(nil)
)

// NewCard returns a card of content.
func NewCard(content fyne.CanvasObject) *Card {
	c := &Card{content: content}
	c.ExtendBaseWidget(c)
	return c
}

func (*Card) Tapped(*fyne.PointEvent)          {}
func (*Card) TappedSecondary(*fyne.PointEvent) {}
func (*Card) Scrolled(*fyne.ScrollEvent)       {}
func (*Card) MouseIn(*desktop.MouseEvent)      {}
func (*Card) MouseMoved(*desktop.MouseEvent)   {}
func (*Card) MouseOut()                        {}

func (c *Card) CreateRenderer() fyne.WidgetRenderer {
	background := canvas.NewRectangle(nil)
	r := &cardRenderer{
		WidgetRenderer: widget.NewSimpleRenderer(container.NewStack(background, container.NewPadded(container.NewPadded(c.content)))),
		card:           c,
		background:     background,
	}
	r.applyTheme()
	return r
}

// cardRenderer lays the card out as a simple renderer does, and applies the
// theme's colours to its background on each refresh.
type cardRenderer struct {
	fyne.WidgetRenderer
	card       *Card
	background *canvas.Rectangle
}

func (r *cardRenderer) Refresh() {
	r.applyTheme()
	r.WidgetRenderer.Refresh()
}

// applyTheme colours the card as Fyne colours a pop-up.
func (r *cardRenderer) applyTheme() {
	th := r.card.Theme()
	v := fyne.CurrentApp().Settings().ThemeVariant()
	r.background.FillColor = th.Color(theme.ColorNameOverlayBackground, v)
	r.background.StrokeColor = th.Color(theme.ColorNameSeparator, v)
	r.background.StrokeWidth = 1
	r.background.CornerRadius = th.Size(theme.SizeNamePopupRadius)
	r.background.Refresh()
}

// Corner lays its objects out in its bottom trailing corner, lined up with
// its trailing edge and the padding above its bottom, Width wide at most and
// as tall as they need, as cards that float over a view are.
type Corner struct {
	Width float32
}

func (c Corner) Layout(objects []fyne.CanvasObject, size fyne.Size) {
	pad := theme.Padding()
	for _, o := range objects {
		width := min(c.Width, size.Width)
		// A wrapped label's height depends on its width, so the object is
		// given its width before its height is read.
		o.Resize(fyne.NewSize(width, o.MinSize().Height))
		o.Resize(fyne.NewSize(width, o.MinSize().Height))
		o.Move(fyne.NewPos(size.Width-width, size.Height-pad-o.Size().Height))
	}
}

func (Corner) MinSize([]fyne.CanvasObject) fyne.Size {
	return fyne.Size{}
}
