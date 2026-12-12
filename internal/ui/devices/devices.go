// Package devices is the Devices screen: the MPCs the user paired, one of
// them active, and the others found on the network, to pair, or paired by
// their address when the network doesn't let them be found. Pairing guides
// the user on the device's card until the app can log in to it, then
// remembers it; nothing changes on it. The app stays connected to the active
// device.
package devices

import (
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"image/color"
	"net"
	"slices"
	"strings"
	"time"
	"unicode"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/lang"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"

	"github.com/psrpinto/roger/internal/discovery"
	"github.com/psrpinto/roger/internal/mpc"
	"github.com/psrpinto/roger/internal/permission"
	"github.com/psrpinto/roger/internal/ui/permissions"
)

// cardWidth is the width of a device's card, which sets the column's.
const cardWidth = 420

const (
	// pairedKey holds the paired devices as JSON. Their names and hosts are
	// kept so they're listed while they're off.
	pairedKey = "devices.paired"
	// activeKey holds the active device's ID, or nothing.
	activeKey = "devices.active"
	// namesKey holds the names the user gave paired devices, by ID, as JSON.
	// They're kept apart from the names devices advertise, which the search
	// updates.
	namesKey = "devices.names"
	// modelsKey holds the paired devices' product codes, by ID, as JSON.
	modelsKey = "devices.models"
)

var (
	// connect keeps the app logged in to an MPC. Tests replace it.
	connect = mpc.Connect
	// productCode returns the product code of the MPC a login is to. Tests
	// replace it.
	productCode = (*mpc.Client).ProductCode
	// checkAccess says whether the app may reach the local network. Tests
	// replace it.
	checkAccess = permission.CheckLocalNetwork
	// connectingDelay is how long the guides wait before they say the app
	// is connecting, so a quick connection doesn't flash it. Tests replace it.
	connectingDelay = time.Second
	// do runs a pairing's or the connection's update on the UI goroutine.
	// Tests replace it to run updates on theirs.
	do = fyne.Do
)

// Screen lists the paired MPCs and the others it finds on the network, once
// the app may reach it, and keeps the app connected to the active one.
type Screen struct {
	ctx   context.Context
	app   fyne.App
	prefs fyne.Preferences
	// stop ends the current visit's checks, search and pairings, or is nil
	// while the screen isn't shown.
	stop context.CancelFunc
	// visit lasts while the screen shows, and pairings with it.
	visit context.Context
	// searching is the visit the search runs for.
	searching context.Context
	// gate shows content once the app may reach the local network, and until
	// then the steps to allow it.
	gate    *permissions.Gate
	content fyne.CanvasObject
	// onStatus is told the active device's name and connection state, or
	// an empty name while none is active.
	onStatus func(name string, state mpc.State)
	// onOpen opens the screen, from a guide.
	onOpen func()
	// onLogin is told each login to the active device, and nil once it
	// ends.
	onLogin func(*mpc.Client)
	// onFeedback shows how to send feedback, from the note on a model whose
	// support is experimental, or is nil.
	onFeedback func()

	// The rest is only used on the UI goroutine.
	found []discovery.Device
	// paired is in the order the devices were paired.
	paired []discovery.Device
	// names are the names the user gave paired devices, by ID.
	names map[string]string
	// models are the paired devices' product codes, by ID, for those the app
	// could read.
	models map[string]string
	active string
	// renaming is the ID of the paired device being renamed, in rename, or
	// empty.
	renaming string
	rename   *widget.Entry
	// pairings are the devices being paired, by ID.
	pairings map[string]*pairing
	// checkEvery is how often pairing checks a device.
	checkEvery time.Duration
	conn       connection
	// status says what the search is doing while it lists no other devices.
	status               *widget.Label
	pairedBox, othersBox *fyne.Container
	// byAddress pairs a device the search doesn't find, by the address typed
	// in address, with the name typed in addressName, if any. addressNote
	// says why the address can't be paired.
	// guides say how to get connected, and notes why the app isn't.
	guides      []*guide
	notes       []*note
	byAddress   fyne.CanvasObject
	addressName *widget.Entry
	address     *widget.Entry
	addressPair *widget.Button
	addressNote *widget.Label
	// manual is the device being paired by its address, or nil.
	manual *discovery.Device
}

// connection is the app's connection to the active device.
type connection struct {
	// host is where the device was when the connection started.
	host string
	// stop ends it, or is nil while no device is active.
	stop  context.CancelFunc
	state mpc.State
	err   error
	// slow is set once the app has been connecting for connectingDelay.
	slow bool
	// client is the login to the device while the app is connected, or nil.
	client *mpc.Client
}

// New returns the screen, and connects to the active device, if any, once the
// user has asked for local network access.
// onStatus is told each change to the active device or its connection, and
// onOpen opens the screen from a guide. onLogin is told each login to the
// active device, and nil once it ends; it may be nil. The connection,
// searches and pairings stop when ctx is done.
func New(ctx context.Context, a fyne.App, onStatus func(name string, state mpc.State), onOpen func(), onLogin func(*mpc.Client)) *Screen {
	s := &Screen{
		ctx:        ctx,
		app:        a,
		prefs:      a.Preferences(),
		onStatus:   onStatus,
		onOpen:     onOpen,
		onLogin:    onLogin,
		pairings:   map[string]*pairing{},
		names:      map[string]string{},
		models:     map[string]string{},
		rename:     widget.NewEntry(),
		checkEvery: checkInterval,
		status:     widget.NewLabel(lang.L("Looking for MPCs…")),
		pairedBox:  container.New(layout.NewCustomPaddedVBoxLayout(2 * theme.Padding())),
		othersBox:  container.New(layout.NewCustomPaddedVBoxLayout(2 * theme.Padding())),
	}
	if data := s.prefs.String(pairedKey); data != "" {
		if err := json.Unmarshal([]byte(data), &s.paired); err != nil {
			fyne.LogError("failed to read the paired devices", err)
		}
	}
	if data := s.prefs.String(namesKey); data != "" {
		if err := json.Unmarshal([]byte(data), &s.names); err != nil {
			fyne.LogError("failed to read the devices' names", err)
		}
	}
	if data := s.prefs.String(modelsKey); data != "" {
		if err := json.Unmarshal([]byte(data), &s.models); err != nil {
			fyne.LogError("failed to read the devices' models", err)
		}
	}
	s.active = s.prefs.String(activeKey)
	if s.activateLone() {
		s.save()
	}
	s.rename.OnSubmitted = func(string) { s.saveRename() }
	// "Other" is a plural form to the translation files, so it has an ID.
	body := container.NewVBox(heading(lang.L("Paired")), s.pairedBox, heading(lang.X("devices.other", "Other")), s.othersBox)
	// A column as wide as a card.
	width := canvas.NewRectangle(color.Transparent)
	width.SetMinSize(fyne.NewSize(cardWidth, 0))
	column := container.NewStack(width, body)
	s.content = container.NewVScroll(container.NewPadded(container.NewHBox(layout.NewSpacer(), column, layout.NewSpacer())))
	s.byAddress = s.addressCard()
	s.gate = permissions.NewGate(a)
	// Once the user has asked for local network access, the app connects
	// from launch; until then, once they ask.
	if permissions.Requested(a) {
		s.connectActive()
	} else {
		s.conn.state = mpc.Disconnected
		s.notify()
	}
	s.render()
	return s
}

// View returns the screen's view. Until the app may reach the local
// network, it shows the steps to allow it instead.
func (s *Screen) View() fyne.CanvasObject {
	return s.gate.View()
}

// Shown shows the screen in View. It checks for local network access, which
// starts the search once the app has it. Call it when the screen is shown:
// until then, nothing searches the network.
func (s *Screen) Shown() {
	ctx := s.startVisit()
	s.visit = ctx
	s.startGate(ctx, s.content, func(ctx context.Context) {
		s.allowed()
		s.startSearch(ctx)
	})
}

// startVisit ends the last visit, and starts one that lasts until Hidden.
func (s *Screen) startVisit() context.Context {
	s.Hidden()
	ctx, stop := context.WithCancel(s.ctx)
	s.stop = stop
	return ctx
}

// startGate puts the gate in front of content. If the system refused the
// connection, it shows the steps at once.
func (s *Screen) startGate(ctx context.Context, content fyne.CanvasObject, onAllowed func(context.Context)) {
	denied := permission.IsDenied(s.conn.err)
	s.gate.Start(ctx, content, onAllowed)
	if denied {
		s.gate.Denied()
	}
}

// allowed connects to the active device once the app may reach the local
// network: right after the user asked, or again after the system refused
// the connection.
func (s *Screen) allowed() {
	if s.conn.stop == nil || permission.IsDenied(s.conn.err) {
		s.connectActive()
	}
	// The guides and notes no longer ask for access.
	s.render()
}

// Hidden stops the search, the checks and any pairing. Call it when the
// screen is left. The devices found stay listed.
func (s *Screen) Hidden() {
	if s.stop != nil {
		s.stop()
	}
	s.stop, s.visit = nil, nil
	if len(s.pairings) == 0 && s.renaming == "" {
		return
	}
	for id, p := range s.pairings {
		p.cancel()
		delete(s.pairings, id)
	}
	s.renaming = ""
	s.render()
}

// startSearch looks for MPCs until ctx is done, unless it already does.
func (s *Screen) startSearch(ctx context.Context) {
	if s.searching == ctx {
		return
	}
	s.searching = ctx
	go discovery.Browse(ctx, func(devices []discovery.Device, err error) {
		fyne.Do(func() {
			// Once the screen is left, a late result changes nothing.
			if ctx.Err() == nil {
				s.update(devices, err)
			}
		})
	})
}

func (s *Screen) update(devices []discovery.Device, err error) {
	// Devices found on earlier visits stay listed.
	for _, d := range devices {
		if i := indexOf(s.found, d.ID); i >= 0 {
			s.found[i] = d
		} else {
			s.found = append(s.found, d)
		}
	}
	slices.SortFunc(s.found, func(a, b discovery.Device) int {
		return cmp.Or(strings.Compare(a.Name, b.Name), strings.Compare(a.ID, b.ID))
	})
	// A paired device may advertise a new name, or move to a new host.
	changed := false
	for i, p := range s.paired {
		if j := indexOf(devices, p.ID); j >= 0 && devices[j] != p {
			s.paired[i] = devices[j]
			changed = true
		}
	}
	if changed {
		s.save()
		if i := indexOf(s.paired, s.active); i >= 0 && s.paired[i].Host != s.conn.host {
			s.connectActive()
		} else {
			s.notify()
		}
	}
	switch {
	case permission.IsDenied(err):
		s.gate.Denied()
	case err != nil:
		// The search repeats every few seconds: log only the first failure.
		text := lang.L("Couldn't search the network. Make sure this device is connected to a network.")
		if s.status.Text != text {
			fyne.LogError("failed to search the network", err)
		}
		s.status.SetText(text)
	default:
		s.status.SetText(lang.L("Looking for MPCs…"))
	}
	s.render()
}

// startPairing pairs d once the app can log in to it, until it's cancelled or
// the screen is left.
func (s *Screen) startPairing(d discovery.Device) {
	if s.visit == nil || s.pairings[d.ID] != nil {
		return
	}
	s.pairings[d.ID] = startPairing(s.visit, d, s.checkEvery, s.checked)
	s.render()
}

// cancelPairing stops pairing the device id.
func (s *Screen) cancelPairing(id string) {
	if p := s.pairings[id]; p != nil {
		p.cancel()
		delete(s.pairings, id)
		s.render()
	}
}

// checked applies the result of a pairing's check: it pairs the device once
// the app could log in to it.
func (s *Screen) checked(p *pairing, err error) {
	if s.pairings[p.device.ID] != p {
		return
	}
	if err == nil {
		p.cancel()
		delete(s.pairings, p.device.ID)
		if s.manual != nil && s.manual.ID == p.device.ID {
			s.addressName.SetText("")
			s.address.SetText("")
		}
		s.setModel(p.device.ID, p.code)
		s.pair(p.device)
		return
	}
	p.update(err)
	s.render()
}

// pair remembers d. The first device paired becomes the active one.
func (s *Screen) pair(d discovery.Device) {
	if indexOf(s.paired, d.ID) >= 0 {
		return
	}
	s.paired = append(s.paired, d)
	if s.active == "" {
		s.active = d.ID
		s.connectActive()
	}
	s.save()
	s.render()
}

// forget forgets the device id. If only one device is left, it becomes
// active; otherwise, if id was active, none is.
func (s *Screen) forget(id string) {
	s.paired = slices.DeleteFunc(s.paired, func(d discovery.Device) bool { return d.ID == id })
	delete(s.names, id)
	delete(s.models, id)
	if s.renaming == id {
		s.renaming = ""
	}
	wasActive := s.active == id
	if wasActive {
		s.active = ""
	}
	if s.activateLone() || wasActive {
		s.connectActive()
	}
	s.save()
	s.render()
}

// activateLone makes the only paired device active, if it isn't. It reports
// whether it did.
func (s *Screen) activateLone() bool {
	if len(s.paired) != 1 || s.active == s.paired[0].ID {
		return false
	}
	s.active = s.paired[0].ID
	return true
}

// startRename shows an entry for the paired device id's name on its card.
func (s *Screen) startRename(id string) {
	i := indexOf(s.paired, id)
	if i < 0 {
		return
	}
	s.renaming = id
	// Emptied, the device goes back to the name it advertises.
	s.rename.SetPlaceHolder(s.paired[i].Name)
	s.rename.SetText(s.name(s.paired[i]))
	s.render()
	if c := s.app.Driver().CanvasForObject(s.rename); c != nil {
		c.Focus(s.rename)
	}
}

// saveRename gives the device being renamed the name typed, or, if there's
// none, the name it advertises.
func (s *Screen) saveRename() {
	i := indexOf(s.paired, s.renaming)
	if i < 0 {
		return
	}
	if name := strings.Join(strings.Fields(s.rename.Text), " "); name == "" || name == s.paired[i].Name {
		delete(s.names, s.renaming)
	} else {
		s.names[s.renaming] = name
	}
	s.renaming = ""
	s.save()
	s.render()
	s.notify()
}

// cancelRename leaves the name as it was.
func (s *Screen) cancelRename() {
	s.renaming = ""
	s.render()
}

// name is the name the user gave d, or the one it advertises.
func (s *Screen) name(d discovery.Device) string {
	return cmp.Or(s.names[d.ID], d.Name)
}

// activate makes the paired device id the active one.
func (s *Screen) activate(id string) {
	s.active = id
	s.connectActive()
	s.save()
	s.render()
}

// connectActive closes the connection to the device that was active, if
// any, and connects to the active one.
func (s *Screen) connectActive() {
	if s.conn.stop != nil {
		s.conn.stop()
	}
	if s.conn.client != nil {
		s.login(nil)
	}
	s.conn = connection{}
	if i := indexOf(s.paired, s.active); i >= 0 {
		host := s.paired[i].Host
		ctx, stop := context.WithCancel(s.ctx)
		s.conn = connection{host: host, stop: stop, state: mpc.Connecting}
		delay, do := connectingDelay, do
		go func() {
			select {
			case <-ctx.Done():
			case <-time.After(delay):
				do(func() {
					if ctx.Err() == nil {
						s.conn.slow = true
						s.renderGuides()
						s.renderNotes()
					}
				})
			}
		}()
		go connect(ctx, host, func(state mpc.State, client *mpc.Client, err error) {
			// macOS refusing local network access looks like the MPC
			// refusing the connection, i.e. the Developer Panel being off,
			// so only asking the system tells them apart. An active device
			// exists only once the user asked for access, so this never
			// makes macOS ask unasked.
			if state == mpc.Disconnected && err != nil && permission.LocalNetworkNeeded {
				if allowed, checkErr := checkAccess(ctx); !allowed && checkErr == nil {
					err = fmt.Errorf("couldn't connect to %s: %w", host, discovery.ErrDenied)
				}
			}
			do(func() {
				// Done means another device is active now.
				if ctx.Err() == nil {
					s.conn.state, s.conn.err = state, err
					if client != s.conn.client {
						s.conn.client = client
						s.login(client)
						if client != nil {
							s.setModel(s.active, productCode(client))
						}
					}
					if permission.IsDenied(err) {
						s.gate.Denied()
					}
					s.render()
					s.notify()
				}
			})
		})
	}
	s.notify()
}

// setModel remembers code as the product code of the paired device id, unless
// it's empty. A device's model is read at each login, so devices paired
// before the app read models get theirs.
func (s *Screen) setModel(id, code string) {
	if code != "" && s.models[id] != code {
		s.models[id] = code
		s.save()
	}
}

// login tells onLogin of a login to the active device, or nil once it ends.
func (s *Screen) login(client *mpc.Client) {
	if s.onLogin != nil {
		s.onLogin(client)
	}
}

// notify tells onStatus the active device's name and connection state.
func (s *Screen) notify() {
	if s.onStatus == nil {
		return
	}
	if i := indexOf(s.paired, s.active); i >= 0 {
		s.onStatus(s.name(s.paired[i]), s.conn.state)
	} else {
		s.onStatus("", mpc.Disconnected)
	}
}

func (s *Screen) save() {
	data, err := json.Marshal(s.paired)
	if err != nil {
		fyne.LogError("failed to save the paired devices", err)
		return
	}
	names, err := json.Marshal(s.names)
	if err != nil {
		fyne.LogError("failed to save the devices' names", err)
		return
	}
	models, err := json.Marshal(s.models)
	if err != nil {
		fyne.LogError("failed to save the devices' models", err)
		return
	}
	s.prefs.SetString(pairedKey, string(data))
	s.prefs.SetString(namesKey, string(names))
	s.prefs.SetString(modelsKey, string(models))
	s.prefs.SetString(activeKey, s.active)
}

// others returns the devices found that aren't paired, sorted by name.
func (s *Screen) others() []discovery.Device {
	return slices.DeleteFunc(slices.Clone(s.found), func(d discovery.Device) bool {
		return indexOf(s.paired, d.ID) >= 0
	})
}

// render lists the paired devices and the others, and shows in the guides
// how to get connected, and in the notes why the app isn't.
func (s *Screen) render() {
	s.renderGuides()
	s.renderNotes()
	// The active device first, then the others in the order they were
	// paired.
	var paired []fyne.CanvasObject
	if i := indexOf(s.paired, s.active); i >= 0 {
		paired = append(paired, s.pairedCard(s.paired[i]))
	}
	for _, d := range s.paired {
		if d.ID != s.active {
			paired = append(paired, s.pairedCard(d))
		}
	}
	none := widget.NewLabel(lang.L("No devices paired yet. Pair one below."))
	none.Importance = widget.LowImportance
	showCards(s.pairedBox, paired, none)

	var others []fyne.CanvasObject
	for _, d := range s.others() {
		others = append(others, s.otherCard(d))
	}
	if len(others) == 0 {
		others = []fyne.CanvasObject{s.status}
	}
	// Last, pairing by address, or the device being paired that way.
	if s.manual != nil && s.pairings[s.manual.ID] == nil {
		s.manual = nil
	}
	if s.manual != nil {
		others = append(others, s.otherCard(*s.manual))
	} else {
		others = append(others, s.byAddress)
	}
	showCards(s.othersBox, others, nil)
	// Wrapped text, as in pairing's steps, only knows its height once it's
	// laid out at the card's width, so the cards are laid out again.
	s.content.Refresh()
}

// otherCard shows a device that isn't paired: Pair, or how pairing goes.
func (s *Screen) otherCard(d discovery.Device) fyne.CanvasObject {
	p := s.pairings[d.ID]
	if p == nil {
		pair := widget.NewButton(lang.L("Pair"), func() { s.startPairing(d) })
		return deviceCard(d, nil, nil, nil, container.NewBorder(nil, nil, nil, pair))
	}
	status := container.NewHBox(p.activity, widget.NewLabel(lang.L("Pairing…")))
	cancel := widget.NewButton(lang.L("Cancel"), func() { s.cancelPairing(d.ID) })
	return deviceCard(d, nil, status, p.steps(), container.NewBorder(nil, nil, nil, cancel))
}

// addressCard is the card that pairs a device by its address, for networks
// where the search can't find it.
func (s *Screen) addressCard() fyne.CanvasObject {
	s.addressName = widget.NewEntry()
	s.addressName.SetPlaceHolder(lang.L("Optional"))
	s.addressName.OnSubmitted = func(string) { s.pairByAddress() }
	s.address = widget.NewEntry()
	s.address.SetPlaceHolder("192.168.1.20")
	s.addressPair = widget.NewButton(lang.L("Pair"), s.pairByAddress)
	s.addressPair.Disable()
	s.addressNote = paragraph("")
	s.addressNote.Importance = widget.LowImportance
	s.addressNote.Hide()
	s.address.OnChanged = func(text string) {
		s.addressNote.Hide()
		if strings.TrimSpace(text) == "" {
			s.addressPair.Disable()
		} else {
			s.addressPair.Enable()
		}
	}
	s.address.OnSubmitted = func(string) { s.pairByAddress() }
	title := widget.NewLabelWithStyle(lang.L("Not listed?"), fyne.TextAlignLeading, fyne.TextStyle{Bold: true})
	text := paragraph(lang.L("Your MPC must be connected to the same network as this device. If it is and still isn't listed, enter its IP address or host name."))
	form := widget.NewForm(widget.NewFormItem(lang.L("Name"), s.addressName), widget.NewFormItem(lang.L("Address"), s.address))
	// Labels inset their text, forms and buttons don't: the padding lines
	// them up.
	inner := theme.InnerPadding()
	fields := container.New(layout.NewCustomPaddedLayout(0, 0, inner, inner), form)
	actions := container.New(layout.NewCustomPaddedLayout(0, inner, inner, inner), container.NewBorder(nil, nil, nil, s.addressPair))
	return newCard(container.NewVBox(title, text, fields, s.addressNote, actions))
}

// pairByAddress pairs the device at the address typed, unless it's paired
// already.
func (s *Screen) pairByAddress() {
	host, problem := parseAddress(s.address.Text)
	if problem == "" {
		for _, d := range s.paired {
			if strings.EqualFold(d.Host, host) {
				problem = lang.L("{{.Name}} is already paired.", map[string]any{"Name": s.name(d)})
			}
		}
	}
	if problem != "" {
		s.addressNote.SetText(problem)
		s.addressNote.Show()
		s.content.Refresh()
		return
	}
	if host == "" || s.visit == nil {
		return
	}
	// A device the search found is paired as that device, with the name it
	// advertises: the search would rename it anyway.
	for _, d := range s.others() {
		if strings.EqualFold(d.Host, host) {
			s.addressName.SetText("")
			s.address.SetText("")
			s.startPairing(d)
			return
		}
	}
	// Its own name is only known by logging in and reading it, which nothing
	// does yet, so it's the name typed, or its address.
	name := strings.Join(strings.Fields(s.addressName.Text), " ")
	d := discovery.Device{ID: "host:" + host, Name: cmp.Or(name, host), Host: host}
	s.manual = &d
	s.startPairing(d)
}

// parseAddress returns the host name or IP address in text, or what's wrong
// with it. The host is empty if text is.
func parseAddress(text string) (host, problem string) {
	host = strings.TrimSuffix(strings.TrimSpace(text), ".")
	if host == "" {
		return "", ""
	}
	if strings.ContainsFunc(host, unicode.IsSpace) {
		return "", lang.L("Enter an IP address or host name.")
	}
	// The app always connects to SSH's port.
	if _, _, err := net.SplitHostPort(host); err == nil {
		return "", lang.L("Enter the address without a port.")
	}
	return strings.TrimSuffix(strings.TrimPrefix(host, "["), "]"), ""
}

// showCards shows cards in box, one above the other, or empty if there are
// none.
func showCards(box *fyne.Container, cards []fyne.CanvasObject, empty fyne.CanvasObject) {
	if len(cards) == 0 {
		cards = []fyne.CanvasObject{empty}
	}
	box.Objects = cards
	box.Refresh()
}

// pairedCard shows a paired device: whether it's active, and if it is,
// whether the app is connected to it. While it's being renamed, its name is
// an entry.
func (s *Screen) pairedCard(d discovery.Device) fyne.CanvasObject {
	var status *widget.Label
	var activate fyne.CanvasObject
	if d.ID != s.active {
		status = faded(lang.L("Paired"))
		activate = widget.NewButton(lang.L("Make active"), func() { s.activate(d.ID) })
	} else {
		status = widget.NewLabel(connectionText(s.conn.state, s.conn.err))
		status.Truncation = fyne.TextTruncateEllipsis
		if s.conn.state == mpc.Connected {
			status.Importance = widget.SuccessImportance
		} else {
			status.Importance = widget.LowImportance
		}
	}
	shown := d
	shown.Name = s.name(d)
	if s.renaming == d.ID {
		cancel := widget.NewButton(lang.L("Cancel"), s.cancelRename)
		save := widget.NewButton(lang.L("Save"), s.saveRename)
		save.Importance = widget.HighImportance
		// The entry is inset like the labels under it.
		name := container.New(layout.NewCustomPaddedLayout(0, theme.InnerPadding(), theme.InnerPadding(), theme.InnerPadding()), s.rename)
		return deviceCard(shown, name, status, nil, container.NewBorder(nil, nil, nil, container.NewHBox(cancel, save)))
	}
	rename := widget.NewButton(lang.L("Rename"), func() { s.startRename(d.ID) })
	forget := widget.NewButton(lang.L("Forget"), func() { s.forget(d.ID) })
	var left []fyne.CanvasObject
	if activate != nil {
		left = append(left, container.NewHBox(activate))
	}
	return deviceCard(shown, nil, status, s.support(d.ID), container.NewBorder(nil, nil, nil, container.NewHBox(rename, forget), left...))
}

// SetFeedback sets what shows how to send feedback, offered on the card of a
// model whose support is experimental.
func (s *Screen) SetFeedback(show func()) {
	s.onFeedback = show
	s.render()
}

// ActiveModel returns the name of the active device's model, for feedback:
// for a model the app doesn't know, its product code, in English, as
// feedback is written. It's "" while no device is active or its model wasn't
// read.
func (s *Screen) ActiveModel() string {
	code := s.models[s.active]
	if s.active == "" || code == "" {
		return ""
	}
	if m, ok := mpc.ModelOf(code); ok {
		return m.Name
	}
	return "Unknown model (" + code + ")"
}

// support says, for a paired device whose model's support is experimental,
// that it is. It says nothing for a supported model, or one the app couldn't
// read.
func (s *Screen) support(id string) []fyne.CanvasObject {
	code := s.models[id]
	if code == "" {
		return nil
	}
	var text string
	if m, ok := mpc.ModelOf(code); !ok {
		text = lang.L("Support for this model is experimental.")
	} else if !m.Supported {
		text = lang.L("Support for {{.Model}} is experimental.", map[string]any{"Model": m.Name})
	} else {
		return nil
	}
	// A warning icon in the theme's amber marks it, lined up with the text
	// above, which labels inset. The icon stays at the first line's height
	// when the text wraps.
	icon := widget.NewIcon(theme.NewWarningThemedResource(theme.WarningIcon()))
	inner := theme.InnerPadding()
	iconBox := container.New(layout.NewCustomPaddedLayout(inner, 0, inner, 0), container.NewVBox(icon))
	// At its end, a way to say how the model fares.
	var send fyne.CanvasObject
	if s.onFeedback != nil {
		button := widget.NewButton(lang.L("Send feedback"), s.onFeedback)
		button.Importance = widget.LowImportance
		send = container.NewVBox(button)
	}
	return []fyne.CanvasObject{container.NewBorder(nil, nil, iconBox, send, paragraph(text))}
}

// connectionText says what state the connection to the active device is in,
// and why it isn't connected.
func connectionText(state mpc.State, err error) string {
	switch state {
	case mpc.Connected:
		return lang.L("Connected")
	case mpc.Connecting:
		return lang.L("Connecting…")
	}
	return lang.L("Not connected: {{.Reason}}", map[string]any{"Reason": disconnectedReason(err)})
}

// disconnectedReason says why the app isn't connected, given the error the
// connection ended with.
func disconnectedReason(err error) string {
	switch {
	case permission.IsDenied(err):
		return lang.L("local network access is off")
	case errors.Is(err, mpc.ErrSSHOff):
		return lang.L("the Developer Panel is off")
	case errors.Is(err, mpc.ErrLoginRefused):
		return lang.L("it asks for an SSH key or a password")
	default:
		return lang.L("not reachable")
	}
}

// deviceCard shows d's name, serial and host on a card, then its status and
// steps, if any, then actions. name replaces the name, if it isn't nil.
func deviceCard(d discovery.Device, name fyne.CanvasObject, status fyne.CanvasObject, steps []fyne.CanvasObject, actions fyne.CanvasObject) fyne.CanvasObject {
	if name == nil {
		label := widget.NewLabelWithStyle(d.Name, fyne.TextAlignLeading, fyne.TextStyle{Bold: true})
		label.Truncation = fyne.TextTruncateEllipsis
		name = label
	}
	lines := []fyne.CanvasObject{name}
	if d.Serial != "" {
		lines = append(lines, faded(lang.L("Serial {{.Serial}}", map[string]any{"Serial": d.Serial})))
	}
	// A device paired by its address may be named after it.
	if d.Host != d.Name {
		lines = append(lines, faded(d.Host))
	}
	// Labels inset their text, buttons and activity indicators don't: the
	// padding lines them up with the text.
	inner := theme.InnerPadding()
	switch status.(type) {
	case nil:
	case *widget.Label:
		lines = append(lines, status)
	default:
		lines = append(lines, container.New(layout.NewCustomPaddedLayout(0, 0, inner, 0), status))
	}
	actions = container.New(layout.NewCustomPaddedLayout(0, inner, inner, inner), actions)
	// The lines overlap by their labels' padding, to read as one block.
	title := container.New(layout.NewCustomPaddedVBoxLayout(-inner), lines...)
	body := append([]fyne.CanvasObject{title}, steps...)
	return newCard(container.NewVBox(append(body, actions)...))
}

// faded is a line of secondary text that's cut short if it doesn't fit.
func faded(text string) *widget.Label {
	l := widget.NewLabel(text)
	l.Importance = widget.LowImportance
	l.Truncation = fyne.TextTruncateEllipsis
	return l
}

func heading(text string) *widget.Label {
	l := widget.NewLabelWithStyle(text, fyne.TextAlignLeading, fyne.TextStyle{Bold: true})
	l.SizeName = theme.SizeNameSubHeadingText
	return l
}

func indexOf(devices []discovery.Device, id string) int {
	return slices.IndexFunc(devices, func(d discovery.Device) bool { return d.ID == id })
}
