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
	"slices"
	"strings"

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

// State is what a folder is to the expansion maker.
type State int

const (
	// Missing is a folder that isn't there.
	Missing State = iota
	// Empty is a folder with nothing in it but hidden files, such as
	// Finder's .DS_Store.
	Empty
	// Other is a folder with files in it that isn't a workspace.
	Other
	// Ready is a workspace: it has a config and a Kits folder.
	Ready
)

// ErrNotWorkspace says a folder isn't a workspace.
var ErrNotWorkspace = errors.New("not a workspace")

// Inspect returns what dir is to the expansion maker.
func Inspect(dir string) (State, error) {
	entries, err := os.ReadDir(dir)
	if errors.Is(err, fs.ErrNotExist) {
		return Missing, nil
	}
	if err != nil {
		return 0, err
	}
	if !slices.ContainsFunc(entries, func(e fs.DirEntry) bool { return !strings.HasPrefix(e.Name(), ".") }) {
		return Empty, nil
	}
	cfg, cfgErr := os.Stat(filepath.Join(dir, config.File))
	kits, kitsErr := os.Stat(filepath.Join(dir, KitsDir))
	if cfgErr == nil && !cfg.IsDir() && kitsErr == nil && kits.IsDir() {
		return Ready, nil
	}
	return Other, nil
}

// Create makes dir a workspace, and opens it. It creates dir, then the
// folders, the config and the templates that aren't there yet, and changes
// nothing that is.
func Create(dir string) (*Workspace, error) {
	if err := os.MkdirAll(filepath.Join(dir, KitsDir), 0o755); err != nil {
		return nil, fmt.Errorf("creating directory %s: %w", dir, err)
	}
	if _, err := config.LoadOrCreate(dir); err != nil {
		return nil, err
	}
	return Open(dir)
}

// Open opens the workspace in dir. It creates its Output folder and its
// templates if they aren't there, and returns ErrNotWorkspace if dir isn't a
// workspace.
func Open(dir string) (*Workspace, error) {
	state, err := Inspect(dir)
	if err != nil {
		return nil, err
	}
	if state != Ready {
		return nil, ErrNotWorkspace
	}
	w := &Workspace{
		Dir:    dir,
		Kits:   filepath.Join(dir, KitsDir),
		Output: filepath.Join(dir, OutputDir),
	}
	if err := os.MkdirAll(w.Output, 0o755); err != nil {
		return nil, fmt.Errorf("creating directory %s: %w", w.Output, err)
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

// IsPack says whether dir is a pack: a folder right in Kits.
func (w *Workspace) IsPack(dir string) bool {
	return filepath.Dir(dir) == w.Kits
}

// PackOf returns the pack dir is in, or is, or "" if it's in none.
func (w *Workspace) PackOf(dir string) string {
	rel, err := filepath.Rel(w.Kits, dir)
	if err != nil || rel == "." || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
		return ""
	}
	first, _, _ := strings.Cut(rel, string(filepath.Separator))
	return filepath.Join(w.Kits, first)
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
