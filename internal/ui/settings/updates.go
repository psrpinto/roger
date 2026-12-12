package settings

import (
	"context"
	"errors"
	"io/fs"
	"net/url"
	"os"
	"path/filepath"
	"sync"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/lang"
	"fyne.io/fyne/v2/widget"

	"github.com/psrpinto/roger/internal/update"
)

// Preference keys.
const (
	lastCheckKey = "update.lastCheck"
	autoCheckKey = "update.autoCheck"
)

// installer is what Updates needs from an update.Install.
type installer interface {
	CanUpdate() error
	Verify(*update.Staged) error
	Apply(*update.Staged) error
	Relaunch() error
	MoveToApplications() (*update.Install, error)
}

// Updates runs update checks and shows their state in the Updates section of
// Settings.
type Updates struct {
	// OnAvailable is called with true when a check finds a new version, and
	// with false once there's no new version to show.
	OnAvailable func(bool)
	// OnReleaseNotes is called to show the release notes.
	OnReleaseNotes func()

	app     fyne.App
	ctx     context.Context
	updater *update.Updater // nil in development builds
	install installer       // nil if the installation is unknown

	// ready is a verified update that can be installed. A check can finish
	// while the app quits, so it's guarded by mu.
	mu    sync.Mutex
	ready *update.Staged

	// waiting is the new version shown, or nil if there's none, and
	// waitingReady whether it can be installed.
	waiting      *update.Staged
	waitingReady bool

	lastChecked *widget.Label
	check       *widget.Button
	result      *widget.Label
	status      *fyne.Container
}

// NewUpdates returns the update state of app. Checks stop when ctx is done.
// Only packaged release builds check for updates.
func NewUpdates(ctx context.Context, app fyne.App) *Updates {
	meta := app.Metadata()
	if !checksUpdates(meta) {
		return newUpdates(ctx, app, nil, nil)
	}

	install, err := update.CurrentInstall()
	if err != nil {
		fyne.LogError("unknown installation, updates can only be downloaded", err)
	} else {
		if err := install.Cleanup(); err != nil {
			fyne.LogError("failed to clean up after the last update", err)
		}
		if err := install.RecordVersion(meta.ID, meta.Version); err != nil {
			fyne.LogError("failed to record the version for Windows", err)
		}
	}

	keys, err := update.TrustedKeys()
	if err != nil {
		fyne.LogError("failed to load update keys", err)
		return newUpdates(ctx, app, nil, nil)
	}
	cache, err := os.UserCacheDir()
	if err != nil {
		fyne.LogError("no cache directory for updates", err)
		return newUpdates(ctx, app, nil, nil)
	}
	manifestURL := os.Getenv("UPDATE_URL")
	if manifestURL == "" {
		manifestURL = update.DefaultURL(meta.Custom["Repo"])
	}

	updater := &update.Updater{
		Checker: &update.Checker{ManifestURL: manifestURL, Keys: keys, Current: meta.Version},
		Dir:     filepath.Join(cache, app.UniqueID(), "updates"),
		AppName: meta.Name,
	}
	return newUpdates(ctx, app, updater, install)
}

// checksUpdates says whether a build with meta checks for updates: release
// builds of a released version. A release build packaged locally has the
// version 0.0.0, older than every release, so it's a development build too.
func checksUpdates(meta fyne.AppMetadata) bool {
	return meta.Release && meta.Version != "0.0.0"
}

// newUpdates returns the update state of app. updater is nil in development
// builds, and install is nil if the running installation is unknown, in
// which case updates can only be downloaded.
func newUpdates(ctx context.Context, app fyne.App, updater *update.Updater, install *update.Install) *Updates {
	u := &Updates{
		app:         app,
		ctx:         ctx,
		updater:     updater,
		lastChecked: widget.NewLabel(""),
		result:      widget.NewLabel(""),
		status:      container.NewVBox(),
	}
	if install != nil {
		u.install = install
	}
	u.result.Wrapping = fyne.TextWrapWord
	u.check = widget.NewButton(lang.L("Check now"), u.checkNow)
	u.showLastCheck()
	return u
}

// Start shows the update an earlier check found, if it's still waiting, and
// runs automatic checks in the background.
func (u *Updates) Start() {
	if u.updater == nil {
		return
	}
	go func() {
		if s := u.updater.Pending(); s != nil {
			u.handle(update.Result{Staged: s}, false)
		}
		u.updater.Run(u.ctx, u.schedule())
	}()
}

// ApplyPending installs the update that's ready, if any. Call it once the
// app has stopped.
func (u *Updates) ApplyPending() {
	u.mu.Lock()
	s := u.ready
	u.ready = nil
	u.mu.Unlock()
	if s == nil {
		return
	}
	if err := u.install.Apply(s); err != nil {
		fyne.LogError("failed to install the update", err)
	}
}

// View is the Updates section of Settings.
func (u *Updates) View() fyne.CanvasObject {
	meta := u.app.Metadata()
	version := widget.NewLabel(lang.L("Version {{.Version}}", map[string]string{"Version": meta.Version}))
	notes := widget.NewButton(lang.L("Release notes"), func() {
		if u.OnReleaseNotes != nil {
			u.OnReleaseNotes()
		}
	})
	if u.updater == nil {
		return container.NewVBox(version, widget.NewLabel(lang.L("Updates are off in development builds.")), container.NewHBox(notes))
	}

	prefs := u.app.Preferences()
	auto := widget.NewCheck(lang.L("Automatically check for updates"), nil)
	auto.SetChecked(prefs.BoolWithFallback(autoCheckKey, true))
	auto.OnChanged = func(on bool) { prefs.SetBool(autoCheckKey, on) }

	return container.NewVBox(
		version,
		u.lastChecked,
		container.NewBorder(nil, nil, container.NewHBox(u.check, notes), nil, u.result),
		auto,
		u.status,
	)
}

func (u *Updates) schedule() update.Schedule {
	prefs := u.app.Preferences()
	return update.Schedule{
		Now:       time.Now,
		LastCheck: u.lastCheck,
		SetLastCheck: func(t time.Time) {
			prefs.SetString(lastCheckKey, t.UTC().Format(time.RFC3339))
		},
		Enabled:  func() bool { return prefs.BoolWithFallback(autoCheckKey, true) },
		OnResult: func(r update.Result) { u.handle(r, false) },
	}
}

func (u *Updates) lastCheck() time.Time {
	t, _ := time.Parse(time.RFC3339, u.app.Preferences().String(lastCheckKey))
	return t
}

func (u *Updates) showLastCheck() {
	t := u.lastCheck()
	if t.IsZero() {
		u.lastChecked.SetText(lang.L("Not checked yet"))
		return
	}
	u.lastChecked.SetText(lang.L("Last checked {{.When}}", map[string]string{"When": t.Local().Format("2 Jan 2006, 15:04")}))
}

func (u *Updates) checkNow() {
	u.check.Disable()
	u.setResult(lang.L("Checking…"), widget.MediumImportance)
	go func() {
		r := u.updater.CheckNow(u.ctx, u.schedule())
		if u.ctx.Err() == nil {
			u.handle(r, true)
		}
	}()
}

// handle shows the result of a check, from the checking goroutine. manual
// is true for "Check now", whose outcome is always shown; automatic checks
// only show what the user needs to act on.
func (u *Updates) handle(r update.Result, manual bool) {
	var canInstall error
	if r.Staged != nil {
		if u.install == nil {
			canInstall = update.ErrNotWritable
		} else if err := u.install.Verify(r.Staged); err != nil {
			r = update.Result{Err: err}
		} else {
			canInstall = u.install.CanUpdate()
		}
	}

	u.mu.Lock()
	switch {
	case r.Staged != nil && canInstall == nil:
		u.ready = r.Staged
	case r.Staged != nil, r.Err == nil, errors.Is(r.Err, update.ErrVerification):
		u.ready = nil
	}
	u.mu.Unlock()

	fyne.Do(func() { u.show(r, canInstall, manual) })
}

func (u *Updates) show(r update.Result, canInstall error, manual bool) {
	u.showLastCheck()
	if manual {
		u.check.Enable()
		u.setResult("", widget.MediumImportance)
	}
	switch {
	case r.Staged != nil:
		u.showFound(r.Staged, canInstall)
		u.setWaiting(r.Staged, canInstall == nil)
	case errors.Is(r.Err, update.ErrVerification):
		fyne.LogError("an update failed verification", r.Err)
		u.setWaiting(nil, false)
		u.setStatus(wrapped(lang.L("An update failed verification and was discarded.")))
	case r.Err == nil:
		u.setWaiting(nil, false)
		u.setStatus()
		if manual {
			u.setResult(lang.L("You're up to date."), widget.SuccessImportance)
		}
	case errors.Is(r.Err, update.ErrNoInfo):
		if manual {
			u.setResult(lang.L("No update information is available."), widget.MediumImportance)
		}
	default:
		if manual {
			fyne.LogError("update check failed", r.Err)
			u.setResult(lang.L("Couldn't check for updates. Make sure this device is connected to the internet, then try again."), widget.MediumImportance)
		}
	}
}

// showFound shows a new version, and how to install it.
func (u *Updates) showFound(s *update.Staged, canInstall error) {
	meta := u.app.Metadata()
	data := map[string]string{"Version": s.Version, "Current": meta.Version}
	message := wrapped("")

	switch {
	case canInstall == nil:
		message.SetText(lang.L("Restart to update (you're on {{.Current}}).", data))
		restart := widget.NewButton(lang.L("Restart now"), nil)
		restart.Importance = widget.HighImportance
		restart.OnTapped = func() { u.restart(s, restart, message) }
		u.setStatus(title(lang.L("Version {{.Version}} is ready to install", data)), message, container.NewHBox(restart))
	case errors.Is(canInstall, update.ErrNotInApplications):
		message.SetText(lang.L("Move the app to Applications to receive updates."))
		move := widget.NewButton(lang.L("Move now"), nil)
		move.Importance = widget.HighImportance
		move.OnTapped = func() { u.move(move, message) }
		u.setStatus(title(lang.L("Version {{.Version}} is available", data)), message, container.NewHBox(move))
	default:
		if !errors.Is(canInstall, update.ErrNotWritable) {
			fyne.LogError("can't install updates", canInstall)
		}
		message.SetText(lang.L("Updates can't be installed where the app is. Download the new version to install it."))
		download := widget.NewButton(lang.L("Download"), func() { u.openURL(s.NotesURL) })
		download.Importance = widget.HighImportance
		u.setStatus(title(lang.L("Version {{.Version}} is available", data)), message, container.NewHBox(download))
	}
}

// restart installs s and relaunches the app.
func (u *Updates) restart(s *update.Staged, button *widget.Button, message *widget.Label) {
	button.Disable()
	u.mu.Lock()
	u.ready = nil
	u.mu.Unlock()
	go func() {
		applyErr := u.install.Apply(s)
		var relaunchErr error
		if applyErr == nil {
			relaunchErr = u.install.Relaunch()
		}
		fyne.Do(func() {
			data := map[string]string{"Version": s.Version}
			switch {
			case errors.Is(applyErr, update.ErrVerification):
				fyne.LogError("an update failed verification", applyErr)
				u.setWaiting(nil, false)
				u.setStatus(wrapped(lang.L("An update failed verification and was discarded.")))
			case applyErr != nil:
				fyne.LogError("failed to install the update", applyErr)
				message.SetText(lang.L("Couldn't install the update. Try again later."))
				u.mu.Lock()
				u.ready = s
				u.mu.Unlock()
				button.Enable()
			case relaunchErr != nil:
				fyne.LogError("failed to relaunch", relaunchErr)
				u.setStatus(wrapped(lang.L("Version {{.Version}} is installed. Quit and reopen the app to start using it.", data)))
			default:
				u.app.Quit()
			}
		})
	}()
}

// move copies the app to Applications and relaunches the copy.
func (u *Updates) move(button *widget.Button, message *widget.Label) {
	button.Disable()
	go func() {
		moved, err := u.install.MoveToApplications()
		if err == nil {
			// So the copy checks for updates right after it starts.
			u.app.Preferences().RemoveValue(lastCheckKey)
			err = moved.Relaunch()
		}
		fyne.Do(func() {
			if err == nil {
				u.app.Quit()
				return
			}
			button.Enable()
			if errors.Is(err, fs.ErrExist) {
				message.SetText(lang.L("Applications already has a copy of the app. Quit this one and open that one."))
				return
			}
			fyne.LogError("failed to move the app to Applications", err)
			message.SetText(lang.L("Couldn't move the app to Applications. Drag it there in Finder instead."))
		})
	}()
}

// setWaiting records the new version shown, and calls OnAvailable when
// whether there's one changes.
func (u *Updates) setWaiting(s *update.Staged, ready bool) {
	changed := (u.waiting == nil) != (s == nil)
	u.waiting, u.waitingReady = s, ready
	if changed && u.OnAvailable != nil {
		u.OnAvailable(s != nil)
	}
}

// Waiting returns the new version shown, or nil if there's none, and
// whether it can be installed. Call it on the UI goroutine.
func (u *Updates) Waiting() (s *update.Staged, ready bool) {
	return u.waiting, u.waitingReady
}

// setResult shows the outcome of a check, in importance's colour.
func (u *Updates) setResult(text string, importance widget.Importance) {
	u.result.Importance = importance
	u.result.SetText(text)
}

func (u *Updates) setStatus(objects ...fyne.CanvasObject) {
	u.status.Objects = objects
	u.status.Refresh()
}

func (u *Updates) openURL(s string) {
	link, err := url.Parse(s)
	if err != nil {
		fyne.LogError("bad URL", err)
		return
	}
	if err := u.app.OpenURL(link); err != nil {
		fyne.LogError("failed to open "+s, err)
	}
}

func title(text string) *widget.Label {
	return widget.NewLabelWithStyle(text, fyne.TextAlignLeading, fyne.TextStyle{Bold: true})
}

func wrapped(text string) *widget.Label {
	l := widget.NewLabel(text)
	l.Wrapping = fyne.TextWrapWord
	return l
}
