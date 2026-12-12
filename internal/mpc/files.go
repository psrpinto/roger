package mpc

import (
	"fmt"

	"github.com/pkg/sftp"

	"github.com/psrpinto/roger/internal/files"
)

// Files returns the MPC's files, over an SFTP session on the login. It needs
// nothing turned on: SFTP runs inside the SSH login, and the MPC's SSH server
// serves it whenever the Developer Panel is on. The session ends with the
// login.
func (c *Client) Files() (files.FS, error) {
	// Concurrent writes keep uploads fast. A failed upload may leave holes in
	// the file, but a failed copy removes the file it was writing anyway.
	session, err := sftp.NewClient(c.ssh, sftp.UseConcurrentWrites(true))
	if err != nil {
		return nil, fmt.Errorf("couldn't open an SFTP session: %w", err)
	}
	go func() {
		<-c.Done()
		session.Close()
	}()
	return files.Remote(session), nil
}
