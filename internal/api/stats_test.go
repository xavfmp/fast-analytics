package api

import (
	"context"
	"encoding/json"
	"net/url"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"fastanalytics/internal/auth"
	"fastanalytics/internal/store/hits"
	"fastanalytics/internal/store/meta"
)

type fakeStats struct {
	mu        sync.Mutex
	summaries []hits.Query
	breaks    []hits.Query
	dims      []string
	realtime  []uint32
	lives     []uint32
	cityQs    []hits.Query
	cityLimit int
	botQs     []hits.Query
}

func (f *fakeStats) Summary(_ context.Context, q hits.Query) (hits.SummaryResult, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.summaries = append(f.summaries, q)
	return hits.SummaryResult{Visitors: 3, Views: 5, Series: []hits.Point{{T: q.From, Visitors: 3, Views: 5}}, Previous: hits.KPI{Visitors: 1, Views: 2}}, nil
}

func (f *fakeStats) Breakdown(_ context.Context, q hits.Query, dim string, limit int) ([]hits.Row, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.breaks = append(f.breaks, q)
	f.dims = append(f.dims, dim)
	if dim == "bad" {
		return nil, hits.ErrBadDim
	}
	return []hits.Row{{Value: "/a", Visitors: 2, Views: 3}}, nil
}

func (f *fakeStats) Cities(_ context.Context, q hits.Query, limit int) ([]hits.CityPoint, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.cityQs = append(f.cityQs, q)
	f.cityLimit = limit
	return []hits.CityPoint{{Country: "FR", City: "Paris", Lat: 48.86, Lon: 2.35, Visitors: 4, Views: 6}}, nil
}

func (f *fakeStats) Realtime(_ context.Context, id uint32) (uint64, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.realtime = append(f.realtime, id)
	return 4, nil
}

// Live answers Online = site id so tests can tell whose snapshot they got.
func (f *fakeStats) Live(_ context.Context, id uint32, now time.Time) (hits.LiveResult, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.lives = append(f.lives, id)
	return hits.LiveResult{
		Online:       uint64(id),
		PerMinute:    []hits.MinutePoint{{T: now.Truncate(time.Minute), Views: 2}},
		Recent:       []hits.LiveHit{{T: now, Path: "/a", Referrer: "google.com", Country: "FR", City: "Lille", Lat: 50.63, Lon: 3.06, Browser: "Firefox", OS: "Linux", DeviceType: "desktop"}},
		TopPages:     []hits.Row{{Value: "/a", Visitors: 1, Views: 2}},
		TopCountries: []hits.Row{{Value: "FR", Visitors: 1, Views: 2}},
	}, nil
}

func (f *fakeStats) Bots(_ context.Context, id uint32, from, to time.Time, limit int) ([]hits.BotRow, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.botQs = append(f.botQs, hits.Query{SiteID: id, From: from, To: to})
	return []hits.BotRow{{Bot: "Googlebot", Category: "search", Hits: 4, FirstSeen: from, Last: to, ASOrg: "Google LLC", UserAgent: "Googlebot/2.1"}}, nil
}

func (f *fakeStats) calls() int {
	f.mu.Lock()
	defer f.mu.Unlock()
	return len(f.summaries) + len(f.breaks) + len(f.realtime) + len(f.lives) + len(f.cityQs)
}

func newStatsEnv(t *testing.T) (*env, *fakeStats) {
	t.Helper()
	m, err := meta.Open(filepath.Join(t.TempDir(), "meta.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { m.Close() })
	svc := &auth.Service{Meta: m, Registration: "invite"}
	fs := &fakeStats{}
	e := &env{t: t, meta: m, svc: svc}
	e.h = NewRouter(Deps{Meta: m, Auth: svc, BaseURL: "http://localhost:8080", Stats: fs})
	return e, fs
}

func rng(from, to string) string {
	return "&from=" + url.QueryEscape(from) + "&to=" + url.QueryEscape(to)
}

const (
	f1 = "2026-12-01T00:00:00Z"
	t1 = "2026-12-08T00:00:00Z"
)

func TestSummaryHappyPathUsesSiteTimezone(t *testing.T) {
	e, fs := newStatsEnv(t)
	c := e.admin()
	id := siteID(e.do("POST", "/api/sites", `{"domain":"a.com","timezone":"Europe/Paris"}`, csrf, c))
	r := e.do("GET", "/api/stats/summary?site="+id+rng(f1, t1)+"&interval=day&filters="+url.QueryEscape("country:FR,path:/a%2Cb"), "", nil, c)
	if r.Code != 200 || r.json()["visitors"].(float64) != 3 || r.json()["previous"].(map[string]any)["views"].(float64) != 2 {
		t.Fatalf("%d %s", r.Code, r.Body)
	}
	q := fs.summaries[0]
	if q.TZ.String() != "Europe/Paris" || q.Interval != "day" || q.Filters["country"] != "FR" || q.Filters["path"] != "/a,b" || !q.From.Equal(time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC)) {
		t.Fatalf("query: %+v", q)
	}
}

func TestSummaryParamValidation(t *testing.T) {
	e, fs := newStatsEnv(t)
	c := e.admin()
	id := siteID(e.do("POST", "/api/sites", `{"domain":"a.com"}`, csrf, c))
	base := "/api/stats/summary?site=" + id
	for name, qs := range map[string]string{
		"inverted range":    rng(t1, f1),
		"equal range":       rng(f1, f1),
		"range over 5y":     rng("2015-01-01T00:00:00Z", "2026-01-01T00:00:00Z"),
		"unknown interval":  rng(f1, t1) + "&interval=minute",
		"bad from":          "&from=yesterday&to=" + t1,
		"bad filter":        rng(f1, t1) + "&filters=nocolon",
		"unknown filter":    rng(f1, t1) + "&filters=visitor:1",
		"too many filters":  rng(f1, t1) + "&filters=" + strings.Repeat("country:FR,", 20),
		"filter value huge": rng(f1, t1) + "&filters=path:" + strings.Repeat("x", 600),
	} {
		if r := e.do("GET", base+qs, "", nil, c); r.Code != 400 {
			t.Fatalf("%s: %d %s", name, r.Code, r.Body)
		}
	}
	if fs.calls() != 0 {
		t.Fatal("store reached despite invalid params")
	}
}

func TestSummaryDefaultsToLast30Days(t *testing.T) {
	e, fs := newStatsEnv(t)
	c := e.admin()
	id := siteID(e.do("POST", "/api/sites", `{"domain":"a.com"}`, csrf, c))
	if r := e.do("GET", "/api/stats/summary?site="+id, "", nil, c); r.Code != 200 {
		t.Fatalf("%d %s", r.Code, r.Body)
	}
	q := fs.summaries[0]
	if d := q.To.Sub(q.From); d < 29*24*time.Hour || d > 31*24*time.Hour || q.Interval != "day" {
		t.Fatalf("%+v", q)
	}
}

func TestBreakdownDimAndLimit(t *testing.T) {
	e, fs := newStatsEnv(t)
	c := e.admin()
	id := siteID(e.do("POST", "/api/sites", `{"domain":"a.com"}`, csrf, c))
	r := e.do("GET", "/api/stats/breakdown?site="+id+"&dim=path&limit=5"+rng(f1, t1), "", nil, c)
	if r.Code != 200 || !strings.Contains(r.Body.String(), `"/a"`) || fs.dims[0] != "path" {
		t.Fatalf("%d %s", r.Code, r.Body)
	}
	if r := e.do("GET", "/api/stats/breakdown?site="+id+"&dim=bad"+rng(f1, t1), "", nil, c); r.Code != 400 {
		t.Fatalf("bad dim: %d", r.Code)
	}
	if r := e.do("GET", "/api/stats/breakdown?site="+id+rng(f1, t1), "", nil, c); r.Code != 400 {
		t.Fatalf("missing dim: %d", r.Code)
	}
}

func TestStatsRoutesUseRequireSite(t *testing.T) {
	e, fs := newStatsEnv(t)
	e.admin()
	owner, _ := e.user("owner@x.org")
	other, _ := e.user("other@x.org")
	id := siteID(e.do("POST", "/api/sites", `{"domain":"mine.com"}`, csrf, owner))
	for _, p := range []string{"summary", "breakdown?dim=path", "realtime", "live", "cities"} {
		sep := "?"
		if strings.Contains(p, "?") {
			sep = "&"
		}
		u := "/api/stats/" + p + sep + "site=" + id
		if r := e.do("GET", u, "", nil, other); r.Code != 404 {
			t.Fatalf("%s as other account: %d", p, r.Code)
		}
		if r := e.do("GET", u, "", nil); r.Code != 401 {
			t.Fatalf("%s anonymous: %d", p, r.Code)
		}
	}
	if r := e.do("GET", "/api/stats/summary?site=9999", "", nil, other); r.Code != 404 {
		t.Fatalf("unknown site: %d", r.Code)
	}
	if fs.calls() != 0 {
		t.Fatalf("store reached %d times by forbidden requests", fs.calls())
	}
}

func TestRealtime(t *testing.T) {
	e, fs := newStatsEnv(t)
	c := e.admin()
	id := siteID(e.do("POST", "/api/sites", `{"domain":"a.com"}`, csrf, c))
	r := e.do("GET", "/api/stats/realtime?site="+id, "", nil, c)
	if r.Code != 200 || r.json()["visitors"].(float64) != 4 || fs.realtime[0] == 0 {
		t.Fatalf("%d %s", r.Code, r.Body)
	}
}

func TestPublicStatsWorkWithTokenOnly(t *testing.T) {
	e, fs := newStatsEnv(t)
	c := e.admin()
	id := siteID(e.do("POST", "/api/sites", `{"domain":"a.com"}`, csrf, c))
	tok := e.do("POST", "/api/sites/"+id+"/share", "", csrf, c).json()["public_token"].(string)
	for _, p := range []string{"summary?x=1", "breakdown?dim=path", "realtime?x=1"} {
		if r := e.do("GET", "/api/public/"+tok+"/stats/"+p+rng(f1, t1), "", nil); r.Code != 200 {
			t.Fatalf("%s: %d %s", p, r.Code, r.Body)
		}
	}
	if r := e.do("GET", "/api/public/nope/stats/summary", "", nil); r.Code != 404 {
		t.Fatalf("%d", r.Code)
	}
	if len(fs.summaries) != 1 {
		t.Fatalf("calls: %d", len(fs.summaries))
	}
}

func TestLiveShapeAndNoVisitorLeak(t *testing.T) {
	e, _ := newStatsEnv(t)
	c := e.admin()
	id := siteID(e.do("POST", "/api/sites", `{"domain":"a.com"}`, csrf, c))
	r := e.do("GET", "/api/stats/live?site="+id, "", nil, c)
	if r.Code != 200 {
		t.Fatalf("%d %s", r.Code, r.Body)
	}
	j := r.json()
	for _, k := range []string{"online", "per_minute", "recent", "top_pages", "top_countries"} {
		if _, ok := j[k]; !ok {
			t.Fatalf("missing %s in %s", k, r.Body)
		}
	}
	rec := j["recent"].([]any)[0].(map[string]any)
	for _, k := range []string{"t", "path", "referrer", "country", "city", "lat", "lon", "browser", "os", "device_type"} {
		if _, ok := rec[k]; !ok {
			t.Fatalf("recent missing %s: %v", k, rec)
		}
	}
	if rec["lat"].(float64) != 50.63 || rec["lon"].(float64) != 3.06 {
		t.Fatalf("coordinates %v %v", rec["lat"], rec["lon"])
	}
	if strings.Contains(strings.ToLower(r.Body.String()), "visitor\"") || strings.Contains(r.Body.String(), "\"ip\"") {
		t.Fatalf("identifier leaked: %s", r.Body)
	}
}

func TestLiveIsCachedPerSiteAndNeverCrossesSites(t *testing.T) {
	e, fs := newStatsEnv(t)
	c := e.admin()
	a := siteID(e.do("POST", "/api/sites", `{"domain":"a.com"}`, csrf, c))
	b := siteID(e.do("POST", "/api/sites", `{"domain":"b.com"}`, csrf, c))
	for i := 0; i < 3; i++ {
		e.do("GET", "/api/stats/live?site="+a, "", nil, c)
	}
	if len(fs.lives) != 1 {
		t.Fatalf("store called %d times within the cache window", len(fs.lives))
	}
	ra := e.do("GET", "/api/stats/live?site="+a, "", nil, c).json()["online"].(float64)
	rb := e.do("GET", "/api/stats/live?site="+b, "", nil, c).json()["online"].(float64)
	if ra == rb || len(fs.lives) != 2 {
		t.Fatalf("site a=%v b=%v calls=%d", ra, rb, len(fs.lives))
	}
}

func TestLivePublicLinkWorksAndSharesTheSiteCache(t *testing.T) {
	e, fs := newStatsEnv(t)
	c := e.admin()
	id := siteID(e.do("POST", "/api/sites", `{"domain":"a.com"}`, csrf, c))
	tok := e.do("POST", "/api/sites/"+id+"/share", "", csrf, c).json()["public_token"].(string)
	if r := e.do("GET", "/api/public/"+tok+"/stats/live", "", nil); r.Code != 200 {
		t.Fatalf("%d %s", r.Code, r.Body)
	}
	if r := e.do("GET", "/api/public/nope/stats/live", "", nil); r.Code != 404 {
		t.Fatalf("%d", r.Code)
	}
	e.do("GET", "/api/stats/live?site="+id, "", nil, c)
	if len(fs.lives) != 1 {
		t.Fatalf("calls %d", len(fs.lives))
	}
}

func TestCitiesReturnsLocatedPoints(t *testing.T) {
	e, fs := newStatsEnv(t)
	c := e.admin()
	id := siteID(e.do("POST", "/api/sites", `{"domain":"a.com"}`, csrf, c))
	r := e.do("GET", "/api/stats/cities?site="+id+"&filters=country:FR&limit=7"+rng(f1, t1), "", nil, c)
	if r.Code != 200 {
		t.Fatalf("%d %s", r.Code, r.Body)
	}
	for _, want := range []string{`"country":"FR"`, `"city":"Paris"`, `"lat":48.86`, `"lon":2.35`, `"visitors":4`, `"views":6`} {
		if !strings.Contains(r.Body.String(), want) {
			t.Fatalf("missing %s in %s", want, r.Body)
		}
	}
	if fs.cityLimit != 7 || fs.cityQs[0].Filters["country"] != "FR" {
		t.Fatalf("limit=%d q=%+v", fs.cityLimit, fs.cityQs[0])
	}
	if r := e.do("GET", "/api/stats/cities?site="+id+"&limit=0"+rng(f1, t1), "", nil, c); r.Code != 400 {
		t.Fatalf("bad limit: %d", r.Code)
	}
}

func TestIntervalFifteenMinutesIsAcceptedOnShortRangesAndCapped(t *testing.T) {
	e, f := newStatsEnv(t)
	c := e.admin()
	id := siteID(e.do("POST", "/api/sites", `{"domain":"a.com"}`, csrf, c))
	r := e.do("GET", "/api/stats/summary?site="+id+"&interval=15min&from=2026-12-20T00:00:00Z&to=2026-12-20T12:00:00Z", "", nil, c)
	if r.Code != 200 {
		t.Fatalf("%d %s", r.Code, r.Body)
	}
	if len(f.summaries) != 1 || f.summaries[0].Interval != "15min" {
		t.Fatalf("queries %+v", f.summaries)
	}
	// 15-minute points over 30 days would be 2880 points: refused, with the usual hint
	r = e.do("GET", "/api/stats/summary?site="+id+"&interval=15min&from=2026-11-20T00:00:00Z&to=2026-12-20T00:00:00Z", "", nil, c)
	if r.Code != 400 || !strings.Contains(r.Body.String(), "too many points") {
		t.Fatalf("%d %s", r.Code, r.Body)
	}
	r = e.do("GET", "/api/stats/summary?site="+id+"&interval=7min", "", nil, c)
	if r.Code != 400 {
		t.Fatalf("%d", r.Code)
	}
}

func TestBotsEndpointListsRobots(t *testing.T) {
	e, fs := newStatsEnv(t)
	c := e.admin()
	id := siteID(e.do("POST", "/api/sites", `{"domain":"a.com","timezone":"Europe/Paris"}`, csrf, c))
	r := e.do("GET", "/api/stats/bots?site="+id+rng(f1, t1), "", nil, c)
	if r.Code != 200 {
		t.Fatalf("%d %s", r.Code, r.Body)
	}
	var out []map[string]any
	if err := json.Unmarshal(r.Body.Bytes(), &out); err != nil || len(out) != 1 || out[0]["bot"] != "Googlebot" || out[0]["category"] != "search" || out[0]["hits"].(float64) != 4 {
		t.Fatalf("%v %s", err, r.Body)
	}
	if len(fs.botQs) != 1 || !fs.botQs[0].From.Equal(time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC)) {
		t.Fatalf("%+v", fs.botQs)
	}
	if r := e.do("GET", "/api/stats/bots?site="+id, "", nil); r.Code != 401 {
		t.Fatalf("anonymous got %d", r.Code)
	}
}
