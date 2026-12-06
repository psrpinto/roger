package permissions

import (
	"net/url"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/lang"

	"github.com/psrpinto/roger-companion/internal/files"
	"github.com/psrpinto/roger-companion/internal/permission"
)

// folderKey is the preference that holds the system's last answer for f:
// allowed or denied, or nothing until the app first reads it. As with local
// network access, the system can't be asked without trying, and trying
// before the user opens the folder would raise the system's alert unasked.
func folderKey(f permission.Folder) string {
	return "permissions.folders." + string(f)
}

const (
	folderAllowed = "allowed"
	folderDenied  = "denied"
)

// SetFolderAllowed records whether the system let the app read f. Call it
// each time the app reads something in f.
func SetFolderAllowed(a fyne.App, f permission.Folder, allowed bool) {
	answer := folderDenied
	if allowed {
		answer = folderAllowed
	}
	a.Preferences().SetString(folderKey(f), answer)
}

// FolderAccess records whether the system let the app read dir, a folder of
// this device, where err is the error reading it gave. If the system
// refused, it returns what to say: how to allow it. It runs off the UI
// goroutine.
func FolderAccess(dir string, err error) string {
	f, ok := permission.FolderOf(dir)
	if !ok || (err != nil && files.ProblemOf(err) != files.Denied) {
		return ""
	}
	if err != nil {
		// The folder's own permissions may be what refused, not the
		// system: the folder macOS asks about tells which. The system has
		// answered for it, so checking doesn't ask again.
		if allowed, checked := permission.CheckFolder(f); !checked || allowed {
			return ""
		}
	}
	a := fyne.CurrentApp()
	SetFolderAllowed(a, f, err == nil)
	if err == nil {
		return ""
	}
	return lang.L("macOS didn't allow the app to open this folder. To allow it, turn on {{.Setting}} under {{.App}} in System Settings › Privacy & Security › Files and Folders, then reopen the app when macOS asks.",
		map[string]any{"Setting": FolderSetting(f), "App": a.Metadata().Name})
}

// FolderSetting returns the name System Settings gives f, under the app in
// Privacy & Security › Files and Folders.
func FolderSetting(f permission.Folder) string {
	switch f {
	case permission.Desktop:
		return lang.L("Desktop Folder")
	case permission.Documents:
		return lang.L("Documents Folder")
	case permission.Downloads:
		return lang.L("Downloads Folder")
	case permission.RemovableVolumes:
		return lang.L("Removable Volumes")
	default:
		return lang.L("Network Volumes")
	}
}

// folderName names f in Settings.
func folderName(f permission.Folder) string {
	switch f {
	case permission.Desktop:
		return lang.L("Desktop folder")
	case permission.Documents:
		return lang.L("Documents folder")
	case permission.Downloads:
		return lang.L("Downloads folder")
	case permission.RemovableVolumes:
		return lang.L("Removable volumes")
	default:
		return lang.L("Network volumes")
	}
}

// OpenFolderSettings opens Files and Folders in System Settings.
func OpenFolderSettings(a fyne.App) {
	u, err := url.Parse(permission.FoldersSettingsURL)
	if err == nil {
		err = a.OpenURL(u)
	}
	if err != nil {
		fyne.LogError("failed to open System Settings", err)
	}
}
