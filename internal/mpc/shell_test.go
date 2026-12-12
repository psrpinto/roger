package mpc

import (
	"bufio"
	"encoding/binary"
	"fmt"
	"strings"
	"testing"
	"time"

	"golang.org/x/crypto/ssh"
)

func TestShell(t *testing.T) {
	requests := make(chan string, 16)
	stop := make(chan struct{})
	t.Cleanup(func() { close(stop) })
	addr := serveWith(t, &ssh.ServerConfig{NoClientAuth: true}, func(_ *ssh.ServerConn, chans <-chan ssh.NewChannel, reqs <-chan *ssh.Request) {
		go ssh.DiscardRequests(reqs)
		go serveShells(chans, requests)
		<-stop
	})
	changes := start(t, addr)
	expect(t, changes, Connecting, nil)
	client := expect(t, changes, Connected, nil)

	sh, err := client.Shell(24, 80)
	if err != nil {
		t.Fatal(err)
	}
	expectRequest(t, requests, "pty-req xterm-256color 24x80")
	expectRequest(t, requests, "shell")
	if err := sh.Resize(40, 120); err != nil {
		t.Fatal(err)
	}
	expectRequest(t, requests, "window-change 40x120")

	out := bufio.NewReader(sh.Out)
	fmt.Fprintln(sh.In, "hello")
	if line, err := out.ReadString('\n'); err != nil || line != "hello\n" {
		t.Fatalf("read %q, %v; want the echo", line, err)
	}
	// Exiting with a failure still counts as the shell exiting.
	fmt.Fprintln(sh.In, "exit 1")
	if err := sh.Wait(); err != nil {
		t.Fatalf("Wait = %v after exit, want nil", err)
	}
}

func TestShellConnectionLost(t *testing.T) {
	drop := make(chan struct{})
	addr := serveWith(t, &ssh.ServerConfig{NoClientAuth: true}, func(_ *ssh.ServerConn, chans <-chan ssh.NewChannel, reqs <-chan *ssh.Request) {
		go ssh.DiscardRequests(reqs)
		go serveShells(chans, nil)
		<-drop
	})
	changes := start(t, addr)
	expect(t, changes, Connecting, nil)
	client := expect(t, changes, Connected, nil)
	sh, err := client.Shell(24, 80)
	if err != nil {
		t.Fatal(err)
	}
	close(drop)
	done := make(chan error, 1)
	go func() { done <- sh.Wait() }()
	select {
	case err := <-done:
		if err == nil {
			t.Fatal("Wait = nil after the connection was lost, want an error")
		}
	case <-time.After(2 * time.Second):
		t.Fatal("the shell outlived the connection")
	}
}

// serveShells runs a shell that echoes lines on each session, until it's sent
// "exit <status>". It reports the requests it gets to requests, if not nil.
func serveShells(chans <-chan ssh.NewChannel, requests chan<- string) {
	for nc := range chans {
		if nc.ChannelType() != "session" {
			_ = nc.Reject(ssh.UnknownChannelType, "")
			continue
		}
		ch, reqs, err := nc.Accept()
		if err != nil {
			continue
		}
		go func() {
			for req := range reqs {
				// The login reads the product code with a command, which
				// isn't a shell's.
				if req.Type == "exec" {
					_ = req.Reply(false, nil)
					continue
				}
				report := req.Type
				switch req.Type {
				case "pty-req":
					var pty struct {
						Term             string
						Cols, Rows, W, H uint32
						Modes            string
					}
					_ = ssh.Unmarshal(req.Payload, &pty)
					report = fmt.Sprintf("pty-req %s %dx%d", pty.Term, pty.Rows, pty.Cols)
				case "window-change":
					var size struct{ Cols, Rows, W, H uint32 }
					_ = ssh.Unmarshal(req.Payload, &size)
					report = fmt.Sprintf("window-change %dx%d", size.Rows, size.Cols)
				}
				if requests != nil {
					requests <- report
				}
				if req.WantReply {
					_ = req.Reply(true, nil)
				}
			}
		}()
		go func() {
			defer ch.Close()
			in := bufio.NewScanner(ch)
			for in.Scan() {
				line := in.Text()
				if status, ok := strings.CutPrefix(line, "exit "); ok {
					var code uint32
					_, _ = fmt.Sscan(status, &code)
					_, _ = ch.SendRequest("exit-status", false, binary.BigEndian.AppendUint32(nil, code))
					return
				}
				fmt.Fprintln(ch, line)
			}
		}()
	}
}

func expectRequest(t *testing.T, requests <-chan string, want string) {
	t.Helper()
	select {
	case got := <-requests:
		if got != want {
			t.Fatalf("got request %q, want %q", got, want)
		}
	case <-time.After(2 * time.Second):
		t.Fatalf("no request %q", want)
	}
}
