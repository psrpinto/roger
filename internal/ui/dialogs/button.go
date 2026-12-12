package dialogs

import (
	"image/color"
	"slices"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
)

// ringGap is the space between a focused button and the ring around it, and
// ringWidth the ring's width.
const (
	ringGap   = 2
	ringWidth = 2
)

// Button is a dialog's button that the keyboard can reach. While it has the
// focus, Left and Right (or Up and Down) move the focus to the button next to
// it, Return and Space press it, and Esc dismisses the dialog on top, as the
// window does
// while nothing has the focus. A ring in the accent shows the focus, as a
// focused entry's border does: Fyne marks a focused button only by tinting it
// with the focus colour, a translucent accent, so a focused red button looked
// like any other.
type Button struct {
	widget.Button
	row     *[]*Button // the dialog's buttons, in order, this one included
	focused bool
}

// NewButton returns a dialog button labelled text that calls tapped.
func NewButton(text string, tapped func()) *Button {
	b := &Button{}
	b.Text = text
	b.OnTapped = tapped
	b.ExtendBaseWidget(b)
	return b
}

// SetButtons puts buttons at the bottom of d, in order, so that Left and Right
// move between them. To give one the focus once d shows, focus it through the
// window's canvas: the driver knows a widget's canvas only once it's drawn.
func SetButtons(d *dialog.CustomDialog, buttons ...*Button) {
	row := slices.Clone(buttons)
	objects := make([]fyne.CanvasObject, len(row))
	for i, b := range row {
		b.row = &row
		// Fyne spaces a dialog's buttons by the theme padding, which the
		// ring would fill; the margin keeps it clear of the next button.
		margin := float32(ringGap + ringWidth)
		objects[i] = container.New(layout.NewCustomPaddedLayout(0, 0, margin, margin), b)
	}
	rows[d] = row
	d.SetButtons(objects)
}

// Row lays buttons out side by side for a dialog's content, with room for
// the focus ring around each, as SetButtons leaves between a dialog's own.
func Row(buttons ...*Button) fyne.CanvasObject {
	margin := float32(ringGap + ringWidth)
	row := container.NewHBox()
	for _, b := range buttons {
		row.Add(container.New(layout.NewCustomPaddedLayout(margin, margin, margin, margin), b))
	}
	return row
}

// Link makes the arrow keys move the focus between buttons in d's content,
// in order, as SetButtons does for a dialog's own buttons, and gives the
// first or the last of them the focus when Right or Left is pressed while
// nothing in d has it.
func Link(d dialog.Dialog, buttons ...*Button) {
	row := slices.Clone(buttons)
	for _, b := range row {
		b.row = &row
	}
	rows[d] = row
}

func (b *Button) TypedKey(e *fyne.KeyEvent) {
	switch e.Name {
	case fyne.KeyLeft, fyne.KeyUp:
		b.focusNext(-1)
	case fyne.KeyRight, fyne.KeyDown:
		b.focusNext(1)
	case fyne.KeyReturn, fyne.KeyEnter:
		b.Tapped(nil)
	case fyne.KeyEscape:
		DismissTop()
	default:
		b.Button.TypedKey(e)
	}
}

// focusNext gives the focus to the first enabled button after b in the
// direction step, if there's one. b has the focus, so it's drawn and its
// canvas is known.
func (b *Button) focusNext(step int) {
	c := fyne.CurrentApp().Driver().CanvasForObject(b)
	if b.row == nil || c == nil {
		return
	}
	row := *b.row
	focusFrom(c, row, slices.Index(row, b)+step, step)
}

func (b *Button) FocusGained() {
	b.focused = true
	b.Button.FocusGained()
}

func (b *Button) FocusLost() {
	b.focused = false
	b.Button.FocusLost()
}

func (b *Button) CreateRenderer() fyne.WidgetRenderer {
	inner := b.Button.CreateRenderer()
	ring := canvas.NewRectangle(color.Transparent)
	ring.Hide()
	r := &buttonRenderer{WidgetRenderer: inner, button: b, ring: ring}
	r.objects = append(slices.Clone(inner.Objects()), ring)
	r.applyTheme()
	return r
}

type buttonRenderer struct {
	fyne.WidgetRenderer
	button  *Button
	ring    *canvas.Rectangle
	objects []fyne.CanvasObject
}

func (r *buttonRenderer) Objects() []fyne.CanvasObject { return r.objects }

func (r *buttonRenderer) Layout(size fyne.Size) {
	r.WidgetRenderer.Layout(size)
	r.ring.Move(fyne.NewPos(-ringGap, -ringGap))
	r.ring.Resize(size.AddWidthHeight(2*ringGap, 2*ringGap))
}

func (r *buttonRenderer) Refresh() {
	r.applyTheme()
	r.WidgetRenderer.Refresh()
}

func (r *buttonRenderer) applyTheme() {
	th := r.button.Theme()
	v := fyne.CurrentApp().Settings().ThemeVariant()
	r.ring.StrokeColor = th.Color(theme.ColorNamePrimary, v)
	r.ring.StrokeWidth = ringWidth
	r.ring.CornerRadius = th.Size(theme.SizeNameInputRadius) + ringGap
	r.ring.Hidden = !r.button.focused || r.button.Disabled()
	r.ring.Refresh()
}
