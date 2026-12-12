package ui

import (
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/test"
)

func TestSavedWindowSize(t *testing.T) {
	prefs := test.NewTempApp(t).Preferences()
	if got := savedWindowSize(prefs); got != defaultWindowSize {
		t.Errorf("first launch: got %v, want %v", got, defaultWindowSize)
	}
	prefs.SetFloat(windowWidthKey, 1300)
	prefs.SetFloat(windowHeightKey, 200)
	if got, want := savedWindowSize(prefs), fyne.NewSize(1300, minWindowSize.Height); got != want {
		t.Errorf("got %v, want %v", got, want)
	}
}

func TestSizeKeeper(t *testing.T) {
	a := test.NewTempApp(t)
	prefs := a.Preferences()
	w := a.NewWindow("")
	keeper := &sizeKeeper{window: w}
	w.SetContent(container.New(keeper, canvas.NewRectangle(nil)))

	w.Resize(fyne.NewSize(700, 500))
	keeper.save(prefs)
	if got := prefs.FloatWithFallback(windowWidthKey, -1); got != -1 {
		t.Fatalf("saved width %v before the saved size was restored", got)
	}

	keeper.on = true
	w.Resize(fyne.NewSize(1200, 800))
	w.Resize(fyne.NewSize(900, 600))
	if got := prefs.FloatWithFallback(windowWidthKey, -1); got != -1 {
		t.Fatalf("saved width %v before save", got)
	}
	keeper.save(prefs)
	if got := savedWindowSize(prefs); got != fyne.NewSize(900, 600) {
		t.Errorf("saved %v, want 900x600", got)
	}
}
