package expmkr

import (
	"fmt"
	"image/color"
	"slices"
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/lang"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"

	"github.com/psrpinto/roger-companion/internal/tools/expmkr/internal/kit"
	"github.com/psrpinto/roger-companion/internal/tools/expmkr/internal/workspace"
	"github.com/psrpinto/roger-companion/internal/tools/expmkr/internal/xpm"
)

// The preview's colours: a sample on a pad of its type, one that filled a
// pad left empty, and an empty pad or a long sample. They're the theme's, so
// they follow its appearance.
const (
	colorMatched = theme.ColorNameSuccess
	colorFilled  = theme.ColorNameWarning
	colorEmpty   = theme.ColorNameError
)

// padWidth and padHeight are a pad's size in the preview, and padChars the
// most characters of a name it shows. Four pads fit across the panel next to
// the workspace's files.
const (
	padWidth, padHeight = 104, 84
	padChars            = 13
)

// renderPreview returns the preview of what scan found in ws: each pack's
// kits, as pads, then the warnings.
func renderPreview(ws *workspace.Workspace, scan workspace.Scan) fyne.CanvasObject {
	padColors := ws.Templates.PadColors()
	var items []fyne.CanvasObject
	for _, p := range scan.Packs {
		items = append(items, renderPack(p, padColors, ws.Config.DrumTypes, ws.Config.PadLayout))
	}
	if warnings := renderWarnings(scan); warnings != nil {
		items = append(items, warnings)
	}
	return container.NewVBox(items...)
}

// segment returns text in a rich text, in the theme colour c, at the size
// named size.
func segment(text string, c fyne.ThemeColorName, size fyne.ThemeSizeName, bold bool) *widget.TextSegment {
	return &widget.TextSegment{Text: text, Style: widget.RichTextStyle{
		ColorName: c,
		SizeName:  size,
		TextStyle: fyne.TextStyle{Bold: bold},
	}}
}

// inline returns s, set inline, so the next segment continues its line.
func inline(s *widget.TextSegment) *widget.TextSegment {
	s.Style.Inline = true
	return s
}

// renderPack returns the preview of pack p: its name, then each group's
// kits.
func renderPack(p kit.Pack, padColors [16]color.NRGBA, drumTypes []kit.DrumType, padLayout [16][]string) fyne.CanvasObject {
	items := []fyne.CanvasObject{widget.NewRichText(segment(p.Name, theme.ColorNameForeground, theme.SizeNameSubHeadingText, true))}
	for _, group := range p.Groups {
		if len(p.Groups) > 1 && group.Name != "" {
			items = append(items, widget.NewRichText(segment(group.Name, theme.ColorNamePlaceHolder, theme.SizeNameText, true)))
		}
		for _, k := range group.Kits {
			items = append(items, renderKit(k, padColors, drumTypes, padLayout))
		}
	}
	return container.NewVBox(items...)
}

// renderKit returns kit k as its 16 pads, bottom row first as on the MPC,
// with the list of its samples to their right.
func renderKit(k kit.KitData, padColors [16]color.NRGBA, drumTypes []kit.DrumType, padLayout [16][]string) fyne.CanvasObject {
	title := widget.NewRichText(segment(k.Name, theme.ColorNameForeground, theme.SizeNameText, true))
	grid := container.NewGridWithColumns(4)
	for row := 3; row >= 0; row-- {
		for col := range 4 {
			i := row*4 + col
			grid.Add(renderPad(i, k.Samples[i], padColors[i], drumTypes, padLayout))
		}
	}
	// The samples take the width the pads leave, and the pads keep their
	// size whichever is taller.
	pads := container.NewVBox(container.NewHBox(grid))
	return container.NewVBox(title, container.NewBorder(nil, nil, pads, nil, renderSamples(k.Samples)))
}

// renderPad returns pad i, holding sample s, outlined in the pad's colour
// on the template.
func renderPad(i int, s kit.Sample, padColor color.NRGBA, drumTypes []kit.DrumType, padLayout [16][]string) fyne.CanvasObject {
	filename, fileColor := s.Filename, fyne.ThemeColorName(colorFilled)
	switch {
	case filename == "":
		filename, fileColor = lang.L("(empty)"), colorEmpty
	case slices.Contains(padLayout[i], string(kit.DetectSampleKind(s.Filename, drumTypes))):
		fileColor = colorMatched
	}
	caption := theme.SizeNameCaptionText
	text := widget.NewRichText(
		segment(truncate(fmt.Sprintf("%d %s", i+1, s.DrumKind), padChars), theme.ColorNameForeground, caption, true),
		segment(truncate(filename, padChars), fileColor, caption, false),
		segment(truncate(s.CleanName, padChars), theme.ColorNameForeground, caption, false),
		segment(truncate(s.OutputName, padChars), theme.ColorNamePlaceHolder, caption, false),
	)
	return newPad(padColor, text)
}

// pad is a pad in the preview: its content on a card, outlined in its
// colour.
type pad struct {
	widget.BaseWidget
	color   color.NRGBA
	content fyne.CanvasObject
}

func newPad(c color.NRGBA, content fyne.CanvasObject) *pad {
	p := &pad{color: c, content: content}
	p.ExtendBaseWidget(p)
	return p
}

func (p *pad) CreateRenderer() fyne.WidgetRenderer {
	background := canvas.NewRectangle(nil)
	background.StrokeColor = p.color
	background.StrokeWidth = 2
	background.SetMinSize(fyne.NewSize(padWidth, padHeight))
	r := &padRenderer{WidgetRenderer: widget.NewSimpleRenderer(container.NewStack(background, p.content)), pad: p, background: background}
	r.applyTheme()
	return r
}

// padRenderer lays the pad out as a simple renderer does, and applies the
// theme's colours to its background on each refresh.
type padRenderer struct {
	fyne.WidgetRenderer
	pad        *pad
	background *canvas.Rectangle
}

func (r *padRenderer) Refresh() {
	r.applyTheme()
	r.WidgetRenderer.Refresh()
}

func (r *padRenderer) applyTheme() {
	th := r.pad.Theme()
	v := fyne.CurrentApp().Settings().ThemeVariant()
	r.background.FillColor = th.Color(theme.ColorNameInputBackground, v)
	r.background.CornerRadius = th.Size(theme.SizeNameSelectionRadius)
	r.background.Refresh()
}

// renderSamples returns the list of a kit's samples, with their lengths:
// long ones are in the colours of a pad filled or empty.
func renderSamples(samples [16]kit.Sample) fyne.CanvasObject {
	var lines []widget.RichTextSegment
	for i, s := range samples {
		var text string
		c := fyne.ThemeColorName(theme.ColorNameForeground)
		switch {
		case s.Filename == "":
			text, c = fmt.Sprintf("%2d  %s", i+1, lang.L("(empty)")), colorEmpty
		case s.SampleRate > 0:
			ms := s.FrameCount * 1000 / s.SampleRate
			text = fmt.Sprintf("%2d  %s  %dms", i+1, s.CleanName, ms)
			if ms >= 2000 {
				c = colorEmpty
			} else if ms >= 1000 {
				c = colorFilled
			}
		default:
			text = fmt.Sprintf("%2d  %s", i+1, s.CleanName)
		}
		lines = append(lines, segment(text, c, theme.SizeNameCaptionText, false))
	}
	text := widget.NewRichText(lines...)
	// Long names are cut, so they don't widen the panel.
	text.Truncation = fyne.TextTruncateEllipsis
	return text
}

// renderWarnings returns what may be wrong with what scan found, or nil.
func renderWarnings(scan workspace.Scan) fyne.CanvasObject {
	var lines []widget.RichTextSegment
	warn := func(text string) {
		lines = append(lines, segment(text, colorFilled, theme.SizeNameText, false))
	}
	for _, p := range scan.EmptyPacks {
		warn(lang.L("{{.Pack}} has no kits: no folders with WAV files.", map[string]any{"Pack": p}))
	}
	for _, k := range scan.WrongSampleCount {
		warn(lang.L("{{.Kit}} has {{.Count}} WAV files, not 16.", map[string]any{"Kit": k.Kit, "Count": k.Count}))
	}
	var missing []string
	for _, p := range scan.Packs {
		if path, _ := xpm.FindImage(p.Dir); path == "" {
			missing = append(missing, p.Name)
		}
	}
	if len(missing) > 0 {
		warn(lang.L("No cover image for {{.Packs}}. Put an image in a pack's folder to use it as the expansion's cover.", map[string]any{"Packs": strings.Join(missing, ", ")}))
	}
	if len(lines) == 0 {
		return nil
	}
	text := widget.NewRichText(lines...)
	text.Wrapping = fyne.TextWrapWord
	return text
}

// renderLegend says what the preview shows, and what its colours mean.
func renderLegend() fyne.CanvasObject {
	dim := theme.ColorNamePlaceHolder
	size := theme.SizeNameText
	text := widget.NewRichText(
		segment(lang.L("Each grid is a kit's 16 pads, next to its samples and their lengths."), dim, size, false),
		inline(segment(lang.L("On the pads, a sample's name is"), dim, size, false)),
		inline(segment(" "+lang.L("green")+" ", colorMatched, size, true)),
		inline(segment(lang.L("on a pad of its type,"), dim, size, false)),
		inline(segment(" "+lang.L("yellow")+" ", colorFilled, size, true)),
		inline(segment(lang.L("on a pad left over, and"), dim, size, false)),
		inline(segment(" "+lang.L("red")+" ", colorEmpty, size, true)),
		segment(lang.L("marks an empty pad."), dim, size, false),
	)
	text.Wrapping = fyne.TextWrapWord
	return container.NewVBox(text, widget.NewSeparator())
}

// truncate returns s, cut to max characters with an ellipsis.
func truncate(s string, max int) string {
	runes := []rune(s)
	if len(runes) <= max {
		return s
	}
	return string(runes[:max-1]) + "…"
}
