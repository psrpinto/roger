package kit

import "testing"

func TestAssignSamples(t *testing.T) {
	var layout [16][]string
	for i := range layout {
		layout[i] = []string{"Perc"}
	}
	layout[0] = []string{"Kick"}
	layout[1] = []string{"Snare", "Clap"}

	samples := []Sample{
		{Filename: "Perc.wav", DrumKind: "Perc"},
		{Filename: "Clap.wav", DrumKind: "Clap"},
		{Filename: "Kick.wav", DrumKind: "Kick"},
		{Filename: "Ride.wav", DrumKind: ""},
	}
	got := AssignSamples(samples, layout)
	want := []string{"Kick.wav", "Clap.wav", "Perc.wav", "Ride.wav"}
	for i, name := range want {
		if got[i].Filename != name {
			t.Errorf("pad %d = %q, want %q", i+1, got[i].Filename, name)
		}
		// A pad's kind is the first its layout accepts.
		if got[i].DrumKind != SampleKind(layout[i][0]) {
			t.Errorf("pad %d kind = %q, want %q", i+1, got[i].DrumKind, layout[i][0])
		}
	}
	if got[4].Filename != "" {
		t.Errorf("pad 5 = %q, want empty", got[4].Filename)
	}
}

func TestAssignSamplesLowPitchFirst(t *testing.T) {
	var layout [16][]string
	for i := range layout {
		layout[i] = []string{"Tom"}
	}
	samples := []Sample{
		{Filename: "Tom Hi.wav", DrumKind: "Tom"},
		{Filename: "Tom Mid.wav", DrumKind: "Tom"},
		{Filename: "Tom Lo.wav", DrumKind: "Tom"},
	}
	got := AssignSamples(samples, layout)
	for i, name := range []string{"Tom Lo.wav", "Tom Mid.wav", "Tom Hi.wav"} {
		if got[i].Filename != name {
			t.Errorf("pad %d = %q, want %q", i+1, got[i].Filename, name)
		}
	}
}

func TestDetectSampleKind(t *testing.T) {
	types := []DrumType{{Name: "Kick", Tokens: []string{"kick", "bd"}}, {Name: "Snare", Tokens: []string{"snare"}}}
	for name, want := range map[string]SampleKind{
		"Big KICK 01.wav": "Kick",
		"bd_hard.wav":     "Kick",
		"Snare.WAV":       "Snare",
		"Cymbal.wav":      "",
	} {
		if got := DetectSampleKind(name, types); got != want {
			t.Errorf("DetectSampleKind(%q) = %q, want %q", name, got, want)
		}
	}
}
