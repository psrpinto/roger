package xpm

import (
	"bytes"
	"strings"
	"testing"

	"github.com/psrpinto/roger-companion/internal/tools/expmkr/internal/kit"
)

var defaults = Templates{Program: DefaultProgram, Expansion: DefaultExpansion}

func TestRenderProgram(t *testing.T) {
	var bank [16]kit.Sample
	bank[0] = kit.Sample{Filename: "Kick.wav", OutputName: "Pack-1-01-Kick", FrameCount: 1234}
	out, err := defaults.RenderProgram("Pack-1", [][16]kit.Sample{bank})
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"<ProgramName>Pack-1</ProgramName>", "<SampleName>Pack-1-01-Kick</SampleName>", "<SliceEnd>1234</SliceEnd>"} {
		if !bytes.Contains(out, []byte(want)) {
			t.Errorf("program lacks %s", want)
		}
	}
	// It keeps the MPC's own formatting.
	if bytes.Contains(out, []byte("&#34;")) {
		t.Error("program escapes quotes as &#34;, not &quot;")
	}
}

func TestRenderExpansion(t *testing.T) {
	out, err := defaults.RenderExpansion(ExpansionInfo{Identifier: "org.custom.Pack", Title: "Pack", Manufacturer: "Custom", Description: "Pack"})
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"<identifier>org.custom.Pack</identifier>", "<title>Pack</title>"} {
		if !strings.Contains(string(out), want) {
			t.Errorf("expansion lacks %s", want)
		}
	}
}

func TestPadColors(t *testing.T) {
	colors := defaults.PadColors()
	// The default template's first pad is red (16711680).
	if c := colors[0]; c.R != 0xff || c.G != 0 || c.B != 0 {
		t.Errorf("pad 1 colour = %v, want red", c)
	}
}
