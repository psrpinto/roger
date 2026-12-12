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
	"github.com/psrpinto/roger/internal/permission"
	"github.com/psrpinto/roger/internal/ui/permissions"
)

// trouble is why the app isn't connected to the active device, as the
// guides and notes tell it.
type trouble int

const (
	// noTrouble means connected, or connecting for only a moment, so
	// there's nothing to say.
	noTrouble trouble = iota
	// noAccess means the user hasn't asked for local network access yet, or
	// the system refused it. Devices shows the steps to allow it.
	noAccess
	nonePaired
	noneActive
	// connectingSlowly means connecting for longer than connectingDelay.
	connectingSlowly
	panelOff
	loginDenied
	unreachable
)

// trouble returns why the app isn't connected to the active device.
func (s *Screen) trouble() trouble {
	switch {
	case !permissions.Requested(s.app), permission.IsDenied(s.conn.err):
		return noAccess
	case len(s.paired) == 0:
		return nonePaired
	case indexOf(s.paired, s.active) < 0:
		return noneActive
	case s.conn.state == mpc.Connected, s.conn.state == mpc.Connecting && !s.conn.slow:
		return noTrouble
	case s.conn.state == mpc.Connecting:
		return connectingSlowly
	case errors.Is(s.conn.err, mpc.ErrSSHOff):
		return panelOff
	case errors.Is(s.conn.err, mpc.ErrLoginRefused):
		return loginDenied
	default:
		return unreachable
	}
}

// activeName returns the name of the active device, for the guides' and
// notes' text, or none while there's none.
func (s *Screen) activeName() map[string]any {
	names := map[string]any{}
	if i := indexOf(s.paired, s.active); i >= 0 {
		names["Name"] = s.name(s.paired[i])
	}
	return names
}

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
	names := s.activeName()
	var lines []fyne.CanvasObject
	t := s.trouble()
	switch t {
	case noTrouble:
	case noAccess:
		lines = []fyne.CanvasObject{
			heading(lang.L("Allow local network access")),
			paragraph(lang.L("To connect to your MPC, the app needs access to your local network. Devices shows how to allow it.")),
		}
	case nonePaired:
		lines = []fyne.CanvasObject{
			heading(lang.L("Connect your MPC")),
			paragraph(lang.L("MPCs on the same network as this device show in Devices. Pair yours there.")),
		}
	case noneActive:
		lines = []fyne.CanvasObject{
			heading(lang.L("Connect your MPC")),
			paragraph(lang.L("Make one of your paired MPCs active in Devices.")),
		}
	case connectingSlowly:
		lines = []fyne.CanvasObject{container.NewCenter(container.NewHBox(g.activity, widget.NewLabel(lang.L("Connecting to {{.Name}}…", names))))}
	case panelOff:
		lines = append([]fyne.CanvasObject{heading(lang.L("Turn on the Developer Panel"))},
			developerPanelText(lang.L("Connecting to your MPC needs its Developer Panel. On your MPC, open Menu › Preferences › Enhancements and turn on Developer Panel. You'll be connected to {{.Name}} as soon as the Developer Panel is on.", names))...)
	case loginDenied:
		lines = append([]fyne.CanvasObject{heading(lang.L("Can't log in to {{.Name}}", names))}, loginRefusedText()...)
	case unreachable:
		lines = []fyne.CanvasObject{
			heading(lang.L("Can't reach {{.Name}}", names)),
			paragraph(lang.L("Make sure {{.Name}} is on and connected to the same network as this device. You'll be connected as soon as it's back.", names)),
		}
	}
	if t == connectingSlowly {
		g.activity.Start()
	} else {
		g.activity.Stop()
	}
	if len(lines) == 0 {
		g.box.Objects = nil
		g.overlay.Hide()
		return
	}
	if t != connectingSlowly {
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

// note says quietly why the app isn't connected to the active device, with
// a link that opens Devices.
type note struct {
	box      *fyne.Container
	label    *widget.Label
	open     *widget.Hyperlink
	activity *widget.Activity
	// onShown is told whether the note shows, each time it's rendered.
	onShown func(bool)
}

// Note returns a few lines that say why the app isn't connected to the
// active device, or that none is, with a link that opens Devices. They're
// centred, and wrap to the width they're given. The note is hidden while the
// app is connected, and whenever the guides are. onShown is told whether it
// shows each time that may have changed, and once now; it may be nil. Each
// call returns a new one.
func (s *Screen) Note(onShown func(shown bool)) fyne.CanvasObject {
	n := &note{label: widget.NewLabel(""), activity: widget.NewActivity(), onShown: onShown}
	n.label.Alignment = fyne.TextAlignCenter
	n.label.Wrapping = fyne.TextWrapWord
	n.label.Importance = widget.LowImportance
	n.open = widget.NewHyperlink(lang.L("Open Devices"), nil)
	n.open.OnTapped = s.onOpen
	n.box = container.NewVBox(n.label, container.NewCenter(container.NewStack(n.activity, n.open)))
	s.notes = append(s.notes, n)
	s.renderNote(n)
	return n.box
}

// renderNotes shows in each note why the app isn't connected.
func (s *Screen) renderNotes() {
	for _, n := range s.notes {
		s.renderNote(n)
	}
}

func (s *Screen) renderNote(n *note) {
	names := s.activeName()
	t := s.trouble()
	switch t {
	case noAccess:
		n.label.SetText(lang.L("The app needs local network access to connect to your MPC."))
	case nonePaired:
		n.label.SetText(lang.L("Pair your MPC to use the tools that need it."))
	case noneActive:
		n.label.SetText(lang.L("Make one of your paired MPCs active to use the tools that need it."))
	case connectingSlowly:
		n.label.SetText(lang.L("Connecting to {{.Name}}…", names))
	case noTrouble:
	default:
		names["Reason"] = disconnectedReason(s.conn.err)
		n.label.SetText(lang.L("Not connected to {{.Name}}: {{.Reason}}.", names))
	}
	if t == connectingSlowly {
		n.activity.Show()
		n.activity.Start()
		n.open.Hide()
	} else {
		n.activity.Stop()
		n.activity.Hide()
		n.open.Show()
	}
	if t == noTrouble {
		n.box.Hide()
	} else {
		n.box.Show()
	}
	n.box.Refresh()
	if n.onShown != nil {
		n.onShown(t != noTrouble)
	}
}
