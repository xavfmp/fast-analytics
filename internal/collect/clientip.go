package collect

import (
	"net/http"
	"net/netip"
	"strings"
)

func isTrusted(a netip.Addr, trusted []netip.Prefix) bool {
	for _, p := range trusted {
		if p.Contains(a) {
			return true
		}
	}
	return false
}

// ClientIP returns the visitor's address. Forwarding headers are honoured
// only when the direct peer is a trusted proxy; X-Forwarded-For is read from
// the right, skipping trusted hops, so entries injected by the client are
// ignored.
func ClientIP(r *http.Request, trusted []netip.Prefix) netip.Addr {
	var remote netip.Addr
	if ap, err := netip.ParseAddrPort(r.RemoteAddr); err == nil {
		remote = ap.Addr().Unmap()
	} else if a, err := netip.ParseAddr(r.RemoteAddr); err == nil {
		remote = a.Unmap()
	}
	if !remote.IsValid() || !isTrusted(remote, trusted) {
		return remote
	}
	if xff := r.Header.Get("X-Forwarded-For"); xff != "" {
		parts := strings.Split(xff, ",")
		for i := len(parts) - 1; i >= 0; i-- {
			a, err := netip.ParseAddr(strings.TrimSpace(parts[i]))
			if err != nil {
				return remote
			}
			a = a.Unmap()
			if !isTrusted(a, trusted) {
				return a
			}
		}
		return remote
	}
	if a, err := netip.ParseAddr(strings.TrimSpace(r.Header.Get("X-Real-IP"))); err == nil {
		return a.Unmap()
	}
	return remote
}
