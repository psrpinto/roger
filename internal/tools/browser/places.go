package browser

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/lang"

	"github.com/psrpinto/roger/internal/files"
	"github.com/psrpinto/roger/internal/ui/filepane"
)

// mpcPlaces returns the MPC's places in f: its internal storage, its factory
// content, then each drive plugged in, and the whole system if system is true.
func mpcPlaces(f files.FS, system bool) []filepane.Place {
	m, err := files.ReadMounts(f)
	if err != nil {
		fyne.LogError("failed to read the MPC's mounts", err)
	}
	return places(m, system)
}

// places returns the places in m, and the whole system if system is true.
// Factory content is read-only in the app, as it is on the MPC.
func places(m files.Mounts, system bool) []filepane.Place {
	var places []filepane.Place
	if m.Storage != "" {
		places = append(places, filepane.Place{Name: lang.L("Internal storage"), Path: m.Storage, ReadOnly: m.StorageReadOnly})
	}
	if m.Factory != "" {
		places = append(places, filepane.Place{Name: lang.L("Factory content"), Path: m.Factory, ReadOnly: true})
	}
	for _, d := range m.Drives {
		places = append(places, filepane.Place{Name: d.Name, Path: d.Path, ReadOnly: d.ReadOnly})
	}
	if system {
		places = append(places, filepane.Place{Name: lang.L("Whole system"), Path: "/"})
	}
	return places
}
