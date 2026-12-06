package activity

import (
	"image/color"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
)

// Button opens the list of this launch's activity. Its icon is a spinner
// while work goes on, and a dot marks it while a failure is unread, as the
// settings button's marks a new version.
//
// The icon is drawn over an empty button, which takes the taps, since a
// button can't show a spinner.
type Button struct {
	widget.BaseWidget
	button   *widget.Button
	icon     *widget.Icon
	activity *widget.Activity
	// slot holds the icon or the spinner.
	slot *fyne.Container
	dot  *canvas.Rectangle
	// running and unread are what it shows.
	running, unread bool
}

func newButton(tapped func()) *Button {
	b := &Button{
		button:   widget.NewButton("", tapped),
		icon:     widget.NewIcon(theme.HistoryIcon()),
		activity: widget.NewActivity(),
		// The dot is transparent rather than hidden: box layouts give
		// hidden objects no size.
		dot: canvas.NewRectangle(color.Transparent),
	}
	b.button.Importance = widget.LowImportance
	b.slot = container.NewGridWrap(fyne.NewSquareSize(theme.IconInlineSize()), b.icon)
	b.dot.SetMinSize(fyne.NewSquareSize(8))
	b.dot.CornerRadius = 4
	b.ExtendBaseWidget(b)
	return b
}

func (b *Button) CreateRenderer() fyne.WidgetRenderer {
	inner := theme.InnerPadding()
	// Inset as a button's icon is, and centred: the bar may be taller.
	icon := container.NewCenter(container.New(layout.NewCustomPaddedLayout(inner, inner, inner, inner), b.slot))
	dot := container.NewPadded(container.NewVBox(container.NewHBox(layout.NewSpacer(), b.dot)))
	return widget.NewSimpleRenderer(container.NewStack(b.button, icon, dot))
}

// set shows whether work goes on, and whether a failure is unread.
func (b *Button) set(running, unread bool) {
	if running != b.running {
		b.running = running
		if running {
			b.slot.Objects = []fyne.CanvasObject{b.activity}
			b.activity.Start()
		} else {
			b.activity.Stop()
			b.slot.Objects = []fyne.CanvasObject{b.icon}
		}
		b.slot.Refresh()
	}
	b.unread = unread
	b.dot.FillColor = color.Transparent
	if unread {
		b.dot.FillColor = theme.Color(theme.ColorNamePrimary)
	}
	b.dot.Refresh()
}
