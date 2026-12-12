package files

import (
	"crypto/rand"
	"io"
	"io/fs"
	"os"
	"path"
	"slices"
	"time"

	"github.com/pkg/sftp"
)

// remote is an MPC's files, over SFTP.
type remote struct {
	c *sftp.Client
}

// Remote returns the files of the MPC c is a session on. They start in its
// internal storage.
func Remote(c *sftp.Client) FS {
	return remote{c}
}

func (r remote) Home() (string, error) {
	if m, err := ReadMounts(r); err == nil && m.Storage != "" {
		return m.Storage, nil
	}
	// Somewhere other than an MPC, such as a test server.
	if wd, err := r.c.Getwd(); err == nil {
		return wd, nil
	}
	return "/", nil
}

func (r remote) ReadDir(dir string) ([]Entry, error) {
	list, err := r.c.ReadDir(dir)
	if err != nil {
		return nil, err
	}
	entries := make([]Entry, 0, len(list))
	for _, info := range list {
		entries = append(entries, r.entry(path.Join(dir, info.Name()), info))
	}
	return entries, nil
}

// entry describes the file at name, whose own info is info.
func (r remote) entry(name string, info fs.FileInfo) Entry {
	e := Entry{Name: info.Name(), Mode: info.Mode(), Size: info.Size(), Modified: info.ModTime()}
	if info.Mode()&fs.ModeSymlink != 0 {
		e.Link = true
		if target, err := r.c.Stat(name); err == nil {
			e.Mode, e.Size, e.Modified = target.Mode(), target.Size(), target.ModTime()
		}
	}
	return e
}

func (r remote) Stat(name string) (Entry, error) {
	info, err := r.c.Lstat(name)
	if err != nil {
		return Entry{}, err
	}
	e := r.entry(name, info)
	// The server names the root ".", or after the path given.
	e.Name = path.Base(name)
	return e, nil
}

func (r remote) Open(name string) (io.ReadCloser, error) {
	return r.c.Open(name)
}

func (r remote) Create(name string) (io.WriteCloser, error) {
	f, err := r.c.Create(name)
	if err != nil {
		return nil, checkName(path.Base(name), err)
	}
	return f, nil
}

func (r remote) Mkdir(name string) error {
	// The MPC's SFTP server doesn't say why a folder couldn't be made.
	if _, err := r.c.Lstat(name); err == nil {
		return &os.PathError{Op: "mkdir", Path: name, Err: fs.ErrExist}
	}
	return checkName(path.Base(name), r.c.Mkdir(name))
}

func (r remote) Rename(from, to string) error {
	if _, err := r.c.Lstat(to); err == nil {
		if !caseOnly(from, to, path.Base, path.Dir) {
			return &os.LinkError{Op: "rename", Old: from, New: to, Err: fs.ErrExist}
		}
		// On a filesystem that ignores case, such as exFAT, to is from.
		// Only listing the folder tells it from another file whose name
		// differs in case, on one that doesn't.
		list, err := r.c.ReadDir(path.Dir(to))
		if err != nil {
			return err
		}
		if slices.ContainsFunc(list, func(info fs.FileInfo) bool { return info.Name() == path.Base(to) }) {
			return &os.LinkError{Op: "rename", Old: from, New: to, Err: fs.ErrExist}
		}
		return r.renameCase(from, to)
	}
	return checkName(path.Base(to), r.c.Rename(from, to))
}

// renameCase renames from to to, which differs only in case, on a filesystem
// that ignores case. The MPC's SFTP server refuses to rename onto a name
// that's there, and on such a filesystem from's own name is, so it goes
// through a temporary name.
func (r remote) renameCase(from, to string) error {
	temp := path.Join(path.Dir(from), "."+path.Base(from)+"."+rand.Text())
	if err := r.c.Rename(from, temp); err != nil {
		return err
	}
	if err := r.c.Rename(temp, to); err != nil {
		_ = r.c.Rename(temp, from)
		return err
	}
	return nil
}

func (r remote) RemoveAll(name string) error {
	return r.c.RemoveAll(name)
}

func (r remote) Chtimes(name string, modified time.Time) error {
	return r.c.Chtimes(name, modified, modified)
}

func (remote) Join(dir, name string) string {
	return path.Join(dir, name)
}

func (remote) Parent(name string) string {
	return path.Dir(name)
}

func (remote) Base(name string) string {
	return path.Base(name)
}
