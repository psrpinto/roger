package workspace

import (
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/psrpinto/roger/internal/tools/expmkr/internal/config"
	"github.com/psrpinto/roger/internal/tools/expmkr/internal/xpm"
)

func TestCreate(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "workspace")
	w, err := Create(dir)
	if err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{KitsDir, OutputDir, "config.yaml", xpm.ProgramFile, xpm.ExpansionFile} {
		if _, err := os.Stat(filepath.Join(dir, name)); err != nil {
			t.Errorf("%s not created: %v", name, err)
		}
	}
	if len(w.Config.DrumTypes) == 0 {
		t.Error("no drum types in the default config")
	}
	packs, err := w.Packs()
	if err != nil || len(packs) != 0 {
		t.Errorf("Packs() = %v, %v; want none", packs, err)
	}
}

func TestCreateKeepsCustomTemplates(t *testing.T) {
	dir := t.TempDir()
	custom := []byte("<expansion>{{.Title}}</expansion>")
	if err := os.WriteFile(filepath.Join(dir, xpm.ExpansionFile), custom, 0o644); err != nil {
		t.Fatal(err)
	}
	w, err := Create(dir)
	if err != nil {
		t.Fatal(err)
	}
	if string(w.Templates.Expansion) != string(custom) {
		t.Errorf("expansion template = %q, want the workspace's", w.Templates.Expansion)
	}
}

func TestInspect(t *testing.T) {
	root := t.TempDir()
	empty := filepath.Join(root, "Empty")
	other := filepath.Join(root, "Other")
	ready := filepath.Join(root, "Ready")
	for _, d := range []string{empty, other} {
		if err := os.Mkdir(d, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	// Finder's hidden files don't count.
	if err := os.WriteFile(filepath.Join(empty, ".DS_Store"), nil, 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(other, "notes.txt"), nil, 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := Create(ready); err != nil {
		t.Fatal(err)
	}
	for dir, want := range map[string]State{filepath.Join(root, "Gone"): Missing, empty: Empty, other: Other, ready: Ready} {
		if got, err := Inspect(dir); err != nil || got != want {
			t.Errorf("Inspect(%s) = %v, %v; want %v", filepath.Base(dir), got, err, want)
		}
	}
	if _, err := Open(other); !errors.Is(err, ErrNotWorkspace) {
		t.Errorf("Open of a folder that isn't a workspace: %v", err)
	}

	// Open fills in what a workspace lost, but its config and Kits.
	if err := os.RemoveAll(filepath.Join(ready, OutputDir)); err != nil {
		t.Fatal(err)
	}
	if _, err := Open(ready); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(ready, OutputDir)); err != nil {
		t.Errorf("Output not made again: %v", err)
	}
	if err := os.Remove(filepath.Join(ready, config.File)); err != nil {
		t.Fatal(err)
	}
	if got, _ := Inspect(ready); got != Other {
		t.Errorf("a workspace without its config is %v, want Other", got)
	}
}

func TestPackOf(t *testing.T) {
	w := &Workspace{Dir: "/w", Kits: filepath.Join("/w", KitsDir)}
	for dir, want := range map[string]string{
		"/w/Kits":              "",
		"/w":                   "",
		"/w/Output/Pack":       "",
		"/w/Kits/Pack":         "/w/Kits/Pack",
		"/w/Kits/Pack/Kit 1":   "/w/Kits/Pack",
		"/w/Kits/Pack/A/Kit 1": "/w/Kits/Pack",
	} {
		if got := w.PackOf(filepath.FromSlash(dir)); got != filepath.FromSlash(want) {
			t.Errorf("PackOf(%s) = %q, want %q", dir, got, want)
		}
	}
	if !w.IsPack(filepath.FromSlash("/w/Kits/Pack")) || w.IsPack(filepath.FromSlash("/w/Kits/Pack/Kit 1")) {
		t.Error("IsPack doesn't tell a pack from a kit")
	}
}

func TestScanAndGenerateExamples(t *testing.T) {
	w, err := Create(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	if err := w.CreateExamples(); err != nil {
		t.Fatal(err)
	}
	dirs, err := w.Packs()
	if err != nil || len(dirs) != 2 {
		t.Fatalf("Packs() = %v, %v; want the 2 examples", dirs, err)
	}

	var calls int
	scan := w.Scan(dirs, func(done, total int) { calls++ })
	if len(scan.Packs) != 2 || len(scan.EmptyPacks) != 0 || len(scan.WrongSampleCount) != 0 {
		t.Fatalf("scan = %d packs, empty %v, wrong count %v; want 2 packs and no warnings",
			len(scan.Packs), scan.EmptyPacks, scan.WrongSampleCount)
	}
	if calls != 6 {
		t.Errorf("scan reported progress %d times, want once per kit (6)", calls)
	}

	kits, samples, size, err := w.Generate(scan.Packs, nil)
	if err != nil {
		t.Fatal(err)
	}
	if kits != 6 || samples != 6*16 || size == 0 {
		t.Errorf("generated %d kits, %d samples, %d bytes; want 6, 96 and some", kits, samples, size)
	}
	for _, path := range []string{
		"ExamplePack/ExamplePack-1.xpm",
		"ExamplePack/+ExamplePack-Multi.xpm",
		"ExamplePack/[Previews]/ExamplePack-1.xpm.wav",
		"ExamplePack/[Previews]/+ExamplePack-Multi.xpm.wav",
		"ExamplePack/ExamplePack-1-01-Kick.wav",
		"ExamplePack/Expansion.xml",
		"ExamplePack/Expansion.jpg",
		"ExampleGroupedPack/+ExampleGroupedPack-Group-A-Multi.xpm",
		"ExampleGroupedPack/Expansion.xml",
	} {
		if _, err := os.Stat(filepath.Join(w.Output, path)); err != nil {
			t.Errorf("%s not generated: %v", path, err)
		}
	}
}

func TestGenerateReplacesThePacksOutput(t *testing.T) {
	w, err := Create(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	if err := w.CreateExamples(); err != nil {
		t.Fatal(err)
	}
	dirs, err := w.Packs()
	if err != nil {
		t.Fatal(err)
	}
	if _, _, _, err := w.Generate(w.Scan(dirs, nil).Packs, nil); err != nil {
		t.Fatal(err)
	}
	// Something left in each pack's folder, and a kit removed from one
	// pack, which is then made again on its own.
	for _, pack := range []string{"ExamplePack", "ExampleGroupedPack"} {
		if err := os.WriteFile(filepath.Join(w.Output, pack, "stale.txt"), nil, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	pack := filepath.Join(w.Kits, "ExamplePack")
	if err := os.RemoveAll(filepath.Join(pack, "Kit 2")); err != nil {
		t.Fatal(err)
	}
	if _, _, _, err := w.Generate(w.Scan([]string{pack}, nil).Packs, nil); err != nil {
		t.Fatal(err)
	}
	for _, gone := range []string{"ExamplePack/stale.txt", "ExamplePack/ExamplePack-2.xpm", "ExamplePack/[Previews]/ExamplePack-2.xpm.wav"} {
		if _, err := os.Stat(filepath.Join(w.Output, gone)); !errors.Is(err, os.ErrNotExist) {
			t.Errorf("%s is still there after making the pack again (%v)", gone, err)
		}
	}
	for _, kept := range []string{"ExamplePack/ExamplePack-1.xpm", "ExampleGroupedPack/stale.txt"} {
		if _, err := os.Stat(filepath.Join(w.Output, kept)); err != nil {
			t.Errorf("%s is gone: %v", kept, err)
		}
	}
}

// resetWorkspace returns a workspace with the examples, a pack of the
// user's, something made in Output, and changed templates.
func resetWorkspace(t *testing.T) (*Workspace, string) {
	t.Helper()
	w, err := Create(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	if err := w.CreateExamples(); err != nil {
		t.Fatal(err)
	}
	mine := filepath.Join(w.Kits, "Mine", "Kit 1", "Kick.wav")
	if err := os.MkdirAll(filepath.Dir(mine), 0o755); err != nil {
		t.Fatal(err)
	}
	for _, path := range []string{mine, filepath.Join(w.Output, "Mine", "Mine-1.xpm")} {
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte("x"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	for _, name := range []string{config.File, xpm.ProgramFile, xpm.ExpansionFile} {
		if err := os.WriteFile(filepath.Join(w.Dir, name), []byte("changed"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return w, mine
}

func TestReset(t *testing.T) {
	for _, tc := range []struct {
		name  string
		parts Parts
	}{
		{"templates", Parts{Templates: true}},
		{"output", Parts{Output: true}},
		{"examples", Parts{Examples: true}},
		{"all", Parts{Templates: true, Output: true, Examples: true}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			w, mine := resetWorkspace(t)
			if err := Reset(w.Dir, tc.parts); err != nil {
				t.Fatal(err)
			}
			if data, err := os.ReadFile(mine); err != nil || string(data) != "x" {
				t.Errorf("the user's sample changed: %q, %v", data, err)
			}
			for name, want := range map[string][]byte{xpm.ProgramFile: xpm.DefaultProgram, xpm.ExpansionFile: xpm.DefaultExpansion} {
				data, _ := os.ReadFile(filepath.Join(w.Dir, name))
				if restored := string(data) == string(want); restored != tc.parts.Templates {
					t.Errorf("%s restored: %v, want %v", name, restored, tc.parts.Templates)
				}
			}
			cfg, err := config.LoadOrCreate(w.Dir)
			if (err == nil) != tc.parts.Templates {
				t.Errorf("config.yaml loads: %v, want %v", err, tc.parts.Templates)
			} else if err == nil && len(cfg.DrumTypes) == 0 {
				t.Error("the restored config has no drum types")
			}
			entries, err := os.ReadDir(w.Output)
			if err != nil {
				t.Fatalf("Output is gone: %v", err)
			}
			if emptied := len(entries) == 0; emptied != tc.parts.Output {
				t.Errorf("Output emptied: %v, want %v", emptied, tc.parts.Output)
			}
			packs, err := w.Packs()
			if err != nil {
				t.Fatal(err)
			}
			want := 3
			if tc.parts.Examples {
				want = 1
			}
			if len(packs) != want {
				t.Errorf("packs left: %v, want %d", packs, want)
			}
		})
	}
}
