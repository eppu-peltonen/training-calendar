package web

import (
	"net"
	"net/http"
	"strings"
)

// The app either serves the internet itself (DOMAIN set) or sits behind a reverse proxy on the
// same machine, such as Caddy, that terminates TLS and forwards to it over loopback. A request
// that arrives over loopback came through that proxy, so its X-Forwarded-Proto and
// X-Forwarded-For headers say what the proxy saw. From any other address the headers are the
// client's own words and are ignored.

// viaLocalProxy reports whether r came over loopback, that is from a proxy on this machine.
func viaLocalProxy(r *http.Request) bool {
	ip := net.ParseIP(remoteHost(r))
	return ip != nil && ip.IsLoopback()
}

// isHTTPS reports whether the client reached the app over HTTPS: directly over TLS, or through
// the local proxy, which says so in X-Forwarded-Proto.
func isHTTPS(r *http.Request) bool {
	if r.TLS != nil {
		return true
	}
	return viaLocalProxy(r) && strings.EqualFold(lastForwarded(r, "X-Forwarded-Proto"), "https")
}

// clientOf is the address of the client a request came from: the connection's address, or,
// through the local proxy, the address the proxy put last in X-Forwarded-For. Only that last
// entry is the proxy's own; anything before it came from the client and could be made up.
func clientOf(r *http.Request) string {
	if viaLocalProxy(r) {
		if ip := net.ParseIP(lastForwarded(r, "X-Forwarded-For")); ip != nil {
			return ip.String()
		}
	}
	return remoteHost(r)
}

// remoteHost is the connection's address without its port.
func remoteHost(r *http.Request) string {
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return r.RemoteAddr
	}
	return host
}

// lastForwarded is the last comma-separated entry of header, across all its lines, trimmed.
func lastForwarded(r *http.Request, header string) string {
	values := r.Header.Values(header)
	if len(values) == 0 {
		return ""
	}
	entries := strings.Split(values[len(values)-1], ",")
	return strings.TrimSpace(entries[len(entries)-1])
}
