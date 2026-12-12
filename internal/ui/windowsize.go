package ui

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/layout"
)

// The window's size is kept in these preferences. Fyne remembers neither
// the size nor the position, and can't set the position.
const (
	windowWidthKey  = "window.width"
	windowHeightKey = "window.height"
)

var (
	minWindowSize     = fyne.NewSize(640, 480)
	defaultWindowSize = fyne.NewSize(1100, 720)
)

// savedWindowSize returns the size the window was left at, or the default
// size the first time, never smaller than the minimum.
func savedWindowSize(prefs fyne.Preferences) fyne.Size {
	return fyne.NewSize(
		max(float32(prefs.FloatWithFallback(windowWidthKey, float64(defaultWindowSize.Width))), minWindowSize.Width),
		max(float32(prefs.FloatWithFallback(windowHeightKey, float64(defaultWindowSize.Height))), minWindowSize.Height),
	)
}

// sizeKeeper lays out the window's content as a stack, and keeps the
// window's size each time it's laid out, for save to write when the app
// quits. It keeps the canvas's size, not the content's, since on some
// systems the main menu is in the canvas.
type sizeKeeper struct {
	window fyne.Window
	// on is false until the saved size has been restored: before that the
	// content is laid out at its minimum size.
	on   bool
	size fyne.Size
}

func (k *sizeKeeper) MinSize(objects []fyne.CanvasObject) fyne.Size {
	return layout.NewStackLayout().MinSize(objects)
}

func (k *sizeKeeper) Layout(objects []fyne.CanvasObject, size fyne.Size) {
	layout.NewStackLayout().Layout(objects, size)
	// A full-screen window's size isn't one to open at next time.
	if !k.on || k.window.FullScreen() {
		return
	}
	if canvas := k.window.Canvas().Size(); canvas.Width > 0 && canvas.Height > 0 {
		k.size = canvas
	}
}

// save puts the size kept in prefs, if there's one.
func (k *sizeKeeper) save(prefs fyne.Preferences) {
	if k.size.IsZero() {
		return
	}
	prefs.SetFloat(windowWidthKey, float64(k.size.Width))
	prefs.SetFloat(windowHeightKey, float64(k.size.Height))
}
