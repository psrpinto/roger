package settings

import (
	"context"
	"testing"

	"fyne.io/fyne/v2/test"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
)

// The tools' sections come after a header, which can't be selected.
func TestToolSections(t *testing.T) {
	a := test.NewTempApp(t)
	v := NewView(a, newUpdates(context.Background(), a, nil, nil), nil, widget.NewLabel(""), []ToolSection{
		{Name: "Browser", Icon: theme.FolderIcon()},
		{Name: "Shell", Icon: theme.ComputerIcon()},
	})
	if got := v.Selected(); got != -1 {
		t.Fatalf("tool %d selected at first, want Updates", got)
	}
	v.ShowTool(1)
	if got := v.Selected(); got != 1 {
		t.Fatalf("tool %d selected, want 1", got)
	}
	// Updates, About, Feedback, then the header.
	v.nav.Select(3)
	if got := v.Selected(); got != 1 {
		t.Errorf("selecting the header selected tool %d, want 1 kept", got)
	}
	v.nav.Select(0)
	if got := v.Selected(); got != -1 {
		t.Errorf("tool %d selected, want Updates", got)
	}
}
