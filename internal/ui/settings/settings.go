// Package settings is the Settings view: updates, the release notes,
// permissions, information about the app, feedback and the tools' settings.
package settings

import (
	"image/color"
	"net/url"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/lang"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"

	appfeedback "github.com/psrpinto/roger/internal/ui/feedback"
)

// ToolSection is a tool's section of Settings.
type ToolSection struct {
	Name string
	Icon fyne.Resource
	// Color is the theme colour the tool's icon and name are drawn in.
	Color fyne.ThemeColorName
	// View is the tool's settings, or nil if it has none.
	View fyne.CanvasObject
}

// View is the Settings view: a sidebar of sections, the app's then the
// tools', and the section selected.
type View struct {
	content fyne.CanvasObject
	nav     *widget.List
	// firstTool is the row of the first tool's section, feedbackRow the
	// Feedback section's, and selected the row selected.
	firstTool, feedbackRow, selected int
}

// NewView returns the Settings view. permissions is the Permissions section,
// or nil on systems that ask for none, feedback the Feedback section, and
// tools the tools' sections, listed under a header.
func NewView(a fyne.App, updates *Updates, permissions, feedback fyne.CanvasObject, tools []ToolSection) *View {
	rows := []row{{name: lang.L("Updates"), icon: theme.DownloadIcon(), view: updates.View()}}
	if permissions != nil {
		rows = append(rows, row{name: lang.L("Permissions"), icon: theme.VisibilityIcon(), view: permissions})
	}
	rows = append(rows, row{name: lang.L("About"), icon: theme.InfoIcon(), view: aboutView(a)})
	v := &View{feedbackRow: len(rows)}
	rows = append(rows, row{name: lang.L("Feedback"), icon: appfeedback.Icon(), view: feedback})
	if len(tools) > 0 {
		rows = append(rows, row{name: lang.L("Tools"), header: true})
		v.firstTool = len(rows)
		for _, t := range tools {
			view := t.View
			if view == nil {
				view = widget.NewLabel(lang.L("No settings yet."))
			}
			rows = append(rows, row{name: t.Name, icon: t.Icon, color: t.Color, view: view})
		}
	}
	content := container.NewStack()
	v.selected = -1
	v.nav = widget.NewList(
		func() int { return len(rows) },
		func() fyne.CanvasObject {
			// Inset the row so the icon isn't at the edge of the highlight.
			inset := layout.NewCustomPaddedLayout(0, 0, theme.Padding(), 0)
			return container.New(inset, container.NewHBox(widget.NewIcon(nil), widget.NewRichText(&widget.TextSegment{})))
		},
		func(i widget.ListItemID, o fyne.CanvasObject) {
			objects := o.(*fyne.Container).Objects[0].(*fyne.Container).Objects
			rows[i].render(objects[0].(*widget.Icon), objects[1].(*widget.RichText), i == v.selected)
		},
	)
	v.nav.HideSeparators = true
	v.nav.OnSelected = func(i widget.ListItemID) {
		// The header isn't a section: the one selected before stays.
		if rows[i].header {
			if v.selected >= 0 {
				v.nav.Select(v.selected)
			} else {
				v.nav.Unselect(i)
			}
			return
		}
		previous := v.selected
		v.selected = i
		v.nav.RefreshItem(previous)
		v.nav.RefreshItem(i)
		content.Objects = []fyne.CanvasObject{container.NewVScroll(container.NewPadded(rows[i].view))}
		content.Refresh()
	}
	v.nav.Select(0)

	width := canvas.NewRectangle(color.Transparent)
	width.SetMinSize(fyne.NewSize(180, 0))
	sidebar := container.NewBorder(nil, nil, nil, widget.NewSeparator(), container.NewStack(width, container.New(layout.NewCustomPaddedLayout(0, 0, theme.Padding(), theme.Padding()), v.nav)))
	v.content = container.NewBorder(nil, nil, sidebar, nil, content)
	return v
}

// Content returns the view's content.
func (v *View) Content() fyne.CanvasObject {
	return v.content
}

// ShowTool selects tool i's section.
func (v *View) ShowTool(i int) {
	v.nav.Select(v.firstTool + i)
}

// ShowFeedback selects the Feedback section.
func (v *View) ShowFeedback() {
	v.nav.Select(v.feedbackRow)
}

// Selected returns the tool whose section is selected, or -1.
func (v *View) Selected() int {
	if v.selected < v.firstTool {
		return -1
	}
	return v.selected - v.firstTool
}

// row is a line of the Settings sidebar: a section, or the header of the
// tools' sections.
type row struct {
	name string
	icon fyne.Resource
	// color is the theme colour a tool's icon and name are drawn in, or
	// empty for the app's sections, drawn in the accent while selected.
	color fyne.ThemeColorName
	view  fyne.CanvasObject
	// header is set for the header, which has no icon or view.
	header bool
}

// render shows the row in icon and text. The selected section is drawn in
// bold, in its colour: the accent for the app's sections, its own for a
// tool's, whose icon is always in its colour.
func (r row) render(icon *widget.Icon, text *widget.RichText, selected bool) {
	seg := text.Segments[0].(*widget.TextSegment)
	seg.Text = r.name
	seg.Style = widget.RichTextStyleInline
	seg.Style.TextStyle.Bold = selected
	switch {
	case r.header:
		icon.Hide()
		seg.Style.ColorName = theme.ColorNamePlaceHolder
		seg.Style.SizeName = theme.SizeNameCaptionText
		seg.Style.TextStyle.Bold = true
	case r.color != "":
		icon.Show()
		icon.SetResource(theme.NewColoredResource(r.icon, r.color))
		if selected {
			seg.Style.ColorName = r.color
		}
	case selected:
		icon.Show()
		icon.SetResource(theme.NewPrimaryThemedResource(r.icon))
		seg.Style.ColorName = theme.ColorNamePrimary
	default:
		icon.Show()
		icon.SetResource(r.icon)
	}
	text.Refresh()
}

// aboutView shows the version, the build, the licence and the source.
func aboutView(a fyne.App) fyne.CanvasObject {
	meta := a.Metadata()
	repo := "https://github.com/" + meta.Custom["Repo"]
	rows := []fyne.CanvasObject{key(lang.L("Version")), widget.NewLabel(meta.Version)}
	if meta.Release {
		commit := meta.Custom["Commit"]
		rows = append(rows,
			key(lang.L("Commit")), link(commit[:min(len(commit), 7)], repo+"/commit/"+commit),
			key(lang.L("Built")), widget.NewLabel(meta.Custom["Date"]),
		)
	} else {
		rows = append(rows, key(lang.L("Build")), widget.NewLabel(lang.L("Development")))
	}
	rows = append(rows,
		key(lang.L("Licence")), link("GPL-3.0", repo+"/blob/main/LICENSE"),
		key(lang.L("Source")), link(repo, repo),
	)
	return container.New(layout.NewFormLayout(), rows...)
}

func key(text string) *widget.Label {
	return widget.NewLabelWithStyle(text, fyne.TextAlignTrailing, fyne.TextStyle{Bold: true})
}

func link(text, address string) fyne.CanvasObject {
	u, err := url.Parse(address)
	if err != nil {
		return widget.NewLabel(text)
	}
	return widget.NewHyperlink(text, u)
}
