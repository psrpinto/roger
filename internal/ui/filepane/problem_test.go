package filepane

import (
	"errors"
	"testing"

	"github.com/psrpinto/roger/internal/files"
)

func TestDescribeBadName(t *testing.T) {
	err := &files.NameError{Chars: ":?", Err: errors.New("failure")}
	want := "Couldn't rename it. That place may not accept these characters in names: : ?"
	if got := describe("Couldn't rename it.", err); got != want {
		t.Errorf("describe = %q, want %q", got, want)
	}
}
