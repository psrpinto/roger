package browser

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/lang"

	"github.com/psrpinto/roger-companion/internal/files"
	"github.com/psrpinto/roger-companion/internal/ui/filepane"
)

// mpcPlaces returns the MPC's places in f: its internal storage, its factory
// content, then each drive plugged in, and the whole system if system is true.
func mpcPlaces(f files.FS, system bool) []filepane.Place {
	var places []filepane.Place
	if e, err := f.Stat(files.InternalStorage); err == nil && e.Dir() {
		places = append(places, filepane.Place{Name: lang.L("Internal storage"), Path: files.InternalStorage})
	}
	if e, err := f.Stat(files.FactoryContent); err == nil && e.Dir() {
		places = append(places, filepane.Place{Name: lang.L("Factory content"), Path: files.FactoryContent, ReadOnly: true})
	}
	drives, err := files.Drives(f)
	if err != nil {
		fyne.LogError("failed to list the MPC's drives", err)
	}
	for _, d := range drives {
		places = append(places, filepane.Place{Name: d.Name, Path: d.Path})
	}
	if system {
		places = append(places, filepane.Place{Name: lang.L("Whole system"), Path: "/"})
	}
	return places
}
