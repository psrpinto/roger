// Package mpc reaches an MPC over the network.
package mpc

import (
	"context"
	"errors"
	"fmt"
	"net"
	"time"

	"golang.org/x/crypto/ssh"
)

var (
	// ErrSSHOff means the MPC refused the connection: its SSH server runs
	// only while the Developer Panel is on.
	ErrSSHOff = errors.New("SSH is off")
	// ErrLoginRefused means the MPC's SSH server refused the Developer
	// Panel's login (root, no password) and asks for a key or a password,
	// so someone changed its default login.
	ErrLoginRefused = errors.New("SSH refused the login without a password")
)

// timeout is how long logging in to the MPC may take.
const timeout = 5 * time.Second

// CheckSSH logs in to host over SSH as root, the way the Developer Panel
// allows, reads its product code, and logs out again. It returns the product
// code, or "" if it can't be read.
func CheckSSH(ctx context.Context, host string) (string, error) {
	return checkSSH(ctx, net.JoinHostPort(host, "22"))
}

func checkSSH(ctx context.Context, addr string) (string, error) {
	c, err := dial(ctx, addr)
	if err != nil {
		return "", err
	}
	code := productCode(c)
	return code, c.Close()
}

// dial logs in to addr over SSH as root, the way the Developer Panel allows.
// It waits at most timeout for the MPC; after that, the client stays open
// until it's closed.
func dial(ctx context.Context, addr string) (*ssh.Client, error) {
	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	var d net.Dialer
	conn, err := d.DialContext(ctx, "tcp", addr)
	if err != nil {
		if refused(err) {
			return nil, ErrSSHOff
		}
		return nil, err
	}
	closeOnDone := context.AfterFunc(ctx, func() { conn.Close() })

	config := &ssh.ClientConfig{
		User: "root",
		// x/crypto/ssh tries the "none" method first, which the Developer
		// Panel's AuthenticationMethods none accepts. It calls this only if
		// the server refuses it, whatever methods the server offers instead.
		AuthCallback: func(*ssh.ClientAuthContext) (ssh.AuthMethod, error) {
			return nil, ErrLoginRefused
		},
		// The host key isn't checked. The Developer Panel's login sends no
		// secret, and lets anyone on the network log in as root anyway.
		// MPCs seem to share host keys, which change with the firmware, so
		// pinning one would warn after every firmware update. Checking them
		// is left to SSH key setup, once there's a key to protect.
		HostKeyCallback: ssh.InsecureIgnoreHostKey(),
	}
	c, chans, reqs, err := ssh.NewClientConn(conn, addr, config)
	// Once the login is done, the connection outlives ctx.
	if !closeOnDone() {
		if err == nil {
			c.Close()
		}
		return nil, fmt.Errorf("SSH didn't answer: %w", ctx.Err())
	}
	if err != nil {
		conn.Close()
		if errors.Is(err, ErrLoginRefused) {
			return nil, ErrLoginRefused
		}
		return nil, err
	}
	return ssh.NewClient(c, chans, reqs), nil
}
