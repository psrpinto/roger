package browser

import (
	"context"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/lang"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"

	"github.com/psrpinto/roger-companion/internal/files"
	"github.com/psrpinto/roger-companion/internal/ui/popup"
)

var (
	// showDelay is how long the queue copies before it shows, so a quick
	// copy doesn't flash it. Tests replace it.
	showDelay = time.Second
	// minShown is how long the copies show at least, so a copy that ends
	// just after they show doesn't flash them either. Tests replace it.
	minShown = time.Second
)

// cardWidth is the widest the queue's card gets.
const cardWidth = 360

// job is a copy waiting or under way, of one or more items.
type job struct {
	from  *pane
	paths []string
	to    *pane
	dir   string
}

// what says what the job copies: the item's name, or how many items.
func (j job) what() string {
	if len(j.paths) == 1 {
		return j.from.fs.Base(j.paths[0])
	}
	return lang.L("{{.Count}} items", map[string]any{"Count": len(j.paths)})
}

// queue copies one thing at a time. Once it has been copying for showDelay,
// or a copy failed, it shows on a card in the corner of the view it's in:
// the copy under way, the copies waiting and the last problem. It's only
// used on the UI goroutine.
type queue struct {
	// view holds the card, in its bottom trailing corner.
	view    *fyne.Container
	card    *popup.Card
	waiting []job
	// cancel stops the copy under way, or is nil.
	cancel context.CancelFunc
	// busy is set from the first copy started until no more are waiting, and
	// round counts those stretches.
	busy  bool
	round int
	// shown is set while the copies under way show, since shownAt.
	shown   bool
	shownAt time.Time

	running       *fyne.Container
	title, detail *widget.Label
	// sizes says how much the copy under way has copied.
	sizes   string
	bar     *widget.ProgressBar
	failed  *fyne.Container
	problem *widget.Label
}

func newQueue() *queue {
	q := &queue{
		title:   widget.NewLabel(""),
		detail:  widget.NewLabel(""),
		bar:     widget.NewProgressBar(),
		problem: widget.NewLabel(""),
	}
	q.title.Truncation = fyne.TextTruncateEllipsis
	q.detail.Truncation = fyne.TextTruncateEllipsis
	q.problem.Wrapping = fyne.TextWrapWord
	q.problem.Importance = widget.DangerImportance
	// Labels inset their text by the inner padding, so the bar and the
	// buttons' backgrounds are inset as much from the card's edges: every
	// edge in the card is the same distance from the card's. The bar has it
	// below it too, so Cancel is as far from it as the title's text is.
	cancel := widget.NewButton(lang.L("Cancel"), q.stop)
	cancel.Importance = widget.LowImportance
	inner := theme.InnerPadding()
	bar := container.New(layout.NewCustomPaddedLayout(0, inner, inner, inner), q.bar)
	cancelInset := container.New(layout.NewCustomPaddedLayout(0, inner, 0, inner), cancel)
	q.running = container.NewVBox(q.title, bar, container.NewBorder(nil, nil, nil, cancelInset, q.detail))
	dismiss := widget.NewButtonWithIcon("", theme.CancelIcon(), q.dismiss)
	dismiss.Importance = widget.LowImportance
	// The × stays level with the problem's first line.
	dismissInset := container.New(layout.NewCustomPaddedLayout(0, 0, 0, inner), dismiss)
	q.failed = container.NewBorder(nil, nil, nil, container.NewVBox(dismissInset), q.problem)
	q.running.Hide()
	q.failed.Hide()
	q.card = popup.NewCard(container.NewVBox(q.failed, q.running))
	q.card.Hide()
	q.view = container.New(popup.Corner{Width: cardWidth}, q.card)
	return q
}

// add copies j once the copies before it are done.
func (q *queue) add(j job) {
	q.waiting = append(q.waiting, j)
	if q.cancel == nil {
		q.next()
	} else {
		q.showDetail()
	}
}

// next starts the next copy waiting, if there's one.
func (q *queue) next() {
	if len(q.waiting) == 0 {
		q.busy = false
		q.unshow()
		return
	}
	if !q.busy {
		q.busy = true
		q.round++
		round := q.round
		after(showDelay, func() {
			if q.busy && q.round == round && !q.shown {
				q.shown = true
				q.shownAt = time.Now()
				q.render()
			}
		})
	}
	j := q.waiting[0]
	q.waiting = q.waiting[1:]
	ctx, cancel := context.WithCancel(context.Background())
	q.cancel = cancel
	q.title.SetText(lang.L("Copying {{.Name}} to {{.Place}}", map[string]any{"Name": j.what(), "Place": j.to.place}))
	q.bar.SetValue(0)
	q.sizes = lang.L("Counting files…")
	q.showDetail()
	go func() {
		err := files.Copy(ctx, j.from.fs, j.paths, j.to.fs, j.dir, func(p files.Progress) {
			do(func() { q.progress(p) })
		})
		do(func() { q.done(j, err) })
	}()
}

// progress shows how far the copy under way has got.
func (q *queue) progress(p files.Progress) {
	if p.Counting {
		q.sizes = lang.L("Counting files: {{.Count}} so far", map[string]any{"Count": p.Files})
		q.showDetail()
		return
	}
	switch {
	case p.Bytes > 0:
		q.bar.SetValue(float64(p.BytesDone) / float64(p.Bytes))
	case p.Files > 0:
		q.bar.SetValue(float64(p.FilesDone) / float64(p.Files))
	}
	sizes := lang.L("{{.Done}} of {{.Total}}", map[string]any{"Done": formatSize(p.BytesDone), "Total": formatSize(p.Bytes)})
	if p.Files > 1 {
		sizes = lang.L("{{.Done}} of {{.Total}} files, {{.Sizes}}", map[string]any{"Done": p.FilesDone, "Total": p.Files, "Sizes": sizes})
	}
	q.sizes = sizes
	q.showDetail()
}

// showDetail says how much the copy under way has copied, and how many
// copies are waiting.
func (q *queue) showDetail() {
	text := q.sizes
	if n := len(q.waiting); n > 0 {
		more := lang.L("{{.Count}} more waiting", map[string]any{"Count": n})
		if text == "" {
			text = more
		} else {
			text += " · " + more
		}
	}
	q.detail.SetText(text)
}

// done ends job j, which ended with err, and starts the next.
func (q *queue) done(j job, err error) {
	q.cancel()
	q.cancel = nil
	switch {
	case err == nil:
	case files.ProblemOf(err) == files.Cancelled:
	default:
		q.problem.SetText(describe(lang.L("Couldn't copy {{.Name}} to {{.Place}}.", map[string]any{"Name": j.what(), "Place": j.to.place}), err))
		q.failed.Show()
	}
	// Even a failed copy may have copied something.
	if j.to.dir == j.dir {
		names := make([]string, len(j.paths))
		for i, path := range j.paths {
			names[i] = j.from.fs.Base(path)
		}
		j.to.load(j.dir, names...)
	}
	q.next()
	q.render()
}

// unshow stops showing the copies once they have shown for minShown, unless
// more have started by then.
func (q *queue) unshow() {
	if !q.shown {
		return
	}
	after(minShown-time.Since(q.shownAt), func() {
		if !q.busy {
			q.shown = false
			q.render()
		}
	})
}

// render shows the card while the copies show or a copy failed, with the
// copy under way while they show, and the problem while one failed.
func (q *queue) render() {
	if q.shown {
		q.running.Show()
	} else {
		q.running.Hide()
	}
	if q.shown || q.failed.Visible() {
		q.card.Show()
	} else {
		q.card.Hide()
	}
	// The card's height changes with what it shows.
	q.view.Refresh()
}

// dismiss hides the last problem.
func (q *queue) dismiss() {
	q.failed.Hide()
	q.problem.SetText("")
	q.render()
}

// stop cancels the copy under way and those waiting.
func (q *queue) stop() {
	q.waiting = nil
	if q.cancel != nil {
		q.cancel()
	}
}

// after runs f on the UI goroutine once d has passed.
func after(d time.Duration, f func()) {
	time.AfterFunc(d, func() { do(f) })
}
