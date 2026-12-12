package workspace

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"

	"github.com/psrpinto/roger/internal/tools/expmkr/internal/config"
	"github.com/psrpinto/roger/internal/tools/expmkr/internal/examples"
	"github.com/psrpinto/roger/internal/tools/expmkr/internal/xpm"
)

// Parts are the parts of a workspace Reset resets.
type Parts struct {
	// Templates restores config.yaml and the templates to their defaults.
	Templates bool
	// Output empties Output.
	Output bool
	// Examples removes the example packs from Kits.
	Examples bool
}

// Reset resets parts of the workspace in dir. Nothing else in Kits changes.
func Reset(dir string, parts Parts) error {
	if parts.Templates {
		if err := config.WriteDefault(dir); err != nil {
			return err
		}
		for name, data := range map[string][]byte{xpm.ProgramFile: xpm.DefaultProgram, xpm.ExpansionFile: xpm.DefaultExpansion} {
			if err := os.WriteFile(filepath.Join(dir, name), data, 0o644); err != nil {
				return fmt.Errorf("writing %s: %w", name, err)
			}
		}
	}
	if parts.Output {
		output := filepath.Join(dir, OutputDir)
		entries, err := os.ReadDir(output)
		if err != nil && !errors.Is(err, fs.ErrNotExist) {
			return fmt.Errorf("emptying %s: %w", OutputDir, err)
		}
		for _, e := range entries {
			if err := os.RemoveAll(filepath.Join(output, e.Name())); err != nil {
				return fmt.Errorf("emptying %s: %w", OutputDir, err)
			}
		}
	}
	if parts.Examples {
		for _, name := range examples.Packs {
			if err := os.RemoveAll(filepath.Join(dir, KitsDir, name)); err != nil {
				return fmt.Errorf("removing the example packs: %w", err)
			}
		}
	}
	return nil
}
