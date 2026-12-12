package expmkr

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/lang"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/widget"
)

// settingsSection is the expansion maker's section of Settings: the
// workspace, and a button that changes it. It follows the view, and is only
// used on the UI goroutine.
type settingsSection struct {
	m    *Maker
	view fyne.CanvasObject
	// path is the workspace's folder, or says there's none, and note says
	// what's left to do with it.
	path, note *widget.Label
	change     *widget.Button
}

func newSettingsSection(m *Maker) *settingsSection {
	s := &settingsSection{m: m, path: widget.NewLabel(""), note: widget.NewLabel("")}
	s.path.Wrapping = fyne.TextWrapBreak
	s.path.Selectable = true
	s.note.Wrapping = fyne.TextWrapWord
	s.change = widget.NewButton("", func() {
		current := ""
		if s.m.v != nil && s.m.v.ws != nil {
			current = s.m.v.ws.Dir
		}
		chooseFolder(windowOf(s.view), current, s.m.use)
	})
	key := widget.NewLabelWithStyle(lang.L("Workspace"), fyne.TextAlignTrailing, fyne.TextStyle{Bold: true})
	rows := container.New(layout.NewFormLayout(), key, container.NewVBox(s.path, s.note))
	s.view = container.NewVBox(rows, container.NewHBox(s.change))
	s.update()
	return s
}

// update shows the workspace the view has open, or the folder its guide is
// about, or, until the view is made, the workspace it will open.
func (s *settingsSection) update() {
	dir, pending := fyne.CurrentApp().Preferences().String(workspaceKey), false
	if v := s.m.v; v != nil {
		switch {
		case v.ws != nil:
			dir = v.ws.Dir
		case v.pending != "":
			dir, pending = v.pending, true
		default:
			dir = ""
		}
	}
	s.note.Hidden = !pending
	if pending {
		s.note.SetText(lang.L("This folder isn't a workspace yet. Open the Expansion maker to finish setting it up."))
	}
	if dir == "" {
		s.path.Importance = widget.LowImportance
		s.path.SetText(lang.L("None yet. Set one up in the Expansion maker, or choose a folder."))
		s.change.SetText(lang.L("Choose…"))
		return
	}
	s.path.Importance = widget.MediumImportance
	s.path.SetText(dir)
	s.change.SetText(lang.L("Change…"))
}
