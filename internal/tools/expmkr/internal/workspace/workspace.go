// Package workspace is the folder expansions are made in: packs of kits in
// Kits, the expansions made from them in Output, and the config and
// templates they're made with.
package workspace

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"

	"github.com/psrpinto/roger-companion/internal/tools/expmkr/internal/config"
	"github.com/psrpinto/roger-companion/internal/tools/expmkr/internal/examples"
	"github.com/psrpinto/roger-companion/internal/tools/expmkr/internal/sampler"
	"github.com/psrpinto/roger-companion/internal/tools/expmkr/internal/xpm"
)

// The names of a workspace's folders.
const (
	KitsDir   = "Kits"
	OutputDir = "Output"
)

// Workspace is a workspace folder, opened.
type Workspace struct {
	// Dir is the workspace folder, Kits holds its packs and Output the
	// expansions made from them.
	Dir, Kits, Output string
	Config            *config.Config
	Templates         xpm.Templates
}

// Open opens the workspace in dir. It creates the folders, the config and
// the templates that aren't there yet.
func Open(dir string) (*Workspace, error) {
	w := &Workspace{
		Dir:    dir,
		Kits:   filepath.Join(dir, KitsDir),
		Output: filepath.Join(dir, OutputDir),
	}
	for _, d := range []string{dir, w.Kits, w.Output} {
		if err := os.MkdirAll(d, 0o755); err != nil {
			return nil, fmt.Errorf("creating directory %s: %w", d, err)
		}
	}

	cfg, err := config.LoadOrCreate(dir)
	if err != nil {
		return nil, err
	}
	w.Config = cfg

	defaults := map[string][]byte{xpm.ProgramFile: xpm.DefaultProgram, xpm.ExpansionFile: xpm.DefaultExpansion}
	for name, data := range defaults {
		path := filepath.Join(dir, name)
		if _, err := os.Stat(path); errors.Is(err, fs.ErrNotExist) {
			if err := os.WriteFile(path, data, 0o644); err != nil {
				return nil, fmt.Errorf("writing %s: %w", name, err)
			}
		}
	}
	w.Templates = xpm.LoadTemplates(dir)
	return w, nil
}

// Packs returns the folders of the packs in Kits.
func (w *Workspace) Packs() ([]string, error) {
	if err := os.MkdirAll(w.Kits, 0o755); err != nil {
		return nil, err
	}
	return sampler.ListSubdirs(w.Kits)
}

// CreateExamples creates example packs in Kits.
func (w *Workspace) CreateExamples() error {
	return examples.CreateExampleDirs(w.Kits)
}
