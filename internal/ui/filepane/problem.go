package filepane

import (
	"errors"
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/lang"

	"github.com/psrpinto/roger/internal/files"
)

// describe returns failed, which says what failed, followed by why err
// happened, in plain words. It logs errors it can't explain.
func describe(failed string, err error) string {
	var reason string
	switch files.ProblemOf(err) {
	case files.Cancelled:
		return failed
	case files.NotFound:
		reason = lang.L("It isn't there any more.")
	case files.AlreadyExists:
		reason = lang.L("Something with that name is already there.")
	case files.Denied:
		reason = lang.L("Access was denied.")
	case files.NoSpace:
		reason = lang.L("There's no space left.")
	case files.ReadOnly:
		reason = lang.L("That place is read-only.")
	case files.OtherDrive:
		reason = lang.L("It can't be moved to another drive.")
	case files.Refused:
		reason = lang.L("The MPC refused. That place may be read-only, or full.")
	case files.Lost:
		reason = lang.L("The connection to the MPC was lost.")
	case files.BadName:
		var name *files.NameError
		errors.As(err, &name)
		chars := strings.Join(strings.Split(name.Chars, ""), " ")
		reason = lang.L("That place may not accept these characters in names: {{.Chars}}", map[string]any{"Chars": chars})
	default:
		fyne.LogError(failed, err)
		reason = lang.L("Something went wrong.")
	}
	return failed + " " + reason
}
