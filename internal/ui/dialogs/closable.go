package dialogs

import (
	"image/color"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/driver/desktop"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"

	"github.com/psrpinto/roger/internal/ui/popup"
)

// Closable is a dialog with no buttons at its bottom, for content that is
// itself a choice, or that's only read: a × at the end of its title closes
// it, as do a click outside it and Esc. Fyne's own dialogs have neither: their title is only
// text, and a click outside one does nothing. Show it with Show.
type Closable struct {
	window   fyne.Window
	root     *backdrop
	closed   []func()
	shown    bool
	closeBtn *Button
}

var _ dialog.Dialog = (*Closable)(nil)

// NewClosable returns a dialog titled title that shows content over w, as
// wide as the app's other dialogs.
func NewClosable(w fyne.Window, title string, content fyne.CanvasObject) *Closable {
	d := &Closable{window: w}
	heading := widget.NewLabelWithStyle(title, fyne.TextAlignLeading, fyne.TextStyle{Bold: true})
	d.closeBtn = NewButton("", d.Hide)
	d.closeBtn.Icon = theme.CancelIcon()
	d.closeBtn.Importance = widget.LowImportance
	wide := canvas.NewRectangle(color.Transparent)
	wide.SetMinSize(fyne.NewSize(width, 0))
	body := container.NewStack(wide, container.NewBorder(container.NewBorder(nil, nil, nil, d.closeBtn, heading), nil, nil, nil, content))
	d.root = newBackdrop(popup.NewCard(body), d.Hide)
	return d
}

// Fill makes the dialog fill the window, but for margin on each side, as
// the window's size changes, instead of being as big as its content.
func (d *Closable) Fill(margin float32) {
	d.root.margin = margin
}

// Show shows the dialog. Call the package's Show instead, so Esc reaches it.
func (d *Closable) Show() {
	if d.shown {
		return
	}
	d.shown = true
	d.root.Resize(d.window.Canvas().Size())
	d.window.Canvas().Overlays().Add(d.root)
	// Wrapped text is as tall as the width it was last laid out at, so the
	// dialog is laid out again once it has its width.
	d.root.Refresh()
}

// Hide closes the dialog.
func (d *Closable) Hide() {
	if !d.shown {
		return
	}
	d.shown = false
	d.window.Canvas().Overlays().Remove(d.root)
	for _, f := range d.closed {
		f()
	}
}

// Dismiss closes the dialog, as its × does.
func (d *Closable) Dismiss() { d.Hide() }

// SetOnClosed adds f to what's called when the dialog closes.
func (d *Closable) SetOnClosed(f func()) { d.closed = append(d.closed, f) }

// Refresh lays the dialog out again, as after its content changed.
func (d *Closable) Refresh() { d.root.Refresh() }

// MinSize is the size of the card the dialog shows its content on.
func (d *Closable) MinSize() fyne.Size { return d.root.card.MinSize() }

// Resize does nothing: the dialog covers the window, with its card as big
// as its content.
func (d *Closable) Resize(fyne.Size) {}

// SetDismissText does nothing: the dialog has no dismiss button.
func (d *Closable) SetDismissText(string) {}

// CloseButton is the × at the end of the title.
func (d *Closable) CloseButton() *Button { return d.closeBtn }

// backdrop dims the window under a card in its middle, as Fyne dims it under
// a modal pop-up, and calls tapped when it's clicked outside the card. It
// takes the hovers and scrolls meant for what's under it. The card is as big
// as its content, or, with a margin, fills the backdrop but for it.
type backdrop struct {
	widget.BaseWidget
	card   *popup.Card
	tapped func()
	margin float32
}

var (
	_ fyne.Tappable          = (*backdrop)(nil)
	_ fyne.SecondaryTappable = (*backdrop)(nil)
	_ fyne.Scrollable        = (*backdrop)(nil)
	_ desktop.Hoverable      = (*backdrop)(nil)
)

func newBackdrop(card *popup.Card, tapped func()) *backdrop {
	b := &backdrop{card: card, tapped: tapped}
	b.ExtendBaseWidget(b)
	return b
}

// The card takes the taps on it, so the backdrop gets only those outside.
func (b *backdrop) Tapped(*fyne.PointEvent)          { b.tapped() }
func (b *backdrop) TappedSecondary(*fyne.PointEvent) { b.tapped() }
func (*backdrop) Scrolled(*fyne.ScrollEvent)         {}
func (*backdrop) MouseIn(*desktop.MouseEvent)        {}
func (*backdrop) MouseMoved(*desktop.MouseEvent)     {}
func (*backdrop) MouseOut()                          {}

func (b *backdrop) CreateRenderer() fyne.WidgetRenderer {
	r := &backdropRenderer{backdrop: b, shade: canvas.NewRectangle(color.Transparent)}
	r.applyTheme()
	return r
}

// backdropRenderer lays the shade over the whole backdrop and the card on
// it, and applies the theme's colour to the shade on each refresh.
type backdropRenderer struct {
	backdrop *backdrop
	shade    *canvas.Rectangle
}

func (r *backdropRenderer) Objects() []fyne.CanvasObject {
	return []fyne.CanvasObject{r.shade, r.backdrop.card}
}

func (r *backdropRenderer) Layout(size fyne.Size) {
	r.shade.Resize(size)
	card := r.backdrop.card
	if m := r.backdrop.margin; m > 0 {
		card.Resize(size.SubtractWidthHeight(2*m, 2*m).Max(card.MinSize()))
		card.Move(fyne.NewPos(m, m))
		return
	}
	// Wrapped text is as tall as the width it was last laid out at, so the
	// card is given its width before its height is read.
	card.Resize(card.MinSize())
	card.Resize(card.MinSize())
	card.Move(fyne.NewPos((size.Width-card.Size().Width)/2, (size.Height-card.Size().Height)/2))
}

func (r *backdropRenderer) MinSize() fyne.Size {
	return r.backdrop.card.MinSize()
}

func (r *backdropRenderer) Refresh() {
	r.applyTheme()
	r.Layout(r.backdrop.Size())
	r.backdrop.card.Refresh()
}

func (r *backdropRenderer) Destroy() {}

func (r *backdropRenderer) applyTheme() {
	th := r.backdrop.Theme()
	v := fyne.CurrentApp().Settings().ThemeVariant()
	r.shade.FillColor = th.Color(theme.ColorNameShadow, v)
	r.shade.Refresh()
}
