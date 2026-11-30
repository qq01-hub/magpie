//go:build linux

package proc

import (
	"context"
	"encoding/hex"
	"errors"
	"net/netip"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

// connectionOwner finds the client side in /proc/net/tcp or tcp6 by its
// local and remote endpoints, then the process holding that socket inode.
// Another user's descriptors may not be readable, so the owner is unknown
// then.
func connectionOwner(ctx context.Context, local, remote netip.AddrPort) (int, error) {
	files := []string{"/proc/net/tcp", "/proc/net/tcp6"}
	if local.Addr().Is6() {
		files = files[1:]
	} else {
		files = files[:1]
	}
	read := false
	for _, file := range files {
		b, err := os.ReadFile(file)
		if err != nil {
			continue
		}
		read = true
		if inode := connectionInode(string(b), local, remote); inode != "" {
			return processWithInode(ctx, inode)
		}
	}
	if !read {
		return 0, errors.New("can't read Linux's TCP tables")
	}
	return 0, errors.New("Linux does not list the connection's owner")
}

func connectionInode(table string, local, remote netip.AddrPort) string {
	for _, line := range strings.Split(table, "\n")[1:] {
		fields := strings.Fields(line)
		if len(fields) < 10 || fields[3] != "01" {
			continue
		}
		gotLocal, okLocal := procEndpoint(fields[1])
		gotRemote, okRemote := procEndpoint(fields[2])
		if okLocal && okRemote && gotLocal == local && gotRemote == remote && fields[9] != "0" {
			return fields[9]
		}
	}
	return ""
}

func procEndpoint(field string) (netip.AddrPort, bool) {
	address, portText, ok := strings.Cut(field, ":")
	if !ok {
		return netip.AddrPort{}, false
	}
	port, err := strconv.ParseUint(portText, 16, 16)
	if err != nil {
		return netip.AddrPort{}, false
	}
	b, err := hex.DecodeString(address)
	if err != nil {
		return netip.AddrPort{}, false
	}
	var addr netip.Addr
	switch len(b) {
	case 4:
		addr = netip.AddrFrom4([4]byte{b[3], b[2], b[1], b[0]})
	case 16:
		for i := 0; i < len(b); i += 4 {
			b[i], b[i+1], b[i+2], b[i+3] = b[i+3], b[i+2], b[i+1], b[i]
		}
		addr = netip.AddrFrom16([16]byte(b)).Unmap()
	default:
		return netip.AddrPort{}, false
	}
	return netip.AddrPortFrom(addr, uint16(port)), true
}

func processWithInode(ctx context.Context, inode string) (int, error) {
	want := "socket:[" + inode + "]"
	dirs, err := os.ReadDir("/proc")
	if err != nil {
		return 0, err
	}
	for _, dir := range dirs {
		pid, err := strconv.Atoi(dir.Name())
		if err != nil {
			continue
		}
		if ctx.Err() != nil {
			return 0, ctx.Err()
		}
		fds, err := os.ReadDir(filepath.Join("/proc", dir.Name(), "fd"))
		if err != nil {
			continue
		}
		for _, fd := range fds {
			link, err := os.Readlink(filepath.Join("/proc", dir.Name(), "fd", fd.Name()))
			if err == nil && link == want {
				return pid, nil
			}
		}
	}
	return 0, errors.New("no process this user can see holds the connection")
}
