package expmkr

import (
	"path/filepath"
	"slices"
	"strings"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/lang"
	"fyne.io/fyne/v2/widget"

	"github.com/psrpinto/roger/internal/files"
	"github.com/psrpinto/roger/internal/tools/expmkr/internal/kit"
	"github.com/psrpinto/roger/internal/tools/expmkr/internal/sampler"
	"github.com/psrpinto/roger/internal/tools/expmkr/internal/workspace"
	"github.com/psrpinto/roger/internal/ui/filepane"
)

var (
	// scanDelay is how long the selection stays the same before the panel
	// reads the packs, so moving through them doesn't read each.
	scanDelay = 300 * time.Millisecond
	// wait runs f on the UI goroutine once d has passed. Tests replace it.
	wait = func(d time.Duration, f func()) {
		time.AfterFunc(d, func() { do(f) })
	}
)

// panel previews the expansions the packs selected in Kits make, or the pack
// the pane is in, with a button that makes them. Elsewhere, it says what to
// do. It's only used on the UI goroutine.
type panel struct {
	v    *view
	view fyne.CanvasObject
	// body shows what the panel says, under its title.
	body *fyne.Container
	// packs are the packs previewed or being read, and scans counts the
	// times the panel started reading packs, so only the last one shows.
	packs []string
	scans int
	// make is on the title's row, enabled only while packs are previewed
	// (ready) and no expansions are being made (making).
	ready, making bool
	make          *widget.Button
	reading       *widget.Label
}

func newPanel(v *view) *panel {
	p := &panel{v: v, body: container.NewStack(), reading: widget.NewLabel("")}
	title := widget.NewLabelWithStyle(lang.L("Preview"), fyne.TextAlignLeading, fyne.TextStyle{Bold: true})
	p.make = primary(widget.NewButton(lang.L("Make expansions"), nil))
	p.make.Disable()
	// The button stays when there's nothing to make, disabled, so the row
	// keeps its height, level with the workspace pane's title row.
	top := container.NewVBox(container.NewBorder(nil, nil, nil, p.make, title), widget.NewSeparator())
	p.view = container.NewBorder(top, nil, nil, nil, p.body)
	return p
}

// invalidate makes the next update read the packs again, even if they're
// those previewed.
func (p *panel) invalidate() {
	p.packs = nil
}

// update shows what fits the folder pane shows and its selection: in Kits,
// the packs selected, or how to choose some, or add some; in a pack, that
// pack; elsewhere, how to choose packs.
func (p *panel) update(pane *filepane.Pane) {
	dir, ws := pane.Dir(), p.v.ws
	if dir == "" {
		return
	}
	var packs []string
	switch {
	case dir == ws.Kits:
		for _, e := range pane.Selected() {
			if e.Dir() {
				packs = append(packs, filepath.Join(dir, e.Name))
			}
		}
		if len(packs) == 0 {
			p.stop()
			if slices.ContainsFunc(pane.Entries(), files.Entry.Dir) {
				p.say(lang.L("Select the packs to make expansions of."))
			} else {
				p.showNoPacks()
			}
			return
		}
	case ws.PackOf(dir) != "":
		packs = []string{ws.PackOf(dir)}
	default:
		p.stop()
		open := widget.NewButton(lang.L("Open Kits"), func() { pane.Load(ws.Kits) })
		p.say(lang.L("Select packs in the Kits folder to preview the expansions they make."), open)
		return
	}
	if slices.Equal(packs, p.packs) {
		return
	}
	p.packs = packs
	p.scan()
}

// stop stops showing the packs previewed, or reading them.
func (p *panel) stop() {
	p.packs = nil
	p.scans++
}

// say shows text, and buttons under it.
func (p *panel) say(text string, buttons ...fyne.CanvasObject) {
	objects := []fyne.CanvasObject{paragraph(text)}
	if len(buttons) > 0 {
		objects = append(objects, container.NewHBox(buttons...))
	}
	p.show(container.NewVBox(objects...))
}

// show shows content in the panel, under its title. Until showPreview says
// otherwise, there's nothing to make.
func (p *panel) show(content fyne.CanvasObject) {
	p.ready = false
	p.updateMake()
	p.body.Objects = []fyne.CanvasObject{content}
	p.body.Refresh()
}

// showNoPacks says there are no packs, how to add some, and offers to make
// example packs.
func (p *panel) showNoPacks() {
	examples := primary(widget.NewButton(lang.L("Make example packs"), p.createExamples))
	p.say(lang.L("There are no packs in the workspace yet. Put your drum sample packs in its Kits folder, one folder each, or drop their folders on the window. Or make example packs to see how they're laid out."), examples)
}

// createExamples makes example packs in the workspace, then lists them.
func (p *panel) createExamples() {
	v, ws := p.v, p.v.ws
	run(func() {
		err := ws.CreateExamples()
		do(func() {
			if err != nil {
				v.source.ReportError(lang.L("Couldn't make the example packs: {{.Error}}", map[string]any{"Error": err.Error()}))
			}
			if v.ws == ws {
				v.pane.Reload()
			}
		})
	})
}

// scan reads the packs once the selection has stayed the same for
// scanDelay, then previews them.
func (p *panel) scan() {
	p.scans++
	n, packs, ws := p.scans, p.packs, p.v.ws
	p.reading.SetText(lang.L("Reading samples…"))
	activity := widget.NewActivity()
	activity.Start()
	p.show(container.NewVBox(container.NewHBox(activity, p.reading)))
	wait(scanDelay, func() {
		if n != p.scans {
			return
		}
		run(func() {
			scan := ws.Scan(packs, func(done, total int) {
				do(func() {
					if n == p.scans {
						p.reading.SetText(lang.L("Reading samples: {{.Done}} of {{.Total}} kits", map[string]any{"Done": done, "Total": total}))
					}
				})
			})
			do(func() {
				activity.Stop()
				if n == p.scans {
					p.showPreview(scan)
				}
			})
		})
	})
}

// showPreview shows the pads of each kit scan found, with the button that
// makes their expansions. What the colours mean stays above the pads as
// they scroll.
func (p *panel) showPreview(scan workspace.Scan) {
	if len(scan.Packs) == 0 {
		p.say(lang.L("There are no kits in these packs: no folders with WAV files."))
		return
	}
	title := scan.Packs[0].Name
	if len(scan.Packs) > 1 {
		title = lang.L("{{.Count}} packs", map[string]any{"Count": len(scan.Packs)})
	}
	name := widget.NewLabelWithStyle(title, fyne.TextAlignLeading, fyne.TextStyle{Bold: true})
	name.Truncation = fyne.TextTruncateEllipsis
	top := container.NewVBox(name, renderLegend())
	p.show(container.NewBorder(top, nil, nil, nil, container.NewVScroll(renderPreview(p.v.ws, scan))))
	p.make.OnTapped = func() { p.makeExpansions(scan.Packs) }
	p.ready = true
	p.updateMake()
}

// setMaking disables the make button while making is set.
func (p *panel) setMaking(making bool) {
	changed := p.making != making
	p.making = making
	p.updateMake()
	if changed {
		p.v.changed()
	}
}

// updateMake enables the make button while packs are previewed and no
// expansions are being made.
func (p *panel) updateMake() {
	if p.ready && !p.making {
		p.make.Enable()
	} else {
		p.make.Disable()
	}
}

// makeExpansions makes the expansions of packs, as a task in the app's
// activity, then lists them if the pane shows where they are.
func (p *panel) makeExpansions(packs []kit.Pack) {
	v, ws := p.v, p.v.ws
	p.setMaking(true)
	task := v.source.Start(lang.L("Making expansions"), nil)
	run(func() {
		kits, samples, size, err := ws.Generate(packs, func(done, total int) {
			do(func() {
				if total > 0 {
					task.Set(float64(done)/float64(total), lang.L("{{.Done}} of {{.Total}} kits", map[string]any{"Done": done, "Total": total}))
				}
			})
		})
		do(func() {
			p.setMaking(false)
			if err != nil {
				task.Fail(lang.L("Couldn't make the expansions: {{.Error}}", map[string]any{"Error": err.Error()}))
				return
			}
			task.Done(lang.L("Made {{.Kits}} kits with {{.Samples}} samples, {{.Size}}, in the workspace's Output folder.",
				map[string]any{"Kits": kits, "Samples": samples, "Size": sampler.FormatSize(size)}))
			if v.ws != ws {
				return
			}
			if dir := v.pane.Dir(); dir == ws.Dir || dir == ws.Output || strings.HasPrefix(dir, ws.Output+string(filepath.Separator)) {
				v.pane.Reload()
			}
		})
	})
}
