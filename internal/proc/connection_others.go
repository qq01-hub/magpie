//go:build !darwin && !linux && !windows

package proc

import (
	"context"
	"net/netip"
)

func connectionOwner(context.Context, netip.AddrPort, netip.AddrPort) (int, error) {
	return 0, errUnsupported
}
