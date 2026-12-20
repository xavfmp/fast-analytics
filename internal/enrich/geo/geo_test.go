package geo

import (
	"bytes"
	"compress/gzip"
	"context"
	"net"
	"net/http"
	"net/http/httptest"
	"net/netip"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/maxmind/mmdbwriter"
	"github.com/maxmind/mmdbwriter/mmdbtype"
)

func cityDB(t *testing.T, country, region, city string, lat, lon float64) []byte {
	t.Helper()
	w, err := mmdbwriter.New(mmdbwriter.Options{DatabaseType: "DBIP-City-Lite", RecordSize: 24, IncludeReservedNetworks: true})
	if err != nil {
		t.Fatal(err)
	}
	_, n, _ := net.ParseCIDR("203.0.113.0/24")
	if err := w.Insert(n, mmdbtype.Map{
		"country":      mmdbtype.Map{"iso_code": mmdbtype.String(country)},
		"subdivisions": mmdbtype.Slice{mmdbtype.Map{"names": mmdbtype.Map{"en": mmdbtype.String(region)}}},
		"city":         mmdbtype.Map{"names": mmdbtype.Map{"en": mmdbtype.String(city)}},
		"location":     mmdbtype.Map{"latitude": mmdbtype.Float64(lat), "longitude": mmdbtype.Float64(lon)},
	}); err != nil {
		t.Fatal(err)
	}
	var b bytes.Buffer
	if _, err := w.WriteTo(&b); err != nil {
		t.Fatal(err)
	}
	return b.Bytes()
}

func asnDB(t *testing.T, asn uint, org string) []byte {
	t.Helper()
	w, err := mmdbwriter.New(mmdbwriter.Options{DatabaseType: "DBIP-ASN-Lite", RecordSize: 24, IncludeReservedNetworks: true})
	if err != nil {
		t.Fatal(err)
	}
	_, n, _ := net.ParseCIDR("203.0.113.0/24")
	if err := w.Insert(n, mmdbtype.Map{
		"autonomous_system_number":       mmdbtype.Uint32(asn),
		"autonomous_system_organization": mmdbtype.String(org),
	}); err != nil {
		t.Fatal(err)
	}
	var b bytes.Buffer
	if _, err := w.WriteTo(&b); err != nil {
		t.Fatal(err)
	}
	return b.Bytes()
}

func write(t *testing.T, dir, name string, b []byte) {
	t.Helper()
	if err := os.WriteFile(filepath.Join(dir, name), b, 0o644); err != nil {
		t.Fatal(err)
	}
}

var testIP = netip.MustParseAddr("203.0.113.9")

func TestOpenMissingFilesReturnsEmptyReader(t *testing.T) {
	r, err := Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	if g := r.Lookup(testIP); g != (Geo{}) {
		t.Fatalf("got %+v", g)
	}
}

func TestOpenCorruptFilesReturnsEmptyReader(t *testing.T) {
	d := t.TempDir()
	write(t, d, "dbip-city-lite-2026-12.mmdb", []byte("garbage"))
	r, err := Open(d)
	if err != nil {
		t.Fatal(err)
	}
	if g := r.Lookup(testIP); g != (Geo{}) {
		t.Fatalf("got %+v", g)
	}
}

func TestLookupUsesTestMMDB(t *testing.T) {
	d := t.TempDir()
	write(t, d, "dbip-city-lite-2026-12.mmdb", cityDB(t, "FR", "Île-de-France", "Paris", 48.85661, 2.35222))
	write(t, d, "dbip-asn-lite-2026-12.mmdb", asnDB(t, 3215, "Orange S.A."))
	r, _ := Open(d)
	// coordinates are rounded to two decimals (about 1 km)
	want := Geo{Country: "FR", Region: "Île-de-France", City: "Paris", Lat: 48.86, Lon: 2.35, ASN: 3215, ASOrg: "Orange S.A."}
	if g := r.Lookup(testIP); g != want {
		t.Fatalf("got %+v", g)
	}
	if g := r.Lookup(netip.MustParseAddr("198.51.100.1")); g != (Geo{}) {
		t.Fatalf("unknown ip: %+v", g)
	}
	if g := r.Lookup(netip.Addr{}); g != (Geo{}) {
		t.Fatalf("invalid ip: %+v", g)
	}
}

func TestReloadSwapsAtomically(t *testing.T) {
	d := t.TempDir()
	write(t, d, "dbip-city-lite-2026-11.mmdb", cityDB(t, "FR", "A", "Paris", 0, 0))
	r, _ := Open(d)
	if r.Lookup(testIP).City != "Paris" {
		t.Fatal("setup")
	}
	write(t, d, "dbip-city-lite-2026-12.mmdb", cityDB(t, "DE", "B", "Berlin", 0, 0))
	if err := r.Reload(); err != nil {
		t.Fatal(err)
	}
	if g := r.Lookup(testIP); g.City != "Berlin" || g.Country != "DE" {
		t.Fatalf("got %+v (cache must be reset)", g)
	}
}

func gz(t *testing.T, b []byte) []byte {
	var buf bytes.Buffer
	zw := gzip.NewWriter(&buf)
	zw.Write(b)
	zw.Close()
	return buf.Bytes()
}

func TestUpdaterDownloadsWhenMissingAndKeepsOldOnFailure(t *testing.T) {
	fail := false
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if fail {
			http.Error(w, "boom", 500)
			return
		}
		switch filepath.Base(r.URL.Path) {
		case "dbip-city-lite-2026-12.mmdb.gz":
			w.Write(gz(t, cityDB(t, "FR", "R", "Paris", 0, 0)))
		case "dbip-asn-lite-2026-12.mmdb.gz":
			w.Write(gz(t, asnDB(t, 3215, "Orange")))
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()
	d := t.TempDir()
	reader, _ := Open(d)
	u := &Updater{Dir: d, Client: srv.Client(), Reader: reader, URLs: func(now time.Time) []string {
		m := now.Format("2006-01")
		return []string{srv.URL + "/dbip-city-lite-" + m + ".mmdb.gz", srv.URL + "/dbip-asn-lite-" + m + ".mmdb.gz"}
	}}
	dec := time.Date(2026, 12, 5, 0, 0, 0, 0, time.UTC)
	if err := u.Update(context.Background(), dec); err != nil {
		t.Fatal(err)
	}
	if g := reader.Lookup(testIP); g.City != "Paris" || g.ASN != 3215 {
		t.Fatalf("after update: %+v", g)
	}
	// Next month the download fails: the old files and lookups must survive.
	fail = true
	if err := u.Update(context.Background(), dec.AddDate(0, 1, 0)); err == nil {
		t.Fatal("expected error")
	}
	if g := reader.Lookup(testIP); g.City != "Paris" {
		t.Fatalf("lookup broke after failed update: %+v", g)
	}
	if m, _ := filepath.Glob(filepath.Join(d, "*.tmp*")); len(m) != 0 {
		t.Fatalf("temp files left: %v", m)
	}
}
