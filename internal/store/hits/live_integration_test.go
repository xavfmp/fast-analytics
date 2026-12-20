//go:build integration

package hits

import (
	"context"
	"testing"
	"time"
)

func liveNow() time.Time { return time.Date(2026, 12, 20, 12, 0, 30, 0, time.UTC) }

func TestLiveEmptySiteHasFullZeroWindowAndNonNilLists(t *testing.T) {
	s := newStore(t)
	r, err := s.Live(context.Background(), 1, liveNow())
	if err != nil {
		t.Fatal(err)
	}
	if r.Online != 0 || len(r.PerMinute) != 30 || r.Recent == nil || r.TopPages == nil || r.TopCountries == nil {
		t.Fatalf("%+v", r)
	}
	if !r.PerMinute[29].T.Equal(time.Date(2026, 12, 20, 12, 0, 0, 0, time.UTC)) || !r.PerMinute[0].T.Equal(time.Date(2026, 12, 20, 11, 31, 0, 0, time.UTC)) {
		t.Fatalf("window %v .. %v", r.PerMinute[0].T, r.PerMinute[29].T)
	}
}

func TestLiveWindowsAndCounts(t *testing.T) {
	s := newStore(t)
	n := liveNow()
	seed(t, s,
		hit(1, 1, "/a", n.Add(-10*time.Second)),
		hit(1, 2, "/a", n.Add(-2*time.Minute)),
		hit(1, 2, "/b", n.Add(-3*time.Minute)),
		hit(1, 3, "/old", n.Add(-20*time.Minute)),  // in feed + chart, not in 5-minute figures
		hit(1, 4, "/gone", n.Add(-45*time.Minute)), // outside everything
	)
	r, err := s.Live(context.Background(), 1, n)
	if err != nil {
		t.Fatal(err)
	}
	if r.Online != 2 {
		t.Fatalf("online %d", r.Online)
	}
	if len(r.Recent) != 4 || r.Recent[0].Path != "/a" || r.Recent[3].Path != "/old" {
		t.Fatalf("recent %+v", r.Recent)
	}
	if len(r.TopPages) != 2 || r.TopPages[0].Value != "/a" || r.TopPages[0].Views != 2 {
		t.Fatalf("top pages %+v", r.TopPages)
	}
	if len(r.TopCountries) != 1 || r.TopCountries[0].Value != "FR" || r.TopCountries[0].Visitors != 2 {
		t.Fatalf("top countries %+v", r.TopCountries)
	}
	var total uint64
	for _, p := range r.PerMinute {
		total += p.Views
	}
	if total != 4 || r.PerMinute[29].Views != 1 {
		t.Fatalf("per minute total %d last %d", total, r.PerMinute[29].Views)
	}
}

func TestLiveIgnoresEventsAndOtherSites(t *testing.T) {
	s := newStore(t)
	n := liveNow()
	ev := hit(1, 9, "/evt", n.Add(-5*time.Second))
	ev.Kind = "event"
	seed(t, s, ev, hit(2, 8, "/other", n.Add(-5*time.Second)), hit(1, 7, "/mine", n.Add(-5*time.Second)))
	r, err := s.Live(context.Background(), 1, n)
	if err != nil {
		t.Fatal(err)
	}
	if r.Online != 1 || len(r.Recent) != 1 || r.Recent[0].Path != "/mine" {
		t.Fatalf("%+v", r)
	}
}

func TestLiveFeedIsCappedAtThirtyNewestFirst(t *testing.T) {
	s := newStore(t)
	n := liveNow()
	var hs []Hit
	for i := 0; i < 40; i++ {
		hs = append(hs, hit(1, uint64(i), "/p", n.Add(-time.Duration(i+1)*time.Second)))
	}
	seed(t, s, hs...)
	r, err := s.Live(context.Background(), 1, n)
	if err != nil {
		t.Fatal(err)
	}
	if len(r.Recent) != 30 || !r.Recent[0].T.After(r.Recent[29].T) {
		t.Fatalf("%d", len(r.Recent))
	}
}

func TestLiveRecentCarriesCityCoordinates(t *testing.T) {
	s := newStore(t)
	n := liveNow()
	h := hit(1, 1, "/a", n.Add(-10*time.Second))
	h.City, h.Lat, h.Lon = "Lille", 50.63, 3.06
	seed(t, s, h)
	r, err := s.Live(context.Background(), 1, n)
	if err != nil {
		t.Fatal(err)
	}
	if len(r.Recent) != 1 || r.Recent[0].Lat != 50.63 || r.Recent[0].Lon != 3.06 {
		t.Fatalf("recent %+v", r.Recent)
	}
}
