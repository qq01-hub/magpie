package proc

import (
	"context"
	"errors"
	"net/netip"
	"path/filepath"
	"strings"
)

// ProgramOfConnection is the base name of the program this user can see
// owning the established TCP connection whose local and remote endpoints
// are local and remote. Only the program's base name leaves this function:
// no pid, path or command line is exposed to its caller.
func ProgramOfConnection(ctx context.Context, local, remote netip.AddrPort) (string, error) {
	local = netip.AddrPortFrom(local.Addr().Unmap(), local.Port())
	remote = netip.AddrPortFrom(remote.Addr().Unmap(), remote.Port())
	pid, err := connectionOwner(ctx, local, remote)
	if err != nil {
		return "", err
	}
	if path, err := Executable(pid); err == nil {
		if name := baseProgramName(path); name != "" {
			return name, nil
		}
	}
	if name := baseProgramName(processName(pid)); name != "" {
		return name, nil
	}
	return "", errors.New("the connection's program has no name this user can read")
}

// baseProgramName keeps a program's own name, including .exe on Windows,
// without the folder it runs from.
func baseProgramName(path string) string {
	path = strings.TrimSpace(path)
	if path == "" {
		return ""
	}
	name := filepath.Base(filepath.Clean(strings.ReplaceAll(path, `\`, "/")))
	if name == "." || name == "/" {
		return ""
	}
	return name
}
