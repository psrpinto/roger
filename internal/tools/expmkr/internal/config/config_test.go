package config

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestLoadOrCreateWritesDefaults(t *testing.T) {
	dir := t.TempDir()
	created, err := LoadOrCreate(dir)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(dir, "config.yaml")); err != nil {
		t.Fatal("config.yaml not written:", err)
	}
	loaded, err := LoadOrCreate(dir)
	if err != nil {
		t.Fatal("the default config doesn't load:", err)
	}
	if len(loaded.DrumTypes) != len(created.DrumTypes) || !samePads(loaded.PadLayout, created.PadLayout) {
		t.Error("the config read back differs from the one written")
	}
}

func samePads(a, b [16][]string) bool {
	for i := range a {
		if strings.Join(a[i], ",") != strings.Join(b[i], ",") {
			return false
		}
	}
	return true
}

func TestLoadOrCreateRejectsUnknownType(t *testing.T) {
	dir := t.TempDir()
	yaml := "drum_types:\n  - name: Kick\n    tokens: [kick]\npad_layout:\n"
	for range 16 {
		yaml += "  - [Snare]\n"
	}
	if err := os.WriteFile(filepath.Join(dir, "config.yaml"), []byte(yaml), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := LoadOrCreate(dir); err == nil || !strings.Contains(err.Error(), "unknown drum type") {
		t.Errorf("err = %v, want an unknown drum type", err)
	}
}
