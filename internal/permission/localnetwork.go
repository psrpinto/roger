// Package permission checks the operating system permissions the app needs.
package permission

import (
	"errors"

	"github.com/psrpinto/roger/internal/discovery"
)

// IsDenied reports whether err is the system refusing local network access,
// e.g. an error from discovery.
func IsDenied(err error) bool {
	return errors.Is(err, discovery.ErrDenied)
}
