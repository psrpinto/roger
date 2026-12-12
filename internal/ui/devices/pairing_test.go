package devices

import (
	"errors"
	"testing"

	"fyne.io/fyne/v2/lang"
	"fyne.io/fyne/v2/test"

	"github.com/psrpinto/roger/internal/discovery"
	"github.com/psrpinto/roger/internal/mpc"
)

func TestPairingSteps(t *testing.T) {
	h := newHarness(t)
	s := h.screen()
	s.update([]discovery.Device{xse}, nil)
	test.Tap(findButton(t, s.othersBox, lang.L("Pair")))

	// The steps show on the device's card.
	h.checks <- mpc.ErrSSHOff
	h.runUI()
	assertLabel(t, s.othersBox, lang.L("Turn on the Developer Panel"))
	problem := lang.L("Can't reach {{.Name}}. Make sure it's on and connected to the same network as this device.", map[string]any{"Name": xse.Name})
	if hasLabel(s.othersBox, problem) {
		t.Error("problem shown for the expected refusal")
	}

	// Another failure shows under the step, which stays.
	h.checks <- errors.New("no route to host")
	h.runUI()
	assertLabel(t, s.othersBox, lang.L("Turn on the Developer Panel"))
	assertLabel(t, s.othersBox, problem)

	h.checks <- mpc.ErrLoginRefused
	h.runUI()
	assertLabel(t, s.othersBox, lang.L("Can't log in"))
	if hasLabel(s.othersBox, problem) {
		t.Error("old problem still shown")
	}
	assertPaired(t, s)

	// Once the app can log in, the device moves to the paired ones.
	h.checks <- nil
	h.runUI()
	assertPaired(t, s, xse)
	assertOthers(t, s)
}

func TestPairingCancel(t *testing.T) {
	h := newHarness(t)
	s := h.screen()
	s.update([]discovery.Device{xse}, nil)
	test.Tap(findButton(t, s.othersBox, lang.L("Pair")))
	p := s.pairings[xse.ID]

	test.Tap(findButton(t, s.othersBox, lang.L("Cancel")))
	findButton(t, s.othersBox, lang.L("Pair"))
	if len(s.pairings) != 0 {
		t.Fatal("still pairing")
	}
	// The check under way ends, and its result changes nothing.
	h.runUI()
	if s.pairings[xse.ID] == p {
		t.Fatal("pairing came back")
	}
	assertPaired(t, s)
}

func TestPairingStopsWhenHidden(t *testing.T) {
	h := newHarness(t)
	s := h.screen()
	s.update([]discovery.Device{xse}, nil)
	test.Tap(findButton(t, s.othersBox, lang.L("Pair")))

	s.Hidden()
	findButton(t, s.othersBox, lang.L("Pair"))
	h.runUI()
	assertPaired(t, s)
	// Until it's shown again, Pair does nothing.
	test.Tap(findButton(t, s.othersBox, lang.L("Pair")))
	if len(s.pairings) != 0 {
		t.Fatal("pairing while hidden")
	}
}
