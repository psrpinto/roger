package mpc

import (
	"strings"
	"time"

	"golang.org/x/crypto/ssh"
)

// Model is a model of MPC.
type Model struct {
	// Name is the model's name, with its generation when an earlier model
	// has the same name, e.g. "MPC One (Gen 2)".
	Name string
	// Supported says the app is known to work with it. Its support for the
	// other models is experimental.
	Supported bool
}

// models are the MPC models, by product code. The supported ones share the
// X SE's layout, the only one seen on a device.
var models = map[string]Model{
	"ACV5":  {Name: "MPC X", Supported: true},
	"ACV5S": {Name: "MPC X SE", Supported: true},
	"ACV8":  {Name: "MPC Live", Supported: true},
	"ACVB":  {Name: "MPC Live II", Supported: true},
	"ACVM":  {Name: "MPC Key 61", Supported: true},
	"ACVA":  {Name: "MPC One"},
	"ACVA2": {Name: "MPC One+"},
	"ACVR":  {Name: "MPC Key 37"},
	"ACVA3": {Name: "MPC One (Gen 2)"},
	"ACVR2": {Name: "MPC Key 37 (Gen 2)"},
	"ACVC":  {Name: "MPC XL"},
	"ACVG":  {Name: "MPC Live III"},
	"ADA2S": {Name: "Force (Gen 2)"},
}

// ModelOf returns the model whose product code is code, and whether it's
// known.
func ModelOf(code string) (Model, bool) {
	m, ok := models[code]
	return m, ok
}

// productCodePath is where an MPC's device tree gives its product code.
const productCodePath = "/sys/firmware/devicetree/base/inmusic,product-code"

// productCode returns the product code of the MPC c is logged in to, such as
// ACV5S, or "" if it can't be read, as on something other than an MPC. It
// waits at most timeout.
func productCode(c *ssh.Client) string {
	s, err := c.NewSession()
	if err != nil {
		return ""
	}
	defer s.Close()
	stop := time.AfterFunc(timeout, func() { s.Close() })
	defer stop.Stop()
	out, err := s.Output("cat " + productCodePath)
	if err != nil {
		return ""
	}
	// Device tree strings end with a NUL.
	return strings.Trim(string(out), "\x00 \n")
}
