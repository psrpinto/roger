package expmkr

import (
	"path/filepath"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"

	"github.com/psrpinto/roger/internal/tools/expmkr/internal/workspace"
)

// desktopAnswer is the system's answer for the Desktop folder, as Settings ›
// Permissions shows it.
const desktopAnswer = "permissions.folders.desktop"

func TestDesktopAccessRecordedOnCreate(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	h := newHarness(t)
	h.desktop = filepath.Join(home, "Desktop", "App")
	v := h.open()
	if got := fyne.CurrentApp().Preferences().String(desktopAnswer); got != "" {
		t.Fatalf("the Desktop answer is %q before the workspace was made", got)
	}
	test.Tap(button(v.body, "Create workspace on the Desktop"))
	h.listed(filepath.Join(h.desktop, workspace.KitsDir))
	if got := fyne.CurrentApp().Preferences().String(desktopAnswer); got != "allowed" {
		t.Errorf("the Desktop answer is %q, want allowed", got)
	}
}

func TestDesktopAccessRecordedOnOpen(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	h := newHarness(t)
	dir := filepath.Join(home, "Desktop", "Workspace")
	if _, err := workspace.Create(dir); err != nil {
		t.Fatal(err)
	}
	fyne.CurrentApp().Preferences().SetString(workspaceKey, dir)
	h.open()
	h.listed(filepath.Join(dir, workspace.KitsDir))
	if got := fyne.CurrentApp().Preferences().String(desktopAnswer); got != "allowed" {
		t.Errorf("the Desktop answer is %q, want allowed", got)
	}
}
