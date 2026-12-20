package collect

import (
	"crypto/sha256"
	"encoding/binary"
	"net/netip"
)

// VisitorID derives a daily-rotating anonymous visitor identifier.
func VisitorID(salt []byte, siteID uint32, ip netip.Addr, ua string) uint64 {
	h := sha256.New()
	h.Write(salt)
	var b [4]byte
	binary.BigEndian.PutUint32(b[:], siteID)
	h.Write(b[:])
	a := ip.Unmap().As16()
	h.Write(a[:])
	h.Write([]byte{0})
	h.Write([]byte(ua))
	return binary.BigEndian.Uint64(h.Sum(nil)[:8])
}
