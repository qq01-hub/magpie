//go:build linux

package proc

import (
	"net/netip"
	"testing"
)

// Linux writes IPv4 each word reversed and IPv6 each 32-bit word reversed.
// The client side of 127.0.0.1:50000 -> 127.0.0.1:3425 is found without
// confusing it with the server's opposite row (#8119).
func TestConnectionInodeFromProcTable(t *testing.T) {
	const table = `  sl  local_address rem_address   st tx_queue rx_queue tr tm->when retrnsmt   uid  timeout inode
   0: 0100007F:C350 0100007F:0D61 01 00000000:00000000 00:00000000 00000000  1000        0 4242 1 0000000000000000 100 0 0 10 0
   1: 0100007F:0D61 0100007F:C350 01 00000000:00000000 00:00000000 00000000  1000        0 4343 1 0000000000000000 100 0 0 10 0`
	local := netip.MustParseAddrPort("127.0.0.1:50000")
	remote := netip.MustParseAddrPort("127.0.0.1:3425")
	if got := connectionInode(table, local, remote); got != "4242" {
		t.Fatalf("client inode %q", got)
	}
}

func TestProcIPv6Endpoint(t *testing.T) {
	got, ok := procEndpoint("00000000000000000000000001000000:C350")
	if !ok || got != netip.MustParseAddrPort("[::1]:50000") {
		t.Fatalf("IPv6 endpoint %v %v", got, ok)
	}
}
