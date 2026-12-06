package workspace

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/psrpinto/roger-companion/internal/tools/expmkr/internal/xpm"
)

func TestOpenCreatesWorkspace(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "workspace")
	w, err := Open(dir)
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

func TestOpenKeepsCustomTemplates(t *testing.T) {
	dir := t.TempDir()
	custom := []byte("<expansion>{{.Title}}</expansion>")
	if err := os.WriteFile(filepath.Join(dir, xpm.ExpansionFile), custom, 0o644); err != nil {
		t.Fatal(err)
	}
	w, err := Open(dir)
	if err != nil {
		t.Fatal(err)
	}
	if string(w.Templates.Expansion) != string(custom) {
		t.Errorf("expansion template = %q, want the workspace's", w.Templates.Expansion)
	}
}

func TestScanAndGenerateExamples(t *testing.T) {
	w, err := Open(t.TempDir())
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
