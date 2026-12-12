package ui

import (
	"context"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/lang"
	"fyne.io/fyne/v2/test"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"

	"github.com/psrpinto/roger/internal/ui/dialogs"
	"github.com/psrpinto/roger/internal/ui/settings"
)

// newTestWindow returns the main window of a test app.
func newTestWindow(t *testing.T) *Window {
	t.Helper()
	a := test.NewTempApp(t)
	ctx, cancel := context.WithCancel(context.Background())
	t.Cleanup(cancel)
	w := NewWindow(ctx, a, settings.NewUpdates(ctx, a), "")
	t.Cleanup(w.Close)
	return w
}

// Settings goes back to the view it was opened from, through the release
// notes and Settings opened again, and opened from a tool shows its section.
func TestSettingsGoesBackToOrigin(t *testing.T) {
	w := newTestWindow(t)
	shell := 1

	w.showTool(shell)
	w.ShowSettings()
	if got := w.settings.Selected(); got != shell {
		t.Errorf("tool section %d selected, want %d", got, shell)
	}
	w.ShowReleaseNotes()
	w.goBack()
	w.ShowSettings()
	w.goBack()
	if w.openTool != shell {
		t.Fatalf("back on tool %d, want %d", w.openTool, shell)
	}

	w.ShowDevices()
	w.ShowSettings()
	// Opened from elsewhere, the section stays.
	if got := w.settings.Selected(); got != shell {
		t.Errorf("tool section %d selected, want %d", got, shell)
	}
	w.goBack()
	if w.titleText.Text != "Devices" {
		t.Errorf("back on %q, want Devices", w.titleText.Text)
	}

	w.ShowHome()
	w.ShowSettings()
	w.goBack()
	if w.back != nil {
		t.Errorf("back on %q, want the home view", w.titleText.Text)
	}
}

// The help button and the Help menu's item of a tool show only while it
// does, and the settings button takes its colour.
func TestHelpWhileToolShows(t *testing.T) {
	w := newTestWindow(t)
	assertHelp := func(view string, tool int) {
		t.Helper()
		if w.helpButton.Visible() != (tool >= 0) {
			t.Errorf("%s: help button shown %v", view, w.helpButton.Visible())
		}
		for i, item := range w.helpItems {
			if item.Disabled != (i != tool) {
				t.Errorf("%s: %q enabled %v", view, item.Label, !item.Disabled)
			}
		}
		// Settings is in the tool's colour while it shows.
		want := theme.SettingsIcon().Name()
		if tool >= 0 {
			want = theme.NewColoredResource(theme.SettingsIcon(), w.tools[tool].Color).Name()
		}
		if got := w.settingsButton.Icon.Name(); got != want {
			t.Errorf("%s: settings icon %q, want %q", view, got, want)
		}
	}
	assertHelp("home", -1)
	for i := range w.tools {
		w.showTool(i)
		assertHelp(w.tools[i].Name, i)
	}
	w.ShowSettings()
	assertHelp("Settings", -1)
	w.ShowDevices()
	assertHelp("Devices", -1)

	// Leaving a tool leaves no gap where the help button was.
	w.showTool(0)
	w.ShowHome()
	at := fyne.CurrentApp().Driver().AbsolutePositionForObject
	if gap := at(w.settingsButton).X - (at(w.feedbackButton).X + w.feedbackButton.Size().Width); gap > theme.Padding() {
		t.Errorf("a gap of %v before the settings button, want the padding", gap)
	}

	// The button opens the help of the tool shown.
	w.showTool(0)
	test.Tap(w.helpButton)
	if w.Canvas().Overlays().Top() == nil {
		t.Error("no help shown")
	}
}

// Settings › Feedback opens from the top bar, the Help menu and the home
// view's footer, wherever the window is, and goes back there.
func TestFeedback(t *testing.T) {
	w := newTestWindow(t)
	assertOpens := func(how string, open func(), back string) {
		t.Helper()
		open()
		if w.titleText.Text != "Settings" || !hasButton(w.body, lang.L("Report a bug")) {
			t.Errorf("%s: shows %q, want Settings › Feedback", how, w.titleText.Text)
		}
		w.goBack()
		if w.titleText.Text != back {
			t.Errorf("%s: back on %q, want %q", how, w.titleText.Text, back)
		}
	}
	var item *fyne.MenuItem
	for _, m := range w.MainMenu().Items {
		if m.Label == "Help" {
			for _, i := range m.Items {
				if i.Label == lang.L("Send Feedback…") {
					item = i
				}
			}
		}
	}
	if item == nil {
		t.Fatal("no Send Feedback… in the Help menu")
	}
	for _, view := range []struct {
		name, title string
		show        func()
	}{{"home", "", w.ShowHome}, {"a tool", w.tools[0].Name, func() { w.showTool(0) }}} {
		view.show()
		if item.Disabled {
			t.Errorf("%s: Send Feedback… disabled", view.name)
		}
		assertOpens(view.name+", top bar", func() { test.Tap(w.feedbackButton) }, view.title)
		view.show()
		assertOpens(view.name+", Help menu", item.Action, view.title)
	}

	w.ShowHome()
	var send, dismiss *widget.Button
	for _, o := range test.LaidOutObjects(w.home.Menu()) {
		if b, ok := o.(*widget.Button); ok {
			switch {
			case b.Text == lang.L("Send feedback"):
				send = b
			case b.Text == "" && b.Icon != nil && b.Icon.Name() == theme.CancelIcon().Name():
				dismiss = b
			}
		}
	}
	if send == nil || dismiss == nil {
		t.Fatal("no Send feedback or × under the menu")
	}
	assertOpens("footer", func() { test.Tap(send) }, "")

	// Dismissed, the footer leaves its room to the menu.
	test.Tap(dismiss)
	dialogs.DismissTop()
	menu := w.home.Menu()
	if scroll := menu.(*fyne.Container).Objects[0]; scroll.Size().Height != menu.Size().Height {
		t.Errorf("the menu's scroll is %v tall, want the whole %v", scroll.Size().Height, menu.Size().Height)
	}
}

// hasButton reports whether a button labelled label is in o.
func hasButton(o fyne.CanvasObject, label string) bool {
	for _, o := range test.LaidOutObjects(o) {
		if b, ok := o.(*widget.Button); ok && b.Text == label {
			return true
		}
	}
	return false
}

// Until the app has local network access, only Devices shows the gate's
// steps: the menu and the tools show, the tools that need the MPC under the
// guide.
func TestGateOnlyOnDevices(t *testing.T) {
	w := newTestWindow(t)
	if got := w.body.Objects[0]; got != w.home.Menu() {
		t.Fatalf("home shows %T, want the menu", got)
	}
	for i := range w.tools {
		w.showTool(i)
		if got := w.body.Objects[0]; got == w.devices.View() {
			t.Errorf("%s shows the gate", w.tools[i].Name)
		}
		if w.openTool != i {
			t.Errorf("%s not open", w.tools[i].Name)
		}
	}
	w.ShowDevices()
	if got := w.body.Objects[0]; got != w.devices.View() {
		t.Errorf("Devices shows %T, want its gated view", got)
	}
}

// While the app isn't connected, the View menu doesn't open the tools that
// need the MPC, as the home menu doesn't.
func TestViewMenuWhileOffline(t *testing.T) {
	w := newTestWindow(t)
	for i, tool := range w.tools {
		if w.toolItems[i].Disabled != !tool.Offline {
			t.Errorf("%s's item disabled %v", tool.Name, w.toolItems[i].Disabled)
		}
	}
	w.openFromMenu(0)
	if w.openTool != -1 {
		t.Errorf("%s opened while not connected", w.tools[0].Name)
	}
	w.openFromMenu(2)
	if w.openTool != 2 {
		t.Errorf("%s didn't open", w.tools[2].Name)
	}
}
