package collect

import (
	"net/http"
	"net/netip"
	"testing"
)

var trusted = []netip.Prefix{netip.MustParsePrefix("10.0.0.0/8")}

func req(remote string, hdr map[string]string) *http.Request {
	r, _ := http.NewRequest("GET", "/", nil)
	r.RemoteAddr = remote
	for k, v := range hdr {
		r.Header.Set(k, v)
	}
	return r
}

func TestClientIPIgnoresForwardedFromUntrusted(t *testing.T) {
	ip := ClientIP(req("198.51.100.9:1234", map[string]string{"X-Forwarded-For": "1.2.3.4", "X-Real-IP": "5.6.7.8"}), trusted)
	if ip != netip.MustParseAddr("198.51.100.9") {
		t.Fatalf("got %v", ip)
	}
}

func TestClientIPUsesForwardedFromTrustedProxy(t *testing.T) {
	ip := ClientIP(req("10.0.0.1:80", map[string]string{"X-Forwarded-For": "9.9.9.9, 1.2.3.4, 10.0.0.5"}), trusted)
	if ip != netip.MustParseAddr("1.2.3.4") {
		t.Fatalf("got %v (spoofed left entry must be ignored)", ip)
	}
}

func TestClientIPUsesRealIPWhenNoForwarded(t *testing.T) {
	ip := ClientIP(req("10.0.0.1:80", map[string]string{"X-Real-IP": "1.2.3.4"}), trusted)
	if ip != netip.MustParseAddr("1.2.3.4") {
		t.Fatalf("got %v", ip)
	}
}

func TestClientIPUnmapsIPv4InIPv6(t *testing.T) {
	ip := ClientIP(req("[::ffff:198.51.100.9]:1234", nil), nil)
	if ip != netip.MustParseAddr("198.51.100.9") {
		t.Fatalf("got %v", ip)
	}
}

func TestClientIPGarbageForwardedFallsBackToRemote(t *testing.T) {
	ip := ClientIP(req("10.0.0.1:80", map[string]string{"X-Forwarded-For": "not-an-ip"}), trusted)
	if ip != netip.MustParseAddr("10.0.0.1") {
		t.Fatalf("got %v", ip)
	}
}

func TestClientIPIPv6(t *testing.T) {
	ip := ClientIP(req("[2001:db8::1]:443", nil), nil)
	if ip != netip.MustParseAddr("2001:db8::1") {
		t.Fatalf("got %v", ip)
	}
}
