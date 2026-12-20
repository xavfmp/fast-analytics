//go:build integration

package hits

import (
	"context"
	"errors"
	"testing"
	"time"
)

var utc = time.UTC

func day(y int, m time.Month, d, h, mi int) time.Time { return time.Date(y, m, d, h, mi, 0, 0, utc) }

func seed(t *testing.T, s *Store, hs ...Hit) {
	t.Helper()
	if err := s.InsertBatch(context.Background(), hs); err != nil {
		t.Fatal(err)
	}
}

func q(from, to time.Time, interval string, tz *time.Location) Query {
	return Query{SiteID: 1, From: from, To: to, Interval: interval, TZ: tz}
}

func TestSummaryUniqueVisitorsMergeAcrossDays(t *testing.T) {
	s := newStore(t)
	seed(t, s,
		hit(1, 42, "/a", day(2026, 12, 1, 10, 0)),
		hit(1, 42, "/b", day(2026, 12, 2, 10, 0)),
		hit(1, 43, "/a", day(2026, 12, 2, 11, 0)),
	)
	r, err := s.Summary(context.Background(), q(day(2026, 12, 1, 0, 0), day(2026, 12, 3, 0, 0), "day", utc))
	if err != nil {
		t.Fatal(err)
	}
	if r.Visitors != 2 || r.Views != 3 {
		t.Fatalf("period totals: visitors=%d views=%d (visitor seen on two days must count once)", r.Visitors, r.Views)
	}
	if len(r.Series) != 2 || r.Series[0].Visitors != 1 || r.Series[1].Visitors != 2 || r.Series[0].Views != 1 || r.Series[1].Views != 2 {
		t.Fatalf("series: %+v", r.Series)
	}
}

func TestSummaryDayBucketsUseSiteTimezone(t *testing.T) {
	s := newStore(t)
	auckland, err := time.LoadLocation("Pacific/Auckland") // UTC+13 in December
	if err != nil {
		t.Fatal(err)
	}
	seed(t, s, hit(1, 1, "/a", day(2026, 12, 1, 23, 30)))
	r, err := s.Summary(context.Background(), q(day(2026, 12, 1, 0, 0), day(2026, 12, 3, 0, 0), "day", auckland))
	if err != nil {
		t.Fatal(err)
	}
	var got string
	for _, p := range r.Series {
		if p.Views > 0 {
			got = p.T.In(auckland).Format("2006-01-02")
		}
	}
	if got != "2026-12-02" {
		t.Fatalf("hit landed on %q, want 2026-12-02 (series %+v)", got, r.Series)
	}
}

func TestSummaryFillsEmptyBucketsAndPrevious(t *testing.T) {
	s := newStore(t)
	seed(t, s,
		hit(1, 1, "/a", day(2026, 12, 1, 10, 0)), // previous period
		hit(1, 2, "/a", day(2026, 12, 3, 10, 0)), // current period, day 3
		hit(1, 3, "/a", day(2026, 12, 3, 12, 0)),
	)
	r, err := s.Summary(context.Background(), q(day(2026, 12, 3, 0, 0), day(2026, 12, 6, 0, 0), "day", utc))
	if err != nil {
		t.Fatal(err)
	}
	if len(r.Series) != 3 || r.Series[0].Views != 2 || r.Series[1].Views != 0 || r.Series[2].Views != 0 {
		t.Fatalf("series: %+v", r.Series)
	}
	// previous period = the 3 days before: Dec 0..3 contains Dec 1 only
	if r.Previous.Views != 1 || r.Previous.Visitors != 1 {
		t.Fatalf("previous: %+v", r.Previous)
	}
}

func TestSummaryWithFilterReadsRawHits(t *testing.T) {
	s := newStore(t)
	a := hit(1, 1, "/a", day(2026, 12, 1, 10, 0))
	b := hit(1, 2, "/b", day(2026, 12, 1, 11, 0))
	b.Country = "DE"
	seed(t, s, a, b)
	qq := q(day(2026, 12, 1, 0, 0), day(2026, 12, 2, 0, 0), "day", utc)
	qq.Filters = map[string]string{"country": "DE"}
	r, err := s.Summary(context.Background(), qq)
	if err != nil {
		t.Fatal(err)
	}
	if r.Visitors != 1 || r.Views != 1 {
		t.Fatalf("%+v", r)
	}
}

func TestSummaryIsolatesSites(t *testing.T) {
	s := newStore(t)
	seed(t, s, hit(1, 1, "/a", day(2026, 12, 1, 10, 0)), hit(2, 1, "/a", day(2026, 12, 1, 10, 0)))
	r, _ := s.Summary(context.Background(), q(day(2026, 12, 1, 0, 0), day(2026, 12, 2, 0, 0), "day", utc))
	if r.Views != 1 {
		t.Fatalf("views=%d", r.Views)
	}
}

func TestBreakdownOrdersByVisitorsThenViews(t *testing.T) {
	s := newStore(t)
	seed(t, s,
		hit(1, 1, "/a", day(2026, 12, 1, 10, 0)), hit(1, 2, "/a", day(2026, 12, 1, 10, 1)),
		hit(1, 1, "/b", day(2026, 12, 1, 10, 2)), hit(1, 1, "/b", day(2026, 12, 1, 10, 3)), hit(1, 1, "/b", day(2026, 12, 1, 10, 4)),
		hit(1, 3, "/c", day(2026, 12, 1, 10, 5)),
	)
	rows, err := s.Breakdown(context.Background(), q(day(2026, 12, 1, 0, 0), day(2026, 12, 2, 0, 0), "day", utc), "path", 10)
	if err != nil {
		t.Fatal(err)
	}
	if len(rows) != 3 || rows[0].Value != "/a" || rows[0].Visitors != 2 || rows[1].Value != "/b" || rows[1].Views != 3 || rows[2].Value != "/c" {
		t.Fatalf("%+v", rows)
	}
	rows, _ = s.Breakdown(context.Background(), q(day(2026, 12, 1, 0, 0), day(2026, 12, 2, 0, 0), "day", utc), "path", 1)
	if len(rows) != 1 {
		t.Fatalf("limit ignored: %d rows", len(rows))
	}
}

func TestBreakdownWithFilter(t *testing.T) {
	s := newStore(t)
	a := hit(1, 1, "/fr", day(2026, 12, 1, 10, 0))
	b := hit(1, 2, "/de", day(2026, 12, 1, 10, 0))
	b.Country = "DE"
	seed(t, s, a, b)
	qq := q(day(2026, 12, 1, 0, 0), day(2026, 12, 2, 0, 0), "day", utc)
	qq.Filters = map[string]string{"country": "DE"}
	rows, err := s.Breakdown(context.Background(), qq, "path", 10)
	if err != nil || len(rows) != 1 || rows[0].Value != "/de" {
		t.Fatalf("%+v %v", rows, err)
	}
}

func TestBreakdownRejectsUnknownDim(t *testing.T) {
	s := newStore(t)
	qq := q(day(2026, 12, 1, 0, 0), day(2026, 12, 2, 0, 0), "day", utc)
	for _, d := range []string{"nope", "path; DROP TABLE hits", "", "visitor"} {
		if _, err := s.Breakdown(context.Background(), qq, d, 10); !errors.Is(err, ErrBadDim) {
			t.Fatalf("dim %q: %v", d, err)
		}
	}
	qq.Filters = map[string]string{"visitor": "1"}
	if _, err := s.Breakdown(context.Background(), qq, "path", 10); !errors.Is(err, ErrBadDim) {
		t.Fatalf("filter key must be whitelisted: %v", err)
	}
}

func TestFilterValueIsParameterized(t *testing.T) {
	s := newStore(t)
	seed(t, s, hit(1, 1, "/a", day(2026, 12, 1, 10, 0)))
	qq := q(day(2026, 12, 1, 0, 0), day(2026, 12, 2, 0, 0), "day", utc)
	qq.Filters = map[string]string{"path": "' OR 1=1 --"}
	r, err := s.Summary(context.Background(), qq)
	if err != nil || r.Views != 0 {
		t.Fatalf("%+v %v", r, err)
	}
	rows, err := s.Breakdown(context.Background(), qq, "path", 10)
	if err != nil || len(rows) != 0 {
		t.Fatalf("%+v %v", rows, err)
	}
}

func TestBreakdownASNCarriesOrgLabel(t *testing.T) {
	s := newStore(t)
	h := hit(1, 1, "/a", day(2026, 12, 1, 10, 0))
	h.ASN, h.ASOrg = 3215, "Orange S.A."
	seed(t, s, h)
	rows, err := s.Breakdown(context.Background(), q(day(2026, 12, 1, 0, 0), day(2026, 12, 2, 0, 0), "day", utc), "asn", 10)
	if err != nil || len(rows) != 1 || rows[0].Value != "3215" || rows[0].Label != "Orange S.A." {
		t.Fatalf("%+v %v", rows, err)
	}
}

func TestRealtimeWindowFiveMinutes(t *testing.T) {
	s := newStore(t)
	now := time.Now().UTC()
	seed(t, s,
		hit(1, 1, "/a", now.Add(-4*time.Minute)),
		hit(1, 1, "/b", now.Add(-3*time.Minute)),
		hit(1, 2, "/a", now.Add(-1*time.Minute)),
		hit(1, 3, "/a", now.Add(-6*time.Minute)),
		hit(2, 4, "/a", now.Add(-1*time.Minute)),
	)
	n, err := s.Realtime(context.Background(), 1)
	if err != nil || n != 2 {
		t.Fatalf("n=%d err=%v", n, err)
	}
}

func located(h Hit, country, city string, lat, lon float32) Hit {
	h.Country, h.City, h.Lat, h.Lon = country, city, lat, lon
	return h
}

func TestCitiesGroupsByCityAndSkipsUnlocated(t *testing.T) {
	s := newStore(t)
	at := day(2026, 12, 1, 10, 0)
	seed(t, s,
		located(hit(1, 1, "/a", at), "FR", "Paris", 48.86, 2.35),
		located(hit(1, 1, "/b", at.Add(time.Minute)), "FR", "Paris", 48.86, 2.35),
		located(hit(1, 2, "/a", at.Add(2*time.Minute)), "FR", "Paris", 48.86, 2.35),
		located(hit(1, 3, "/a", at), "FR", "Lyon", 45.76, 4.84),
		located(hit(1, 4, "/a", at), "FR", "Nice", 0, 0),         // recorded before coordinates existed
		located(hit(1, 5, "/a", at), "FR", "", 46.0, 2.0),        // country-level fix only
		located(hit(2, 6, "/a", at), "FR", "Paris", 48.86, 2.35), // other site
	)
	rows, err := s.Cities(context.Background(), q(day(2026, 12, 1, 0, 0), day(2026, 12, 2, 0, 0), "day", utc), 10)
	if err != nil {
		t.Fatal(err)
	}
	if len(rows) != 2 {
		t.Fatalf("%+v", rows)
	}
	p := rows[0]
	if p.Country != "FR" || p.City != "Paris" || p.Visitors != 2 || p.Views != 3 || p.Lat != 48.86 || p.Lon != 2.35 {
		t.Fatalf("%+v", p)
	}
	if rows[1].City != "Lyon" {
		t.Fatalf("%+v", rows[1])
	}
}

func TestCitiesHonoursFiltersAndLimit(t *testing.T) {
	s := newStore(t)
	at := day(2026, 12, 1, 10, 0)
	seed(t, s,
		located(hit(1, 1, "/a", at), "FR", "Paris", 48.86, 2.35),
		located(hit(1, 2, "/a", at), "DE", "Berlin", 52.52, 13.4),
		located(hit(1, 3, "/a", at), "DE", "Munich", 48.14, 11.58),
	)
	qq := q(day(2026, 12, 1, 0, 0), day(2026, 12, 2, 0, 0), "day", utc)
	qq.Filters = map[string]string{"country": "DE"}
	rows, err := s.Cities(context.Background(), qq, 10)
	if err != nil || len(rows) != 2 {
		t.Fatalf("%+v %v", rows, err)
	}
	if rows, _ = s.Cities(context.Background(), qq, 1); len(rows) != 1 {
		t.Fatalf("limit ignored: %d", len(rows))
	}
	qq.Filters = map[string]string{"bogus": "x"}
	if _, err := s.Cities(context.Background(), qq, 10); !errors.Is(err, ErrBadDim) {
		t.Fatalf("err=%v", err)
	}
}

func TestSummaryFifteenMinuteBucketsReadRawHitsAndFillGaps(t *testing.T) {
	s := newStore(t)
	d := time.Date(2026, 12, 20, 12, 0, 0, 0, time.UTC)
	seed(t, s,
		hit(1, 1, "/a", d.Add(3*time.Minute)),
		hit(1, 2, "/a", d.Add(14*time.Minute)),
		hit(1, 1, "/b", d.Add(16*time.Minute)),
		hit(1, 3, "/b", d.Add(50*time.Minute)),
	)
	r, err := s.Summary(context.Background(), q(d, d.Add(time.Hour), "15min", time.UTC))
	if err != nil {
		t.Fatal(err)
	}
	if len(r.Series) != 4 {
		t.Fatalf("%+v", r.Series)
	}
	wantViews := []uint64{2, 1, 0, 1}
	wantVisitors := []uint64{2, 1, 0, 1}
	for i := range wantViews {
		if r.Series[i].Views != wantViews[i] || r.Series[i].Visitors != wantVisitors[i] {
			t.Fatalf("bucket %d: %+v", i, r.Series[i])
		}
	}
	if !r.Series[1].T.Equal(d.Add(15 * time.Minute)) {
		t.Fatalf("second bucket starts at %v", r.Series[1].T)
	}
	if r.Views != 4 {
		t.Fatalf("totals %d", r.Views)
	}
}

func TestSummaryFifteenMinuteBucketsHonourFilters(t *testing.T) {
	s := newStore(t)
	d := time.Date(2026, 12, 20, 12, 0, 0, 0, time.UTC)
	other := hit(1, 2, "/a", d.Add(4*time.Minute))
	other.Country = "BE"
	seed(t, s, hit(1, 1, "/a", d.Add(3*time.Minute)), other)
	qq := q(d, d.Add(30*time.Minute), "15min", time.UTC)
	qq.Filters = map[string]string{"country": "FR"}
	r, err := s.Summary(context.Background(), qq)
	if err != nil {
		t.Fatal(err)
	}
	if len(r.Series) != 2 || r.Series[0].Views != 1 {
		t.Fatalf("%+v", r.Series)
	}
}
