//go:build windows

package proc

import (
	"context"
	"encoding/binary"
	"errors"
	"net/netip"
	"syscall"
	"unsafe"
)

const (
	afINET                      = 2
	afINET6                     = 23
	tcpTableOwnerPIDConnections = 4
	tcpTableRow4Size            = 24
	tcpTableRow6Size            = 56
)

var getExtendedTcpTable = syscall.NewLazyDLL("iphlpapi.dll").NewProc("GetExtendedTcpTable")

// connectionOwner reads Windows' table of established TCP connections and
// returns the process on the client side of local -> remote. The API reports
// addresses and ports in network byte order, so the matcher reads their bytes
// without first turning them into host-order integers.
func connectionOwner(ctx context.Context, local, remote netip.AddrPort) (int, error) {
	if err := ctx.Err(); err != nil {
		return 0, err
	}
	family := uint32(afINET)
	rowSize := tcpTableRow4Size
	if local.Addr().Is6() {
		family, rowSize = afINET6, tcpTableRow6Size
	}
	table, err := tcpOwnerTable(family)
	if err != nil {
		return 0, err
	}
	if pid, ok := tcpOwnerInTable(table, rowSize, local, remote); ok {
		return pid, nil
	}
	return 0, errors.New("Windows does not list the connection's owner")
}

func tcpOwnerTable(family uint32) ([]byte, error) {
	var size uint32
	status, _, _ := getExtendedTcpTable.Call(
		0,
		uintptr(unsafe.Pointer(&size)),
		0,
		uintptr(family),
		tcpTableOwnerPIDConnections,
		0,
	)
	if status != uintptr(syscall.ERROR_INSUFFICIENT_BUFFER) {
		if status == 0 && size == 0 {
			return nil, errors.New("Windows listed no TCP connections")
		}
		return nil, syscall.Errno(status)
	}
	table := make([]byte, size)
	status, _, _ = getExtendedTcpTable.Call(
		uintptr(unsafe.Pointer(&table[0])),
		uintptr(unsafe.Pointer(&size)),
		0,
		uintptr(family),
		tcpTableOwnerPIDConnections,
		0,
	)
	if status != 0 {
		return nil, syscall.Errno(status)
	}
	if size < 4 {
		return nil, errors.New("Windows returned a short TCP table")
	}
	return table[:size], nil
}

func tcpOwnerInTable(table []byte, rowSize int, local, remote netip.AddrPort) (int, bool) {
	if len(table) < 4 {
		return 0, false
	}
	count := binary.LittleEndian.Uint32(table[:4])
	need := 4 + int(count)*rowSize
	if need > len(table) {
		return 0, false
	}
	for i := 0; i < int(count); i++ {
		row := table[4+i*rowSize : 4+(i+1)*rowSize]
		switch rowSize {
		case tcpTableRow4Size:
			if networkPort(row[8:12]) == local.Port() &&
				networkPort(row[16:20]) == remote.Port() &&
				netip.AddrFrom4([4]byte(row[4:8])) == local.Addr() &&
				netip.AddrFrom4([4]byte(row[12:16])) == remote.Addr() {
				return int(binary.LittleEndian.Uint32(row[20:24])), true
			}
		case tcpTableRow6Size:
			if networkPort(row[20:24]) == local.Port() &&
				networkPort(row[44:48]) == remote.Port() &&
				netip.AddrFrom16([16]byte(row[0:16])) == local.Addr() &&
				netip.AddrFrom16([16]byte(row[24:40])) == remote.Addr() {
				return int(binary.LittleEndian.Uint32(row[52:56])), true
			}
		}
	}
	return 0, false
}

func networkPort(field []byte) uint16 {
	return binary.BigEndian.Uint16(field[:2])
}
