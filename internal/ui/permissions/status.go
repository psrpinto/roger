package permissions

import (
	"context"
	"image/color"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/lang"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"

	"github.com/psrpinto/roger/internal/permission"
)

// Status shows whether the app has its permissions, in Settings.
type Status struct {
	ctx   context.Context
	app   fyne.App
	state *widget.Label
	setUp *widget.Button
	// folders shows the system's answer for each of permission.Folders.
	folders []*widget.Label
	view    fyne.CanvasObject
}

// NewStatus returns the permissions' status. setUp shows the steps to allow
// local network access. Checks stop when ctx is done.
func NewStatus(ctx context.Context, a fyne.App, setUp func()) *Status {
	s := &Status{ctx: ctx, app: a, state: widget.NewLabel(""), setUp: widget.NewButton(lang.L("Set up"), setUp)}
	box := container.NewVBox(
		heading(lang.L("Local network")),
		container.New(layout.NewFormLayout(), key(lang.L("Status")), s.state),
		container.NewHBox(s.setUp),
	)
	s.view = box
	if len(permission.Folders) > 0 {
		rows := container.New(layout.NewFormLayout())
		for _, f := range permission.Folders {
			state := widget.NewLabel("")
			s.folders = append(s.folders, state)
			rows.Add(key(folderName(f)))
			rows.Add(state)
		}
		gap := canvas.NewRectangle(color.Transparent)
		gap.SetMinSize(fyne.NewSize(0, 2*theme.Padding()))
		box.Add(gap)
		box.Add(heading(lang.L("Files and folders")))
		box.Add(rows)
		box.Add(paragraph(lang.L("macOS asks the first time the app opens each of these. The app learns your answer only when it opens one, so it says Unknown until then, even if you answered before. To change your answer, turn it on or off in System Settings, then reopen the app when macOS asks.")))
		box.Add(container.NewHBox(widget.NewButton(lang.L("Open System Settings"), func() { OpenFolderSettings(a) })))
	}
	return s
}

// heading titles a section of the status.
func heading(text string) *widget.Label {
	l := widget.NewLabelWithStyle(text, fyne.TextAlignLeading, fyne.TextStyle{Bold: true})
	l.SizeName = theme.SizeNameSubHeadingText
	return l
}

// key labels a row of the status.
func key(text string) *widget.Label {
	return widget.NewLabelWithStyle(text, fyne.TextAlignTrailing, fyne.TextStyle{Bold: true})
}

// View returns the status's view.
func (s *Status) View() fyne.CanvasObject {
	return s.view
}

// Refresh checks the permissions again. It checks only what the system has
// asked the user about: checking anything else would raise its alert.
func (s *Status) Refresh() {
	s.refreshFolders()
	if !s.app.Preferences().Bool(requestedKey) {
		s.show(lang.L("Not set up"), true)
		return
	}
	s.state.Importance = widget.MediumImportance
	s.state.SetText(lang.L("Checking…"))
	go func() {
		ok, err := permission.CheckLocalNetwork(s.ctx)
		fyne.Do(func() {
			switch {
			case err != nil:
				fyne.LogError("failed to check for local network access", err)
				s.show(lang.L("Couldn't reach the local network. Make sure this device is connected to a network."), false)
			case ok:
				s.show(lang.L("Allowed"), false)
				s.state.Importance = widget.SuccessImportance
				s.state.Refresh()
			default:
				s.show(lang.L("Not allowed"), true)
			}
		})
	}()
}

// show shows state, and the Set up button if setUp is true.
func (s *Status) show(state string, setUp bool) {
	s.state.Importance = widget.MediumImportance
	s.state.SetText(state)
	if setUp {
		s.setUp.Show()
	} else {
		s.setUp.Hide()
	}
}

// refreshFolders shows the system's last answer for each folder, then checks
// the ones it has answered for again, since the user may have changed them
// in System Settings.
func (s *Status) refreshFolders() {
	for i, f := range permission.Folders {
		answer := s.app.Preferences().String(folderKey(f))
		showFolder(s.folders[i], answer)
		if answer == "" {
			continue
		}
		go func() {
			allowed, checked := permission.CheckFolder(f)
			if !checked {
				// Nothing to check it with, such as no drive
				// plugged in: the last answer stands.
				return
			}
			SetFolderAllowed(s.app, f, allowed)
			fyne.Do(func() { showFolder(s.folders[i], s.app.Preferences().String(folderKey(f))) })
		}()
	}
}

// showFolder shows answer, the system's answer for a folder, on state.
func showFolder(state *widget.Label, answer string) {
	state.Importance = widget.MediumImportance
	switch answer {
	case folderAllowed:
		state.Importance = widget.SuccessImportance
		state.SetText(lang.L("Allowed"))
	case folderDenied:
		state.SetText(lang.L("Not allowed"))
	default:
		state.SetText(lang.L("Unknown"))
	}
}
