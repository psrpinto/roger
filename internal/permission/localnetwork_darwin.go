package permission

import (
	"context"
	"errors"

	"github.com/psrpinto/roger/internal/discovery"
)

// LocalNetworkNeeded reports whether the system asks the user before the app
// may reach the local network. macOS does, since macOS 15.
const LocalNetworkNeeded = true

// LocalNetworkSettingsURL opens Privacy & Security in System Settings, where
// Local Network is listed. That page has no anchor to link to directly (no
// Privacy_LocalNetwork, unlike Privacy_Camera and the like; checked on macOS
// 15.8), so the user picks Local Network there.
const LocalNetworkSettingsURL = "x-apple.systempreferences:com.apple.settings.PrivacySecurity.extension"

// CheckLocalNetwork reports whether the app may reach the local network. It
// searches for MPCs, which makes macOS ask the user the first time, so call
// it only once the user has asked for access.
func CheckLocalNetwork(ctx context.Context) (bool, error) {
	err := discovery.Probe(ctx)
	if errors.Is(err, discovery.ErrDenied) {
		return false, nil
	}
	return err == nil, err
}
