// Package xpm makes what an MPC Expansion holds: drum programs (.xpm), their
// audio previews, the Expansion.xml and the cover image.
package xpm

import (
	"bytes"
	_ "embed"
	"encoding/json"
	"encoding/xml"
	"fmt"
	"image/color"
	"os"
	"path/filepath"
)

// The default templates, which a workspace starts with.
var (
	//go:embed templates/program.xpm
	DefaultProgram []byte
	//go:embed templates/expansion.xml
	DefaultExpansion []byte
)

// The names of a workspace's templates.
const (
	ProgramFile   = "kit.xpm"
	ExpansionFile = "expansion.xml"
)

// Templates are what programs and expansions are made from: a drum program,
// whose pads' settings and colours every program gets, and an Expansion.xml
// with the expansion's details as Go template fields.
type Templates struct {
	Program   []byte
	Expansion []byte
}

// LoadTemplates returns the templates in dir, and the default for each one
// that isn't there.
func LoadTemplates(dir string) Templates {
	t := Templates{Program: DefaultProgram, Expansion: DefaultExpansion}
	if data, err := os.ReadFile(filepath.Join(dir, ProgramFile)); err == nil {
		t.Program = data
	}
	if data, err := os.ReadFile(filepath.Join(dir, ExpansionFile)); err == nil {
		t.Expansion = data
	}
	return t
}

// PadColors returns the colours of the program template's 16 pads, grey for
// those it can't read.
func (t Templates) PadColors() [16]color.NRGBA {
	var colors [16]color.NRGBA
	for i := range colors {
		colors[i] = color.NRGBA{R: 128, G: 128, B: 128, A: 255}
	}

	decoder := xml.NewDecoder(bytes.NewReader(t.Program))
	var padsJSON string
	for {
		tok, err := decoder.Token()
		if err != nil {
			break
		}
		se, ok := tok.(xml.StartElement)
		if !ok || se.Name.Local != "ProgramPads-v2.10" {
			continue
		}
		if err := decoder.DecodeElement(&padsJSON, &se); err != nil {
			break
		}
		break
	}
	if padsJSON == "" {
		return colors
	}

	var data map[string]any
	if err := json.Unmarshal([]byte(padsJSON), &data); err != nil {
		return colors
	}
	programPads, ok := data["ProgramPads-v2.10"].(map[string]any)
	if !ok {
		return colors
	}
	pads, ok := programPads["pads"].(map[string]any)
	if !ok {
		return colors
	}

	for i := range 16 {
		val, ok := pads[fmt.Sprintf("value%d", i)].(float64)
		if !ok {
			continue
		}
		colorInt := int(val)
		colors[i] = color.NRGBA{
			R: uint8((colorInt >> 16) & 0xFF),
			G: uint8((colorInt >> 8) & 0xFF),
			B: uint8(colorInt & 0xFF),
			A: 255,
		}
	}
	return colors
}
