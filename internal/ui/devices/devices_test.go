package devices

import (
	"context"
	"slices"
	"strings"
	"testing"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/lang"
	"fyne.io/fyne/v2/test"
	"fyne.io/fyne/v2/widget"

	"github.com/psrpinto/roger/internal/discovery"
	"github.com/psrpinto/roger/internal/mpc"
	"github.com/psrpinto/roger/internal/permission"
)

var (
	live = discovery.Device{ID: "live", Name: "MPC Live", Host: "mpc-live.local"}
	one  = discovery.Device{ID: "one", Name: "MPC One", Host: "mpc-one.local"}
	xse  = discovery.Device{ID: "xse", Name: "MPC X SE", Host: "mpc-x-se.local"}
)

func TestPair(t *testing.T) {
	h := newHarness(t)
	s := h.screen()
	s.update([]discovery.Device{live, xse}, nil)
	assertOthers(t, s, live, xse)

	// Pair checks the device, and pairs it only once the app could log in.
	test.Tap(findButton(t, s.othersBox, lang.L("Pair")))
	assertLabel(t, s.othersBox, lang.L("Pairing…"))
	assertPaired(t, s)
	h.checks <- nil
	h.runUI()

	// The first device paired is active, and the app connects to it.
	assertPaired(t, s, live)
	assertOthers(t, s, xse)
	assertActive(t, s, live.ID)
	c := h.connected(live.Host)
	h.assertStatus(live.Name, mpc.Connecting)
	assertLabel(t, s.pairedBox, lang.L("Connecting…"))
	c.update(mpc.Connected, nil)
	h.runUI()
	h.assertStatus(live.Name, mpc.Connected)
	assertLabel(t, s.pairedBox, lang.L("Connected"))

	// Later ones aren't active.
	s.pair(xse)
	assertPaired(t, s, live, xse)
	assertActive(t, s, live.ID)
	assertLabel(t, s.pairedBox, lang.L("Paired"))

	assertCards(t, s, live, xse)

	// Making another active connects to it instead, and lists it first.
	test.Tap(findButton(t, s.content, lang.L("Make active")))
	assertActive(t, s, xse.ID)
	assertCards(t, s, xse, live)
	assertPaired(t, s, live, xse)
	if c.ctx.Err() == nil {
		t.Error("still connected to the device that was active")
	}
	h.connected(xse.Host)
	h.assertStatus(xse.Name, mpc.Connecting)

	// Restarted, it remembers them, listed while they're off, and connects
	// to the active one.
	s = h.screen()
	assertPaired(t, s, live, xse)
	assertActive(t, s, xse.ID)
	assertOthers(t, s)
	h.connected(xse.Host)
}

func TestConnectionState(t *testing.T) {
	h := newHarness(t)
	s := h.screen()
	s.pair(xse)
	c := h.connected(xse.Host)

	for _, tt := range []struct {
		err  error
		want string
	}{
		{mpc.ErrSSHOff, "the Developer Panel is off"},
		{mpc.ErrLoginRefused, "it asks for an SSH key or a password"},
		{context.DeadlineExceeded, "not reachable"},
	} {
		c.update(mpc.Disconnected, tt.err)
		h.runUI()
		assertLabel(t, s.pairedBox, lang.L("Not connected: {{.Reason}}", map[string]any{"Reason": lang.L(tt.want)}))
		h.assertStatus(xse.Name, mpc.Disconnected)
	}
}

// TestConnectionDenied checks that a connection macOS refuses says local
// network access is off, though it fails like the Developer Panel being off.
func TestConnectionDenied(t *testing.T) {
	if !permission.LocalNetworkNeeded {
		t.Skip("only macOS asks for local network access")
	}
	h := newHarness(t)
	s := h.screen()
	s.pair(xse)
	c := h.connected(xse.Host)

	// Access is only checked after a failure.
	c.update(mpc.Connected, nil)
	h.runUI()
	c.update(mpc.Disconnected, mpc.ErrSSHOff)
	h.runUI()
	assertLabel(t, h.home, lang.L("Turn on the Developer Panel"))
	if h.accessChecks != 1 {
		t.Fatalf("checked access %d times, want 1", h.accessChecks)
	}

	h.denied = true
	c.update(mpc.Disconnected, mpc.ErrSSHOff)
	h.runUI()
	assertLabel(t, s.pairedBox, lang.L("Not connected: {{.Reason}}", map[string]any{"Reason": lang.L("local network access is off")}))
	h.assertStatus(xse.Name, mpc.Disconnected)
	assertLabel(t, h.home, lang.L("Allow local network access"))
	h.assertNote(lang.L("{{.Name}} isn't connected.\nTools that need it are unavailable until it is.", map[string]any{"Name": xse.Name}))
}

// TestNotRequested checks that until the user asks for local network
// access, the guides and notes send the user to Devices, which shows the
// gate's steps, and nothing connects.
func TestNotRequested(t *testing.T) {
	if !permission.LocalNetworkNeeded {
		t.Skip("only macOS asks for local network access")
	}
	h := newHarness(t)
	s := h.screen()
	s.pair(xse)
	h.connected(xse.Host)

	h.app.Preferences().RemoveValue("permissions.localNetwork.requested")
	s = h.screen()
	h.assertStatus(xse.Name, mpc.Disconnected)
	assertLabel(t, h.home, lang.L("Allow local network access"))
	h.assertNote(lang.L("{{.Name}} isn't connected.\nTools that need it are unavailable until it is.", map[string]any{"Name": xse.Name}))
	s.Shown()
	findButton(t, s.View(), lang.L("Continue"))
	select {
	case c := <-h.conns:
		t.Fatalf("connected to %q before the user asked for access", c.host)
	default:
	}
}

func TestHome(t *testing.T) {
	h := newHarness(t)
	s := h.screen()
	names := map[string]any{"Name": xse.Name}

	// Nothing paired: how to pair one, from Devices.
	assertLabel(t, h.home, lang.L("Connect your MPC"))
	h.assertNote(lang.L("No MPC is connected.\nTools that need one are unavailable until it is."))
	test.Tap(findButton(t, h.home, lang.L("Open Devices")))
	test.Tap(h.noteButton())
	if h.opened != 2 {
		t.Fatalf("opened %d times, want 2: from the guide and the note", h.opened)
	}

	// A quick connection isn't announced; a slow one is.
	connectingDelay = 0
	s.pair(xse)
	c := h.connected(xse.Host)
	if hasLabel(h.home, lang.L("Connecting to {{.Name}}…", names)) {
		t.Error("connecting shown at once")
	}
	h.assertNote("")
	h.runUI()
	assertLabel(t, h.home, lang.L("Connecting to {{.Name}}…", names))
	if hasButton(h.home, lang.L("Open Devices")) {
		t.Error("Open Devices shown while connecting")
	}
	h.assertNote(lang.L("Connecting to {{.Name}}…", names))
	if h.noteButton().Visible() {
		t.Error("the note's Open Devices shown while connecting")
	}

	for _, tt := range []struct {
		err  error
		want string
	}{
		{mpc.ErrSSHOff, lang.L("Turn on the Developer Panel")},
		{mpc.ErrLoginRefused, lang.L("Can't log in to {{.Name}}", names)},
		{context.DeadlineExceeded, lang.L("Can't reach {{.Name}}", names)},
	} {
		c.update(mpc.Disconnected, tt.err)
		h.runUI()
		assertLabel(t, h.home, tt.want)
		findButton(t, h.home, lang.L("Open Devices"))
		h.assertNote(lang.L("{{.Name}} isn't connected.\nTools that need it are unavailable until it is.", names))
		if !h.noteButton().Visible() {
			t.Error("the note's Open Devices hidden")
		}
	}

	// Connected: nothing to say, and the login is told once, though other
	// things change.
	c.update(mpc.Connected, nil)
	h.runUI()
	if h.guide.Visible() {
		t.Error("guide shown while connected")
	}
	h.assertNote("")
	s.update([]discovery.Device{xse}, nil)
	if h.client == nil || h.logins != 1 {
		t.Fatalf("told %d logins, last %v; want 1, not nil", h.logins, h.client)
	}
	// Losing the connection ends the login; the next one is told again.
	c.update(mpc.Disconnected, context.DeadlineExceeded)
	h.runUI()
	if h.client != nil {
		t.Error("login not ended on disconnecting")
	}
	assertLabel(t, h.home, lang.L("Can't reach {{.Name}}", names))
	c.update(mpc.Connected, nil)
	h.runUI()
	if h.client == nil || h.logins != 2 {
		t.Fatalf("told %d logins, last %v; want 2, not nil", h.logins, h.client)
	}

	// Forgetting the active device leaves none connected while several are
	// paired.
	s.pair(one)
	s.pair(live)
	s.forget(xse.ID)
	if h.client != nil {
		t.Error("login not ended on forgetting the active device")
	}
	assertLabel(t, h.home, lang.L("Make one of your paired MPCs active in Devices."))
	h.assertNote(lang.L("No MPC is connected.\nTools that need one are unavailable until it is."))
	// The only one left becomes active.
	s.forget(live.ID)
	assertActive(t, s, one.ID)
	h.connected(one.Host)
	s.forget(one.ID)
	assertLabel(t, h.home, lang.L("Connect your MPC"))
}

func TestForget(t *testing.T) {
	h := newHarness(t)
	s := h.screen()
	s.update([]discovery.Device{one, xse}, nil)
	s.pair(one)
	c := h.connected(one.Host)
	s.pair(xse)

	// Each paired device has its own Forget button; the second is xse's.
	test.Tap(findButtons(t, s.content, lang.L("Forget"))[1])
	assertPaired(t, s, one)
	assertActive(t, s, one.ID)
	assertOthers(t, s, xse)

	// Forgetting the active device makes the only one left active.
	s.pair(xse)
	s.forget(one.ID)
	assertPaired(t, s, xse)
	assertActive(t, s, xse.ID)
	if c.ctx.Err() == nil {
		t.Error("still connected to the device forgotten")
	}
	c = h.connected(xse.Host)
	h.assertStatus(xse.Name, mpc.Connecting)

	// Forgetting the last one leaves none active, and disconnects.
	s.forget(xse.ID)
	assertPaired(t, s)
	assertActive(t, s, "")
	if c.ctx.Err() == nil {
		t.Error("still connected to the device forgotten")
	}
	h.assertStatus("", mpc.Disconnected)

	s = h.screen()
	assertPaired(t, s)
	assertActive(t, s, "")
}

func TestModels(t *testing.T) {
	h := newHarness(t)
	s := h.screen()
	s.update([]discovery.Device{one, xse}, nil)
	experimental := lang.L("Support for {{.Model}} is experimental.", map[string]any{"Model": "MPC One (Gen 2)"})

	// Pairing reads the model, and the card says when its support is
	// experimental.
	h.code = "ACVA3"
	test.Tap(findButton(t, s.othersBox, lang.L("Pair")))
	h.checks <- nil
	h.runUI()
	assertPaired(t, s, one)
	h.connected(one.Host)
	assertLabel(t, s.pairedBox, experimental)
	assertActiveModel(t, s, "MPC One (Gen 2)")
	// The note offers feedback once the screen knows how to show it.
	if hasButton(s.pairedBox, lang.L("Send feedback")) {
		t.Error("the note offers feedback with nothing to show it")
	}
	feedback := 0
	s.SetFeedback(func() { feedback++ })
	test.Tap(findButton(t, s.pairedBox, lang.L("Send feedback")))
	if feedback != 1 {
		t.Errorf("Send feedback showed feedback %d times, want 1", feedback)
	}
	if s := h.screen(); !hasLabel(s.pairedBox, experimental) {
		t.Error("the model isn't remembered")
	}
	h.connected(one.Host)

	// A device paired without its model gets it at its next login, and a
	// supported one says nothing.
	s.pair(xse)
	s.activate(xse.ID)
	h.loginCode = "ACV5S"
	h.connected(xse.Host).update(mpc.Connected, nil)
	h.runUI()
	if s.models[xse.ID] != "ACV5S" {
		t.Errorf("xse's model = %q, want ACV5S", s.models[xse.ID])
	}
	assertActiveModel(t, s, "MPC X SE")
	if notes := countLabels(s.pairedBox, "experimental."); notes != 1 {
		t.Errorf("%d notes of experimental support, want only one's", notes)
	}

	// A model the app doesn't know is experimental too.
	s.setModel(xse.ID, "ACVZ")
	s.render()
	assertLabel(t, s.pairedBox, lang.L("Support for this model is experimental."))
	assertActiveModel(t, s, "Unknown model (ACVZ)")

	// Forgetting a device forgets its model.
	s.forget(one.ID)
	if _, ok := s.models[one.ID]; ok {
		t.Error("the model of a device forgotten is kept")
	}
}

// countLabels counts the labels in in whose text ends with suffix.
func countLabels(in fyne.CanvasObject, suffix string) int {
	n := 0
	for _, o := range test.LaidOutObjects(in) {
		if l, ok := o.(*widget.Label); ok && strings.HasSuffix(l.Text, suffix) {
			n++
		}
	}
	return n
}

func TestLonePairedBecomesActive(t *testing.T) {
	h := newHarness(t)
	s := h.screen()
	s.pair(one)
	h.connected(one.Host)
	// Paired before the only paired device was always active.
	h.app.Preferences().SetString(activeKey, "")

	s = h.screen()
	assertActive(t, s, one.ID)
	if got := h.app.Preferences().String(activeKey); got != one.ID {
		t.Errorf("active saved as %q, want %q", got, one.ID)
	}
	h.connected(one.Host)
	h.assertStatus(one.Name, mpc.Connecting)
}

func TestFoundStayListed(t *testing.T) {
	h := newHarness(t)
	s := h.screen()
	s.update([]discovery.Device{xse, live}, nil)
	// A later search, e.g. on the next visit, that misses them keeps them.
	s.update([]discovery.Device{one}, nil)
	assertOthers(t, s, live, one, xse)
}

func TestPairedRenamed(t *testing.T) {
	h := newHarness(t)
	s := h.screen()
	s.pair(xse)
	h.connected(xse.Host)

	// A new name and host: the app connects to the new host.
	renamed := discovery.Device{ID: xse.ID, Name: "Studio", Host: "studio.local"}
	s.update([]discovery.Device{renamed}, nil)
	assertPaired(t, s, renamed)
	assertOthers(t, s)
	h.connected(renamed.Host)
	h.assertStatus(renamed.Name, mpc.Connecting)

	s = h.screen()
	assertPaired(t, s, renamed)
}

// harness replaces the screen's checks, connections and UI updates with ones
// the test drives.
type harness struct {
	t   *testing.T
	ctx context.Context
	app fyne.App
	// checks answers pairing's checks.
	checks chan error
	// conns receives each connection the screen starts.
	conns chan fakeConn
	// ui receives the updates to run on the UI goroutine.
	ui chan func()
	// opened counts the times a guide opened the screen.
	opened int
	// guide is the guide the test checks, and home what it shows.
	guide fyne.CanvasObject
	home  *fyne.Container
	// note is the note the test checks, and noteShown what it last said
	// of whether it shows.
	note      fyne.CanvasObject
	noteShown bool
	// code is the product code pairing reads, and loginCode the one each
	// login reads.
	code, loginCode string
	// client is the last login onLogin was told, and logins counts the
	// ones that weren't nil.
	client *mpc.Client
	logins int
	// denied makes the system refuse local network access, and
	// accessChecks counts the times the screen asked.
	denied       bool
	accessChecks int
	// status is the last thing onStatus was told.
	status struct {
		name  string
		state mpc.State
	}
}

// fakeConn is a connection the screen started.
type fakeConn struct {
	ctx    context.Context
	host   string
	update func(mpc.State, error)
}

func newHarness(t *testing.T) *harness {
	ctx, cancel := context.WithCancel(context.Background())
	t.Cleanup(cancel)
	h := &harness{t: t, ctx: ctx, app: test.NewTempApp(t), checks: make(chan error), conns: make(chan fakeConn, 8), ui: make(chan func(), 8)}
	// The user asked for local network access long ago.
	h.app.Preferences().SetBool("permissions.localNetwork.requested", true)
	oldCheck, oldConnect, oldAccess, oldDo, oldDelay, oldCode := check, connect, checkAccess, do, connectingDelay, productCode
	t.Cleanup(func() {
		check, connect, checkAccess, do, connectingDelay, productCode = oldCheck, oldConnect, oldAccess, oldDo, oldDelay, oldCode
	})
	productCode = func(*mpc.Client) string { return h.loginCode }
	// Only TestHome waits for the guide to say it's connecting.
	connectingDelay = time.Hour
	check = func(ctx context.Context, string string) (string, error) {
		select {
		case err := <-h.checks:
			if err != nil {
				return "", err
			}
			return h.code, nil
		case <-ctx.Done():
			return "", ctx.Err()
		}
	}
	connect = func(ctx context.Context, host string, update func(mpc.State, *mpc.Client, error)) {
		h.conns <- fakeConn{ctx, host, func(state mpc.State, err error) {
			var client *mpc.Client
			if state == mpc.Connected {
				client = &mpc.Client{}
			}
			update(state, client, err)
		}}
	}
	checkAccess = func(context.Context) (bool, error) {
		h.accessChecks++
		return !h.denied, nil
	}
	do = func(f func()) { h.ui <- f }
	return h
}

// screen returns a new screen, shown, as if the app was launched again.
func (h *harness) screen() *Screen {
	s := New(h.ctx, h.app, func(name string, state mpc.State) {
		h.status.name, h.status.state = name, state
	}, func() { h.opened++ }, func(client *mpc.Client) {
		h.client = client
		if client != nil {
			h.logins++
		}
	})
	h.guide = s.Guide()
	h.home = s.guides[len(s.guides)-1].box
	h.note = s.Note(func(shown bool) { h.noteShown = shown })
	s.visit = h.ctx
	s.checkEvery = time.Millisecond
	return s
}

// runUI runs the next update on the UI goroutine.
func (h *harness) runUI() {
	h.t.Helper()
	select {
	case f := <-h.ui:
		f()
	case <-time.After(time.Second):
		h.t.Fatal("no update")
	}
}

// connected returns the connection the screen started, which must be to
// host.
func (h *harness) connected(host string) fakeConn {
	h.t.Helper()
	select {
	case c := <-h.conns:
		if c.host != host {
			h.t.Fatalf("connected to %q, want %q", c.host, host)
		}
		return c
	case <-time.After(time.Second):
		h.t.Fatalf("not connected to %q", host)
		return fakeConn{}
	}
}

// noteButton returns the note's button that opens Devices.
func (h *harness) noteButton() *widget.Button {
	h.t.Helper()
	return findButton(h.t, h.note, lang.L("Open Devices"))
}

// assertNote checks the note shows text, or is hidden if text is empty, and
// said so.
func (h *harness) assertNote(text string) {
	h.t.Helper()
	if text == "" {
		if h.note.Visible() || h.noteShown {
			h.t.Fatalf("note shown (told %v), want it hidden", h.noteShown)
		}
		return
	}
	if !h.note.Visible() || !h.noteShown {
		h.t.Fatalf("note hidden (told shown %v), want %q", h.noteShown, text)
	}
	assertLabel(h.t, h.note, text)
}

func (h *harness) assertStatus(name string, state mpc.State) {
	h.t.Helper()
	if h.status.name != name || h.status.state != state {
		h.t.Fatalf("status = %q %d, want %q %d", h.status.name, h.status.state, name, state)
	}
}

func assertPaired(t *testing.T, s *Screen, want ...discovery.Device) {
	t.Helper()
	if !slices.Equal(s.paired, want) {
		t.Fatalf("paired = %+v, want %+v", s.paired, want)
	}
}

// assertCards checks the paired devices' cards are shown in the order want.
func assertCards(t *testing.T, s *Screen, want ...discovery.Device) {
	t.Helper()
	cards := s.pairedBox.Objects
	if len(cards) != len(want) {
		t.Fatalf("%d paired cards shown, want %d", len(cards), len(want))
	}
	for i, d := range want {
		if !hasLabel(cards[i], d.Name) {
			t.Fatalf("paired card %d isn't %s", i, d.Name)
		}
	}
}

func assertOthers(t *testing.T, s *Screen, want ...discovery.Device) {
	t.Helper()
	if got := s.others(); !slices.Equal(got, want) {
		t.Fatalf("others = %+v, want %+v", got, want)
	}
}

func assertActive(t *testing.T, s *Screen, want string) {
	t.Helper()
	if s.active != want {
		t.Fatalf("active = %q, want %q", s.active, want)
	}
}

func assertLabel(t *testing.T, in fyne.CanvasObject, text string) {
	t.Helper()
	if !hasLabel(in, text) {
		t.Fatalf("%q not shown", text)
	}
}

func hasLabel(in fyne.CanvasObject, text string) bool {
	for _, o := range test.LaidOutObjects(in) {
		if l, ok := o.(*widget.Label); ok && l.Text == text {
			return true
		}
	}
	return false
}

func hasButton(in fyne.CanvasObject, label string) bool {
	for _, o := range test.LaidOutObjects(in) {
		if b, ok := o.(*widget.Button); ok && b.Text == label {
			return true
		}
	}
	return false
}

func findButton(t *testing.T, in fyne.CanvasObject, label string) *widget.Button {
	t.Helper()
	buttons := findButtons(t, in, label)
	if len(buttons) == 0 {
		t.Fatalf("no %q button", label)
	}
	return buttons[0]
}

func findButtons(t *testing.T, in fyne.CanvasObject, label string) []*widget.Button {
	t.Helper()
	var found []*widget.Button
	for _, o := range test.LaidOutObjects(in) {
		if b, ok := o.(*widget.Button); ok && b.Text == label {
			found = append(found, b)
		}
	}
	return found
}

func TestPairByAddress(t *testing.T) {
	h := newHarness(t)
	s := h.screen()
	addr := "192.168.1.20"
	manual := discovery.Device{ID: "host:" + addr, Name: "Studio MPC", Host: addr}

	// Pair is off until there's an address.
	test.Type(s.addressName, " Studio  MPC ")
	if !s.addressPair.Disabled() {
		t.Error("Pair enabled with no address")
	}
	test.Type(s.address, addr)
	test.Tap(s.addressPair)
	assertLabel(t, s.othersBox, lang.L("Pairing…"))

	// Its card shows the steps, and once the app can log in, it's paired
	// and active.
	h.checks <- mpc.ErrSSHOff
	h.runUI()
	assertLabel(t, s.othersBox, lang.L("Turn on the Developer Panel"))
	h.checks <- nil
	h.runUI()
	assertPaired(t, s, manual)
	assertActive(t, s, manual.ID)
	h.connected(addr)
	assertLabel(t, s.othersBox, lang.L("Not listed?"))
	if s.address.Text != "" || s.addressName.Text != "" {
		t.Errorf("address = %q, name = %q once paired, want none", s.address.Text, s.addressName.Text)
	}

	// Pairing it again says it's paired.
	test.Type(s.address, addr+".")
	test.Tap(s.addressPair)
	assertLabel(t, s.othersBox, lang.L("{{.Name}} is already paired.", map[string]any{"Name": manual.Name}))
	if len(s.pairings) > 0 {
		t.Error("pairing a device already paired")
	}

	s = h.screen()
	assertPaired(t, s, manual)
	h.connected(addr)
}

func TestPairByAddressUnnamed(t *testing.T) {
	h := newHarness(t)
	s := h.screen()

	// Without a name, it's named after its address.
	test.Type(s.address, "mpc.lan")
	test.Tap(s.addressPair)
	h.checks <- nil
	h.runUI()
	assertPaired(t, s, discovery.Device{ID: "host:mpc.lan", Name: "mpc.lan", Host: "mpc.lan"})
}

func TestPairByAddressFound(t *testing.T) {
	h := newHarness(t)
	s := h.screen()
	s.update([]discovery.Device{xse}, nil)

	// The address of a device found pairs that device.
	test.Type(s.address, "MPC-X-SE.local")
	test.Tap(s.addressPair)
	h.checks <- nil
	h.runUI()
	assertPaired(t, s, xse)
}

func TestPairByAddressStopped(t *testing.T) {
	h := newHarness(t)
	s := h.screen()
	test.Type(s.address, "mpc.lan")

	// Cancel brings the address back, as typed.
	test.Tap(s.addressPair)
	test.Tap(findButton(t, s.othersBox, lang.L("Cancel")))
	assertLabel(t, s.othersBox, lang.L("Not listed?"))
	if s.address.Text != "mpc.lan" {
		t.Errorf("address = %q after Cancel, want %q", s.address.Text, "mpc.lan")
	}

	// So does leaving the screen.
	s.visit = h.ctx
	test.Tap(s.addressPair)
	s.Hidden()
	assertLabel(t, s.othersBox, lang.L("Not listed?"))
	assertPaired(t, s)
}

func TestParseAddress(t *testing.T) {
	for _, tt := range []struct {
		text, host, problem string
	}{
		{" 192.168.1.20 ", "192.168.1.20", ""},
		{"mpc-x-se.local.", "mpc-x-se.local", ""},
		{"fe80::1", "fe80::1", ""},
		{"[fe80::1]", "fe80::1", ""},
		{"", "", ""},
		{"mpc x", "", "Enter an IP address or host name."},
		{"mpc.local:22", "", "Enter the address without a port."},
	} {
		want := tt.problem
		if want != "" {
			want = lang.L(want)
		}
		host, problem := parseAddress(tt.text)
		if host != tt.host || problem != want {
			t.Errorf("parseAddress(%q) = %q, %q, want %q, %q", tt.text, host, problem, tt.host, tt.problem)
		}
	}
}

func TestRename(t *testing.T) {
	h := newHarness(t)
	s := h.screen()
	s.update([]discovery.Device{xse}, nil)
	s.pair(xse)
	h.connected(xse.Host)

	// Rename shows the name in an entry; Cancel leaves it.
	test.Tap(findButton(t, s.pairedBox, lang.L("Rename")))
	if s.rename.Text != xse.Name {
		t.Errorf("entry = %q, want %q", s.rename.Text, xse.Name)
	}
	s.rename.SetText("Studio")
	test.Tap(findButton(t, s.pairedBox, lang.L("Cancel")))
	assertLabel(t, s.pairedBox, xse.Name)

	// Save gives it the name, here and in the top bar.
	test.Tap(findButton(t, s.pairedBox, lang.L("Rename")))
	s.rename.SetText("  Studio   MPC ")
	test.Tap(findButton(t, s.pairedBox, lang.L("Save")))
	assertLabel(t, s.pairedBox, "Studio MPC")
	h.assertStatus("Studio MPC", mpc.Connecting)

	// The name it advertises doesn't replace it, and it's remembered.
	advertised := discovery.Device{ID: xse.ID, Name: "MPC X", Host: xse.Host}
	s.update([]discovery.Device{advertised}, nil)
	assertLabel(t, s.pairedBox, "Studio MPC")
	s = h.screen()
	h.connected(xse.Host)
	assertLabel(t, s.pairedBox, "Studio MPC")

	// Emptied, it goes back to the name it advertises; Enter saves.
	test.Tap(findButton(t, s.pairedBox, lang.L("Rename")))
	s.rename.SetText("")
	s.rename.TypedKey(&fyne.KeyEvent{Name: fyne.KeyReturn})
	assertLabel(t, s.pairedBox, advertised.Name)
	h.assertStatus(advertised.Name, mpc.Connecting)

	// Forgetting it forgets its name.
	test.Tap(findButton(t, s.pairedBox, lang.L("Rename")))
	s.rename.SetText("Studio")
	test.Tap(findButton(t, s.pairedBox, lang.L("Save")))
	s.forget(xse.ID)
	s.pair(advertised)
	h.connected(xse.Host)
	assertLabel(t, s.pairedBox, advertised.Name)
}

func TestRenameHidden(t *testing.T) {
	h := newHarness(t)
	s := h.screen()
	s.pair(xse)
	h.connected(xse.Host)
	test.Tap(findButton(t, s.pairedBox, lang.L("Rename")))
	s.Hidden()
	findButton(t, s.pairedBox, lang.L("Rename"))
}

// assertActiveModel checks the model s says the active device is, for
// feedback.
func assertActiveModel(t *testing.T, s *Screen, want string) {
	t.Helper()
	if got := s.ActiveModel(); got != want {
		t.Errorf("active model %q, want %q", got, want)
	}
}
