// Package help shows a tool's help: pages of text, a tab each, in a dialog
// that fills the window.
package help

import (
	"image/color"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/lang"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"

	"github.com/psrpinto/roger/internal/ui/dialogs"
)

// margin is the space between the help dialog and each edge of the window:
// the dialog takes the rest.
const margin = 24

// Page is a tab of a tool's help.
type Page struct {
	// Title and Text are the tab's title and its text, in markdown. Both
	// are translated when shown.
	Title, Text string
}

// Show shows the help of the tool named tool, its pages a tab each, over w.
func Show(w fyne.Window, tool string, pages []Page) {
	tabs := container.NewAppTabs()
	for _, page := range pages {
		text := widget.NewRichTextFromMarkdown(lang.L(page.Text))
		text.Wrapping = fyne.TextWrapWord
		for i, seg := range text.Segments {
			if c, ok := seg.(*widget.CodeBlockSegment); ok {
				text.Segments[i] = &codeBlock{c}
			}
		}
		tabs.Append(container.NewTabItem(lang.L(page.Title), container.NewVScroll(text)))
	}
	size := canvas.NewRectangle(color.Transparent)
	d := dialog.NewCustomWithoutButtons(Title(tool), container.NewStack(size, tabs), w)
	closeButton := dialogs.NewButton(lang.L("Close"), d.Hide)
	closeButton.Importance = widget.HighImportance
	dialogs.SetButtons(d, closeButton)
	// The dialog is as big as its content asks: in the running app, a size
	// given with Resize doesn't stay (the test driver keeps it). So the
	// content asks for the window's size, less the margins and what the
	// dialog puts around it (title, buttons, padding), measured with the
	// content larger than anything else in it.
	measure := fyne.NewSize(2000, 2000)
	size.SetMinSize(measure)
	chrome := d.MinSize().Subtract(measure)
	size.SetMinSize(w.Canvas().Size().Subtract(chrome).SubtractWidthHeight(2*margin, 2*margin))
	dialogs.Show(d)
	w.Canvas().Focus(closeButton)
}

// Title is the title of the help of the tool named tool, as its dialog and
// the Help menu show it.
func Title(tool string) string {
	return lang.L("{{.Tool}} Help", map[string]any{"Tool": tool})
}

// codeBlock is a code block that doesn't scroll. Fyne's own sits in a
// horizontal scroll, which takes the wheel's events while the pointer is over
// it, so the help stopped scrolling there (fyne-io/fyne#6158). The help's
// blocks are narrow enough not to need it.
type codeBlock struct {
	*widget.CodeBlockSegment
}

func (c *codeBlock) Visual() fyne.CanvasObject {
	bg := canvas.NewRectangle(theme.Color(theme.ColorNameInputBackground))
	bg.StrokeColor = theme.Color(theme.ColorNameInputBorder)
	bg.StrokeWidth = 1
	bg.CornerRadius = theme.Size(theme.SizeNameInputRadius)
	label := widget.NewLabelWithStyle(c.Text, fyne.TextAlignLeading, fyne.TextStyle{Monospace: true})
	return container.NewStack(bg, label)
}

func (c *codeBlock) Update(o fyne.CanvasObject) {
	o.(*fyne.Container).Objects[1].(*widget.Label).SetText(c.Text)
}
