package workspace

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/psrpinto/roger-companion/internal/tools/expmkr/internal/kit"
	"github.com/psrpinto/roger-companion/internal/tools/expmkr/internal/sampler"
)

// Scan is what Scan found in the packs it was given.
type Scan struct {
	// Packs are the packs with kits.
	Packs []kit.Pack
	// EmptyPacks are the names of the packs with no kits.
	EmptyPacks []string
	// WrongSampleCount are the kits without 16 samples.
	WrongSampleCount []SampleCount
}

// SampleCount is a kit's number of samples.
type SampleCount struct {
	// Kit is the kit's folder, in Kits.
	Kit   string
	Count int
}

// Scan reads the packs in topLevelDirs, folders in Kits, and assigns their
// kits' samples to pads. It calls onProgress, if not nil, after each kit.
func (w *Workspace) Scan(topLevelDirs []string, onProgress func(done, total int)) Scan {
	srcDir, cfg := w.Kits, w.Config
	totalKits := 0
	for _, topDir := range topLevelDirs {
		totalKits += len(sampler.FindKitDirs(topDir))
	}
	kitsDone := 0

	var packs []kit.Pack
	var wrongSampleCount []SampleCount
	var emptyPacks []string

	for _, topDir := range topLevelDirs {
		packName := sampler.FormatKitName(topDir)
		kitPaths := sampler.FindKitDirs(topDir)

		if len(kitPaths) == 0 {
			emptyPacks = append(emptyPacks, filepath.Base(topDir))
			continue
		}

		type groupKey struct {
			dir  string
			name string
		}
		var groupOrder []groupKey
		groupSeen := make(map[string]bool)
		kitGroupDir := make(map[string]string)

		for _, kitPath := range kitPaths {
			rel, _ := filepath.Rel(topDir, kitPath)
			parts := strings.Split(rel, string(filepath.Separator))
			var gk groupKey
			if len(parts) <= 1 {
				gk = groupKey{dir: topDir, name: ""}
			} else {
				gk = groupKey{dir: filepath.Join(topDir, parts[0]), name: sampler.FormatKitName(parts[0])}
			}
			kitGroupDir[kitPath] = gk.dir
			if !groupSeen[gk.dir] {
				groupSeen[gk.dir] = true
				groupOrder = append(groupOrder, gk)
			}
		}

		kitsByGroup := make(map[string][]kit.KitData)
		for _, kitPath := range kitPaths {
			kitsDone++
			if onProgress != nil {
				onProgress(kitsDone, totalKits)
			}

			dirTokens := sampler.DeriveSrcTokens(topDir, kitPath)

			kitEntries, err := os.ReadDir(kitPath)
			if err != nil {
				continue
			}

			var samples []kit.Sample
			for _, entry := range kitEntries {
				if !entry.IsDir() && strings.EqualFold(filepath.Ext(entry.Name()), ".wav") && !strings.HasPrefix(entry.Name(), "._") {
					name := entry.Name()
					displayName := strings.TrimSuffix(name, filepath.Ext(name))
					sourcePath := filepath.Join(kitPath, name)

					frameCount, sampleRate, err := sampler.ReadSampleInfo(sourcePath)
					if err != nil {
						continue
					}

					samples = append(samples, kit.Sample{
						Filename:   name,
						Extension:  filepath.Ext(name),
						CleanName:  sampler.CleanSampleName(displayName, dirTokens),
						DrumKind:   kit.DetectSampleKind(name, cfg.DrumTypes),
						SourcePath: sourcePath,
						FrameCount: frameCount,
						SampleRate: sampleRate,
					})
				}
			}

			if len(samples) == 0 {
				continue
			}

			if len(samples) != 16 {
				rel, _ := filepath.Rel(srcDir, kitPath)
				wrongSampleCount = append(wrongSampleCount, SampleCount{Kit: rel, Count: len(samples)})
			}

			kitName := sampler.DeriveKitName(topDir, kitPath)
			assigned := kit.AssignSamples(samples, cfg.PadLayout)
			for i := range assigned {
				assigned[i].OutputName = fmt.Sprintf("%s-%02d-%s", kitName, i+1, sampler.FormatKitName(assigned[i].CleanName))
			}
			gDir := kitGroupDir[kitPath]
			kitsByGroup[gDir] = append(kitsByGroup[gDir], kit.KitData{Name: kitName, KitPath: kitPath, Samples: assigned})
		}

		var groups []kit.KitGroup
		for _, gk := range groupOrder {
			kits := kitsByGroup[gk.dir]
			if len(kits) == 0 {
				continue
			}
			groups = append(groups, kit.KitGroup{Name: gk.name, Dir: gk.dir, Kits: kits})
		}
		sort.Slice(groups, func(i, j int) bool {
			return groups[i].Name < groups[j].Name
		})

		if len(groups) == 0 {
			continue
		}

		packs = append(packs, kit.Pack{Name: packName, Dir: topDir, Groups: groups})
	}

	return Scan{Packs: packs, EmptyPacks: emptyPacks, WrongSampleCount: wrongSampleCount}
}
