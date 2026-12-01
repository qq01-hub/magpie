package gateway

import (
	"net"
	"net/url"
	"strings"

	"github.com/yetone/magpie/internal/provider"
)

// upstreamUsage names the endpoint and wire API a gateway try selected.
// A plugin's fetch chooses its own destination, so both stay unknown there.
func upstreamUsage(p provider.Provider, proto provider.Protocol) (host, protocol string) {
	if p.IsPlugin() {
		return "", ""
	}
	return upstreamTarget(p.Base(proto), proto)
}

// upstreamTarget names an endpoint already chosen for a wire API.
func upstreamTarget(base string, proto provider.Protocol) (host, protocol string) {
	switch proto {
	case provider.Chat, provider.Responses, provider.Anthropic, provider.Gemini:
		protocol = string(proto)
	}
	u, err := url.Parse(strings.TrimSpace(base))
	if err != nil || u.Scheme != "http" && u.Scheme != "https" || u.Hostname() == "" {
		return "", protocol
	}
	name := strings.ToLower(u.Hostname())
	if port := u.Port(); port != "" {
		return net.JoinHostPort(name, port), protocol
	}
	if strings.Contains(name, ":") {
		name = "[" + name + "]"
	}
	return name, protocol
}
