package mpc

import (
	"context"
	"encoding/binary"
	"testing"

	"golang.org/x/crypto/ssh"
)

// serveProductCode serves sessions that run commands: cat of the product
// code's path prints code, as an MPC's device tree has it; anything else
// fails.
func serveProductCode(chans <-chan ssh.NewChannel, code string) {
	for nc := range chans {
		ch, reqs, err := nc.Accept()
		if err != nil {
			continue
		}
		go func() {
			defer ch.Close()
			for req := range reqs {
				var command struct{ Command string }
				if req.Type != "exec" || ssh.Unmarshal(req.Payload, &command) != nil {
					_ = req.Reply(false, nil)
					continue
				}
				_ = req.Reply(true, nil)
				status := uint32(1)
				if command.Command == "cat "+productCodePath {
					_, _ = ch.Write([]byte(code + "\x00"))
					status = 0
				}
				_, _ = ch.SendRequest("exit-status", false, binary.BigEndian.AppendUint32(nil, status))
				return
			}
		}()
	}
}

func TestProductCode(t *testing.T) {
	stop := make(chan struct{})
	t.Cleanup(func() { close(stop) })
	addr := serveWith(t, &ssh.ServerConfig{NoClientAuth: true}, func(_ *ssh.ServerConn, chans <-chan ssh.NewChannel, reqs <-chan *ssh.Request) {
		go ssh.DiscardRequests(reqs)
		go serveProductCode(chans, "ACVA3")
		<-stop
	})
	if code, err := checkSSH(context.Background(), addr); err != nil || code != "ACVA3" {
		t.Errorf("checkSSH = %q, %v; want ACVA3", code, err)
	}
	changes := start(t, addr)
	expect(t, changes, Connecting, nil)
	if client := expect(t, changes, Connected, nil); client.ProductCode() != "ACVA3" {
		t.Errorf("ProductCode = %q, want ACVA3", client.ProductCode())
	}
}

func TestProductCodeUnreadable(t *testing.T) {
	// A server that runs no commands, unlike an MPC.
	if code, err := checkSSH(context.Background(), serve(t, &ssh.ServerConfig{NoClientAuth: true})); err != nil || code != "" {
		t.Errorf("checkSSH = %q, %v; want no code", code, err)
	}
}

func TestModelOf(t *testing.T) {
	if m, ok := ModelOf("ACV5S"); !ok || !m.Supported || m.Name != "MPC X SE" {
		t.Errorf("ModelOf(ACV5S) = %+v, %v; want the supported MPC X SE", m, ok)
	}
	if m, ok := ModelOf("ACVR2"); !ok || m.Supported || m.Name != "MPC Key 37 (Gen 2)" {
		t.Errorf("ModelOf(ACVR2) = %+v, %v; want the experimental MPC Key 37 (Gen 2)", m, ok)
	}
	if _, ok := ModelOf("ACVZ"); ok {
		t.Error("ModelOf(ACVZ) is known")
	}
}
