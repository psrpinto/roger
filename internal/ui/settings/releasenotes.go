package settings

import (
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/lang"
	"fyne.io/fyne/v2/widget"

	"github.com/psrpinto/roger/internal/changelog"
)

// NewReleaseNotes returns a view of the release notes, newest first: those of the update
// that's waiting, if any, then those of the installed version and earlier
// ones. current is the installed version, and installed the changelog
// built into the app.
func NewReleaseNotes(current string, installed []changelog.Release, updates *Updates) fyne.CanvasObject {
	var blocks []fyne.CanvasObject
	if s, ready := updates.Waiting(); s != nil {
		status := lang.L("Available")
		if ready {
			status = lang.L("Ready to install")
		}
		for _, r := range changelog.Newer(changelog.Parse(s.Changelog), current) {
			blocks = append(blocks, releaseBlock(r, status, widget.HighImportance))
		}
	}
	for _, r := range installed {
		status := ""
		if r.Version == current {
			status = lang.L("Installed")
		}
		blocks = append(blocks, releaseBlock(r, status, widget.MediumImportance))
	}
	if len(blocks) == 0 {
		blocks = append(blocks, widget.NewLabel(lang.L("No release notes.")))
	}

	list := container.NewVBox()
	for i, b := range blocks {
		if i > 0 {
			list.Add(widget.NewSeparator())
		}
		list.Add(b)
	}
	return container.NewVScroll(list)
}

// releaseBlock shows a release's version, date, status and notes.
func releaseBlock(r changelog.Release, status string, importance widget.Importance) fyne.CanvasObject {
	version := title(r.Version)
	version.Importance = widget.HighImportance
	heading := container.NewHBox(version)
	if d, err := time.Parse(time.DateOnly, r.Date); err == nil {
		heading.Add(widget.NewLabel(d.Format("2 Jan 2006")))
	}
	if status != "" {
		label := widget.NewLabel(status)
		label.Importance = importance
		heading.Add(label)
	}
	notes := widget.NewRichTextFromMarkdown(r.Notes)
	notes.Wrapping = fyne.TextWrapWord
	return container.NewVBox(heading, notes)
}
