package discord

import (
	"fmt"
	"net"
	"net/netip"
	"net/url"
	"strconv"
	"strings"

	"k8s.io/apimachinery/pkg/util/validation"
)

const defaultHTTPSPort = "443"

// ExtraHosts are the webhook hosts the operator's administrator allows besides
// AllowedWebhookHosts, for servers with a Discord-compatible webhook API such
// as Fluxer. Each is a lowercase host:port: an entry allows exactly one port,
// so a Secret can't aim posts at another service on the same machine. Build it
// with ParseExtraHosts, and only from operator configuration, never from a
// FeedGroup or a Secret.
type ExtraHosts map[string]bool

// ParseExtraHosts parses a comma-separated list of host or host:port entries
// (the port defaults to 443). Blank entries are ignored. Anything else, such as
// a URL or a wildcard, is an error, not an entry that never matches.
func ParseExtraHosts(list string) (ExtraHosts, error) {
	hosts := ExtraHosts{}
	for entry := range strings.SplitSeq(list, ",") {
		entry = strings.ToLower(strings.TrimSpace(entry))
		if entry == "" {
			continue
		}
		u, ok := parseHostEntry(entry)
		if !ok {
			return nil, fmt.Errorf("invalid webhook host %q: want a host name or IP address, optionally with a port "+
				"(chat.example.com or chat.example.com:8443), without a scheme, path or wildcard", entry)
		}
		hosts[hostPort(u)] = true
	}
	return hosts, nil
}

// parseHostEntry parses a host or host:port. ok is false if entry has anything
// more (or less) than that, such as a path or an empty port.
func parseHostEntry(entry string) (u *url.URL, ok bool) {
	u, err := url.Parse("https://" + entry)
	if err != nil || u.Host != entry {
		return nil, false
	}
	return u, !strings.HasSuffix(entry, ":") && validPort(u.Port()) && validHostname(u.Hostname())
}

// allows reports whether u's host and port are exactly one of the entries. It
// does not look at the scheme: prepareRequest requires HTTPS for every host.
func (h ExtraHosts) allows(u *url.URL) bool {
	return h[hostPort(u)]
}

func hostPort(u *url.URL) string {
	port := u.Port()
	if port == "" {
		port = defaultHTTPSPort
	}
	return net.JoinHostPort(strings.ToLower(u.Hostname()), port)
}

// validPort reports whether port is empty (the default) or a TCP port written
// as hostPort will compare it: 1-65535, without leading zeros.
func validPort(port string) bool {
	if port == "" {
		return true
	}
	n, err := strconv.ParseUint(port, 10, 16)
	return err == nil && n > 0 && strconv.FormatUint(n, 10) == port
}

func validHostname(host string) bool {
	if _, err := netip.ParseAddr(host); err == nil {
		return true
	}
	return len(validation.IsDNS1123Subdomain(host)) == 0
}
