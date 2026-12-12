package ui

import (
	"context"
	"testing"

	"fyne.io/fyne/v2/test"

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
