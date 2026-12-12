package mpc

import (
	"context"
	"crypto/ed25519"
	"errors"
	"net"
	"testing"
	"time"

	"golang.org/x/crypto/ssh"
)

func TestCheckSSH(t *testing.T) {
	// As the Developer Panel sets it up: no authentication.
	open := &ssh.ServerConfig{NoClientAuth: true}
	if _, err := checkSSH(context.Background(), serve(t, open)); err != nil {
		t.Fatalf("open server: %v", err)
	}

	// Locked down, any way: the Developer Panel's login is refused.
	for name, config := range map[string]*ssh.ServerConfig{
		"keys only": {PublicKeyCallback: func(ssh.ConnMetadata, ssh.PublicKey) (*ssh.Permissions, error) {
			return nil, errors.New("unknown key")
		}},
		"password only": {PasswordCallback: func(ssh.ConnMetadata, []byte) (*ssh.Permissions, error) {
			return nil, errors.New("wrong password")
		}},
		"keyboard-interactive only": {KeyboardInteractiveCallback: func(ssh.ConnMetadata, ssh.KeyboardInteractiveChallenge) (*ssh.Permissions, error) {
			return nil, errors.New("wrong answer")
		}},
	} {
		if _, err := checkSSH(context.Background(), serve(t, config)); !errors.Is(err, ErrLoginRefused) {
			t.Errorf("%s: err = %v, want ErrLoginRefused", name, err)
		}
	}
}

func TestCheckSSHOff(t *testing.T) {
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	addr := l.Addr().String()
	l.Close()
	if _, err := checkSSH(context.Background(), addr); !errors.Is(err, ErrSSHOff) {
		t.Fatalf("err = %v, want ErrSSHOff", err)
	}
}

func TestCheckSSHCancel(t *testing.T) {
	// A server that accepts the connection and never answers.
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { l.Close() })
	go func() {
		for {
			c, err := l.Accept()
			if err != nil {
				return
			}
			t.Cleanup(func() { c.Close() })
		}
	}()
	ctx, cancel := context.WithCancel(context.Background())
	time.AfterFunc(100*time.Millisecond, cancel)
	start := time.Now()
	if _, err := checkSSH(ctx, l.Addr().String()); !errors.Is(err, context.Canceled) {
		t.Fatalf("err = %v, want context.Canceled", err)
	}
	if d := time.Since(start); d > time.Second {
		t.Fatalf("returned after %v", d)
	}
}

// serve runs an SSH server with config until the test ends, and returns its
// address.
func serve(t *testing.T, config *ssh.ServerConfig) string {
	t.Helper()
	return serveWith(t, config, func(conn *ssh.ServerConn, chans <-chan ssh.NewChannel, reqs <-chan *ssh.Request) {
		go ssh.DiscardRequests(reqs)
		for ch := range chans {
			_ = ch.Reject(ssh.Prohibited, "")
		}
	})
}

// serveWith runs an SSH server with config until the test ends, and returns
// its address. handle serves each connection once the client logged in, and
// the connection closes when it returns.
func serveWith(t *testing.T, config *ssh.ServerConfig, handle func(*ssh.ServerConn, <-chan ssh.NewChannel, <-chan *ssh.Request)) string {
	t.Helper()
	config.AddHostKey(hostKey(t))
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { l.Close() })
	serveOn(l, config, handle)
	return l.Addr().String()
}

// hostKey returns a new host key for a test server.
func hostKey(t *testing.T) ssh.Signer {
	t.Helper()
	_, key, err := ed25519.GenerateKey(nil)
	if err != nil {
		t.Fatal(err)
	}
	signer, err := ssh.NewSignerFromKey(key)
	if err != nil {
		t.Fatal(err)
	}
	return signer
}

// serveOn serves SSH with config on l until l is closed. Connections already
// open stay open.
func serveOn(l net.Listener, config *ssh.ServerConfig, handle func(*ssh.ServerConn, <-chan ssh.NewChannel, <-chan *ssh.Request)) {
	go func() {
		for {
			c, err := l.Accept()
			if err != nil {
				return
			}
			go func() {
				defer c.Close()
				if conn, chans, reqs, err := ssh.NewServerConn(c, config); err == nil {
					handle(conn, chans, reqs)
					conn.Close()
				}
			}()
		}
	}()
}
