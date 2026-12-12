// Package permissions guides the user through allowing what the app needs
// from the system, and shows the permissions' status in Settings.
package permissions

import (
	"context"
	"image/color"
	"net/url"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/lang"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"

	"github.com/psrpinto/roger/internal/permission"
)

// requestedKey is set once the user has asked for local network access.
// The system can't be asked whether the app has access: only trying tells,
// and trying before the user asked would raise the system's alert unasked.
const requestedKey = "permissions.localNetwork.requested"

// pollInterval is how often the gate checks for access while it waits.
const pollInterval = time.Second

// Gate shows a view once the app may reach the local network, and until then
// the steps to allow it. There's one gate, in front of every view that needs
// the local network, so the steps are always the same.
type Gate struct {
	app  fyne.App
	body *fyne.Container

	// The rest is only used on the UI goroutine.
	// ctx, content and onAllowed are the ones Start was last called with.
	ctx            context.Context
	content        fyne.CanvasObject
	onAllowed      func(context.Context)
	showingContent bool
	// pollCtx is the ctx a poll runs for, if any.
	pollCtx context.Context
	// problem shows why the last check failed, on the waiting step.
	problem *widget.Label
}

// NewGate returns a gate.
func NewGate(a fyne.App) *Gate {
	return &Gate{app: a, body: container.NewStack()}
}

// Requested reports whether the user has asked for local network access, or
// the system doesn't ask for it. Until then, nothing may reach the local
// network: it would raise the system's alert unasked.
func Requested(a fyne.App) bool {
	return !permission.LocalNetworkNeeded || a.Preferences().Bool(requestedKey)
}

// View returns the gate's view.
func (g *Gate) View() fyne.CanvasObject {
	return g.body
}

// Start puts the gate in front of content. It shows the intro if the user
// hasn't asked for access yet, and otherwise content at once. Content
// reaching the network is the check: it calls Denied if the system refuses,
// which macOS does at once. onAllowed is called with ctx each time content
// shows because the app has access. The gate's own checks stop when ctx is
// done.
func (g *Gate) Start(ctx context.Context, content fyne.CanvasObject, onAllowed func(context.Context)) {
	g.ctx, g.content, g.onAllowed = ctx, content, onAllowed
	if !Requested(g.app) {
		g.showIntro()
		return
	}
	g.allow()
}

// Denied shows the steps again after the system refused content's access.
func (g *Gate) Denied() {
	if g.showingContent {
		g.wait(false)
	}
}

func (g *Gate) allow() {
	g.showingContent = true
	g.body.Objects = []fyne.CanvasObject{g.content}
	g.body.Refresh()
	g.onAllowed(g.ctx)
}

func (g *Gate) showIntro() {
	g.showingContent = false
	cont := widget.NewButton(lang.L("Continue"), g.request)
	cont.Importance = widget.HighImportance
	g.showStep(
		paragraph(lang.L("To connect to your MPC, the app needs access to your local network. macOS will ask you to allow it.")),
		buttons(cont),
	)
}

// request asks for local network access, which the first check does, and
// waits for it.
func (g *Gate) request() {
	g.app.Preferences().SetBool(requestedKey, true)
	g.wait(true)
}

// wait shows the step that waits for access, and checks until the app has
// it. asked is true right after the user clicked Continue. The app can't tell
// whether macOS is asking then, or answered before (it asks only once), so
// the step covers both. Otherwise access was already refused.
func (g *Gate) wait(asked bool) {
	g.showingContent = false
	name := map[string]string{"App": g.app.Metadata().Name}
	text := lang.L("Local network access is off. Turn it on in System Settings › Privacy & Security › Local Network.")
	if asked {
		text = lang.L("Choose Allow if macOS asks. If it doesn't ask, or you chose Don't Allow, turn on {{.App}} in System Settings › Privacy & Security › Local Network.", name)
	}
	g.problem = paragraph("")
	g.problem.Hide()
	g.showStep(paragraph(text), buttons(widget.NewButton(lang.L("Open System Settings"), g.openSettings)), g.problem)
	if g.pollCtx != g.ctx {
		g.pollCtx = g.ctx
		go g.poll(g.ctx)
	}
}

// poll checks for access until the app has it or ctx is done.
func (g *Gate) poll(ctx context.Context) {
	ticker := time.NewTicker(pollInterval)
	defer ticker.Stop()
	for {
		ok, err := permission.CheckLocalNetwork(ctx)
		fyne.Do(func() {
			// Done means the gate was left: what's shown is no longer
			// this poll's to change.
			if ctx.Err() != nil {
				return
			}
			if ok {
				g.pollCtx = nil
				g.allow()
			} else {
				g.showProblem(err)
			}
		})
		if ok {
			return
		}
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		}
	}
}

// showProblem shows err on the waiting step, or hides the last one if err is
// nil (the check was refused, as the step expects).
func (g *Gate) showProblem(err error) {
	if err == nil {
		g.problem.Hide()
		return
	}
	// The gate checks every second: log only the first failure.
	if !g.problem.Visible() {
		fyne.LogError("failed to check for local network access", err)
	}
	g.problem.SetText(lang.L("Couldn't reach the local network. Make sure this device is connected to a network."))
	g.problem.Show()
}

func (g *Gate) openSettings() {
	u, err := url.Parse(permission.LocalNetworkSettingsURL)
	if err == nil {
		err = g.app.OpenURL(u)
	}
	if err != nil {
		fyne.LogError("failed to open System Settings", err)
	}
}

// showStep shows a step under the heading.
func (g *Gate) showStep(content ...fyne.CanvasObject) {
	g.body.Objects = []fyne.CanvasObject{newStep(lang.L("Allow local network access"), content...)}
	g.body.Refresh()
}

// stepWidth is the width of a step's column, which suits reading.
const stepWidth = 440

// newStep shows content under the heading title, centred in a column.
func newStep(title string, content ...fyne.CanvasObject) fyne.CanvasObject {
	heading := widget.NewLabelWithStyle(title, fyne.TextAlignLeading, fyne.TextStyle{Bold: true})
	heading.SizeName = theme.SizeNameSubHeadingText
	width := canvas.NewRectangle(color.Transparent)
	width.SetMinSize(fyne.NewSize(stepWidth, 0))
	column := container.NewVBox(append([]fyne.CanvasObject{heading}, content...)...)
	return container.NewCenter(container.NewStack(width, column))
}

// buttons lines up buttons on the left, with the text above: labels inset
// their text, buttons don't.
func buttons(b ...fyne.CanvasObject) fyne.CanvasObject {
	inset := layout.NewCustomPaddedLayout(theme.Padding(), 0, theme.InnerPadding(), 0)
	return container.New(inset, container.NewHBox(b...))
}

// paragraph is text that wraps at the step's width.
func paragraph(text string) *widget.Label {
	l := widget.NewLabel(text)
	l.Wrapping = fyne.TextWrapWord
	return l
}
