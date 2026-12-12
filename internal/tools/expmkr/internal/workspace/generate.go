package workspace

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/psrpinto/roger/internal/tools/expmkr/internal/kit"
	"github.com/psrpinto/roger/internal/tools/expmkr/internal/sampler"
	"github.com/psrpinto/roger/internal/tools/expmkr/internal/xpm"
)

// Generate makes an expansion in Output of each of packs, as Scan returned
// them, in a folder of its own that it empties first, so kits renamed or
// removed since leave nothing behind: a program and a preview of each kit, a Multikit program of each
// group's kits, eight at most in each, the samples, the Expansion.xml and the
// cover image. It calls onProgress, if not nil, after each kit, and returns
// the number of kits and samples, and the size of what it made.
func (w *Workspace) Generate(packs []kit.Pack, onProgress func(done, total int)) (kitCount int, sampleCount int, totalSize int64, err error) {
	destDir, padLayout := w.Output, w.Config.PadLayout
	kitCount = 0
	for _, p := range packs {
		for _, group := range p.Groups {
			kitCount += len(group.Kits)
		}
	}
	kitsGenerated := 0

	for _, p := range packs {
		packOutDir := filepath.Join(destDir, p.Name)
		previewDir := filepath.Join(packOutDir, "[Previews]")
		if err = os.RemoveAll(packOutDir); err != nil {
			err = fmt.Errorf("clearing output directory: %w", err)
			return
		}
		for _, dir := range []string{packOutDir, previewDir} {
			if err = os.MkdirAll(dir, 0o755); err != nil {
				err = fmt.Errorf("creating output directory: %w", err)
				return
			}
		}

		for _, group := range p.Groups {
			for _, k := range group.Kits {
				var program []byte
				program, err = w.Templates.RenderProgram(k.Name, [][16]kit.Sample{k.Samples})
				if err != nil {
					return
				}
				if err = os.WriteFile(filepath.Join(packOutDir, k.Name+".xpm"), program, 0o644); err != nil {
					return
				}
				totalSize += int64(len(program))

				previewPath := filepath.Join(previewDir, k.Name+".xpm.wav")
				if previewErr := xpm.GeneratePreview([][16]kit.Sample{k.Samples}, padLayout, previewPath); previewErr == nil {
					if info, statErr := os.Stat(previewPath); statErr == nil {
						totalSize += info.Size()
					}
				}

				kitsGenerated++
				if onProgress != nil {
					onProgress(kitsGenerated, kitCount)
				}
			}

			if len(group.Kits) <= 1 {
				continue
			}
			var multiBaseName string
			if group.Name == "" {
				multiBaseName = "+" + p.Name + "-Multi"
			} else {
				multiBaseName = "+" + sampler.DedupeTokens(p.Name+"-"+group.Name) + "-Multi"
			}
			for chunkIdx := 0; chunkIdx*8 < len(group.Kits); chunkIdx++ {
				start := chunkIdx * 8
				end := start + 8
				if end > len(group.Kits) {
					end = len(group.Kits)
				}
				chunk := group.Kits[start:end]
				if len(chunk) <= 1 && chunkIdx > 0 {
					continue
				}

				var banks [][16]kit.Sample
				for _, k := range chunk {
					banks = append(banks, k.Samples)
				}

				programName := multiBaseName
				if len(group.Kits) > 8 {
					programName = fmt.Sprintf("%s-%d", multiBaseName, chunkIdx+1)
				}

				var program []byte
				program, err = w.Templates.RenderProgram(programName, banks)
				if err != nil {
					return
				}
				if err = os.WriteFile(filepath.Join(packOutDir, programName+".xpm"), program, 0o644); err != nil {
					return
				}
				totalSize += int64(len(program))

				previewPath := filepath.Join(previewDir, programName+".xpm.wav")
				if previewErr := xpm.GeneratePreview(banks, padLayout, previewPath); previewErr == nil {
					if info, statErr := os.Stat(previewPath); statErr == nil {
						totalSize += info.Size()
					}
				}
			}
		}

		for _, group := range p.Groups {
			for _, k := range group.Kits {
				for _, s := range k.Samples {
					if s.Filename == "" {
						continue
					}
					sampleCount++
					destPath := filepath.Join(packOutDir, s.OutputName+s.Extension)
					if info, statErr := os.Stat(destPath); statErr == nil {
						totalSize += info.Size()
						continue
					}
					if err = sampler.CopyFile(s.SourcePath, destPath); err != nil {
						err = fmt.Errorf("copying %s: %w", s.Filename, err)
						return
					}
					if info, statErr := os.Stat(destPath); statErr == nil {
						totalSize += info.Size()
					}
				}
			}
		}

		expansion := xpm.ExpansionInfo{
			Identifier:   fmt.Sprintf("org.custom.%s", p.Name),
			Title:        p.Name,
			Manufacturer: "Custom",
			Description:  p.Name,
		}

		var expansionXml []byte
		expansionXml, err = w.Templates.RenderExpansion(expansion)
		if err != nil {
			return
		}
		if err = os.WriteFile(filepath.Join(packOutDir, "Expansion.xml"), expansionXml, 0o644); err != nil {
			return
		}
		totalSize += int64(len(expansionXml))

		if imgPath, _ := xpm.FindImage(p.Dir); imgPath != "" {
			imgDest := filepath.Join(packOutDir, "Expansion.jpg")
			if convertErr := xpm.ConvertCoverImage(imgPath, imgDest); convertErr == nil {
				if info, statErr := os.Stat(imgDest); statErr == nil {
					totalSize += info.Size()
				}
			}
		}
	}

	return
}
