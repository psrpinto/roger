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
	{"Workspace", "Your workspace is a folder with:\n\n" +
		"- **Kits**: your sample packs. Each folder in Kits is a pack, and becomes one expansion.\n" +
		"- **Output**: the finished expansions.\n" +
		"- **config.yaml**: the settings that decide which pad each sample goes on. See Pads.\n" +
		"- **kit.xpm**: the drum program every program made starts from, with its pad colours and other settings. To use your own, export a drum program from your MPC and save it here as kit.xpm.\n" +
		"- **expansion.xml**: the template for each expansion's details, such as its title and description."},
	{"Packs and kits", "A pack is a folder in Kits. Each folder of WAV files inside it is a kit, with one sample per pad. A kit should have 16 samples: if it has more, the extra ones are left out.\n\n" +
		"In a big pack, you can sort the kits into group folders. To give the expansion a cover, put an image (PNG, JPEG or BMP) in the pack's folder.\n\n" +
		"```\nKits/\n  MyPack/\n    Cover.png\n    Kit 1/\n      Kick.wav\n      Snare.wav\n  MyGroupedPack/\n    Group A/\n      Kit 1/\n        Kick.wav\n```"},
	{"Pads", "Each sample goes on a pad for its type (kick, snare, hi-hat and so on), which is read from its file name. Samples that don't fit any pad, or whose pads are taken, go on the pads still empty. Samples with lo or low in their name go first, and those with hi or high last, so toms go from low to high.\n\n" +
		"The types and pads are set in the workspace's config.yaml.\n\n" +
		"**drum_types** lists the types, each with the words that identify it. A sample is of a type when its file name contains one of those words, in upper or lower case:\n\n" +
		"```\ndrum_types:\n  - name: Kick\n    tokens: [kick, kik, bass drum, bd]\n  - name: Snare\n    tokens: [snare, snr, sd]\n```\n\n" +
		"**pad_layout** lists the 16 pads in order, with the types each one takes. A pad gets its first type if the kit has a sample of it, and otherwise the next. Use the names from drum_types:\n\n" +
		"```\npad_layout:\n  - [Kick]          # pad 1\n  - [Snare, Clap]   # pad 2: a snare, or a clap if there's none\n```"},
	{"Making expansions", "Select packs in Kits, or open a pack, to see its kits in the preview. Check which pad each sample went on, then click Make expansions. Each pack's expansion is made in a folder of its own in Output.\n\n" +
		"To use the expansions, copy their folders from Output to the Expansions folder on your MPC, on its internal storage or a drive plugged into it.\n\n" +
		"Each expansion has:\n\n" +
		"- A drum program for each kit.\n" +
		"- Multikit programs, which hold up to 8 kits each, one per pad bank: one set for each group, or for the whole pack if it has no groups.\n" +
		"- An audio preview of each program, played in the MPC's browser.\n" +
		"- The pack's cover image, if it has one."},
}
