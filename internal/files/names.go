package files

import (
	"strings"
)

// NameError is a failure to give a file a name that has characters some
// filesystems don't accept, such as exFAT's and FAT's, used by USB drives
// and by some MPCs' internal storage.
type NameError struct {
	// Chars are the characters in the name that may be refused, each once,
	// in the order they first appear.
	Chars string
	Err   error
}

func (e *NameError) Error() string {
	return e.Err.Error()
}

func (e *NameError) Unwrap() error {
	return e.Err
}

// refusedChars are the characters exFAT, FAT and Windows refuse in names.
const refusedChars = `:*?"<>|\`

// checkName returns err, a failure to give a file the name name, as a
// NameError if name has characters some filesystems refuse and nothing else
// explains the failure. These filesystems give no reason of their own.
func checkName(name string, err error) error {
	if err == nil {
		return nil
	}
	if p := ProblemOf(err); p != Refused && p != Other {
		return err
	}
	var chars strings.Builder
	for _, c := range name {
		if strings.ContainsRune(refusedChars, c) && !strings.ContainsRune(chars.String(), c) {
			chars.WriteRune(c)
		}
	}
	if chars.Len() == 0 {
		return err
	}
	return &NameError{Chars: chars.String(), Err: err}
}

// caseOnly says whether renaming from to to only changes the case of the
// name, base returning a path's last element and parent the folder it's in.
func caseOnly(from, to string, base, parent func(string) string) bool {
	return from != to && parent(from) == parent(to) && strings.EqualFold(base(from), base(to))
}
