package collect

import (
	"net/netip"
	"testing"
)

var (
	salt1 = []byte("salt-one-0123456")
	salt2 = []byte("salt-two-0123456")
	ip1   = netip.MustParseAddr("203.0.113.7")
)

func TestVisitorIDStableSameDay(t *testing.T) {
	if VisitorID(salt1, 1, ip1, "ua") != VisitorID(salt1, 1, ip1, "ua") {
		t.Fatal("not deterministic")
	}
}

func TestVisitorIDDiffersAcrossSalts(t *testing.T) {
	if VisitorID(salt1, 1, ip1, "ua") == VisitorID(salt2, 1, ip1, "ua") {
		t.Fatal("same id across salts")
	}
}

func TestVisitorIDDiffersAcrossSites(t *testing.T) {
	if VisitorID(salt1, 1, ip1, "ua") == VisitorID(salt1, 2, ip1, "ua") {
		t.Fatal("same id across sites")
	}
}

func TestVisitorIDDiffersAcrossIPAndUA(t *testing.T) {
	a := VisitorID(salt1, 1, ip1, "ua")
	if a == VisitorID(salt1, 1, netip.MustParseAddr("203.0.113.8"), "ua") || a == VisitorID(salt1, 1, ip1, "ub") {
		t.Fatal("collision")
	}
}

func TestVisitorIDTreatsMappedIPv4AsIPv4(t *testing.T) {
	m := netip.MustParseAddr("::ffff:203.0.113.7")
	if VisitorID(salt1, 1, ip1, "ua") != VisitorID(salt1, 1, m, "ua") {
		t.Fatal("mapped address hashed differently")
	}
}
