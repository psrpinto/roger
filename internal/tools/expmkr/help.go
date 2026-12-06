package expmkr

import (
	"image/color"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/lang"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"

	"github.com/psrpinto/roger-companion/internal/ui/dialogs"
)

// helpMargin is the space between the help dialog and each edge of the
// window: the dialog takes the rest.
const helpMargin = 24

// showHelp says what's in a workspace, how packs are laid out, how samples
// go on pads and how expansions are made, a tab each.
func (v *view) showHelp() {
	w := windowOf(v)
	if w == nil {
		return
	}
	tabs := container.NewAppTabs()
	for _, page := range helpPages {
		text := widget.NewRichTextFromMarkdown(lang.L(page.text))
		text.Wrapping = fyne.TextWrapWord
		for i, seg := range text.Segments {
			if c, ok := seg.(*widget.CodeBlockSegment); ok {
				text.Segments[i] = &codeBlock{c}
			}
		}
		tabs.Append(container.NewTabItem(lang.L(page.title), container.NewVScroll(text)))
	}
	size := canvas.NewRectangle(color.Transparent)
	d := dialog.NewCustomWithoutButtons(lang.L("How it works"), container.NewStack(size, tabs), w)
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
	size.SetMinSize(w.Canvas().Size().Subtract(chrome).SubtractWidthHeight(2*helpMargin, 2*helpMargin))
	dialogs.Show(d)
	w.Canvas().Focus(closeButton)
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

// helpPages are the help's tabs: a title, and its text in markdown.
var helpPages = []struct{ title, text string }{
	{"Workspace", "The workspace holds:\n\n" +
		"- **Kits**: your packs. Each folder in it is a pack, made into an expansion of its own.\n" +
		"- **Output**: the expansions made from them.\n" +
		"- **config.yaml**: how samples are told apart by their names, and which pads they go on.\n" +
		"- **kit.xpm**: the program every program is made from. To keep your own pad colours and settings, export a drum program from your MPC and save it under this name.\n" +
		"- **expansion.xml**: the template of each expansion's details."},
	{"Packs and kits", "In a pack, each folder of WAV files is a kit of 16 pads, and kits can also be grouped, a folder for each group. An image in a pack's folder (PNG, JPEG or BMP) becomes the expansion's cover.\n\n" +
		"```\nKits/\n  MyPack/\n    Cover.png\n    Kit 1/\n      Kick.wav\n      Snare.wav\n  MyGroupedPack/\n    Group A/\n      Kit 1/\n        Kick.wav\n```"},
	{"Pads", "Each sample goes on a pad by its type (kick, snare, hi-hat and so on), read from its name. Samples left over, of no type or of a type no pad took, fill the pads left empty, and samples past the 16th are left out. The workspace's config.yaml sets the types and their pads.\n\n" +
		"Its **drum_types** lists the drum types and the words that tell them apart. A sample whose name contains one of a type's words (in any case) is of that type:\n\n" +
		"```\ndrum_types:\n  - name: Kick\n    tokens: [kick, kik, bass drum, bd]\n  - name: Snare\n    tokens: [snare, snr, sd]\n```\n\n" +
		"Its **pad_layout** lists the 16 pads in order, each with the types it takes, the first preferred and the rest used when there's none of it. The names must be ones drum_types defines:\n\n" +
		"```\npad_layout:\n  - [Kick]          # pad 1\n  - [Snare, Clap]   # pad 2: a snare, or a clap if there's none\n```"},
	{"Making expansions", "Select packs in Kits, or open one, to preview their kits' pads next to the workspace's files, then make their expansions from the preview, in Output.\n\n" +
		"Each expansion has a program of each kit, and of each group's kits a Multikit program, a kit per bank, with an audio preview of each program.\n\n" +
		"To use the expansions, copy their folders from Output to the Expansions folder on your MPC's internal storage or a drive plugged into it."},
}
