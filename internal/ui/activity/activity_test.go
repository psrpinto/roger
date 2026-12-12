package activity

import (
	"image/color"
	"testing"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/lang"
	"fyne.io/fyne/v2/test"
	"fyne.io/fyne/v2/theme"
)

// harness shows a center's button and cards in a window, and runs the
// center's timers on the test's goroutine.
type harness struct {
	t  *testing.T
	ui chan func()
	c  *Center
	w  fyne.Window
}

func newHarness(t *testing.T) *harness {
	test.NewTempApp(t)
	h := &harness{t: t, ui: make(chan func(), 64)}
	h.c = New(func(f func()) { h.ui <- f })
	oldDelay, oldMin, oldSuccess := showDelay, minShown, successShown
	showDelay, minShown, successShown = 0, 30*time.Millisecond, 30*time.Millisecond
	t.Cleanup(func() { showDelay, minShown, successShown = oldDelay, oldMin, oldSuccess })
	h.w = test.NewTempWindow(t, container.NewBorder(container.NewHBox(h.c.Button()), nil, nil, nil, h.c.Layer()))
	h.w.Resize(fyne.NewSize(800, 600))
	return h
}

// until runs the timers' updates until cond is true.
func (h *harness) until(cond func() bool) {
	h.t.Helper()
	deadline := time.After(2 * time.Second)
	for !cond() {
		select {
		case f := <-h.ui:
			f()
		case <-deadline:
			h.t.Fatal("timed out")
		}
	}
}

// cards returns the tasks whose cards show, in the corner.
func (h *harness) cards() []*Task {
	var shown []*Task
	for _, o := range h.c.cards.Objects {
		for _, t := range h.c.tasks {
			if t.card == o {
				shown = append(shown, t)
			}
		}
	}
	return shown
}

func TestTaskShowsAfterDelay(t *testing.T) {
	h := newHarness(t)
	showDelay = time.Hour
	src := h.c.Source("Browser", theme.ColorNameForeground)
	quick := src.Start("Copying", nil)
	quick.Done("")
	if quick.Shown() || len(h.cards()) != 0 {
		t.Error("a quick task showed")
	}
	if quick.State() != Succeeded || len(h.c.Tasks()) != 1 {
		t.Errorf("state %v, %d tasks; want it done, listed", quick.State(), len(h.c.Tasks()))
	}
}

func TestTaskShowsAtLeastMinShown(t *testing.T) {
	h := newHarness(t)
	src := h.c.Source("Browser", theme.ColorNameForeground)
	task := src.Start("Copying Kick.wav", nil)
	h.until(task.Shown)
	if !h.c.button.running {
		t.Error("the button doesn't spin while a task runs")
	}
	task.Set(0.5, "1 of 2 files")
	if task.card.bar.Value != 0.5 || task.card.detail.Text != "1 of 2 files" || task.entry.detail.Text != "1 of 2 files" {
		t.Error("the card and the entry don't show the progress")
	}
	if !task.card.cancelInset.Hidden {
		t.Error("Cancel shows for a task that can't be cancelled")
	}
	ended := time.Now()
	task.Done("")
	if !task.Shown() {
		t.Error("the card hid before minShown")
	}
	h.until(func() bool { return !task.Shown() })
	if time.Since(ended) < minShown/2 {
		t.Error("the card hid too soon")
	}
	if h.c.button.running {
		t.Error("the button still spins")
	}
}

func TestSuccessFades(t *testing.T) {
	h := newHarness(t)
	src := h.c.Source("Expansion maker", theme.ColorNameForeground)
	task := src.Start("Making expansions", nil)
	task.Done("Made 6 kits.")
	if !task.Shown() || task.card.message.Text != "Made 6 kits." {
		t.Fatalf("the success doesn't show at once: shown %v, %q", task.Shown(), task.card.message.Text)
	}
	h.until(func() bool { return !task.Shown() })
	if h.c.button.unread {
		t.Error("a success marks the button")
	}
}

func TestFailureStaysUntilDismissed(t *testing.T) {
	h := newHarness(t)
	src := h.c.Source("Browser", theme.ColorNameForeground)
	task := src.Start("Copying Kick.wav", nil)
	task.Fail("Couldn't copy Kick.wav.")
	if !task.Shown() || !h.c.button.unread || h.c.button.dot.FillColor == color.Transparent {
		t.Fatal("a failure doesn't show, or doesn't mark the button")
	}
	// Past every timer, it still shows.
	time.Sleep(3 * minShown)
	for len(h.ui) > 0 {
		(<-h.ui)()
	}
	if !task.Shown() {
		t.Fatal("the failure hid by itself")
	}
	test.Tap(task.card.dismiss)
	if task.Shown() || h.c.button.unread {
		t.Error("dismissing the failure leaves it shown, or the button marked")
	}
	if task.State() != Failed || len(h.c.Tasks()) != 1 {
		t.Error("the failure isn't in the list once dismissed")
	}
}

func TestReports(t *testing.T) {
	h := newHarness(t)
	src := h.c.Source("Expansion maker", theme.ColorNameForeground)
	src.ReportError("Couldn't make the example packs.")
	src.Report("Made the example packs.")
	tasks := h.c.Tasks()
	if len(tasks) != 2 || tasks[0].State() != Failed || tasks[1].State() != Succeeded {
		t.Fatalf("tasks %v, want a failure then a success", tasks)
	}
	if got := h.cards(); len(got) != 2 || !tasks[0].card.title.Hidden {
		t.Error("the reports don't both show on cards, without a title")
	}
	h.until(func() bool { return !tasks[1].Shown() })
	if !tasks[0].Shown() {
		t.Error("the failure hid with the success")
	}
}

func TestMostCards(t *testing.T) {
	h := newHarness(t)
	src := h.c.Source("Browser", theme.ColorNameForeground)
	for range mostCards + 2 {
		src.ReportError("Couldn't copy.")
	}
	tasks := h.c.Tasks()
	if got := h.cards(); len(got) != mostCards || got[0] != tasks[2] {
		t.Errorf("%d cards, want the newest %d", len(got), mostCards)
	}
}

func TestCancel(t *testing.T) {
	h := newHarness(t)
	src := h.c.Source("Browser", theme.ColorNameForeground)
	var task *Task
	task = src.Start("Copying", func() { task.Cancelled() })
	if task.card.cancelInset.Hidden {
		t.Fatal("no Cancel for a task that can be cancelled")
	}
	test.Tap(task.card.cancel)
	if task.State() != Cancelled || task.entry.message.Text != lang.L("Cancelled") {
		t.Errorf("state %v, entry %q; want it cancelled", task.State(), task.entry.message.Text)
	}
	// It ended, so Cancel and the methods that end it do nothing more.
	task.Fail("late")
	if task.State() != Cancelled {
		t.Error("a task that ended failed")
	}
}

func TestList(t *testing.T) {
	h := newHarness(t)
	src := h.c.Source("Browser", theme.ColorNameForeground)
	if !h.c.list.clear.Disabled() || h.c.list.empty.Hidden {
		t.Error("an empty list doesn't say so, or offers Clear")
	}
	running := src.Start("Copying Song.wav", nil)
	src.ReportError("Couldn't copy Kick.wav.")

	test.Tap(h.c.list.center.button.button)
	if !h.c.list.shown() {
		t.Fatal("the button doesn't open the list")
	}
	if h.c.button.unread {
		t.Error("the button stays marked once the list shows the failure")
	}
	entries := h.c.list.entries.Objects
	if len(entries) != 3 || entries[0] != h.c.tasks[1].entry || entries[2] != running.entry {
		t.Error("the list isn't the tasks, newest first, with a separator between")
	}
	if !h.c.list.empty.Hidden || h.c.list.clear.Disabled() {
		t.Error("the list says it's empty, or Clear is disabled with a task ended")
	}
	if pos, size := h.c.list.popUp.Position(), h.c.list.popUp.Size(); pos.Y < h.c.button.Size().Height || size.Width != cardWidth {
		t.Errorf("the list, at %v sized %v, isn't under the button", pos, size)
	}

	// Esc closes it.
	if !h.c.TypedKey(&fyne.KeyEvent{Name: fyne.KeyEscape}) || h.c.list.shown() {
		t.Error("Esc doesn't close the list")
	}
	if h.c.TypedKey(&fyne.KeyEvent{Name: fyne.KeyEscape}) {
		t.Error("Esc is taken while the list doesn't show")
	}

	// Clear keeps the tasks under way.
	h.c.clear()
	if tasks := h.c.Tasks(); len(tasks) != 1 || tasks[0] != running || len(h.c.list.entries.Objects) != 1 {
		t.Errorf("%d tasks after Clear, want the one under way", len(tasks))
	}
}

func TestEndedTaskShowsItsResult(t *testing.T) {
	h := newHarness(t)
	src := h.c.Source("Expansion maker", theme.ColorNameForeground)
	made := src.Start("Making expansions", nil)
	copied := src.Start("Copying Song.wav", nil)
	stopped := src.Start("Copying Kick.wav", nil)
	made.Done("Made 4 kits.")
	copied.Done("")
	stopped.Cancelled()
	for _, tc := range []struct {
		task  *Task
		title bool
	}{{made, false}, {copied, true}, {stopped, true}} {
		v := newView(tc.task, false)
		v.update(tc.task)
		if shown := !v.title.Hidden; shown != tc.title {
			t.Errorf("%q, ended with %q: title shown %v, want %v", tc.task.Title(), v.message.Text, shown, tc.title)
		}
	}
}
