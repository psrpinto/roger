// Package activity shows the work the tools do, wherever the user is in the
// app: on cards in the bottom trailing corner of the window, over every view,
// and in a list of this launch's activity that a button in the top bar opens.
package activity

import (
	"slices"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"

	"github.com/psrpinto/roger-companion/internal/ui/popup"
)

var (
	// showDelay is how long a task runs before its card shows, so quick work
	// doesn't flash it. Tests replace it.
	showDelay = time.Second
	// minShown is how long a task's card shows at least, so work that ends
	// just after it shows doesn't flash it either. Tests replace it.
	minShown = time.Second
	// successShown is how long a success shows on its card. A failure shows
	// until it's dismissed. Tests replace it.
	successShown = 5 * time.Second
)

const (
	// cardWidth is the widest the cards get, and the list.
	cardWidth = 360
	// mostCards is how many cards show at most, the newest. The others are
	// in the list.
	mostCards = 3
)

// State is how far a task has got.
type State int

const (
	// Running is a task under way.
	Running State = iota
	// Succeeded is a task done, or a result reported.
	Succeeded
	// Failed is a task that failed, or a problem reported.
	Failed
	// Cancelled is a task the user stopped.
	Cancelled
)

// Center holds this launch's activity, and shows it. It's only used on the UI
// goroutine.
type Center struct {
	// do runs a function on the UI goroutine.
	do func(func())
	// tasks are this launch's tasks, the newest last.
	tasks []*Task
	// cards holds the cards shown, in layer's bottom trailing corner.
	cards  *fyne.Container
	layer  *fyne.Container
	button *Button
	list   *list
}

// New returns an empty center. do runs a function on the UI goroutine, as
// fyne.Do does: tests pass their own.
func New(do func(func())) *Center {
	c := &Center{do: do, cards: container.NewVBox()}
	c.layer = container.New(popup.Corner{Width: cardWidth}, c.cards)
	c.list = newList(c)
	c.button = newButton(c.list.toggle)
	return c
}

// Layer returns the layer of the cards, to stack over the views: they show in
// its bottom trailing corner.
func (c *Center) Layer() fyne.CanvasObject {
	return c.layer
}

// Button returns the button that opens the list of this launch's activity.
// It spins while work goes on, and is marked while a failure is unread.
func (c *Center) Button() fyne.CanvasObject {
	return c.button
}

// Tasks returns this launch's tasks, the newest last, those cleared from the
// list left out.
func (c *Center) Tasks() []*Task {
	return slices.Clone(c.tasks)
}

// TypedKey handles a key that reached the window because nothing in it has
// the focus, and reports whether it did: Esc closes the list while it shows.
func (c *Center) TypedKey(e *fyne.KeyEvent) bool {
	if e.Name == fyne.KeyEscape && c.list.shown() {
		c.list.hide()
		return true
	}
	return false
}

// Source returns where a tool reports its work, named name and drawn in the
// theme colour color on the cards and in the list.
func (c *Center) Source(name string, color fyne.ThemeColorName) *Source {
	return &Source{center: c, name: name, color: color}
}

// add adds t, and shows it.
func (c *Center) add(t *Task) {
	c.tasks = append(c.tasks, t)
	c.list.added(t)
	c.render()
}

// clear removes the tasks that ended from the list.
func (c *Center) clear() {
	var kept []*Task
	for _, t := range c.tasks {
		if t.state == Running {
			kept = append(kept, t)
			continue
		}
		t.onCard, t.unread = false, false
	}
	c.tasks = kept
	c.list.rebuild()
	c.render()
}

// read marks the failures read: the list shows them.
func (c *Center) read() {
	for _, t := range c.tasks {
		t.unread = false
	}
	c.render()
}

// render shows the newest cards, the state of the work on the button, and
// the list again if it shows.
func (c *Center) render() {
	var cards []fyne.CanvasObject
	running, unread := false, false
	for _, t := range c.tasks {
		t.card.update(t)
		t.entry.update(t)
		if t.onCard {
			cards = append(cards, t.card)
		}
		running = running || t.state == Running
		unread = unread || t.unread
	}
	if len(cards) > mostCards {
		cards = cards[len(cards)-mostCards:]
	}
	c.cards.Objects = cards
	c.cards.Refresh()
	// The cards' height changes with what they show.
	c.layer.Refresh()
	c.button.set(running, unread)
	c.list.render()
}

// Source is where a tool reports its work. It's only used on the UI
// goroutine.
type Source struct {
	center *Center
	name   string
	color  fyne.ThemeColorName
}

// Start starts a task called title. Its card shows once it has run for a
// moment. If cancel isn't nil, the card and the list offer Cancel, which
// calls it; the task then still ends with one of its methods.
func (s *Source) Start(title string, cancel func()) *Task {
	t := newTask(s, title, Running)
	t.cancel = cancel
	s.center.add(t)
	s.center.after(showDelay, func() {
		if t.state == Running && !t.onCard {
			t.onCard = true
			t.shownAt = time.Now()
			s.center.render()
		}
	})
	return t
}

// Report reports message, a result of work that wasn't a task, at once.
func (s *Source) Report(message string) {
	t := newTask(s, "", Succeeded)
	t.message = message
	t.onCard = true
	s.center.add(t)
	t.fade()
}

// ReportError reports message, a problem with work that wasn't a task, at
// once, until it's dismissed.
func (s *Source) ReportError(message string) {
	t := newTask(s, "", Failed)
	t.message = message
	t.onCard, t.unread = true, true
	s.center.add(t)
}

// Task is a piece of work a tool reports. It's only used on the UI goroutine.
type Task struct {
	source                 *Source
	title, detail, message string
	// value is how far it has got, from 0 to 1.
	value float64
	state State
	// cancel stops it, or is nil.
	cancel func()
	// at is when it started.
	at time.Time
	// onCard is set while its card shows, since shownAt. unread is set while
	// it failed and the user hasn't seen it in the list or dismissed it.
	onCard  bool
	shownAt time.Time
	unread  bool
	// card shows it in the corner, and entry in the list.
	card, entry *view
}

func newTask(s *Source, title string, state State) *Task {
	t := &Task{source: s, title: title, state: state, at: time.Now()}
	t.card = newView(t, true)
	t.entry = newView(t, false)
	return t
}

// Title returns what the task is called.
func (t *Task) Title() string { return t.title }

// Detail returns what it says about its progress.
func (t *Task) Detail() string { return t.detail }

// Value returns how far it has got, from 0 to 1.
func (t *Task) Value() float64 { return t.value }

// State returns how far it has got.
func (t *Task) State() State { return t.state }

// Message returns what it reported once it ended, if anything.
func (t *Task) Message() string { return t.message }

// Shown says whether its card shows.
func (t *Task) Shown() bool { return t.onCard }

// SetTitle changes what the task is called.
func (t *Task) SetTitle(title string) {
	t.title = title
	t.source.center.render()
}

// Set shows how far the task has got, value, from 0 to 1, and detail, which
// says it in words.
func (t *Task) Set(value float64, detail string) {
	t.value, t.detail = value, detail
	t.source.center.render()
}

// Done ends the task. If message isn't empty, its card says it at once for
// a few seconds; otherwise the card stops showing once it has shown for a
// moment.
func (t *Task) Done(message string) {
	if t.state != Running {
		return
	}
	t.state, t.message = Succeeded, message
	if message == "" {
		t.unshow()
	} else {
		t.onCard = true
		t.fade()
	}
	t.source.center.render()
}

// Fail ends the task with message, a problem, which its card says at once,
// until it's dismissed.
func (t *Task) Fail(message string) {
	if t.state != Running {
		return
	}
	t.state, t.message = Failed, message
	t.onCard, t.unread = true, true
	t.source.center.render()
}

// Cancelled ends the task, stopped by the user. Its card stops showing once
// it has shown for a moment.
func (t *Task) Cancelled() {
	if t.state != Running {
		return
	}
	t.state = Cancelled
	t.unshow()
	t.source.center.render()
}

// Cancel asks the task to stop, as its Cancel button does.
func (t *Task) Cancel() {
	if t.cancel != nil && t.state == Running {
		t.cancel()
	}
}

// dismiss stops showing its card, which says it failed or succeeded.
func (t *Task) dismiss() {
	t.onCard, t.unread = false, false
	t.source.center.render()
}

// unshow stops showing its card once it has shown for minShown.
func (t *Task) unshow() {
	if !t.onCard {
		return
	}
	t.source.center.after(minShown-time.Since(t.shownAt), func() {
		if t.state != Running && t.state != Failed {
			t.onCard = false
			t.source.center.render()
		}
	})
}

// fade stops showing its card, which says it succeeded, after successShown.
func (t *Task) fade() {
	t.source.center.after(successShown, func() {
		if t.state == Succeeded {
			t.onCard = false
			t.source.center.render()
		}
	})
}

// after runs f on the UI goroutine once d has passed.
func (c *Center) after(d time.Duration, f func()) {
	time.AfterFunc(d, func() { c.do(f) })
}
