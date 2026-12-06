package expmkr

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/lang"
	"fyne.io/fyne/v2/widget"

	"github.com/psrpinto/roger-companion/internal/ui/dialogs"
)

// helpWidth is the width of the help dialog.
const helpWidth = 560

// showHelp says how packs are laid out, and how samples go on pads.
func (v *view) showHelp() {
	w := windowOf(v)
	if w == nil {
		return
	}
	text := widget.NewRichTextFromMarkdown(lang.L(helpText))
	text.Wrapping = fyne.TextWrapWord
	scroll := container.NewVScroll(text)
	scroll.SetMinSize(fyne.NewSize(helpWidth, 400))
	d := dialog.NewCustomWithoutButtons(lang.L("Packs and kits"), scroll, w)
	closeButton := dialogs.NewButton(lang.L("Close"), d.Hide)
	closeButton.Importance = widget.HighImportance
	dialogs.SetButtons(d, closeButton)
	dialogs.Show(d)
	w.Canvas().Focus(closeButton)
}

// helpText says how packs are laid out, and how samples go on pads.
const helpText = "Each folder in the workspace's Kits folder is a pack, made into an expansion of its own. In a pack, each folder of WAV files is a kit of 16 pads:\n\n" +
	"```\nMyPack/\n  Kit 1/\n    Kick.wav\n    Snare.wav\n  Kit 2/\n    Kick.wav\n    Snare.wav\n```\n\n" +
	"Kits can also be grouped, a folder for each group:\n\n" +
	"```\nMyPack/\n  Group A/\n    Kit 1/\n      Kick.wav\n  Group B/\n    Kit 1/\n      Kick.wav\n```\n\n" +
	"Select packs in Kits, or open one, to preview their kits. A kit has up to 16 samples. Each goes on a pad by its type (kick, snare, hi-hat and so on), read from its name. The rest fill the pads left empty, and samples past the 16th are left out. The workspace's config.yaml sets the types, the words in names that tell them apart, and the pads each goes on.\n\n" +
	"Each expansion has a program of each kit, and of each group's kits a Multikit program, a kit per bank, with an audio preview of each program. An image in a pack's folder (PNG, JPEG or BMP) becomes the expansion's cover.\n\n" +
	"Programs are made from the workspace's kit.xpm. To keep your own pad colours and settings, export a drum program from your MPC and put it there under that name.\n\n" +
	"To use the expansions, copy their folders from Output to the Expansions folder on your MPC's internal storage or a drive plugged into it."
