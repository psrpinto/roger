package devices

import (
	"errors"
	"image/color"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/lang"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"

	"github.com/psrpinto/roger/internal/mpc"
)

// guide says how to get connected, while the app isn't connected to the
// active device or none is active.
type guide struct {
	overlay *overlay
	box     *fyne.Container
	// activity spins while the app connects.
	activity *widget.Activity
}

// Guide returns an overlay that says how to get connected, over the view
// it's stacked on, while the app isn't connected to the active device or
// none is active. It's hidden otherwise. Each call returns a new one, so
// that several views can show it. The steps to allow local network access
// are the gate's.
func (s *Screen) Guide() fyne.CanvasObject {
	box := container.NewVBox()
	// A column as wide as a card.
	width := canvas.NewRectangle(color.Transparent)
	width.SetMinSize(fyne.NewSize(cardWidth, 0))
	g := &guide{overlay: newOverlay(container.NewStack(width, box)), box: box, activity: widget.NewActivity()}
	s.guides = append(s.guides, g)
	s.renderGuide(g)
	return g.overlay
}

// renderGuides shows in each guide how to get connected.
func (s *Screen) renderGuides() {
	for _, g := range s.guides {
		s.renderGuide(g)
	}
}

func (s *Screen) renderGuide(g *guide) {
	names := map[string]any{}
	if i := indexOf(s.paired, s.active); i >= 0 {
		names["Name"] = s.name(s.paired[i])
	}
	var lines []fyne.CanvasObject
	connecting := false
	switch {
	case len(s.paired) == 0:
		lines = []fyne.CanvasObject{
			heading(lang.L("Connect your MPC")),
			paragraph(lang.L("MPCs on the same network as this device show in Devices. Pair yours there.")),
		}
	case names["Name"] == nil:
		lines = []fyne.CanvasObject{
			heading(lang.L("Connect your MPC")),
			paragraph(lang.L("Make one of your paired MPCs active in Devices.")),
		}
	// Connected, or connecting for only a moment: nothing to say.
	case s.conn.state == mpc.Connected, s.conn.state == mpc.Connecting && !s.conn.slow:
	case s.conn.state == mpc.Connecting:
		connecting = true
		lines = []fyne.CanvasObject{container.NewCenter(container.NewHBox(g.activity, widget.NewLabel(lang.L("Connecting to {{.Name}}…", names))))}
	case errors.Is(s.conn.err, mpc.ErrSSHOff):
		lines = append([]fyne.CanvasObject{heading(lang.L("Turn on the Developer Panel"))},
			developerPanelText(lang.L("Connecting to your MPC needs its Developer Panel. On your MPC, open Menu › Preferences › Enhancements and turn on Developer Panel. You'll be connected to {{.Name}} as soon as the Developer Panel is on.", names))...)
	case errors.Is(s.conn.err, mpc.ErrLoginRefused):
		lines = append([]fyne.CanvasObject{heading(lang.L("Can't log in to {{.Name}}", names))}, loginRefusedText()...)
	default:
		lines = []fyne.CanvasObject{
			heading(lang.L("Can't reach {{.Name}}", names)),
			paragraph(lang.L("Make sure {{.Name}} is on and connected to the same network as this device. You'll be connected as soon as it's back.", names)),
		}
	}
	if connecting {
		g.activity.Start()
	} else {
		g.activity.Stop()
	}
	if len(lines) == 0 {
		g.box.Objects = nil
		g.overlay.Hide()
		return
	}
	if !connecting {
		open := widget.NewButton(lang.L("Open Devices"), s.onOpen)
		open.Importance = widget.HighImportance
		// Labels inset their text, buttons don't: the padding lines it up,
		// and leaves as much room under it as there is above the heading.
		inset := layout.NewCustomPaddedLayout(theme.Padding(), theme.InnerPadding(), theme.InnerPadding(), 0)
		lines = append(lines, container.New(inset, container.NewHBox(open)))
	}
	g.box.Objects = lines
	g.box.Refresh()
	g.overlay.Show()
}
