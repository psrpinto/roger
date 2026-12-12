package mpc

import (
	"context"
	"errors"
	"io"
	"net"
	"time"

	"golang.org/x/crypto/ssh"
)

// State is the state of the connection to an MPC.
type State int

const (
	// Connecting means the first login is under way.
	Connecting State = iota
	// Connected means the app is logged in to the MPC.
	Connected
	// Disconnected means the app couldn't log in, or the connection was
	// lost. Connect tries again a little later.
	Disconnected
)

// timing is how often Connect does things.
type timing struct {
	// retry is how long Connect waits before it logs in again.
	retry time.Duration
	// keepalive is how often Connect checks that the MPC answers. An MPC
	// that loses power doesn't close the connection.
	keepalive time.Duration
	// answer is how long the MPC may take to answer.
	answer time.Duration
}

var defaultTiming = timing{retry: 5 * time.Second, keepalive: 10 * time.Second, answer: 5 * time.Second}

var (
	// errClosed means the MPC closed the connection.
	errClosed = errors.New("the MPC closed the connection")
	// errNoAnswer means the MPC stopped answering.
	errNoAnswer = errors.New("the MPC stopped answering")
)

// Client is a login to an MPC, which Connect keeps open while it reports
// Connected.
type Client struct {
	ssh  *ssh.Client
	done chan struct{}
	// product is the MPC's product code, or "" if it couldn't be read.
	product string
}

// Done is closed once the login ends.
func (c *Client) Done() <-chan struct{} {
	return c.done
}

// ProductCode returns the product code of the MPC, such as ACV5S, read at
// login, or "" if it couldn't be read.
func (c *Client) ProductCode() string {
	return c.product
}

// Connect keeps the app logged in to host over SSH until ctx is done. It calls
// update with Connecting first, then each time the state changes: with the
// login when it's Connected, and with the reason when it's Disconnected. It
// logs in again every 5 s while it's disconnected.
func Connect(ctx context.Context, host string, update func(State, *Client, error)) {
	connect(ctx, net.JoinHostPort(host, "22"), defaultTiming, update)
}

func connect(ctx context.Context, addr string, tm timing, update func(State, *Client, error)) {
	update(Connecting, nil, nil)
	for {
		c, err := dial(ctx, addr)
		if err == nil {
			client := &Client{ssh: c, done: make(chan struct{}), product: productCode(c)}
			update(Connected, client, nil)
			err = hold(ctx, c, addr, tm)
			c.Close()
			close(client.done)
		}
		if ctx.Err() != nil {
			return
		}
		update(Disconnected, nil, err)
		select {
		case <-ctx.Done():
			return
		case <-time.After(tm.retry):
		}
	}
}

// hold keeps c open until ctx is done, the MPC closes it or stops answering,
// or SSH is turned off at addr, and returns why it ended.
func hold(ctx context.Context, c *ssh.Client, addr string, tm timing) error {
	closed := make(chan error, 1)
	go func() { closed <- c.Wait() }()
	ticker := time.NewTicker(tm.keepalive)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case err := <-closed:
			if err == nil || errors.Is(err, io.EOF) {
				err = errClosed
			}
			return err
		case <-ticker.C:
			if err := keepalive(c, tm.answer); err != nil {
				return err
			}
			if !listening(ctx, addr, tm.answer) {
				return ErrSSHOff
			}
		}
	}
}

// listening says whether the MPC still accepts connections at addr. Turning
// off the Developer Panel stops the SSH server, but the logins it served
// stay open and keep answering, so only a new connection tells. Anything but
// a refusal counts as listening: keepalive tells whether the MPC answers.
func listening(ctx context.Context, addr string, timeout time.Duration) bool {
	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	var d net.Dialer
	conn, err := d.DialContext(ctx, "tcp", addr)
	if err != nil {
		return !refused(err)
	}
	conn.Close()
	return true
}

// keepalive checks that the MPC answers on c within timeout. Any answer will
// do, even a refusal.
func keepalive(c *ssh.Client, timeout time.Duration) error {
	answered := make(chan error, 1)
	go func() {
		_, _, err := c.SendRequest("keepalive@openssh.com", true, nil)
		answered <- err
	}()
	select {
	case err := <-answered:
		return err
	case <-time.After(timeout):
		// Closing c, as the caller does, ends the request.
		return errNoAnswer
	}
}
