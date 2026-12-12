package devices

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"

	"github.com/psrpinto/roger/internal/mpc"
)

// Button opens the devices. It shows the active device's name, then whether
// the app is connected to it by its icon: a spinner while it connects, green
// once it's connected, a red warning when it isn't.
//
// The name and icon are drawn over an empty button, which takes the taps: a
// button's own gap between its text and icon is the theme's padding, too
// tight here, and it can't show a spinner.
type Button struct {
	widget.BaseWidget
	button   *widget.Button
	name     *widget.Label
	icon     *widget.Icon
	activity *widget.Activity
	// content holds the name and the icon or the spinner.
	content *fyne.Container
}

// NewButton returns the button, showing only the devices icon until Set is
// called. tapped is called when it's tapped.
func NewButton(tapped func()) *Button {
	b := &Button{
		button:   widget.NewButton("", tapped),
		name:     widget.NewLabelWithStyle("", fyne.TextAlignLeading, fyne.TextStyle{Bold: true}),
		icon:     widget.NewIcon(theme.ComputerIcon()),
		activity: widget.NewActivity(),
		content:  container.NewStack(),
	}
	b.button.Importance = widget.LowImportance
	b.ExtendBaseWidget(b)
	b.show(false)
	return b
}

// Set shows the active device's name and the state of the connection to it.
func (b *Button) Set(name string, state mpc.State) {
	switch state {
	case mpc.Connecting:
	case mpc.Connected:
		b.icon.SetResource(theme.NewSuccessThemedResource(theme.ComputerIcon()))
	default:
		b.icon.SetResource(theme.NewPrimaryThemedResource(theme.WarningIcon()))
	}
	b.name.SetText(name)
	b.show(state == mpc.Connecting)
}

// Clear shows only the devices icon, while no device is active.
func (b *Button) Clear() {
	b.icon.SetResource(theme.ComputerIcon())
	b.name.SetText("")
	b.show(false)
}

// show lays out the name, if any, then the icon or the spinner, inset like a
// button's content.
func (b *Button) show(spinning bool) {
	var icon fyne.CanvasObject = b.icon
	if spinning {
		icon = b.activity
		b.activity.Start()
	} else {
		b.activity.Stop()
	}
	inner := theme.InnerPadding()
	// The label insets its text by the inner padding, which spaces it from
	// the icon and the button's leading edge.
	objects := []fyne.CanvasObject{icon}
	leading := inner
	if b.name.Text != "" {
		objects = []fyne.CanvasObject{b.name, icon}
		leading = 0
	}
	row := container.New(layout.NewCustomPaddedHBoxLayout(0), objects...)
	// Centred, as a button's content is: the bar may be taller.
	b.content.Objects = []fyne.CanvasObject{container.NewCenter(container.New(layout.NewCustomPaddedLayout(0, 0, leading, inner), row))}
	b.content.Refresh()
	b.Refresh()
}

func (b *Button) CreateRenderer() fyne.WidgetRenderer {
	return widget.NewSimpleRenderer(container.NewStack(b.button, b.content))
}
