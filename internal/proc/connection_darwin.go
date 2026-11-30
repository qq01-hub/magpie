//go:build darwin

package proc

import (
	"bytes"
	"context"
	"errors"
	"net/netip"
	"os"
	"os/exec"
	"strconv"
	"strings"
)

// connectionOwner asks lsof for the established connection on the client's
// local port and keeps only the process whose local->remote endpoints match.
// It runs off the request path in the gateway's cache.
func connectionOwner(ctx context.Context, local, remote netip.AddrPort) (int, error) {
	lsof := "/usr/sbin/lsof"
	if _, err := os.Stat(lsof); err != nil {
		lsof = "lsof"
	}
	out, err := CommandContext(ctx, lsof, "-nP", "-a", "-iTCP:"+strconv.Itoa(int(local.Port())), "-sTCP:ESTABLISHED", "-Fpn").Output()
	var ee *exec.ExitError
	if err != nil && !(errors.As(err, &ee) && len(bytes.TrimSpace(out)) == 0) {
		return 0, err
	}
	if pid, ok := lsofOwner(string(out), local, remote); ok {
		return pid, nil
	}
	return 0, errors.New("lsof does not list the connection's owner")
}

func lsofOwner(out string, local, remote netip.AddrPort) (int, bool) {
	pid := 0
	for _, line := range strings.Split(out, "\n") {
		if len(line) < 2 {
			continue
		}
		switch line[0] {
		case 'p':
			pid, _ = strconv.Atoi(line[1:])
		case 'n':
			from, to, ok := strings.Cut(line[1:], "->")
			if !ok || pid <= 0 {
				continue
			}
			gotLocal, okLocal := lsofEndpoint(from)
			gotRemote, okRemote := lsofEndpoint(to)
			if okLocal && okRemote && gotLocal == local && gotRemote == remote {
				return pid, true
			}
		}
	}
	return 0, false
}

func lsofEndpoint(endpoint string) (netip.AddrPort, bool) {
	endpoint = strings.TrimSpace(endpoint)
	if i := strings.LastIndex(endpoint, " ("); i >= 0 {
		endpoint = endpoint[:i]
	}
	addr, err := netip.ParseAddrPort(endpoint)
	if err != nil {
		return netip.AddrPort{}, false
	}
	return netip.AddrPortFrom(addr.Addr().WithZone("").Unmap(), addr.Port()), true
}
