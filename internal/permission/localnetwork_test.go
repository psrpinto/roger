package permission

import (
	"errors"
	"fmt"
	"testing"

	"github.com/psrpinto/roger/internal/discovery"
)

func TestIsDenied(t *testing.T) {
	if !IsDenied(fmt.Errorf("search: %w", discovery.ErrDenied)) {
		t.Error("IsDenied(wrapped ErrDenied) = false")
	}
	if IsDenied(errors.New("no network")) || IsDenied(nil) {
		t.Error("IsDenied is true for another error")
	}
}
