package expmkr

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/lang"
	"fyne.io/fyne/v2/widget"

	"github.com/psrpinto/roger/internal/tools/expmkr/internal/workspace"
	"github.com/psrpinto/roger/internal/ui/dialogs"
)

// settingsSection is the expansion maker's section of Settings: the
// workspace, with buttons that change it and reset it. It follows the view,
// and is only used on the UI goroutine.
type settingsSection struct {
	m    *Maker
	view *fyne.Container
	// path is the workspace's folder, or says there's none, and note says
	// what's left to do with it.
	path, note    *widget.Label
	change, reset *widget.Button
	// dir is the workspace shown, or empty, and resetting is set while it's
	// reset.
	dir       string
	resetting bool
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
	s.reset = widget.NewButton(lang.L("Reset workspace…"), s.askReset)
	// The path is under its title rather than beside it: a form's wrapped
	// label keeps the height it had at a narrower width.
	title := widget.NewLabelWithStyle(lang.L("Workspace"), fyne.TextAlignLeading, fyne.TextStyle{Bold: true})
	s.view = container.NewVBox(title, s.path, s.note, container.NewHBox(s.change, s.reset))
	s.note.Hide()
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
	s.dir = ""
	if !pending {
		s.dir = dir
	}
	making := s.m.v != nil && s.m.v.panel != nil && s.m.v.panel.making
	if s.dir == "" || making || s.resetting {
		s.reset.Disable()
	} else {
		s.reset.Enable()
	}
	if pending {
		s.note.SetText(lang.L("Not set up yet. Open the Expansion maker to finish."))
		s.note.Show()
	} else {
		s.note.Hide()
	}
	// The box lays its rows out again, as the note shows or hides.
	defer s.view.Refresh()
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

// askReset asks what to reset of the workspace, then resets it.
func (s *settingsSection) askReset() {
	w := windowOf(s.view)
	if w == nil || s.dir == "" {
		return
	}
	templates := widget.NewCheck(lang.L("Restore config.yaml, kit.xpm and expansion.xml"), nil)
	output := widget.NewCheck(lang.L("Empty the Output folder"), nil)
	examples := widget.NewCheck(lang.L("Remove the example packs"), nil)
	forget := widget.NewCheck(lang.L("Forget the workspace"), nil)
	note := widget.NewLabel(lang.L("Restoring puts back the files the workspace started with, so changes made to them are lost. Forgetting leaves the folder as it is, and the Expansion maker asks for a workspace again. Your packs in Kits are never touched."))
	note.Wrapping = fyne.TextWrapWord
	note.Importance = widget.LowImportance
	reset := dialogs.NewButton(lang.L("Reset"), nil)
	reset.Disable()
	checks := []*widget.Check{templates, output, examples, forget}
	for _, c := range checks {
		c.OnChanged = func(bool) {
			reset.Disable()
			for _, c := range checks {
				if c.Checked {
					reset.Enable()
				}
			}
		}
	}
	d := dialogs.New(w, lang.L("Reset workspace"), container.NewVBox(templates, output, examples, forget, note), reset)
	dir := s.dir
	reset.OnTapped = func() {
		d.Hide()
		s.resetWorkspace(dir, workspace.Parts{Templates: templates.Checked, Output: output.Checked, Examples: examples.Checked}, forget.Checked)
	}
	dialogs.ShowFitted(d)
}

// resetWorkspace resets parts of the workspace in dir, and forgets it if
// forget is set, as a task in the app's activity. The view then opens the
// workspace again, so it uses what was restored, or shows the intro.
func (s *settingsSection) resetWorkspace(dir string, parts workspace.Parts, forget bool) {
	s.resetting = true
	s.update()
	task := s.m.source.Start(lang.L("Resetting the workspace"), nil)
	run(func() {
		err := workspace.Reset(dir, parts)
		do(func() {
			s.resetting = false
			if err != nil {
				task.Fail(lang.L("Couldn't reset the workspace: {{.Error}}", map[string]any{"Error": err.Error()}))
				s.update()
				return
			}
			if forget {
				fyne.CurrentApp().Preferences().SetString(workspaceKey, "")
				task.Done(lang.L("Reset and forgot the workspace."))
			} else {
				task.Done(lang.L("Reset the workspace."))
			}
			v := s.m.v
			switch {
			case v == nil:
			case forget:
				v.showIntro()
			case v.ws != nil && v.ws.Dir == dir && parts.Templates:
				v.resolve(dir, true)
			case v.ws != nil && v.ws.Dir == dir:
				v.Shown()
			}
			s.update()
		})
	})
}
