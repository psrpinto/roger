package activity

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/lang"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
)

// listHeight is the tallest the list gets before it scrolls.
const listHeight = 420

// list shows this launch's activity, the newest first, in a pop-up under the
// button: the tasks under way, with their progress and Cancel, and those that
// ended, with what they reported. Clear removes those that ended. It's only
// used on the UI goroutine.
type list struct {
	center *Center
	// popUp shows box, made the first time the list shows.
	popUp   *widget.PopUp
	box     fyne.CanvasObject
	header  fyne.CanvasObject
	entries *fyne.Container
	scroll  *container.Scroll
	empty   *widget.Label
	clear   *widget.Button
}

func newList(c *Center) *list {
	l := &list{
		center:  c,
		entries: container.NewVBox(),
		empty:   widget.NewLabel(lang.L("No activity yet.")),
	}
	l.clear = widget.NewButton(lang.L("Clear"), c.clear)
	l.clear.Importance = widget.LowImportance
	title := widget.NewLabelWithStyle(lang.L("Activity"), fyne.TextAlignLeading, fyne.TextStyle{Bold: true})
	l.header = container.NewVBox(container.NewBorder(nil, nil, nil, l.clear, title), widget.NewSeparator())
	l.scroll = container.NewVScroll(container.NewVBox(l.empty, l.entries))
	l.box = container.NewPadded(container.NewBorder(l.header, nil, nil, nil, l.scroll))
	l.rebuild()
	return l
}

// toggle shows the list, or hides it if it shows.
func (l *list) toggle() {
	if l.shown() {
		l.hide()
		return
	}
	c := fyne.CurrentApp().Driver().CanvasForObject(l.center.button)
	if c == nil {
		return
	}
	if l.popUp == nil || l.popUp.Canvas != c {
		l.popUp = widget.NewPopUp(l.box, c)
	}
	l.place()
	l.popUp.Show()
	// The list shows the failures, so they're read.
	l.center.read()
}

// shown says whether the list shows.
func (l *list) shown() bool {
	return l.popUp != nil && l.popUp.Visible()
}

func (l *list) hide() {
	if l.popUp != nil {
		l.popUp.Hide()
	}
}

// added adds t's entry, at the top.
func (l *list) added(*Task) {
	l.rebuild()
}

// rebuild lists the tasks again, the newest first, with a separator between
// each.
func (l *list) rebuild() {
	var objects []fyne.CanvasObject
	tasks := l.center.tasks
	for i := len(tasks) - 1; i >= 0; i-- {
		if len(objects) > 0 {
			objects = append(objects, widget.NewSeparator())
		}
		objects = append(objects, tasks[i].entry)
	}
	l.entries.Objects = objects
	l.entries.Refresh()
	l.empty.Hidden = len(tasks) > 0
	l.render()
}

// render enables Clear while a task has ended, and sizes the list to what it
// shows if it shows.
func (l *list) render() {
	ended := false
	for _, t := range l.center.tasks {
		ended = ended || t.state != Running
	}
	if ended {
		l.clear.Enable()
	} else {
		l.clear.Disable()
	}
	if l.shown() {
		l.place()
	}
}

// place sizes the list to what it shows, up to listHeight, under the button,
// lined up with its trailing edge.
func (l *list) place() {
	content := l.scroll.Content
	pad := 2 * theme.Padding()
	// Wrapped text is as tall as the width it was last laid out at, so the
	// entries are given their width before their height is read.
	content.Resize(fyne.NewSize(cardWidth-pad, content.MinSize().Height))
	// The border layout spaces the header from the entries by the padding.
	height := min(l.header.MinSize().Height+theme.Padding()+content.MinSize().Height+pad, listHeight)
	l.popUp.Resize(fyne.NewSize(cardWidth, height))
	d := fyne.CurrentApp().Driver()
	b := l.center.button
	at := d.AbsolutePositionForObject(b)
	l.popUp.Move(fyne.NewPos(at.X+b.Size().Width-l.popUp.Size().Width, at.Y+b.Size().Height))
}
