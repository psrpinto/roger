// Package ui is the app's user interface.
package ui

import (
	"context"
	"image/color"
	"strconv"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/driver/desktop"
	"fyne.io/fyne/v2/lang"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"

	"github.com/psrpinto/roger/internal/changelog"
	"github.com/psrpinto/roger/internal/mpc"
	"github.com/psrpinto/roger/internal/permission"
	"github.com/psrpinto/roger/internal/tools/browser"
	"github.com/psrpinto/roger/internal/tools/expmkr"
	"github.com/psrpinto/roger/internal/tools/shell"
	"github.com/psrpinto/roger/internal/ui/activity"
	"github.com/psrpinto/roger/internal/ui/devices"
	"github.com/psrpinto/roger/internal/ui/dialogs"
	"github.com/psrpinto/roger/internal/ui/feedback"
	"github.com/psrpinto/roger/internal/ui/help"
	"github.com/psrpinto/roger/internal/ui/home"
	"github.com/psrpinto/roger/internal/ui/permissions"
	"github.com/psrpinto/roger/internal/ui/settings"
	apptheme "github.com/psrpinto/roger/internal/ui/theme"
)

// Window is the main window. It shows the home view, a menu of the tools
// that says under it why the app isn't connected to an MPC while it isn't, a
// tool, the devices, Settings or the release notes.
type Window struct {
	fyne.Window
	app      fyne.App
	updates  *settings.Updates
	releases []changelog.Release
	body     *fyne.Container
	settings *settings.View
	// current shows the view shown again, or is nil while Settings or the
	// release notes show. openTool is the tool shown, or -1.
	current  func()
	openTool int
	// settingsOrigin shows the view Settings was opened from, where it goes
	// back to.
	settingsOrigin func()
	devices        *devices.Screen
	tools          []home.Tool
	home           *home.Home
	// activity shows the work the tools do, over every view, and lists it
	// from its button in the top bar.
	activity *activity.Center
	// permissions is the Permissions section of Settings, or nil on systems
	// that ask for none.
	permissions *permissions.Status
	// hide stops what the view shown does while it shows, if anything.
	hide func()
	// back leaves the view shown, or is nil on the home view.
	back     func()
	backItem *fyne.MenuItem
	// title is the back button and the view's name, shown instead of the
	// wordmark on every view but home. bar is laid out again when they swap.
	bar, title *fyne.Container
	// titleName shows titleText, the view's name. It and backButton are in
	// a tool's colour while a tool shows.
	titleName  *widget.RichText
	titleText  *widget.TextSegment
	backButton *widget.Button
	// helpButton opens the help of the tool shown, if it has any, and
	// helpItems are the Help menu's items, by tool, nil for a tool with no
	// help. Each is enabled only while its tool shows.
	helpButton *widget.Button
	helpItems  []*fyne.MenuItem
	// feedbackButton opens Settings › Feedback. It isn't in a tool's colour:
	// feedback is about the whole app.
	feedbackButton *widget.Button
	// settingsButton opens Settings, in the open tool's colour while one is
	// open, since Settings then opens on the tool's section.
	settingsButton *widget.Button
	// toolItems are the View menu's items, by tool.
	toolItems []*fyne.MenuItem
	wordmark  *widget.Label
	// updateDot marks the settings button while a new version is waiting.
	updateDot *canvas.Rectangle
	// devicesButton shows the active device's name, and whether the app is
	// connected to it.
	devicesButton *devices.Button
	// feedback opens new discussions on the app's GitHub Discussions, from
	// Settings › Feedback.
	feedback *feedback.Feedback
	// size keeps the window's size until the app quits.
	size *sizeKeeper
}

// NewWindow creates the main window. changes is the app's CHANGELOG.md. The
// window looks for devices only while it shows them, connects to the active
// device, and stops both once ctx is done.
func NewWindow(ctx context.Context, a fyne.App, updates *settings.Updates, changes string) *Window {
	name := a.Metadata().Name
	w := &Window{Window: a.NewWindow(name), app: a, updates: updates, releases: changelog.Parse(changes)}

	w.wordmark = widget.NewLabelWithStyle(name, fyne.TextAlignLeading, fyne.TextStyle{Bold: true})
	w.wordmark.SizeName = theme.SizeNameHeadingText
	w.wordmark.Importance = widget.HighImportance
	w.settingsButton = widget.NewButtonWithIcon("", theme.SettingsIcon(), w.ShowSettings)
	w.settingsButton.Importance = widget.LowImportance
	// The dot is transparent rather than hidden: box layouts give hidden
	// objects no size, and showing one doesn't lay its parents out again.
	w.updateDot = canvas.NewRectangle(color.Transparent)
	w.updateDot.SetMinSize(fyne.NewSquareSize(8))
	w.updateDot.CornerRadius = 4
	settingsCorner := container.NewStack(w.settingsButton, container.NewPadded(container.NewVBox(container.NewHBox(layout.NewSpacer(), w.updateDot))))
	w.devicesButton = devices.NewButton(w.ShowDevices)
	w.activity = activity.New(fyne.Do)
	w.backButton = widget.NewButtonWithIcon("", theme.NavigateBackIcon(), w.goBack)
	w.backButton.Importance = widget.LowImportance
	w.titleText = &widget.TextSegment{Style: widget.RichTextStyle{
		ColorName: theme.ColorNameForeground,
		SizeName:  theme.SizeNameHeadingText,
		TextStyle: fyne.TextStyle{Bold: true},
	}}
	w.titleName = widget.NewRichText(w.titleText)
	// The button centres its icon in the bar, but the heading's glyphs sit
	// below the middle of their line, so the arrow is moved down to them.
	lowered := layout.NewCustomPaddedLayout(theme.Padding(), 0, 0, 0)
	w.feedbackButton = widget.NewButtonWithIcon("", feedback.Icon(), w.showFeedback)
	w.feedbackButton.Importance = widget.LowImportance
	w.helpButton = widget.NewButtonWithIcon("", theme.QuestionIcon(), func() { w.showHelp(w.openTool) })
	w.helpButton.Importance = widget.LowImportance
	w.title = container.NewHBox(container.New(lowered, w.backButton), w.titleName)
	// The help button shows by Settings while a tool with help is open.
	w.bar = container.NewBorder(nil, nil, container.NewStack(w.wordmark, w.title), container.NewHBox(w.devicesButton, w.activity.Button(), w.feedbackButton, w.helpButton, settingsCorner))
	top := container.NewVBox(w.bar, widget.NewSeparator())

	w.devices = devices.New(ctx, a, w.setDevice, w.ShowDevices, func(client *mpc.Client) {
		// The home view is made once the screen is, with its guides.
		if w.home != nil {
			w.home.SetClient(client)
		}
	})
	w.feedback = feedback.New(a, w.devices.ActiveModel)
	w.devices.SetFeedback(w.showFeedback)
	// Each tool's work shows in the activity under its name, in its colour.
	browserActivity := w.activity.Source(lang.L("Browser"), apptheme.ColorNameYellow)
	maker := expmkr.New(w.activity.Source(lang.L("Expansion maker"), apptheme.ColorNamePurple))
	w.tools = []home.Tool{
		{Name: lang.L("Browser"), Icon: browser.Icon(), Color: apptheme.ColorNameYellow, New: func(c *mpc.Client) fyne.CanvasObject {
			return browser.New(c, browserActivity)
		}, Settings: browser.Settings(a), Help: browser.HelpPages},
		{Name: lang.L("Shell"), Icon: shell.Icon(), Color: apptheme.ColorNameBlue, New: shell.New, Help: shell.HelpPages},
		{Name: lang.L("Expansion maker"), Icon: expmkr.Icon(), Color: apptheme.ColorNamePurple, New: maker.View, Offline: true,
			Settings: maker.Settings(), Help: expmkr.HelpPages},
	}
	// The note under the menu marks the tools that need the MPC as
	// unavailable while it shows. It's told once before the home view
	// exists, which is then told what the note says.
	note := w.devices.Note(func(shown bool) {
		if w.home != nil {
			w.setOffline(shown)
		}
	})
	footer := w.feedback.Footer(w.Window, w.showFeedback, func() { w.home.Menu().Refresh() })
	w.home = home.New(w.tools, note, footer, w.devices.Guide(), w.showTool)
	// Files dropped on the window go to the tool open, if it takes them.
	w.SetOnDropped(func(_ fyne.Position, uris []fyne.URI) { w.home.Dropped(uris) })
	var permissionsView fyne.CanvasObject
	if permission.LocalNetworkNeeded {
		w.permissions = permissions.NewStatus(ctx, a, w.ShowDevices)
		permissionsView = w.permissions.View()
	}
	var toolSettings []settings.ToolSection
	for _, t := range w.tools {
		toolSettings = append(toolSettings, settings.ToolSection{Name: t.Name, Icon: t.Icon, Color: t.Color, View: t.Settings})
	}
	w.settings = settings.NewView(a, updates, permissionsView, w.feedback.View(), toolSettings)
	w.settingsOrigin = w.ShowHome
	w.body = container.NewStack()

	minSize := canvas.NewRectangle(color.Transparent)
	minSize.SetMinSize(minWindowSize)
	w.size = &sizeKeeper{window: w}
	// The activity's cards show over every view, under the top bar.
	w.SetContent(container.New(w.size, minSize, container.NewBorder(top, nil, nil, nil, container.NewStack(w.body, w.activity.Layer()))))

	// Fyne moves an item labelled exactly "Settings…" into the macOS app
	// menu, so the label isn't translated.
	settingsItem := fyne.NewMenuItem("Settings…", w.ShowSettings)
	settingsItem.Shortcut = &desktop.CustomShortcut{KeyName: fyne.KeyComma, Modifier: fyne.KeyModifierShortcutDefault}
	w.Canvas().AddShortcut(settingsItem.Shortcut, func(fyne.Shortcut) { w.ShowSettings() })
	w.backItem = fyne.NewMenuItem(lang.L("Back"), w.goBack)
	w.backItem.Shortcut = &desktop.CustomShortcut{KeyName: fyne.KeyLeftBracket, Modifier: fyne.KeyModifierShortcutDefault}
	w.Canvas().AddShortcut(w.backItem.Shortcut, func(fyne.Shortcut) { w.goBack() })
	// The View menu opens each tool, the first nine with a shortcut, as the
	// menu does: not those it fades.
	var viewItems []*fyne.MenuItem
	for i, tool := range w.tools {
		item := fyne.NewMenuItem(tool.Name, func() { w.openFromMenu(i) })
		if i < 9 {
			item.Shortcut = &desktop.CustomShortcut{KeyName: fyne.KeyName(strconv.Itoa(i + 1)), Modifier: fyne.KeyModifierShortcutDefault}
			w.Canvas().AddShortcut(item.Shortcut, func(fyne.Shortcut) { w.openFromMenu(i) })
		}
		viewItems = append(viewItems, item)
		w.toolItems = append(w.toolItems, item)
	}
	viewItems = append(viewItems, fyne.NewMenuItemSeparator(), w.backItem)
	// The Help menu opens the help of the tool shown, and Settings ›
	// Feedback. Fyne makes a menu labelled exactly "Help" the macOS Help menu,
	// so the label isn't translated.
	var helpItems []*fyne.MenuItem
	for i, tool := range w.tools {
		if tool.Help == nil {
			w.helpItems = append(w.helpItems, nil)
			continue
		}
		item := fyne.NewMenuItem(help.Title(tool.Name), func() { w.showHelp(i) })
		item.Disabled = true
		w.helpItems = append(w.helpItems, item)
		helpItems = append(helpItems, item)
	}
	if len(helpItems) > 0 {
		helpItems = append(helpItems, fyne.NewMenuItemSeparator())
	}
	helpItems = append(helpItems, fyne.NewMenuItem(lang.L("Send Feedback…"), w.showFeedback))
	// Keys only reach the canvas while no widget has focus. The activity's
	// list, then a dialog, take them first: Esc closes the list, or
	// dismisses the dialog, as its Cancel button would.
	w.Canvas().SetOnTypedKey(func(e *fyne.KeyEvent) {
		if w.activity.TypedKey(e) {
			return
		}
		if !dialogs.TypedKey(w.Canvas(), e) && e.Name == fyne.KeyEscape {
			w.goBack()
		}
	})
	w.SetMainMenu(fyne.NewMainMenu(
		fyne.NewMenu(lang.L("File"), settingsItem),
		fyne.NewMenu(lang.L("View"), viewItems...),
		fyne.NewMenu("Help", helpItems...),
	))
	w.setOffline(note.Visible())
	w.ShowHome()
	w.SetMaster()
	w.size.on = true
	w.Resize(savedWindowSize(a.Preferences()))
	return w
}

// SaveSize puts the window's size in the preferences, for the next launch to
// open at. Call it as the app stops: Fyne then writes the preferences, so
// they aren't written at every step of a resize.
func (w *Window) SaveSize() {
	w.size.save(w.app.Preferences())
}

// ShowSettings shows the Settings view, which goes back to the view it was
// opened from. Opened from a tool, it shows the tool's section.
func (w *Window) ShowSettings() {
	// From the release notes, or from Settings itself, it keeps going back
	// to where it was first opened from.
	if w.current != nil {
		w.settingsOrigin = w.current
		if w.openTool >= 0 {
			w.settings.ShowTool(w.openTool)
		}
	}
	w.show(w.settings.Content(), lang.L("Settings"), w.settingsOrigin)
	if w.permissions != nil {
		w.permissions.Refresh()
	}
}

// ShowReleaseNotes shows the release notes. It builds them again each time,
// so they include an update found since.
func (w *Window) ShowReleaseNotes() {
	w.show(settings.NewReleaseNotes(w.app.Metadata().Version, w.releases, w.updates), lang.L("Release notes"), w.ShowSettings)
}

// ShowDevices shows the devices. It checks for local network access, which
// starts the search once the app has it, until another view shows.
func (w *Window) ShowDevices() {
	w.show(w.devices.View(), lang.L("Devices"), w.ShowHome)
	w.current = w.ShowDevices
	w.devices.Shown()
	w.hide = w.devices.Hidden
}

// setDevice shows the active device's name and connection state on the
// devices button, or only its icon while name is empty.
func (w *Window) setDevice(name string, state mpc.State) {
	if name == "" {
		w.devicesButton.Clear()
	} else {
		w.devicesButton.Set(name, state)
	}
	w.bar.Refresh()
}

// ShowHome shows the home view, the menu of the tools.
func (w *Window) ShowHome() {
	w.show(w.home.Menu(), "", nil)
	w.current = w.ShowHome
}

// setOffline fades the tools that need the MPC on the menu, and disables
// their View menu items, while offline is set.
func (w *Window) setOffline(offline bool) {
	w.home.SetOffline(offline)
	for i, item := range w.toolItems {
		item.Disabled = !w.home.Available(i)
	}
	if w.MainMenu() != nil {
		w.MainMenu().Refresh()
	}
}

// openFromMenu shows tool i, as the View menu and its shortcuts ask, unless
// the home menu fades it.
func (w *Window) openFromMenu(i int) {
	if w.home.Available(i) {
		w.showTool(i)
	}
}

// showTool shows tool i, a child of the home view.
func (w *Window) showTool(i int) {
	// The view shown is left first: leaving a tool closes it, which would
	// close tool i once it's open.
	if w.hide != nil {
		w.hide()
		w.hide = nil
	}
	w.show(w.home.Open(i), w.tools[i].Name, w.ShowHome)
	w.current = func() { w.showTool(i) }
	w.openTool = i
	w.settingsButton.SetIcon(theme.NewColoredResource(theme.SettingsIcon(), w.tools[i].Color))
	if item := w.helpItems[i]; item != nil {
		item.Disabled = false
		w.helpButton.SetIcon(theme.NewColoredResource(theme.QuestionIcon(), w.tools[i].Color))
		w.helpButton.Show()
		w.bar.Refresh()
		w.MainMenu().Refresh()
	}
	w.setTitle(w.tools[i].Name, w.tools[i].Color)
	w.home.Shown()
	w.hide = w.home.Close
}

// SetUpdateAvailable shows or hides the dot that marks a new version on the
// settings button.
func (w *Window) SetUpdateAvailable(available bool) {
	w.updateDot.FillColor = color.Transparent
	if available {
		w.updateDot.FillColor = theme.Color(theme.ColorNamePrimary)
	}
	w.updateDot.Refresh()
}

// show shows view, named name in the top bar. back leaves it, and is nil for
// the home view, which shows the wordmark instead.
func (w *Window) show(view fyne.CanvasObject, name string, back func()) {
	if w.hide != nil {
		w.hide()
		w.hide = nil
	}
	w.body.Objects = []fyne.CanvasObject{view}
	w.body.Refresh()
	w.setTitle(name, theme.ColorNameForeground)
	if back == nil {
		w.title.Hide()
		w.wordmark.Show()
	} else {
		w.wordmark.Hide()
		w.title.Show()
	}
	// The help button is hidden before the bar is laid out again: hiding it
	// doesn't, which left a gap where it was.
	w.helpButton.Hide()
	w.bar.Refresh()
	w.current, w.openTool = nil, -1
	w.settingsButton.SetIcon(theme.SettingsIcon())
	for _, item := range w.helpItems {
		if item != nil {
			item.Disabled = true
		}
	}
	w.back = back
	w.backItem.Disabled = back == nil
	w.MainMenu().Refresh()
}

// setTitle shows name in the top bar, with the back button, in the theme
// colour colorName.
func (w *Window) setTitle(name string, colorName fyne.ThemeColorName) {
	w.titleText.Text = name
	w.titleText.Style.ColorName = colorName
	w.titleName.Refresh()
	w.backButton.SetIcon(theme.NewColoredResource(theme.NavigateBackIcon(), colorName))
}

// showHelp shows tool i's help, if it's shown.
func (w *Window) showHelp(i int) {
	if i >= 0 && i == w.openTool {
		help.Show(w.Window, w.tools[i].Name, w.tools[i].Help)
	}
}

// showFeedback shows Settings › Feedback, which goes back to where it was
// opened from, as Settings does.
func (w *Window) showFeedback() {
	w.ShowSettings()
	w.settings.ShowFeedback()
}

// goBack leaves the view shown, unless it's the home view.
func (w *Window) goBack() {
	if w.back != nil {
		w.back()
	}
}
