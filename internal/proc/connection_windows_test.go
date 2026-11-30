//go:build windows

package proc

import (
	"context"
	"net"
	"net/netip"
	"os"
	"path/filepath"
	"testing"
	"time"
)

// A local library caller can be named from the TCP table while its
// connection is open (#8119). Both ends of these test connections belong to
// the test binary, so each client side names that program.
func TestConnectionOwnerNamesAPeerProgram(t *testing.T) {
	for _, tc := range []struct {
		name, network, listen string
	}{
		{name: "IPv4", network: "tcp4", listen: "127.0.0.1:0"},
		{name: "IPv6", network: "tcp6", listen: "[::1]:0"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			checkPeerProgram(t, tc.network, tc.listen)
		})
	}
}

func checkPeerProgram(t *testing.T, network, listen string) {
	t.Helper()
	ln, err := net.Listen(network, listen)
	if err != nil {
		t.Skipf("%s loopback is unavailable: %v", network, err)
	}
	defer ln.Close()
	accepted := make(chan net.Conn, 1)
	acceptErr := make(chan error, 1)
	go func() {
		conn, err := ln.Accept()
		if err != nil {
			acceptErr <- err
			return
		}
		accepted <- conn
	}()
	client, err := net.Dial(network, ln.Addr().String())
	if err != nil {
		t.Fatal(err)
	}
	defer client.Close()
	var server net.Conn
	select {
	case server = <-accepted:
		defer server.Close()
	case err := <-acceptErr:
		t.Fatal(err)
	case <-time.After(10 * time.Second):
		t.Fatal("loopback connection was not accepted")
	}
	local, ok := client.LocalAddr().(*net.TCPAddr)
	if !ok {
		t.Fatalf("client local address %T", client.LocalAddr())
	}
	remote, ok := client.RemoteAddr().(*net.TCPAddr)
	if !ok {
		t.Fatalf("client remote address %T", client.RemoteAddr())
	}
	localAddr, ok := netip.AddrFromSlice(local.IP)
	if !ok {
		t.Fatalf("client local IP %v", local.IP)
	}
	remoteAddr, ok := netip.AddrFromSlice(remote.IP)
	if !ok {
		t.Fatalf("client remote IP %v", remote.IP)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	got, err := ProgramOfConnection(ctx, netip.AddrPortFrom(localAddr.Unmap(), uint16(local.Port)), netip.AddrPortFrom(remoteAddr.Unmap(), uint16(remote.Port)))
	if err != nil {
		t.Fatal(err)
	}
	self, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	want := filepath.Base(self)
	if got != want {
		t.Fatalf("program %q, want %q", got, want)
	}
}
