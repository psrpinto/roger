package devices

import (
	"context"
	"errors"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/lang"
	"fyne.io/fyne/v2/widget"

	"github.com/psrpinto/roger/internal/discovery"
	"github.com/psrpinto/roger/internal/mpc"
)

// checkInterval is how often pairing checks the MPC while it waits for it.
const checkInterval = 2 * time.Second

// check logs in to an MPC and out again, and returns its product code. Tests
// replace it.
var check = mpc.CheckSSH

// stage is what pairing waits for.
type stage int

const (
	// checking is the first check.
	checking stage = iota
	// developerPanel waits for the user to turn on the Developer Panel.
	developerPanel
	// loginRefused waits for SSH to accept the Developer Panel's login again.
	loginRefused
)

// pairing checks a device until the app can log in to it, and says on the
// device's card what to set up on it until then. It's only used on the UI
// goroutine.
type pairing struct {
	device discovery.Device
	// code is the device's product code, once the app could log in to it
	// and read it.
	code string
	// stop ends the checks.
	stop  context.CancelFunc
	stage stage
	// problem says why the last check failed, if it wasn't for the reason
	// the stage expects.
	problem string
	// activity is kept from one rendering to the next: it animates until
	// it's stopped.
	activity *widget.Activity
}

// startPairing checks d every interval until ctx is done or the app can log in
// to it, and calls checked with each result on the UI goroutine.
func startPairing(ctx context.Context, d discovery.Device, interval time.Duration, checked func(*pairing, error)) *pairing {
	ctx, stop := context.WithCancel(ctx)
	p := &pairing{device: d, stop: stop, activity: widget.NewActivity()}
	p.activity.Start()
	go p.poll(ctx, interval, checked)
	return p
}

// cancel stops the checks.
func (p *pairing) cancel() {
	p.stop()
	p.activity.Stop()
}

// poll checks the device every interval until the app can log in to it or ctx
// is done.
func (p *pairing) poll(ctx context.Context, interval time.Duration, checked func(*pairing, error)) {
	ticker := time.NewTicker(interval)
	defer ticker.Stop()
	for {
		code, err := check(ctx, p.device.Host)
		do(func() {
			// Done means pairing was cancelled: it no longer happens.
			if ctx.Err() == nil {
				p.code = code
				checked(p, err)
			}
		})
		if err == nil {
			return
		}
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		}
	}
}

// update applies a failed check's result.
func (p *pairing) update(err error) {
	switch {
	case errors.Is(err, mpc.ErrSSHOff):
		p.stage = developerPanel
	case errors.Is(err, mpc.ErrLoginRefused):
		p.stage = loginRefused
	default:
		// The error is for developers: a timeout, an unknown host and the
		// like all mean the same to the user.
		fyne.LogError("pairing couldn't reach "+p.device.Host, err)
		p.problem = lang.L("Can't reach {{.Name}}. Make sure it's on and connected to the same network as this device.", map[string]any{"Name": p.device.Name})
		return
	}
	p.problem = ""
}

// steps returns what the user has to do for pairing to finish, if anything,
// to show on the device's card.
func (p *pairing) steps() []fyne.CanvasObject {
	names := map[string]string{"Name": p.device.Name}
	var title string
	var text []fyne.CanvasObject
	switch p.stage {
	case checking:
	case developerPanel:
		title = lang.L("Turn on the Developer Panel")
		text = developerPanelText(lang.L("Connecting to your MPC needs its Developer Panel. On your MPC, open Menu › Preferences › Enhancements and turn on Developer Panel. {{.Name}} will be paired as soon as the Developer Panel is on.", names))
	case loginRefused:
		title = lang.L("Can't log in")
		text = loginRefusedText()
	}
	var steps []fyne.CanvasObject
	if title != "" {
		steps = append(steps, widget.NewLabelWithStyle(title, fyne.TextAlignLeading, fyne.TextStyle{Bold: true}))
		steps = append(steps, text...)
	}
	if p.problem != "" {
		problem := paragraph(p.problem)
		problem.Importance = widget.LowImportance
		steps = append(steps, problem)
	}
	return steps
}

// developerPanelText is how to turn on the Developer Panel, told by text, and
// what turning it on means.
func developerPanelText(text string) []fyne.CanvasObject {
	note := paragraph(lang.L("With the Developer Panel on, anyone on your network can log in to your MPC."))
	note.Importance = widget.LowImportance
	return []fyne.CanvasObject{paragraph(text), note}
}

// loginRefusedText says the app needs the Developer Panel's default login,
// which this device no longer allows, and how to get it back.
func loginRefusedText() []fyne.CanvasObject {
	restore := paragraph(lang.L("To restore that login, undo your changes to:"))
	restore.Importance = widget.LowImportance
	path := widget.NewLabelWithStyle("/data/ssh/sshd_config.d/allow-access.conf", fyne.TextAlignLeading, fyne.TextStyle{Monospace: true})
	path.Wrapping = fyne.TextWrapBreak
	path.Importance = widget.LowImportance
	return []fyne.CanvasObject{
		paragraph(lang.L("This MPC asks for an SSH key or a password. Only the Developer Panel's default login is supported: root, with no password.")),
		restore,
		path,
	}
}

// paragraph is text that wraps at the card's width.
func paragraph(text string) *widget.Label {
	l := widget.NewLabel(text)
	l.Wrapping = fyne.TextWrapWord
	return l
}
