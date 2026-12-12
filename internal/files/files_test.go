package files

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"

	"github.com/pkg/sftp"
)

// mtime is the modification time the test files get.
var mtime = time.Date(2026, 11, 5, 9, 20, 0, 0, time.UTC)

// write creates the file name in dir, with content, and its parents.
func write(t *testing.T, dir, name, content string) {
	t.Helper()
	p := filepath.Join(dir, name)
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.Chtimes(p, mtime, mtime); err != nil {
		t.Fatal(err)
	}
}

// read returns the content of the file name in dir.
func read(t *testing.T, dir, name string) string {
	t.Helper()
	b, err := os.ReadFile(filepath.Join(dir, name))
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

// remoteFS returns this computer's files over SFTP, through a server in the
// test.
func remoteFS(t *testing.T) FS {
	t.Helper()
	clientRead, serverWrite := io.Pipe()
	serverRead, clientWrite := io.Pipe()
	server, err := sftp.NewServer(struct {
		io.Reader
		io.WriteCloser
	}{serverRead, serverWrite})
	if err != nil {
		t.Fatal(err)
	}
	go func() { _ = server.Serve() }()
	client, err := sftp.NewClientPipe(clientRead, clientWrite, sftp.UseConcurrentWrites(true))
	if err != nil {
		t.Fatal(err)
	}
	// Closing the server's end ends the client's.
	t.Cleanup(func() {
		server.Close()
		client.Close()
	})
	return Remote(client)
}

// systems are the ways to reach the files, each tested both ways.
func systems(t *testing.T) map[string][2]FS {
	return map[string][2]FS{
		"local to local":   {Local(), Local()},
		"upload":           {Local(), remoteFS(t)},
		"download":         {remoteFS(t), Local()},
		"remote to remote": {remoteFS(t), remoteFS(t)},
	}
}

func TestCopyFolder(t *testing.T) {
	for name, fss := range systems(t) {
		t.Run(name, func(t *testing.T) {
			src, dst := t.TempDir(), t.TempDir()
			big := string(bytes.Repeat([]byte("x"), 1<<20))
			write(t, src, "Project/Kit.xpj", "kit")
			write(t, src, "Project/Samples/Kick.wav", big)
			write(t, src, "Project/Empty/.keep", "")
			if err := os.Symlink(filepath.Join(src, "Project"), filepath.Join(src, "Project", "Loop")); err != nil {
				t.Fatal(err)
			}
			for _, p := range []string{"Project/Samples", "Project/Empty", "Project"} {
				if err := os.Chtimes(filepath.Join(src, p), mtime, mtime); err != nil {
					t.Fatal(err)
				}
			}

			var reports []Progress
			err := Copy(context.Background(), fss[0], []string{filepath.Join(src, "Project")}, fss[1], dst, func(p Progress) {
				if !p.Counting {
					reports = append(reports, p)
				}
			})
			if err != nil {
				t.Fatal(err)
			}
			if got := read(t, dst, "Project/Kit.xpj"); got != "kit" {
				t.Errorf("Kit.xpj = %q", got)
			}
			if got := read(t, dst, "Project/Samples/Kick.wav"); got != big {
				t.Errorf("Kick.wav has %d bytes, want %d", len(got), len(big))
			}
			if _, err := os.Lstat(filepath.Join(dst, "Project", "Loop")); !errors.Is(err, fs.ErrNotExist) {
				t.Errorf("the link to a folder was copied: %v", err)
			}
			for _, p := range []string{"Project", "Project/Samples", "Project/Kit.xpj"} {
				info, err := os.Stat(filepath.Join(dst, p))
				if err != nil || !info.ModTime().Equal(mtime) {
					t.Errorf("%s: modified %v (%v), want %v", p, info.ModTime(), err, mtime)
				}
			}
			first, last := reports[0], reports[len(reports)-1]
			want := Progress{Files: 3, Bytes: int64(len(big)) + 3}
			if first != want {
				t.Errorf("first progress %+v, want %+v", first, want)
			}
			want.FilesDone, want.BytesDone = 3, want.Bytes
			if last != want {
				t.Errorf("last progress %+v, want %+v", last, want)
			}
		})
	}
}

func TestCopyMerges(t *testing.T) {
	for name, fss := range systems(t) {
		t.Run(name, func(t *testing.T) {
			src, dst := t.TempDir(), t.TempDir()
			write(t, src, "Project/Kit.xpj", "new")
			write(t, dst, "Project/Kit.xpj", "old")
			write(t, dst, "Project/Other.xpj", "other")
			if err := Copy(context.Background(), fss[0], []string{filepath.Join(src, "Project")}, fss[1], dst, func(Progress) {}); err != nil {
				t.Fatal(err)
			}
			if got := read(t, dst, "Project/Kit.xpj"); got != "new" {
				t.Errorf("Kit.xpj = %q, want it replaced", got)
			}
			if got := read(t, dst, "Project/Other.xpj"); got != "other" {
				t.Errorf("Other.xpj = %q, want it kept", got)
			}
		})
	}
}

func TestCopySeveral(t *testing.T) {
	for name, fss := range systems(t) {
		t.Run(name, func(t *testing.T) {
			src, dst := t.TempDir(), t.TempDir()
			write(t, src, "Kick.wav", "kick")
			write(t, src, "Project/Kit.xpj", "kit")
			var last Progress
			err := Copy(context.Background(), fss[0], []string{filepath.Join(src, "Kick.wav"), filepath.Join(src, "Project")}, fss[1], dst, func(p Progress) {
				last = p
			})
			if err != nil {
				t.Fatal(err)
			}
			if got := read(t, dst, "Kick.wav"); got != "kick" {
				t.Errorf("Kick.wav = %q", got)
			}
			if got := read(t, dst, "Project/Kit.xpj"); got != "kit" {
				t.Errorf("Kit.xpj = %q", got)
			}
			if want := (Progress{Files: 2, FilesDone: 2, Bytes: 7, BytesDone: 7}); last != want {
				t.Errorf("last progress %+v, want %+v", last, want)
			}
		})
	}
}

// TestCopyReportsSeldom checks that a copy of many small files reports
// progress every 100 ms at most, besides once it has counted and once it's
// done.
func TestCopyReportsSeldom(t *testing.T) {
	src, dst := t.TempDir(), t.TempDir()
	for i := range 500 {
		write(t, src, fmt.Sprintf("Samples/%03d.wav", i), "x")
	}
	reports := 0
	start := time.Now()
	if err := Copy(context.Background(), Local(), []string{filepath.Join(src, "Samples")}, Local(), dst, func(Progress) { reports++ }); err != nil {
		t.Fatal(err)
	}
	if most := 3 + int(time.Since(start)/every); reports > most {
		t.Errorf("%d reports, want %d at most", reports, most)
	}
}

func TestCopyCancelled(t *testing.T) {
	for name, fss := range systems(t) {
		t.Run(name, func(t *testing.T) {
			src, dst := t.TempDir(), t.TempDir()
			write(t, src, "Kick.wav", string(bytes.Repeat([]byte("x"), 1<<20)))
			ctx, cancel := context.WithCancel(context.Background())
			// Cancelled once it has counted, before it copies anything.
			err := Copy(ctx, fss[0], []string{filepath.Join(src, "Kick.wav")}, fss[1], dst, func(p Progress) {
				if !p.Counting {
					cancel()
				}
			})
			if ProblemOf(err) != Cancelled {
				t.Fatalf("Copy = %v, want it cancelled", err)
			}
			if _, err := os.Stat(filepath.Join(dst, "Kick.wav")); !errors.Is(err, fs.ErrNotExist) {
				t.Errorf("the unfinished file was kept: %v", err)
			}
		})
	}
}

func TestChanges(t *testing.T) {
	for name, f := range map[string]FS{"local": Local(), "remote": remoteFS(t)} {
		t.Run(name, func(t *testing.T) {
			dir := t.TempDir()
			write(t, dir, "Kit.xpj", "kit")
			write(t, dir, "Project/Song.xpj", "song")

			if err := f.Mkdir(f.Join(dir, "Samples")); err != nil {
				t.Fatal(err)
			}
			if err := f.Mkdir(f.Join(dir, "Samples")); ProblemOf(err) != AlreadyExists {
				t.Errorf("Mkdir of an existing folder = %v, want AlreadyExists", err)
			}
			if err := f.Rename(f.Join(dir, "Kit.xpj"), f.Join(dir, "Project")); ProblemOf(err) != AlreadyExists {
				t.Errorf("Rename onto a folder = %v, want AlreadyExists", err)
			}
			if err := f.Rename(f.Join(dir, "Kit.xpj"), f.Join(dir, "Drums.xpj")); err != nil {
				t.Fatal(err)
			}
			if err := f.RemoveAll(f.Join(dir, "Project")); err != nil {
				t.Fatal(err)
			}
			entries, err := f.ReadDir(dir)
			if err != nil {
				t.Fatal(err)
			}
			var names []string
			for _, e := range entries {
				names = append(names, e.Name)
			}
			slices.Sort(names)
			if !slices.Equal(names, []string{"Drums.xpj", "Samples"}) {
				t.Errorf("listed %v", names)
			}
			if _, err := f.ReadDir(f.Join(dir, "Project")); ProblemOf(err) != NotFound {
				t.Errorf("ReadDir of a removed folder = %v, want NotFound", err)
			}
		})
	}
}

func TestLinks(t *testing.T) {
	for name, f := range map[string]FS{"local": Local(), "remote": remoteFS(t)} {
		t.Run(name, func(t *testing.T) {
			dir := t.TempDir()
			write(t, dir, "Project/Kit.xpj", "kit")
			if err := os.Symlink(filepath.Join(dir, "Project"), filepath.Join(dir, "Shortcut")); err != nil {
				t.Fatal(err)
			}
			if err := os.Symlink(filepath.Join(dir, "Nowhere"), filepath.Join(dir, "Broken")); err != nil {
				t.Fatal(err)
			}
			entries, err := f.ReadDir(dir)
			if err != nil {
				t.Fatal(err)
			}
			for _, e := range entries {
				switch e.Name {
				case "Shortcut":
					if !e.Link || !e.Dir() {
						t.Errorf("Shortcut = %+v, want a link to a folder", e)
					}
				case "Broken":
					if !e.Link || e.Dir() || e.Mode.IsRegular() {
						t.Errorf("Broken = %+v, want a link to nothing", e)
					}
				}
			}
		})
	}
}

// ignoresCase says whether the filesystem dir is on ignores the case of names.
func ignoresCase(t *testing.T, dir string) bool {
	t.Helper()
	write(t, dir, "case", "")
	_, err := os.Lstat(filepath.Join(dir, "CASE"))
	if err := os.Remove(filepath.Join(dir, "case")); err != nil {
		t.Fatal(err)
	}
	return err == nil
}

func TestRenameCase(t *testing.T) {
	for name, f := range map[string]FS{"local": Local(), "remote": remoteFS(t)} {
		t.Run(name, func(t *testing.T) {
			dir := t.TempDir()
			insensitive := ignoresCase(t, dir)
			write(t, dir, "kick.wav", "kick")
			if !insensitive {
				// Another file, whose name differs only in case.
				write(t, dir, "Kick.wav", "other")
				err := f.Rename(f.Join(dir, "kick.wav"), f.Join(dir, "Kick.wav"))
				if ProblemOf(err) != AlreadyExists {
					t.Errorf("Rename onto another file = %v, want AlreadyExists", err)
				}
				return
			}
			if err := f.Rename(f.Join(dir, "kick.wav"), f.Join(dir, "Kick.wav")); err != nil {
				t.Fatal(err)
			}
			entries, err := os.ReadDir(dir)
			if err != nil {
				t.Fatal(err)
			}
			if len(entries) != 1 || entries[0].Name() != "Kick.wav" {
				t.Errorf("after renaming, the folder has %v, want only Kick.wav", entries)
			}
			if got := read(t, dir, "Kick.wav"); got != "kick" {
				t.Errorf("Kick.wav has %q, want kick", got)
			}
		})
	}
}

func TestCheckName(t *testing.T) {
	refused := &sftp.StatusError{Code: uint32(sftp.ErrSSHFxFailure)}
	err := checkName(`a:b?c:d`, refused)
	var name *NameError
	if !errors.As(err, &name) || name.Chars != ":?" || ProblemOf(err) != BadName {
		t.Errorf("checkName of a name with : and ? = %v, want a NameError with :?", err)
	}
	if !errors.Is(err, refused) {
		t.Error("the NameError doesn't wrap the failure")
	}
	if err := checkName("ab", refused); err != refused {
		t.Errorf("checkName of a plain name = %v, want the failure itself", err)
	}
	exists := &os.PathError{Err: fs.ErrExist}
	if err := checkName("a:b", exists); err != exists {
		t.Errorf("checkName of a name already there = %v, want the failure itself", err)
	}
	if err := checkName("a:b", nil); err != nil {
		t.Errorf("checkName without a failure = %v", err)
	}
}

func TestProblemOf(t *testing.T) {
	for _, tc := range []struct {
		err  error
		want Problem
	}{
		{context.Canceled, Cancelled},
		{&os.PathError{Err: fs.ErrNotExist}, NotFound},
		{&sftp.StatusError{Code: uint32(sftp.ErrSSHFxFailure)}, Refused},
		{&sftp.StatusError{Code: uint32(sftp.ErrSSHFxPermissionDenied)}, Denied},
		{io.EOF, Lost},
		{errors.New("other"), Other},
	} {
		if got := ProblemOf(tc.err); got != tc.want {
			t.Errorf("ProblemOf(%v) = %v, want %v", tc.err, got, tc.want)
		}
	}
}
