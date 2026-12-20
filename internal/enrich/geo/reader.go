// Package geo resolves an IP address to country/region/city and ASN using
// local DB-IP Lite databases. No network call is made per lookup.
package geo

import (
	"math"
	"net/netip"
	"path/filepath"
	"sort"
	"sync/atomic"

	lru "github.com/hashicorp/golang-lru/v2"
	"github.com/oschwald/maxminddb-golang"
)

type Geo struct {
	Country string
	Region  string
	City    string
	Lat     float32 // city-level latitude rounded to 2 decimals (about 1 km), 0 when unknown
	Lon     float32
	ASN     uint32
	ASOrg   string
}

type cityRec struct {
	Country struct {
		ISOCode string `maxminddb:"iso_code"`
	} `maxminddb:"country"`
	Subdivisions []struct {
		Names map[string]string `maxminddb:"names"`
	} `maxminddb:"subdivisions"`
	City struct {
		Names map[string]string `maxminddb:"names"`
	} `maxminddb:"city"`
	Location struct {
		Latitude  float64 `maxminddb:"latitude"`
		Longitude float64 `maxminddb:"longitude"`
	} `maxminddb:"location"`
}

func round2(v float64) float32 { return float32(math.Round(v*100) / 100) }

type asnRec struct {
	ASN uint   `maxminddb:"autonomous_system_number"`
	Org string `maxminddb:"autonomous_system_organization"`
}

type dbs struct {
	city, asn *maxminddb.Reader
	cache     *lru.Cache[netip.Addr, Geo]
}

type Reader struct {
	dir string
	cur atomic.Pointer[dbs]
}

// Open loads the newest dbip-city-lite*.mmdb and dbip-asn-lite*.mmdb found in
// dir. Missing or unreadable files are not an error: the reader then returns
// empty results for the affected fields.
func Open(dir string) (*Reader, error) {
	r := &Reader{dir: dir}
	r.Reload()
	return r, nil
}

func newest(dir, pattern string) *maxminddb.Reader {
	m, _ := filepath.Glob(filepath.Join(dir, pattern))
	sort.Sort(sort.Reverse(sort.StringSlice(m)))
	for _, f := range m { // fall back to older files if the newest is corrupt
		if db, err := maxminddb.Open(f); err == nil {
			return db
		}
	}
	return nil
}

// Reload re-reads the database files and swaps them in atomically.
func (r *Reader) Reload() error {
	c, _ := lru.New[netip.Addr, Geo](4096)
	n := &dbs{city: newest(r.dir, "dbip-city-lite*.mmdb"), asn: newest(r.dir, "dbip-asn-lite*.mmdb"), cache: c}
	old := r.cur.Swap(n)
	if old != nil {
		// Readers may still be mid-lookup on the old maps; closing is deferred to GC
		// via finalizers of the mmap, so we do not close explicitly.
		_ = old
	}
	return nil
}

func (r *Reader) Lookup(ip netip.Addr) Geo {
	d := r.cur.Load()
	if d == nil || !ip.IsValid() {
		return Geo{}
	}
	ip = ip.Unmap()
	if g, ok := d.cache.Get(ip); ok {
		return g
	}
	var g Geo
	if d.city != nil {
		var rec cityRec
		if err := d.city.Lookup(ip.AsSlice(), &rec); err == nil {
			g.Country = rec.Country.ISOCode
			if len(rec.Subdivisions) > 0 {
				g.Region = rec.Subdivisions[0].Names["en"]
			}
			g.City = rec.City.Names["en"]
			g.Lat, g.Lon = round2(rec.Location.Latitude), round2(rec.Location.Longitude)
		}
	}
	if d.asn != nil {
		var rec asnRec
		if err := d.asn.Lookup(ip.AsSlice(), &rec); err == nil {
			g.ASN = uint32(rec.ASN)
			g.ASOrg = rec.Org
		}
	}
	d.cache.Add(ip, g)
	return g
}
