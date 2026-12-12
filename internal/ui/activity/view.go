package activity

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/lang"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"

	"github.com/psrpinto/roger/internal/ui/popup"
)

// view shows a task: on a card in the corner, or as an entry in the list.
// The tool it's from, in its colour, then what it's called, then its
// progress with Cancel while it runs, or what it reported once it ended.
type view struct {
	widget.BaseWidget
	content fyne.CanvasObject
	// source names the tool, and when, in the list, the task started.
	source                         *widget.RichText
	sourceText, when               *widget.TextSegment
	title, detail, message         *widget.Label
	bar                            *widget.ProgressBar
	cancel, dismiss                *widget.Button
	running, cancelInset, finished *fyne.Container
	// box holds what the view shows, laid out again on each update.
	box *fyne.Container
}

// newView returns a view of t: a card if card is set, a list entry
// otherwise.
func newView(t *Task, card bool) *view {
	v := &view{
		sourceText: &widget.TextSegment{Style: widget.RichTextStyle{SizeName: theme.SizeNameCaptionText, TextStyle: fyne.TextStyle{Bold: true}, Inline: true}},
		when:       &widget.TextSegment{Style: widget.RichTextStyle{SizeName: theme.SizeNameCaptionText, ColorName: theme.ColorNamePlaceHolder}},
		title:      widget.NewLabel(""),
		detail:     widget.NewLabel(""),
		message:    widget.NewLabel(""),
		bar:        widget.NewProgressBar(),
	}
	v.source = widget.NewRichText(v.sourceText, v.when)
	v.title.Truncation = fyne.TextTruncateEllipsis
	v.detail.Truncation = fyne.TextTruncateEllipsis
	v.message.Wrapping = fyne.TextWrapWord
	v.cancel = widget.NewButton(lang.L("Cancel"), t.Cancel)
	v.cancel.Importance = widget.LowImportance
	// Labels inset their text by the inner padding, so the bar and the
	// buttons' backgrounds are inset as much from the card's edges: every
	// edge in the card is the same distance from the card's.
	inner := theme.InnerPadding()
	bar := container.New(layout.NewCustomPaddedLayout(0, inner, inner, inner), v.bar)
	v.cancelInset = container.New(layout.NewCustomPaddedLayout(0, inner, 0, inner), v.cancel)
	v.running = container.NewVBox(bar, container.NewBorder(nil, nil, nil, v.cancelInset, v.detail))
	if card {
		v.dismiss = widget.NewButtonWithIcon("", theme.CancelIcon(), t.dismiss)
		v.dismiss.Importance = widget.LowImportance
		// The × stays level with the message's first line.
		dismissInset := container.New(layout.NewCustomPaddedLayout(0, 0, 0, inner), v.dismiss)
		v.finished = container.NewBorder(nil, nil, nil, container.NewVBox(dismissInset), v.message)
		v.box = container.NewVBox(v.source, v.title, v.running, v.finished)
		v.content = popup.NewCard(v.box)
	} else {
		v.finished = container.NewStack(v.message)
		v.box = container.NewVBox(v.source, v.title, v.running, v.finished)
		v.content = v.box
		v.when.Text = " · " + t.at.Format("15:04")
	}
	v.ExtendBaseWidget(v)
	v.update(t)
	return v
}

func (v *view) CreateRenderer() fyne.WidgetRenderer {
	return widget.NewSimpleRenderer(v.content)
}

// update shows t as it is now.
func (v *view) update(t *Task) {
	v.sourceText.Text = t.source.name
	v.sourceText.Style.ColorName = t.source.color
	v.source.Refresh()
	v.title.SetText(t.title)
	// Once a task has ended with a result, the result says what it did, so
	// the title, what it was doing, would only repeat it. Without one, as a
	// quick copy ends, or once cancelled, it says only "Done" or
	// "Cancelled", so it keeps its title.
	ended := t.state != Running && t.state != Cancelled && t.message != ""
	v.title.Hidden = t.title == "" || ended
	if t.state == Running {
		v.bar.SetValue(t.value)
		v.detail.SetText(t.detail)
		v.cancelInset.Hidden = t.cancel == nil
		v.running.Show()
		v.finished.Hide()
		v.box.Refresh()
		return
	}
	v.running.Hide()
	message := t.message
	switch t.state {
	case Succeeded:
		v.message.Importance = widget.SuccessImportance
		if message == "" {
			message = lang.L("Done")
		}
	case Failed:
		v.message.Importance = widget.DangerImportance
	case Cancelled:
		v.message.Importance = widget.MediumImportance
		message = lang.L("Cancelled")
	}
	v.message.SetText(message)
	v.finished.Show()
	v.box.Refresh()
}
