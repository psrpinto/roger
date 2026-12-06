package expmkr

import (
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/lang"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"

	"github.com/psrpinto/roger-companion/internal/ui/popup"
)

var (
	// showDelay is how long work goes on before its progress shows, so
	// quick work doesn't flash it. Tests replace it.
	showDelay = time.Second
	// minShown is how long progress shows at least, so work that ends just
	// after it shows doesn't flash it either. Tests replace it.
	minShown = time.Second
)

// cardWidth is the widest the progress card gets.
const cardWidth = 360

// progress shows, on a card in the bottom trailing corner of the view, the
// work under way once it has gone on for showDelay, and the last result. It's
// only used on the UI goroutine.
type progress struct {
	// view holds the card, in its bottom trailing corner.
	view *fyne.Container
	card *popup.Card
	// busy is set while work goes on, and round counts the pieces of work.
	busy  bool
	round int
	// shown is set while the work under way shows, since shownAt.
	shown   bool
	shownAt time.Time

	running       *fyne.Container
	title, detail *widget.Label
	bar           *widget.ProgressBar
	result        *fyne.Container
	message       *widget.Label
}

func newProgress() *progress {
	p := &progress{
		title:   widget.NewLabel(""),
		detail:  widget.NewLabel(""),
		bar:     widget.NewProgressBar(),
		message: widget.NewLabel(""),
	}
	p.title.Truncation = fyne.TextTruncateEllipsis
	p.message.Wrapping = fyne.TextWrapWord
	// Labels inset their text by the inner padding, so the bar is inset as
	// much from the card's edges, as in the Browser's copies.
	inner := theme.InnerPadding()
	bar := container.New(layout.NewCustomPaddedLayout(0, 0, inner, inner), p.bar)
	p.running = container.NewVBox(p.title, bar, p.detail)
	dismiss := widget.NewButtonWithIcon("", theme.CancelIcon(), p.dismiss)
	dismiss.Importance = widget.LowImportance
	// The × stays level with the message's first line.
	dismissInset := container.New(layout.NewCustomPaddedLayout(0, 0, 0, inner), dismiss)
	p.result = container.NewBorder(nil, nil, nil, container.NewVBox(dismissInset), p.message)
	p.running.Hide()
	p.result.Hide()
	p.card = popup.NewCard(container.NewVBox(p.result, p.running))
	p.card.Hide()
	p.view = container.New(popup.Corner{Width: cardWidth}, p.card)
	return p
}

// start starts showing work called title, once it has gone on for
// showDelay. It hides the last result.
func (p *progress) start(title string) {
	p.busy = true
	p.round++
	round := p.round
	p.title.SetText(title)
	p.bar.SetValue(0)
	p.detail.SetText("")
	p.result.Hide()
	after(showDelay, func() {
		if p.busy && p.round == round && !p.shown {
			p.shown = true
			p.shownAt = time.Now()
			p.render()
		}
	})
	p.render()
}

// set shows that done of total kits are done.
func (p *progress) set(done, total int) {
	if total > 0 {
		p.bar.SetValue(float64(done) / float64(total))
	}
	p.detail.SetText(lang.L("{{.Done}} of {{.Total}} kits", map[string]any{"Done": done, "Total": total}))
}

// finish ends the work under way. Its progress stops showing once it has
// shown for minShown, unless more work has started by then.
func (p *progress) finish() {
	p.busy = false
	if !p.shown {
		return
	}
	round := p.round
	after(minShown-time.Since(p.shownAt), func() {
		if !p.busy && p.round == round {
			p.shown = false
			p.render()
		}
	})
}

// report shows message, a result, at once, in importance's colour, until
// it's dismissed or other work starts.
func (p *progress) report(message string, importance widget.Importance) {
	p.message.Importance = importance
	p.message.SetText(message)
	p.result.Show()
	p.render()
}

// dismiss hides the last result.
func (p *progress) dismiss() {
	p.result.Hide()
	p.message.SetText("")
	p.render()
}

// render shows the card while work shows or a result does.
func (p *progress) render() {
	if p.shown {
		p.running.Show()
	} else {
		p.running.Hide()
	}
	if p.shown || p.result.Visible() {
		p.card.Show()
	} else {
		p.card.Hide()
	}
	// The card's height changes with what it shows.
	p.view.Refresh()
}

// after runs f on the UI goroutine once d has passed.
func after(d time.Duration, f func()) {
	time.AfterFunc(d, func() { do(f) })
}
