// Package feedback sends feedback: Settings › Feedback opens a new
// discussion in the app's GitHub Discussions, in the category the user picks,
// with the app's version, the system and the MPC's model filled in.
package feedback

import (
	_ "embed"
	"image/color"
	"net/url"
	"runtime"
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/lang"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"

	"github.com/psrpinto/roger/internal/ui/dialogs"
)

// feedbackIcon is Material Icons' "feedback" (Apache-2.0), the family the
// theme's icons come from.
//
//go:embed feedback.svg
var feedbackIcon []byte

// Icon is feedback's icon, a speech bubble.
func Icon() fyne.Resource {
	return theme.NewThemedResource(fyne.NewStaticResource("feedback.svg", feedbackIcon))
}

// Category is a category of the app's GitHub Discussions, by its slug.
type Category string

const (
	Bug      Category = "bug-reports"
	Idea     Category = "ideas"
	Question Category = "q-a"
)

// Info is what a discussion says about where it comes from.
type Info struct {
	// Version is the app's version, and System the system it runs on, its
	// version and the architecture.
	Version, System string
	// Model is the active MPC's model, or empty if it isn't known.
	Model string
}

// Feedback opens new discussions, from its view.
type Feedback struct {
	app fyne.App
	// model returns the active MPC's model, or "". It's asked each time a
	// discussion opens, since the active MPC changes.
	model func() string
}

// New returns feedback for a. model returns the active MPC's model, or "" if
// it isn't known.
func New(a fyne.App, model func() string) *Feedback {
	return &Feedback{app: a, model: model}
}

// choices are the kinds of feedback, a button each.
var choices = []struct {
	label    string
	category Category
}{
	{"Report a bug", Bug},
	{"Propose a feature", Idea},
	{"Ask for help", Question},
}

// View returns what feedback is, and under it a button for each kind, for
// Settings.
func (f *Feedback) View() fyne.CanvasObject {
	problem := problemLabel()
	buttons := container.NewHBox()
	for _, c := range choices {
		buttons.Add(widget.NewButton(lang.L(c.label), func() { f.openOrSay(c.category, problem) }))
	}
	return container.NewVBox(explanation(), buttons, problem)
}

// footerDismissedKey records that the line inviting feedback under the
// menu was dismissed.
const footerDismissedKey = "feedback.footerDismissed"

// Footer returns a quiet line inviting feedback, outlined as one piece and
// padded, for the bottom of the home view. Its button calls show, which
// opens Settings › Feedback, and its × hides it for good, saying in a dialog
// over w that feedback can be sent any time from Settings, with a link that
// calls show.
// Once it's hidden, relayout is called to lay out what holds it again.
func (f *Feedback) Footer(w fyne.Window, show, relayout func()) fyne.CanvasObject {
	text := widget.NewLabel(lang.L("Found a bug, or have an idea?"))
	text.Importance = widget.LowImportance
	send := widget.NewButtonWithIcon(lang.L("Send feedback"), Icon(), show)
	send.Importance = widget.LowImportance
	line := container.NewCenter()
	// It sits clear of the window's bottom edge, as far from it as the help
	// is from the window's edges.
	footer := container.New(layout.NewCustomPaddedLayout(theme.Padding(), 3*theme.InnerPadding(), theme.Padding(), theme.Padding()), line)
	dismiss := widget.NewButtonWithIcon("", theme.CancelIcon(), func() {
		f.app.Preferences().SetBool(footerDismissedKey, true)
		footer.Hide()
		relayout()
		showDismissed(w, show)
	})
	dismiss.Importance = widget.LowImportance
	// The buttons are as faded as the text: a button's text and icon follow
	// its importance, which has no faded one, so their theme draws the
	// foreground in the colour a low-importance label uses.
	// The × comes first, then what it dismisses. It's a compact button, so
	// its hover stays small and clear of the text and the outline, and the
	// row's spacing goes, so the text's inset is the gap after it.
	// Centred, it keeps its own height instead of the row's.
	closeButton := container.NewCenter(container.NewThemeOverride(dismiss, compactTheme{}))
	closer := container.New(layout.NewCustomPaddedHBoxLayout(0), closeButton, text)
	pad := theme.Padding()
	row := container.New(layout.NewCustomPaddedLayout(pad, pad, pad, pad), container.NewHBox(closer, faded(send)))
	line.Add(newOutline(row))
	if f.app.Preferences().Bool(footerDismissedKey) {
		footer.Hide()
	}
	return footer
}

// showDismissed says, in a dialog over w, that feedback can be sent any
// time from Settings, with a link to it that closes the dialog and calls show.
func showDismissed(w fyne.Window, show func()) {
	var d *dialogs.Closable
	link := &widget.HyperlinkSegment{Text: lang.L("Settings › Feedback"), OnTapped: func() {
		d.Hide()
		show()
	}}
	text := widget.NewRichText(
		&widget.TextSegment{Text: lang.L("You can send feedback any time from"), Style: widget.RichTextStyleInline},
		&widget.TextSegment{Text: " ", Style: widget.RichTextStyleInline},
		link,
		&widget.TextSegment{Text: ".", Style: widget.RichTextStyleInline},
	)
	text.Wrapping = fyne.TextWrapWord
	d = dialogs.NewClosable(w, lang.L("Feedback"), text)
	dialogs.Show(d)
}

// outline draws a rounded border around its content, as the menu's tiles
// have, so what's in it reads as one piece.
type outline struct {
	widget.BaseWidget
	content fyne.CanvasObject
}

func newOutline(content fyne.CanvasObject) *outline {
	o := &outline{content: content}
	o.ExtendBaseWidget(o)
	return o
}

func (o *outline) CreateRenderer() fyne.WidgetRenderer {
	border := canvas.NewRectangle(color.Transparent)
	r := &outlineRenderer{WidgetRenderer: widget.NewSimpleRenderer(container.NewStack(border, o.content)), outline: o, border: border}
	r.applyTheme()
	return r
}

// outlineRenderer lays the outline out as a simple renderer does, and
// applies the theme's colours to its border on each refresh.
type outlineRenderer struct {
	fyne.WidgetRenderer
	outline *outline
	border  *canvas.Rectangle
}

func (r *outlineRenderer) Refresh() {
	r.applyTheme()
	r.WidgetRenderer.Refresh()
}

func (r *outlineRenderer) applyTheme() {
	th := r.outline.Theme()
	v := fyne.CurrentApp().Settings().ThemeVariant()
	r.border.StrokeColor = th.Color(theme.ColorNameSeparator, v)
	r.border.StrokeWidth = 1
	r.border.CornerRadius = th.Size(theme.SizeNameSelectionRadius)
	r.border.Refresh()
}

// faded draws o's foreground in the colour a low-importance label uses.
func faded(o fyne.CanvasObject) fyne.CanvasObject {
	return container.NewThemeOverride(o, fadedTheme{})
}

// compactTheme is fadedTheme with buttons' inner padding cut to the theme
// padding, for the feedback line's ×.
type compactTheme struct{ fadedTheme }

func (t compactTheme) Size(n fyne.ThemeSizeName) float32 {
	if n == theme.SizeNameInnerPadding {
		return appTheme().Size(theme.SizeNamePadding)
	}
	return t.fadedTheme.Size(n)
}

// fadedTheme is the app's theme, with the foreground in its disabled colour.
type fadedTheme struct{}

func (fadedTheme) Color(name fyne.ThemeColorName, v fyne.ThemeVariant) color.Color {
	if name == theme.ColorNameForeground {
		name = theme.ColorNameDisabled
	}
	return appTheme().Color(name, v)
}

func (fadedTheme) Font(s fyne.TextStyle) fyne.Resource     { return appTheme().Font(s) }
func (fadedTheme) Icon(n fyne.ThemeIconName) fyne.Resource { return appTheme().Icon(n) }
func (fadedTheme) Size(n fyne.ThemeSizeName) float32       { return appTheme().Size(n) }

// appTheme is the app's theme, whichever is set when asked.
func appTheme() fyne.Theme {
	return fyne.CurrentApp().Settings().Theme()
}

// explanation says where feedback goes, and what makes a good report.
func explanation() *widget.Label {
	text := widget.NewLabel(lang.L("Feedback goes to the project's GitHub Discussions, where anyone can read it, and posting needs a GitHub account. To report a bug, say what you did, what happened and what you expected. The version, this device's system and your MPC's model are filled in for you."))
	text.Wrapping = fyne.TextWrapWord
	return text
}

// problemLabel returns a hidden label for the browser failing to open.
func problemLabel() *widget.Label {
	l := widget.NewLabel("")
	l.Wrapping = fyne.TextWrapWord
	l.Importance = widget.DangerImportance
	l.Hide()
	return l
}

// openOrSay opens a new discussion in category c, and reports whether the
// browser opened, saying in problem why not if it didn't.
func (f *Feedback) openOrSay(c Category, problem *widget.Label) bool {
	if err := f.open(c); err != nil {
		fyne.LogError("failed to open feedback", err)
		problem.SetText(lang.L("The browser didn't open: {{.Error}}", map[string]any{"Error": err.Error()}))
		problem.Show()
		return false
	}
	return true
}

// open opens a new discussion in category c in the browser.
func (f *Feedback) open(c Category) error {
	return f.app.OpenURL(newURL(f.app.Metadata().Custom["Repo"], c, f.info()))
}

// info says where a discussion comes from.
func (f *Feedback) info() Info {
	meta := f.app.Metadata()
	version := meta.Version
	if !meta.Release {
		version += " (development build)"
	}
	var model string
	if f.model != nil {
		model = f.model()
	}
	return Info{Version: version, System: system(runtime.GOARCH), Model: model}
}

// withForm are the categories with a form on GitHub
// (.github/DISCUSSION_TEMPLATE), which takes the details from its field
// details. The others take them in the body.
var withForm = map[Category]bool{Bug: true, Idea: true}

// newURL returns the address of a new discussion in category c of the
// GitHub repository repo, as owner/name, filled in with i: in the form's
// details field, or in a body that leaves room for the question above them.
// The discussions are written in English, whatever language the app shows,
// so the body isn't translated.
func newURL(repo string, c Category, i Info) *url.URL {
	q := url.Values{}
	q.Set("category", string(c))
	if withForm[c] {
		q.Set("details", detailsText(i))
	} else {
		q.Set("body", "### Your question\n\n\n\n### Details\n\n"+detailsText(i))
	}
	return &url.URL{Scheme: "https", Host: "github.com", Path: "/" + repo + "/discussions/new", RawQuery: q.Encode()}
}

// detailsText lists i, a line each, leaving out what isn't known.
func detailsText(i Info) string {
	lines := []string{"- Version: " + i.Version, "- System: " + i.System}
	if i.Model != "" {
		lines = append(lines, "- MPC: "+i.Model)
	}
	return strings.Join(lines, "\n") + "\n"
}
