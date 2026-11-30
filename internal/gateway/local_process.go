package gateway

import (
	"context"
	"net"
	"net/http"
	"net/netip"
	"path"
	"strings"
	"sync"
	"time"

	"github.com/yetone/magpie/internal/proc"
	"github.com/yetone/magpie/internal/usage"
)

// clientProcess is the program behind a request made on this computer whose
// User-Agent says only an HTTP library, a runtime or an SDK. The Routing page
// otherwise draws every such program as one "Go-http-client" or
// "python-httpx" node. The lookup runs beside the request and lives only as
// long as its TCP connection, so a reused port cannot name the wrong program.
type connOwner struct {
	local, remote netip.AddrPort
}

type ownerEntry struct {
	name    string
	looking bool
	done    bool
}

type ownerCache struct {
	look       func(context.Context, connOwner) string
	maxConns   int
	maxLookups int

	mu      sync.Mutex
	m       map[connOwner]*ownerEntry
	running int
}

const (
	ownerConnectionsMost = 4096
	ownerLookupsMost     = 4
)

var clientProcesses = &ownerCache{look: lookClientProcess, maxConns: ownerConnectionsMost, maxLookups: ownerLookupsMost}

// of is the process name on this connection as last found, or "" while it is
// still being looked up. At most one lookup runs for a connection and at most
// four run at once. When the cache is full, a new connection is left unknown
// rather than making open connections repeat an expensive process-table
// lookup. A failed lookup stays unknown until the connection closes.
func (c *ownerCache) of(conn connOwner) string {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.m == nil {
		c.m = map[connOwner]*ownerEntry{}
	}
	e := c.m[conn]
	if e == nil {
		most := c.maxConns
		if most <= 0 {
			most = ownerConnectionsMost
		}
		if len(c.m) >= most {
			return ""
		}
		e = &ownerEntry{}
		c.m[conn] = e
	}
	name := e.name
	if !e.done && !e.looking {
		most := c.maxLookups
		if most <= 0 {
			most = ownerLookupsMost
		}
		if c.running >= most {
			return name
		}
		e.looking = true
		c.running++
		go func() {
			ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
			name := c.look(ctx, conn)
			cancel()
			c.mu.Lock()
			c.running--
			if c.m[conn] == e {
				e.name, e.looking, e.done = cleanProcessName(name), false, true
			}
			c.mu.Unlock()
		}()
	}
	return name
}

func (c *ownerCache) drop(conn connOwner) {
	c.mu.Lock()
	delete(c.m, conn)
	c.mu.Unlock()
}

// dropConn forgets a connection when HTTP is done with it.
func (c *ownerCache) dropConn(conn net.Conn, state http.ConnState) {
	if state != http.StateClosed && state != http.StateHijacked {
		return
	}
	if key, ok := connOwnerOf(conn.LocalAddr(), conn.RemoteAddr()); ok {
		c.drop(key)
	}
}

func lookClientProcess(ctx context.Context, conn connOwner) string {
	name, err := proc.ProgramOfConnection(ctx, conn.local, conn.remote)
	if err != nil {
		return ""
	}
	return name
}

func cleanProcessName(name string) string {
	name = strings.TrimSpace(strings.ReplaceAll(name, "\x00", ""))
	name = path.Base(strings.ReplaceAll(name, `\`, "/"))
	if name == "." || name == ".." || name == "/" {
		return ""
	}
	if runes := []rune(name); len(runes) > 128 {
		name = string(runes[:128])
	}
	return name
}

// localProcessOf names the process behind a library-only caller on this
// computer's loopback interface. A request with an agent in its User-Agent,
// path or magpie-<agent> token never reads the process table.
func localProcessOf(r *http.Request) string {
	if !libraryOnlyCaller(r) {
		return ""
	}
	local, ok := r.Context().Value(http.LocalAddrContextKey).(net.Addr)
	if !ok {
		return ""
	}
	conn, ok := connOwnerOf(local, stringAddr{r.RemoteAddr})
	if !ok {
		return ""
	}
	if !conn.local.Addr().IsLoopback() {
		return ""
	}
	return clientProcesses.of(conn)
}

func libraryOnlyCaller(r *http.Request) bool {
	if pathAgent(r) != "" {
		return false
	}
	if id, ok := strings.CutPrefix(callerKey(r), Token+"-"); ok && id != "" {
		return false
	}
	ua := strings.TrimSpace(r.Header.Get("User-Agent"))
	return ua == "" || usage.IsLibrary(agentOf(r))
}

type stringAddr struct{ value string }

func (a stringAddr) Network() string { return "tcp" }
func (a stringAddr) String() string  { return a.value }

func connOwnerOf(server, peer net.Addr) (connOwner, bool) {
	if server == nil || peer == nil {
		return connOwner{}, false
	}
	gateway, err := netip.ParseAddrPort(server.String())
	if err != nil {
		return connOwner{}, false
	}
	client, err := netip.ParseAddrPort(peer.String())
	if err != nil {
		return connOwner{}, false
	}
	gateway = netip.AddrPortFrom(gateway.Addr().WithZone("").Unmap(), gateway.Port())
	client = netip.AddrPortFrom(client.Addr().WithZone("").Unmap(), client.Port())
	if !gateway.IsValid() || !client.IsValid() {
		return connOwner{}, false
	}
	return connOwner{local: client, remote: gateway}, true
}
