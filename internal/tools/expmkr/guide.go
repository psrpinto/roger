package expmkr

import (
	"path/filepath"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/lang"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"

	"github.com/psrpinto/roger/internal/ui/permissions"
)

// heading returns a page's title.
func heading(text string) fyne.CanvasObject {
	return widget.NewRichText(&widget.TextSegment{Text: text, Style: widget.RichTextStyle{
		ColorName: theme.ColorNameForeground,
		SizeName:  theme.SizeNameSubHeadingText,
		TextStyle: fyne.TextStyle{Bold: true},
	}})
}

// paragraph returns text, wrapped.
func paragraph(text string) *widget.Label {
	l := widget.NewLabel(text)
	l.Wrapping = fyne.TextWrapWord
	return l
}

// primary returns b in the accent, as the page's main action.
func primary(b *widget.Button) *widget.Button {
	b.Importance = widget.HighImportance
	return b
}

// showPage shows a page of the guide: title, then content, then buttons, the
// first of which is the main action.
func (v *view) showPage(title string, content fyne.CanvasObject, buttons ...fyne.CanvasObject) {
	v.leave()
	bottom := container.NewVBox(widget.NewSeparator(), container.NewHBox(buttons...))
	v.body.Objects = []fyne.CanvasObject{container.NewPadded(container.NewBorder(heading(title), bottom, nil, nil, container.NewVScroll(content)))}
	v.body.Refresh()
}

// showPageFor shows a page of the guide about dir, as showPage does.
func (v *view) showPageFor(dir, title string, content fyne.CanvasObject, buttons ...fyne.CanvasObject) {
	v.showPage(title, content, buttons...)
	v.pending = dir
	v.changed()
}

// showIntro says what the expansion maker does, and offers to make a
// workspace on the Desktop, or in a folder the user chooses.
func (v *view) showIntro() {
	text := widget.NewRichTextFromMarkdown(lang.L(introText))
	text.Wrapping = fyne.TextWrapWord
	dir := defaultDir()
	// Fyne's markdown leaves no space between a list and the paragraph
	// after it, so that paragraph is a label of its own.
	where := paragraph(lang.L("Make one on the Desktop, in {{.Folder}}, or choose a folder: an empty one, or one you used before.", map[string]any{"Folder": dir}))
	create := primary(widget.NewButton(lang.L("Create workspace on the Desktop"), func() { v.use(dir) }))
	choose := widget.NewButton(lang.L("Choose a folder…"), v.choose)
	v.showPage(lang.L("Set up a workspace"), container.NewVBox(text, where), create, choose)
	v.changed()
}

// introText says what the expansion maker keeps in its workspace.
const introText = "The expansion maker turns drum sample packs into MPC Expansions. It works in a folder, its workspace, where it keeps:\n\n" +
	"- **Kits**: your drum sample packs.\n" +
	"- **Output**: the expansions made from them.\n" +
	"- **config.yaml**: how samples are told apart by their names, and which pads they go on.\n" +
	"- **kit.xpm** and **expansion.xml**: the templates programs and expansions are made from."

// showSetUp asks whether to make dir, which has other files in it, or lost
// what made it a workspace, a workspace.
func (v *view) showSetUp(dir string) {
	name := filepath.Base(dir)
	text := paragraph(lang.L("{{.Folder}} isn't a workspace yet. Setting it up adds the Kits and Output folders, config.yaml, kit.xpm and expansion.xml to it, and changes nothing that's already there.", map[string]any{"Folder": name}))
	path := paragraph(dir)
	path.Importance = widget.LowImportance
	setUp := primary(widget.NewButton(lang.L("Set up workspace"), func() { v.setUp(dir) }))
	other := widget.NewButton(lang.L("Choose another folder…"), v.choose)
	v.showPageFor(dir, lang.L("Set up {{.Folder}}", map[string]any{"Folder": name}), container.NewVBox(text, path), setUp, other)
}

// showDenied says the system didn't allow the app to read dir, with message,
// and how to allow it.
func (v *view) showDenied(dir, message string) {
	open := primary(widget.NewButton(lang.L("Open System Settings"), func() { permissions.OpenFolderSettings(fyne.CurrentApp()) }))
	again := widget.NewButton(lang.L("Try again"), func() { v.use(dir) })
	other := widget.NewButton(lang.L("Choose another folder…"), v.choose)
	v.showPageFor(dir, filepath.Base(dir), paragraph(message), open, again, other)
}

// showProblem says dir couldn't be opened as a workspace, because of err.
func (v *view) showProblem(dir string, err error) {
	message := paragraph(lang.L("Couldn't open {{.Folder}} as a workspace: {{.Error}}", map[string]any{"Folder": dir, "Error": err.Error()}))
	other := primary(widget.NewButton(lang.L("Choose another folder…"), v.choose))
	again := widget.NewButton(lang.L("Try again"), func() { v.use(dir) })
	v.showPageFor(dir, filepath.Base(dir), message, other, again)
}
