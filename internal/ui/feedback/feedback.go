// Package feedback sends feedback: it opens a new discussion in the app's
// GitHub Discussions, in the category the user picks, with the app's version,
// the system and the MPC's model filled in.
package feedback

import (
	_ "embed"
	"image/color"
	"net/url"
	"runtime"
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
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
	// Version is the app's version, and System the system it runs on and
	// its architecture.
	Version, System string
	// Model is the active MPC's model, or empty if it isn't known.
	Model string
}

// Feedback opens new discussions, from its view or its dialog.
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

// choices are the kinds of feedback, a button each, described next to it as
// its category is on GitHub.
var choices = []struct {
	label, description string
	category           Category
}{
	{"Report a bug", "Report incorrect behaviour.", Bug},
	{"Propose a feature", "Propose a feature or an improvement.", Idea},
	{"Ask for help", "Ask for help with using the app.", Question},
}

// View returns what feedback is, and under it a button for each kind, with
// what it's for. Each call makes a new one, since Settings and the dialog may
// show at once.
func (f *Feedback) View() fyne.CanvasObject {
	problem := problemLabel()
	var buttons []fyne.CanvasObject
	for _, c := range choices {
		buttons = append(buttons, widget.NewButton(lang.L(c.label), func() { f.openOrSay(c.category, problem) }))
	}
	return container.NewVBox(explanation(), described(buttons), problem)
}

// Show shows what feedback is in a dialog over w, with a button for each
// kind under it, as View does, and Close. A kind's button closes it once the browser opens.
// Left and Right, or Up and Down, move between the buttons, Close last.
func (f *Feedback) Show(w fyne.Window) {
	problem := problemLabel()
	var d *dialog.CustomDialog
	var buttons []*dialogs.Button
	var objects []fyne.CanvasObject
	for _, c := range choices {
		b := dialogs.NewButton(lang.L(c.label), func() {
			if f.openOrSay(c.category, problem) {
				d.Hide()
			} else {
				dialogs.Fit(d)
			}
		})
		buttons = append(buttons, b)
		objects = append(objects, b)
	}
	// Spaced from Close as the app's other dialogs' content is (dialogs.New).
	content := container.New(layout.NewCustomPaddedLayout(0, 2*theme.Padding(), 0, 0), container.NewVBox(explanation(), described(objects), problem))
	d = dialog.NewCustomWithoutButtons(lang.L("Send feedback"), content, w)
	closeButton := dialogs.NewButton(lang.L("Close"), d.Hide)
	dialogs.SetButtons(d, closeButton)
	dialogs.Link(append(buttons, closeButton)...)
	dialogs.ShowFitted(d)
	w.Canvas().Focus(closeButton)
}

// described stacks buttons, the choices' buttons in order, each as wide as
// the widest, with each choice's description next to it.
func described(buttons []fyne.CanvasObject) fyne.CanvasObject {
	var cells []fyne.CanvasObject
	for i, b := range buttons {
		text := widget.NewLabel(lang.L(choices[i].description))
		text.Wrapping = fyne.TextWrapWord
		cells = append(cells, b, text)
	}
	return container.New(layout.NewFormLayout(), cells...)
}

// Footer returns a quiet line inviting feedback, with a button that calls
// show, for the bottom of the home view.
func Footer(show func()) fyne.CanvasObject {
	text := widget.NewLabel(lang.L("Found a bug, or have an idea?"))
	text.Importance = widget.LowImportance
	button := widget.NewButtonWithIcon(lang.L("Send feedback"), Icon(), show)
	button.Importance = widget.LowImportance
	// The button is as faded as the text: a button's text and icon follow
	// its importance, which has no faded one, so its theme draws the
	// foreground in the colour a low-importance label uses.
	faded := container.NewThemeOverride(button, fadedTheme{})
	return container.NewCenter(container.NewHBox(text, faded))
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
	return Info{Version: version, System: system(runtime.GOOS, runtime.GOARCH), Model: model}
}

// system names the system goos and the architecture goarch.
func system(goos, goarch string) string {
	name := map[string]string{"darwin": "macOS", "windows": "Windows", "linux": "Linux"}[goos]
	if name == "" {
		name = goos
	}
	return name + " (" + goarch + ")"
}

// The discussions are written in English, whatever language the app shows,
// so their text isn't translated.
var prompts = map[Category][]string{
	Bug:      {"What happened?", "What did you expect?", "Steps to reproduce"},
	Idea:     {"Your idea"},
	Question: {"Your question"},
}

// newURL returns the address of a new discussion in category c of the
// GitHub repository repo, as owner/name, filled in with headings for what to
// say and with i. Category forms take i from the field details, and the
// others from the body.
func newURL(repo string, c Category, i Info) *url.URL {
	details := detailsText(i)
	var body strings.Builder
	for _, p := range prompts[c] {
		body.WriteString("### " + p + "\n\n\n\n")
	}
	body.WriteString("### Details\n\n" + details)
	q := url.Values{}
	q.Set("category", string(c))
	q.Set("body", body.String())
	q.Set("details", details)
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
