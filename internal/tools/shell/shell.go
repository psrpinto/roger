// Package shell is a shell on the active MPC, in a terminal.
package shell

import (
	_ "embed"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/lang"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
	"github.com/fyne-io/terminal"

	"github.com/psrpinto/roger/internal/mpc"
)

// terminalIcon is Material Icons' "terminal" (Apache-2.0), the family the
// theme's icons come from.
//
//go:embed terminal.svg
var terminalIcon []byte

// Icon is the shell's icon.
func Icon() fyne.Resource {
	return theme.NewThemedResource(fyne.NewStaticResource("terminal.svg", terminalIcon))
}

// view runs a shell on an MPC. Once the shell ends, it says so under the
// terminal, and offers to start another.
type view struct {
	widget.BaseWidget
	client *mpc.Client
	body   *fyne.Container
	// term is the terminal shown.
	term *terminal.Terminal
}

// New returns a view that runs a shell on the MPC client is logged in to.
// The shell starts once the view shows, and ends with the login.
func New(client *mpc.Client) fyne.CanvasObject {
	v := &view{client: client, body: container.NewStack()}
	v.ExtendBaseWidget(v)
	v.start()
	return v
}

func (v *view) CreateRenderer() fyne.WidgetRenderer {
	return widget.NewSimpleRenderer(v.body)
}

// Shown gives the terminal focus. Call it when the view shows again.
func (v *view) Shown() {
	v.focus(v.term)
}

// focus gives t focus, if it shows.
func (v *view) focus(t *terminal.Terminal) {
	if c := fyne.CurrentApp().Driver().CanvasForObject(t); c != nil {
		c.Focus(t)
	}
}

// start shows a new terminal, whose shell starts once it's laid out.
func (v *view) start() {
	t := terminal.New()
	v.term = t
	// Sizes are dropped while the channel is full, so it has room for a
	// window being resized.
	sizes := make(chan terminal.Config, 64)
	t.AddListener(sizes)
	v.body.Objects = []fyne.CanvasObject{t}
	v.body.Refresh()
	go v.run(t, sizes)
}

// run runs a shell in t until it exits or the login ends. sizes are t's
// size changes.
func (v *view) run(t *terminal.Terminal, sizes chan terminal.Config) {
	defer t.RemoveListener(sizes)
	// The terminal has a size once it's laid out, i.e. once it shows.
	var size terminal.Config
	select {
	case size = <-sizes:
	case <-v.client.Done():
		return
	}
	sh, err := v.client.Shell(int(size.Rows), int(size.Columns))
	if err != nil {
		select {
		case <-v.client.Done():
			// The guide that replaces the view says why the app isn't
			// connected any more.
		default:
			fyne.LogError("failed to start a shell", err)
			fyne.Do(func() { v.ended(t, lang.L("The shell couldn't start."), lang.L("Try again")) })
		}
		return
	}
	go func() {
		// RemoveListener closes sizes once the shell has ended.
		for c := range sizes {
			if err := sh.Resize(int(c.Rows), int(c.Columns)); err != nil {
				return
			}
		}
	}()
	fyne.Do(func() { v.focus(t) })
	// It returns once the shell's output ends: it exited, or the login
	// ended.
	_ = t.RunWithConnection(sh.In, sh.Out)
	if err := sh.Wait(); err != nil {
		// The login ended, and the guide that replaces the view says why.
		return
	}
	fyne.Do(func() { v.ended(t, lang.L("The shell ended."), lang.L("New shell")) })
}

// ended keeps t's output, and says under it that its shell ended, with
// message, and a button labelled action that starts another.
func (v *view) ended(t *terminal.Terminal, message, action string) {
	again := widget.NewButton(action, v.start)
	again.Importance = widget.HighImportance
	bar := container.NewPadded(container.NewHBox(widget.NewLabel(message), again))
	v.body.Objects = []fyne.CanvasObject{container.NewBorder(nil, container.NewVBox(widget.NewSeparator(), bar), nil, nil, t)}
	v.body.Refresh()
}
