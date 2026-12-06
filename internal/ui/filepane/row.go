package filepane

import (
	"fmt"
	"image/color"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/driver/desktop"
	"fyne.io/fyne/v2/lang"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"

	"github.com/psrpinto/roger-companion/internal/files"
)

const (
	// sizeWidth and modifiedWidth are the widths of the Size and Modified
	// columns. The name gets the rest.
	sizeWidth, modifiedWidth = 80, 140
	// dateFormat is how modification times show.
	dateFormat = "2006-01-02 15:04"
)

// columns lays out a row of a listing: an icon, the name, which takes the
// space left, then the size and modification time, in columns of fixed widths.
type columns struct{}

func (columns) Layout(objects []fyne.CanvasObject, size fyne.Size) {
	pad := padding()
	icon := theme.IconInlineSize()
	widths := []float32{icon, 0, sizeWidth, modifiedWidth}
	widths[1] = max(0, size.Width-icon-sizeWidth-modifiedWidth-3*pad)
	x := float32(0)
	for i, o := range objects {
		h := o.MinSize().Height
		if i == 0 {
			h = icon
		}
		o.Resize(fyne.NewSize(widths[i], h))
		o.Move(fyne.NewPos(x, (size.Height-h)/2))
		x += widths[i] + pad
	}
}

func (columns) MinSize(objects []fyne.CanvasObject) fyne.Size {
	h := theme.IconInlineSize()
	for _, o := range objects {
		h = max(h, o.MinSize().Height)
	}
	pad := padding()
	return fyne.NewSize(theme.IconInlineSize()+sizeWidth+modifiedWidth+3*pad, h)
}

// padding is the app theme's padding, which rowsTheme takes away from the
// rows.
func padding() float32 {
	return fyne.CurrentApp().Settings().Theme().Size(theme.SizeNamePadding)
}

// header names the columns of a listing.
func header() fyne.CanvasObject {
	label := func(text string, align fyne.TextAlign) *widget.Label {
		l := widget.NewLabelWithStyle(text, align, fyne.TextStyle{Bold: true})
		l.Truncation = fyne.TextTruncateEllipsis
		return l
	}
	return container.New(columns{}, widget.NewIcon(nil), label(lang.L("Name"), fyne.TextAlignLeading),
		label(lang.L("Size"), fyne.TextAlignTrailing), label(lang.L("Modified"), fyne.TextAlignLeading))
}

// row is a file or folder in a listing. A tap selects it, and a second one
// soon after opens it, as in Fyne's file dialog. It can be dragged. It shows
// whether it's selected itself, since the pane keeps the selection rather
// than the list.
type row struct {
	widget.BaseWidget
	// background shows the row is selected. Rows touch (see rowsTheme), and
	// it has square corners, so rows selected together show as one block.
	background           *canvas.Rectangle
	content              *fyne.Container
	icon                 *widget.Icon
	name, size, modified *widget.Label
	// id is the item shown. choose selects it, with the modifier keys held
	// down, and open opens it. menu, if set, shows its actions at a
	// position in the canvas. drag, if set, drags it, and dragEnd drops it.
	id         widget.ListItemID
	choose     func(widget.ListItemID, fyne.KeyModifier)
	open       func(widget.ListItemID)
	menu       func(widget.ListItemID, fyne.Position)
	drag       func(widget.ListItemID, *fyne.DragEvent)
	dragEnd    func()
	lastTapped time.Time
}

func newRow(choose func(widget.ListItemID, fyne.KeyModifier), open func(widget.ListItemID)) *row {
	r := &row{
		background: canvas.NewRectangle(color.Transparent),
		icon:       widget.NewIcon(nil),
		name:       widget.NewLabel(""),
		size:       widget.NewLabelWithStyle("", fyne.TextAlignTrailing, fyne.TextStyle{}),
		modified:   widget.NewLabel(""),
		choose:     choose,
		open:       open,
	}
	r.name.Truncation = fyne.TextTruncateEllipsis
	r.modified.Truncation = fyne.TextTruncateClip
	r.content = container.New(columns{}, r.icon, r.name, r.size, r.modified)
	r.ExtendBaseWidget(r)
	return r
}

func (r *row) CreateRenderer() fyne.WidgetRenderer {
	return &rowRenderer{r: r}
}

// set shows e, the item id, selected if selected is true.
func (r *row) set(id widget.ListItemID, e files.Entry, selected bool) {
	if r.id != id {
		r.lastTapped = time.Time{}
	}
	r.id = id
	r.background.FillColor = color.Transparent
	if selected {
		r.background.FillColor = r.Theme().Color(theme.ColorNameSelection, fyne.CurrentApp().Settings().ThemeVariant())
	}
	r.background.Refresh()
	if e.Dir() {
		r.icon.SetResource(theme.FolderIcon())
		r.size.SetText("")
	} else {
		r.icon.SetResource(theme.FileIcon())
		r.size.SetText(formatSize(e.Size))
	}
	r.name.SetText(e.Name)
	r.modified.SetText(e.Modified.Local().Format(dateFormat))
}

// rowsTheme is the theme without padding, for the List of rows: the List
// leaves its padding between rows, where a click reached no row. Each row
// has the padding inside it instead, so the rows are spaced as before but
// touch, as in Finder. Under it, theme.Padding() is 0, so the rows use
// padding().
type rowsTheme struct {
	fyne.Theme
}

func (t rowsTheme) Size(n fyne.ThemeSizeName) float32 {
	if n == theme.SizeNamePadding {
		return 0
	}
	return t.Theme.Size(n)
}

// rowRenderer draws a row's background under its content, which has half the
// padding above and below it.
type rowRenderer struct {
	r *row
}

func (rr *rowRenderer) Layout(size fyne.Size) {
	pad := padding()
	rr.r.content.Resize(fyne.NewSize(size.Width, size.Height-pad))
	rr.r.content.Move(fyne.NewPos(0, pad/2))
	rr.r.background.Resize(size)
}

func (rr *rowRenderer) MinSize() fyne.Size {
	return rr.r.content.MinSize().AddWidthHeight(0, padding())
}

func (rr *rowRenderer) Objects() []fyne.CanvasObject {
	return []fyne.CanvasObject{rr.r.background, rr.r.content}
}

func (rr *rowRenderer) Refresh() {
	rr.Layout(rr.r.Size())
	rr.r.background.Refresh()
	rr.r.content.Refresh()
}

func (rr *rowRenderer) Destroy() {}

func (r *row) Tapped(*fyne.PointEvent) {
	mods := keyModifiers()
	r.choose(r.id, mods)
	now := time.Now()
	// A second tap with a modifier key changes the selection again rather
	// than opening.
	if mods != 0 {
		now = time.Time{}
	} else if now.Sub(r.lastTapped) < fyne.CurrentApp().Driver().DoubleTapDelay() {
		r.open(r.id)
		now = time.Time{}
	}
	r.lastTapped = now
}

// MouseIn, MouseMoved and MouseOut take the pointer's hovering from the
// List's item around the row, since Fyne tells only the innermost object that
// handles it, so rows show no hover highlight, as in Finder.
func (r *row) MouseIn(*desktop.MouseEvent) {}

func (r *row) MouseMoved(*desktop.MouseEvent) {}

func (r *row) MouseOut() {}

// TappedSecondary is a right-click, or a Control-click on macOS, which Fyne
// reports as one.
func (r *row) TappedSecondary(e *fyne.PointEvent) {
	// A tap after it doesn't open the item.
	r.lastTapped = time.Time{}
	if r.menu != nil {
		r.menu(r.id, e.AbsolutePosition)
	}
}

func (r *row) Dragged(e *fyne.DragEvent) {
	if r.drag != nil {
		r.drag(r.id, e)
	}
}

func (r *row) DragEnd() {
	r.lastTapped = time.Time{}
	if r.dragEnd != nil {
		r.dragEnd()
	}
}

// formatSize returns n bytes in the units Finder and Explorer use, in
// thousands.
func formatSize(n int64) string {
	if n < 1000 {
		if n == 1 {
			return lang.L("1 byte")
		}
		return lang.L("{{.Count}} bytes", map[string]any{"Count": n})
	}
	units := []string{"KB", "MB", "GB", "TB"}
	f := float64(n) / 1000
	i := 0
	for f >= 999.5 && i < len(units)-1 {
		f /= 1000
		i++
	}
	if f < 9.95 {
		return fmt.Sprintf("%.1f %s", f, units[i])
	}
	return fmt.Sprintf("%.0f %s", f, units[i])
}
