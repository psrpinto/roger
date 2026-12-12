package permissions

import (
	"context"
	"testing"

	"fyne.io/fyne/v2/lang"
	"fyne.io/fyne/v2/test"
	"fyne.io/fyne/v2/widget"

	"github.com/psrpinto/roger/internal/permission"
)

func TestGateStart(t *testing.T) {
	a := test.NewTempApp(t)
	content := widget.NewLabel("content")
	allowed := 0
	g := NewGate(a)
	g.Start(context.Background(), content, func(context.Context) { allowed++ })

	if !permission.LocalNetworkNeeded {
		if allowed != 1 || g.body.Objects[0] != content {
			t.Fatal("content isn't shown on a system that asks for no permission")
		}
		return
	}
	// The user hasn't asked yet: the intro shows, and nothing has checked.
	if allowed != 0 {
		t.Fatal("content shown before the user asked for access")
	}
	if findButton(g, lang.L("Continue")) == nil {
		t.Fatal("no Continue button")
	}
	if a.Preferences().Bool(requestedKey) {
		t.Error("access requested before Continue")
	}
}

func TestStatusDoesNotCheckBeforeRequest(t *testing.T) {
	a := test.NewTempApp(t)
	s := NewStatus(context.Background(), a, func() {})
	s.Refresh()
	if got, want := s.state.Text, lang.L("Not set up"); got != want {
		t.Errorf("status = %q, want %q", got, want)
	}
	if !s.setUp.Visible() {
		t.Error("Set up is hidden")
	}
}

func TestStatusDoesNotCheckUnaskedFolders(t *testing.T) {
	a := test.NewTempApp(t)
	s := NewStatus(context.Background(), a, func() {})
	s.Refresh()
	if len(s.folders) != len(permission.Folders) {
		t.Fatalf("%d folders shown, want %d", len(s.folders), len(permission.Folders))
	}
	for i, state := range s.folders {
		if got, want := state.Text, lang.L("Not asked yet"); got != want {
			t.Errorf("%s: status = %q, want %q", permission.Folders[i], got, want)
		}
	}
}

func findButton(g *Gate, label string) *widget.Button {
	for _, o := range test.LaidOutObjects(g.View()) {
		if b, ok := o.(*widget.Button); ok && b.Text == label {
			return b
		}
	}
	return nil
}
