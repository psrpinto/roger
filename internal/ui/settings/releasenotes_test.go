package settings

import (
	"strings"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/widget"

	"github.com/psrpinto/roger/internal/changelog"
	"github.com/psrpinto/roger/internal/update"
)

// notesText returns the text of the labels and release notes in a view.
func notesText(o fyne.CanvasObject) string {
	switch o := o.(type) {
	case *widget.Label:
		return o.Text + "\n"
	case *widget.RichText:
		return o.String() + "\n"
	case *container.Scroll:
		return notesText(o.Content)
	case *fyne.Container:
		var b strings.Builder
		for _, c := range o.Objects {
			b.WriteString(notesText(c))
		}
		return b.String()
	}
	return ""
}

func TestNotesShowWaitingAndInstalledVersions(t *testing.T) {
	u := newTestUpdates(t, &fakeInstall{})
	installed := changelog.Parse("## [1.0.0] - 2026-11-28\n\nFirst release.\n")

	got := notesText(NewReleaseNotes("1.0.0", installed, u))
	if strings.Contains(got, "Ready to install") || !strings.Contains(got, "1.0.0\n28 Nov 2026\nInstalled\nFirst release.") {
		t.Errorf("without an update:\n%s", got)
	}

	s := &update.Staged{Version: "1.2.0", Changelog: "## [1.2.0] - 2026-12-02\n\nSecond.\n\n## [1.1.0] - 2026-12-01\n\nFirst.\n\n## [1.0.0] - 2026-11-28\n\nFirst release.\n"}
	u.handle(update.Result{Staged: s}, false)
	got = notesText(NewReleaseNotes("1.0.0", installed, u))
	want := []string{"1.2.0\n2 Dec 2026\nReady to install\nSecond.", "1.1.0\n1 Dec 2026\nReady to install\nFirst.", "1.0.0\n28 Nov 2026\nInstalled\nFirst release."}
	last := -1
	for _, w := range want {
		i := strings.Index(got, w)
		if i <= last {
			t.Fatalf("want %q after the previous block in:\n%s", w, got)
		}
		last = i
	}
}
