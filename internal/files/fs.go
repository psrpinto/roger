// Package files lists, copies and changes files on this device and on an
// MPC, through one interface for both.
package files

import (
	"context"
	"errors"
	"io"
	"io/fs"
	"net"
	"syscall"
	"time"

	"github.com/pkg/sftp"
)

// Entry is a file or folder.
type Entry struct {
	Name string
	// Mode is the mode of what a link points to, or of the link itself if
	// it points nowhere.
	Mode fs.FileMode
	// Link says the entry is a symbolic link.
	Link bool
	// Hidden says the system hides the entry, as macOS's hidden flag and
	// Windows's hidden attribute do. Names starting with a dot aren't
	// marked.
	Hidden   bool
	Size     int64
	Modified time.Time
}

// Dir says the entry is a folder, or a link to one.
func (e Entry) Dir() bool {
	return e.Mode.IsDir()
}

// FS is the files of this device or of an MPC. Paths are absolute, in the
// FS's own form: Join, Parent and Base take them apart and put them together.
type FS interface {
	// Home is the folder to start in.
	Home() (string, error)
	// ReadDir lists dir, in no particular order.
	ReadDir(dir string) ([]Entry, error)
	// Stat describes name, following links.
	Stat(name string) (Entry, error)
	// Open opens the file name for reading.
	Open(name string) (io.ReadCloser, error)
	// Create creates the file name, or empties it if it exists.
	Create(name string) (io.WriteCloser, error)
	// Mkdir creates the folder name. It fails with fs.ErrExist if
	// something has that name.
	Mkdir(name string) error
	// Rename renames from to to. It fails with fs.ErrExist if something
	// has to's name.
	Rename(from, to string) error
	// RemoveAll removes name, and everything in it if it's a folder. It
	// removes links, not what they point to.
	RemoveAll(name string) error
	// Chtimes sets name's modification time.
	Chtimes(name string, modified time.Time) error
	// Join returns the path of name in dir.
	Join(dir, name string) string
	// Parent returns the folder name is in, or name itself at the root.
	Parent(name string) string
	// Base returns name's last element.
	Base(name string) string
}

// Problem is a kind of failure, which says what to tell the user.
type Problem int

const (
	// Other is any failure not listed below.
	Other Problem = iota
	// Cancelled means the user cancelled.
	Cancelled
	// NotFound means the file or folder doesn't exist.
	NotFound
	// AlreadyExists means something already has that name.
	AlreadyExists
	// Denied means the user isn't allowed.
	Denied
	// NoSpace means there's no space left.
	NoSpace
	// ReadOnly means the place can't be changed.
	ReadOnly
	// OtherDrive means a rename would move a file to another drive.
	OtherDrive
	// Refused means the MPC refused without saying why. Its SFTP server
	// reports a read-only place or a full disk this way.
	Refused
	// Lost means the connection to the MPC ended.
	Lost
	// BadName means the name has characters the place may not accept,
	// which a NameError lists.
	BadName
)

// ProblemOf says what kind of failure err is.
func ProblemOf(err error) Problem {
	var status *sftp.StatusError
	var name *NameError
	switch {
	case errors.Is(err, context.Canceled):
		return Cancelled
	case errors.As(err, &name):
		return BadName
	case errors.Is(err, fs.ErrNotExist):
		return NotFound
	case errors.Is(err, fs.ErrExist):
		return AlreadyExists
	case errors.Is(err, fs.ErrPermission):
		return Denied
	case errors.Is(err, syscall.ENOSPC):
		return NoSpace
	case errors.Is(err, syscall.EROFS):
		return ReadOnly
	case errors.Is(err, syscall.EXDEV):
		return OtherDrive
	case errors.As(err, &status):
		switch status.FxCode() {
		case sftp.ErrSSHFxNoSuchFile:
			return NotFound
		case sftp.ErrSSHFxPermissionDenied:
			return Denied
		case sftp.ErrSSHFxNoConnection, sftp.ErrSSHFxConnectionLost:
			return Lost
		case sftp.ErrSSHFxFailure:
			return Refused
		}
	case errors.Is(err, sftp.ErrSSHFxConnectionLost), errors.Is(err, io.EOF),
		errors.Is(err, io.ErrUnexpectedEOF), errors.Is(err, net.ErrClosed):
		return Lost
	}
	return Other
}

// Exists says whether something has the name name in f.
func Exists(f FS, name string) (bool, error) {
	_, err := f.Stat(name)
	if err == nil {
		return true, nil
	}
	if ProblemOf(err) == NotFound {
		return false, nil
	}
	return false, err
}
