package settings

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"
	"fyne.io/fyne/v2/widget"

	"github.com/psrpinto/roger/internal/update"
)

type fakeInstall struct {
	canUpdate, verify, apply error
	applied                  []*update.Staged
}

func (f *fakeInstall) CanUpdate() error            { return f.canUpdate }
func (f *fakeInstall) Verify(*update.Staged) error { return f.verify }
func (f *fakeInstall) Relaunch() error             { return nil }
func (f *fakeInstall) Apply(s *update.Staged) error {
	f.applied = append(f.applied, s)
	return f.apply
}
func (f *fakeInstall) MoveToApplications() (*update.Install, error) {
	return nil, errors.ErrUnsupported
}

func newTestUpdates(t *testing.T, install *fakeInstall) *Updates {
	u := newUpdates(context.Background(), test.NewTempApp(t), nil, nil)
	u.install = install
	return u
}

// texts returns the text of the labels and buttons in o.
func texts(o fyne.CanvasObject) string {
	switch o := o.(type) {
	case *widget.Label:
		return o.Text + "\n"
	case *widget.Button:
		return "[" + o.Text + "]\n"
	case *fyne.Container:
		var b strings.Builder
		for _, c := range o.Objects {
			b.WriteString(texts(c))
		}
		return b.String()
	}
	return ""
}

func staged(version string) update.Result {
	return update.Result{Staged: &update.Staged{Version: version, NotesURL: "https://example.com", Path: "/staged"}}
}

func TestUpdateReadyToInstall(t *testing.T) {
	install := &fakeInstall{}
	u := newTestUpdates(t, install)
	var available []bool
	u.OnAvailable = func(a bool) { available = append(available, a) }

	u.handle(staged("1.1.0"), false)
	u.handle(staged("1.1.0"), false)
	if got := texts(u.status); !strings.Contains(got, "1.1.0 is ready to install") || !strings.Contains(got, "[Restart now]") {
		t.Errorf("status:\n%s", got)
	}
	if fmt.Sprint(available) != "[true]" {
		t.Errorf("OnAvailable got %v, want [true]", available)
	}

	u.ApplyPending()
	u.ApplyPending()
	if len(install.applied) != 1 || install.applied[0].Version != "1.1.0" {
		t.Errorf("applied %v, want 1.1.0 once", install.applied)
	}
}

func TestUpdateThatCantBeInstalled(t *testing.T) {
	for _, tc := range []struct {
		err    error
		button string
	}{
		{update.ErrNotInApplications, "[Move now]"},
		{fmt.Errorf("%w: permission denied", update.ErrNotWritable), "[Download]"},
	} {
		install := &fakeInstall{canUpdate: tc.err}
		u := newTestUpdates(t, install)
		u.handle(staged("1.1.0"), false)
		if got := texts(u.status); !strings.Contains(got, "1.1.0 is available") || !strings.Contains(got, tc.button) {
			t.Errorf("%v: status:\n%s", tc.err, got)
		}
		u.ApplyPending()
		if len(install.applied) != 0 {
			t.Errorf("%v: applied an update that can't be installed", tc.err)
		}
	}
}

func TestUpdateThatFailsVerification(t *testing.T) {
	install := &fakeInstall{verify: fmt.Errorf("%w: codesign", update.ErrVerification)}
	u := newTestUpdates(t, install)
	u.OnAvailable = func(bool) { t.Error("OnAvailable called for a rejected update") }

	u.handle(staged("1.1.0"), false)
	if got := texts(u.status); !strings.Contains(got, "failed verification") {
		t.Errorf("status:\n%s", got)
	}
	u.ApplyPending()
	if len(install.applied) != 0 {
		t.Error("applied a rejected update")
	}
}

func TestCheckResults(t *testing.T) {
	for _, tc := range []struct {
		r      update.Result
		manual bool
		want   string
	}{
		{update.Result{}, true, "You're up to date."},
		{update.Result{}, false, ""},
		{update.Result{Err: update.ErrNoInfo}, true, "No update information is available."},
		{update.Result{Err: update.ErrNoInfo}, false, ""},
		{update.Result{Err: errors.New("offline")}, true, "Couldn't check for updates. Make sure this device is connected to the internet, then try again."},
		{update.Result{Err: errors.New("offline")}, false, ""},
	} {
		u := newTestUpdates(t, &fakeInstall{})
		u.handle(tc.r, tc.manual)
		if u.result.Text != tc.want {
			t.Errorf("%+v, manual %v: got %q, want %q", tc.r, tc.manual, u.result.Text, tc.want)
		}
	}
}

func TestNoUpdateClearsReadyOne(t *testing.T) {
	install := &fakeInstall{}
	u := newTestUpdates(t, install)
	var available []bool
	u.OnAvailable = func(a bool) { available = append(available, a) }
	u.handle(staged("1.1.0"), false)
	u.handle(update.Result{}, false)
	if fmt.Sprint(available) != "[true false]" {
		t.Errorf("OnAvailable got %v, want [true false]", available)
	}
	if got := texts(u.status); got != "" {
		t.Errorf("status:\n%s", got)
	}
	u.ApplyPending()
	if len(install.applied) != 0 {
		t.Error("applied an update that's gone")
	}
}

func TestChecksUpdates(t *testing.T) {
	for _, tt := range []struct {
		meta fyne.AppMetadata
		want bool
	}{
		{fyne.AppMetadata{Release: true, Version: "0.1.0"}, true},
		{fyne.AppMetadata{Release: true, Version: "0.0.0"}, false},
		{fyne.AppMetadata{Release: false, Version: "0.1.0"}, false},
		{fyne.AppMetadata{Release: false, Version: "0.0.0"}, false},
	} {
		if got := checksUpdates(tt.meta); got != tt.want {
			t.Errorf("checksUpdates(Release: %v, Version: %s) = %v, want %v", tt.meta.Release, tt.meta.Version, got, tt.want)
		}
	}
}
