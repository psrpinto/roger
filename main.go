package main

import (
	"context"
	"embed"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"
	"fyne.io/fyne/v2/lang"

	"github.com/psrpinto/roger/internal/ui"
	"github.com/psrpinto/roger/internal/ui/settings"
	apptheme "github.com/psrpinto/roger/internal/ui/theme"
)

//go:embed translations/*.json
var translationsFS embed.FS

//go:embed CHANGELOG.md
var changes string

func main() {
	a := app.New()
	a.Settings().SetTheme(apptheme.New())

	if err := lang.AddTranslationsFS(translationsFS, "translations"); err != nil {
		fyne.LogError("failed to load translations", err)
	}

	ctx, cancel := context.WithCancel(context.Background())
	updates := settings.NewUpdates(ctx, a)
	w := ui.NewWindow(ctx, a, updates, changes)
	// Fyne writes the preferences once this hook has run, however the app
	// quits.
	a.Lifecycle().SetOnStopped(func() {
		w.SaveSize()
		cancel()
	})
	updates.OnAvailable = w.SetUpdateAvailable
	updates.OnReleaseNotes = w.ShowReleaseNotes
	updates.Start()

	w.ShowAndRun()
	updates.ApplyPending()
}
