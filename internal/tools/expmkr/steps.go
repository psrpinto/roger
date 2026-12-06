package expmkr

import (
	"path/filepath"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/lang"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"

	"github.com/psrpinto/roger-companion/internal/tools/expmkr/internal/kit"
	"github.com/psrpinto/roger-companion/internal/tools/expmkr/internal/sampler"
	"github.com/psrpinto/roger-companion/internal/ui/dialogs"
	"github.com/psrpinto/roger-companion/internal/ui/permissions"
)

// helpWidth is the width of the help dialog.
const helpWidth = 560

// heading returns a step's title.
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

// primary returns b in the accent, as the step's main action.
func primary(b *widget.Button) *widget.Button {
	b.Importance = widget.HighImportance
	return b
}

// showIntro says what the expansion maker does, and asks for a workspace.
func (v *view) showIntro() {
	v.ws = nil
	text := widget.NewRichTextFromMarkdown(lang.L(introText))
	text.Wrapping = fyne.TextWrapWord
	// Fyne's markdown leaves no space between a list and the paragraph
	// after it, so that paragraph is a label of its own.
	choosing := paragraph(lang.L("Choose an empty folder, or one you used before. You can create a new folder from the folder picker."))
	choose := primary(v.action(lang.L("Choose folder…"), v.choose))
	v.setStep(heading(lang.L("Choose a workspace")), container.NewVScroll(container.NewVBox(text, choosing)), choose)
}

// introText says what the expansion maker keeps in its workspace.
const introText = "The expansion maker turns drum sample packs into MPC Expansions. It works in a folder you choose, its workspace, where it keeps:\n\n" +
	"- **Kits**: your drum sample packs.\n" +
	"- **Output**: the expansions made from them.\n" +
	"- **config.yaml**: how samples are told apart by their names, and which pads they go on.\n" +
	"- **kit.xpm** and **expansion.xml**: the templates programs and expansions are made from."

// workspaceHeader returns the header of the steps in a workspace: its folder
// and a button that changes it.
func (v *view) workspaceHeader(title string) fyne.CanvasObject {
	path := widget.NewLabel(v.ws.Dir)
	path.Truncation = fyne.TextTruncateEllipsis
	change := v.action(lang.L("Change…"), v.choose)
	return container.NewVBox(heading(title), container.NewBorder(nil, nil, nil, change, path))
}

// showDenied says the system didn't allow the app to read dir, with message,
// and how to allow it.
func (v *view) showDenied(dir, message string) {
	open := primary(widget.NewButton(lang.L("Open System Settings"), func() { permissions.OpenFolderSettings(fyne.CurrentApp()) }))
	again := v.action(lang.L("Try again"), func() { v.open(dir) })
	other := v.action(lang.L("Choose another folder…"), v.choose)
	v.setStep(heading(filepath.Base(dir)), paragraph(message), open, again, other)
}

// showProblem says dir couldn't be opened as a workspace, because of err.
func (v *view) showProblem(dir string, err error) {
	message := paragraph(lang.L("Couldn't open {{.Folder}} as a workspace: {{.Error}}", map[string]any{"Folder": dir, "Error": err.Error()}))
	again := v.action(lang.L("Try again"), func() { v.open(dir) })
	other := primary(v.action(lang.L("Choose another folder…"), v.choose))
	v.setStep(heading(filepath.Base(dir)), message, other, again)
}

// showPacks shows the packs in the workspace's Kits, whose folders are dirs,
// to choose those to make expansions of, or how to add some if there are
// none.
func (v *view) showPacks(dirs []string) {
	help := v.action(lang.L("Help"), v.showHelp)
	if len(dirs) == 0 {
		text := paragraph(lang.L("There are no packs in the workspace yet. Put your drum sample packs in its Kits folder, one folder each, or make example packs to see how they're laid out."))
		examples := primary(v.action(lang.L("Make example packs"), v.createExamples))
		refresh := v.action(lang.L("Refresh"), func() { v.open(v.ws.Dir) })
		v.setStep(v.workspaceHeader(lang.L("No packs yet")), text, examples, refresh, help)
		v.listed = true
		return
	}

	labels := make([]string, len(dirs))
	dirOf := make(map[string]string, len(dirs))
	for i, d := range dirs {
		label := sampler.FormatKitName(filepath.Base(d))
		labels[i] = label
		dirOf[label] = d
	}
	checks := widget.NewCheckGroup(labels, nil)
	checks.SetSelected(labels)
	preview := primary(v.action(lang.L("Preview"), func() {
		var chosen []string
		for _, label := range checks.Selected {
			chosen = append(chosen, dirOf[label])
		}
		v.scan(chosen)
	}))
	checks.OnChanged = func(selected []string) {
		if len(selected) == 0 || v.busy {
			preview.Disable()
		} else {
			preview.Enable()
		}
	}
	refresh := v.action(lang.L("Refresh"), func() { v.open(v.ws.Dir) })
	content := container.NewBorder(paragraph(lang.L("Choose the packs to make expansions of.")), nil, nil, nil, container.NewVScroll(checks))
	v.setStep(v.workspaceHeader(lang.L("Packs")), content, preview, refresh, help)
	v.listed = true
}

// createExamples makes example packs in the workspace, then shows them.
func (v *view) createExamples() {
	ws := v.ws
	v.setBusy(true)
	run(func() {
		err := ws.CreateExamples()
		do(func() {
			v.setBusy(false)
			if err != nil {
				v.progress.report(lang.L("Couldn't make the example packs: {{.Error}}", map[string]any{"Error": err.Error()}), widget.DangerImportance)
			}
			v.open(ws.Dir)
		})
	})
}

// scan reads the packs in dirs, then previews the expansions they make.
func (v *view) scan(dirs []string) {
	ws := v.ws
	v.setBusy(true)
	v.progress.start(lang.L("Reading samples…"))
	run(func() {
		scan := ws.Scan(dirs, func(done, total int) {
			do(func() { v.progress.set(done, total) })
		})
		do(func() {
			v.setBusy(false)
			v.progress.finish()
			if len(scan.Packs) == 0 {
				v.progress.report(lang.L("There are no kits in the packs chosen: no folders with WAV files."), widget.DangerImportance)
				return
			}
			v.showPreview(scan.Packs, renderPreview(ws, scan))
		})
	})
}

// showPreview shows preview, the pads of each kit of packs, with a button
// that makes their expansions.
func (v *view) showPreview(packs []kit.Pack, preview fyne.CanvasObject) {
	back := v.action(lang.L("Back"), func() { v.open(v.ws.Dir) })
	generate := primary(v.action(lang.L("Make expansions"), func() { v.generate(packs) }))
	v.setStep(v.workspaceHeader(lang.L("Preview")), container.NewVScroll(preview), generate, back)
}

// generate makes the expansions of packs, then shows the packs again.
func (v *view) generate(packs []kit.Pack) {
	ws := v.ws
	v.setBusy(true)
	v.progress.start(lang.L("Making expansions…"))
	run(func() {
		kits, samples, size, err := ws.Generate(packs, func(done, total int) {
			do(func() { v.progress.set(done, total) })
		})
		do(func() {
			v.setBusy(false)
			v.progress.finish()
			if err != nil {
				v.progress.report(lang.L("Couldn't make the expansions: {{.Error}}", map[string]any{"Error": err.Error()}), widget.DangerImportance)
				return
			}
			v.progress.report(lang.L("Made {{.Kits}} kits with {{.Samples}} samples, {{.Size}}, in the workspace's Output folder.",
				map[string]any{"Kits": kits, "Samples": samples, "Size": sampler.FormatSize(size)}), widget.SuccessImportance)
			v.open(ws.Dir)
		})
	})
}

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
	"A kit has up to 16 samples. Each goes on a pad by its type (kick, snare, hi-hat and so on), read from its name. The rest fill the pads left empty, and samples past the 16th are left out. The workspace's config.yaml sets the types, the words in names that tell them apart, and the pads each goes on.\n\n" +
	"Each expansion has a program of each kit, and of each group's kits a Multikit program, a kit per bank, with an audio preview of each program. An image in a pack's folder (PNG, JPEG or BMP) becomes the expansion's cover.\n\n" +
	"Programs are made from the workspace's kit.xpm. To keep your own pad colours and settings, export a drum program from your MPC and put it there under that name.\n\n" +
	"To use the expansions, copy their folders from Output to the Expansions folder on your MPC's internal storage or a drive plugged into it."
