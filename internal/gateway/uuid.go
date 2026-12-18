package gateway

import (
	"crypto/rand"
	"fmt"
	"sync/atomic"
	"time"
)

// uuidFallback counts the UUIDs made when crypto/rand fails, so each of
// them still differs from the last.
var uuidFallback atomic.Uint64

// newUUID is a random (version 4) UUID. When crypto/rand fails it mixes
// the time and a counter in instead of handing out the same all-zero
// value to every caller.
func newUUID() string {
	var b [16]byte
	if _, err := rand.Read(b[:]); err != nil {
		n := uuidFallback.Add(1)
		t := uint64(time.Now().UnixNano())
		for i := range b {
			b[i] = byte(t>>(i*4)) ^ byte(n>>(i*3)) ^ byte(i*37+11)
		}
	}
	b[6] = b[6]&0x0f | 0x40
	b[8] = b[8]&0x3f | 0x80
	return fmt.Sprintf("%x-%x-%x-%x-%x", b[0:4], b[4:6], b[6:8], b[8:10], b[10:])
}
