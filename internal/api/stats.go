package api

import (
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"sync"
	"time"

	"fastanalytics/internal/store/hits"
	"fastanalytics/internal/store/meta"
)

const (
	maxRange   = 5 * 366 * 24 * time.Hour
	maxPoints  = 2000
	maxFilters = 10
	maxValue   = 512
)

var intervalStep = map[string]time.Duration{
	"15min": 15 * time.Minute, "hour": time.Hour, "day": 24 * time.Hour, "week": 7 * 24 * time.Hour, "month": 28 * 24 * time.Hour,
}

// parseFilters reads "country:FR,path:/a%2Cb": comma-separated key:value pairs
// whose values are percent-encoded.
func parseFilters(raw string) (map[string]string, error) {
	out := map[string]string{}
	for _, part := range strings.Split(raw, ",") {
		if part == "" {
			continue
		}
		if len(out) >= maxFilters {
			return nil, fmt.Errorf("at most %d filters", maxFilters)
		}
		k, v, ok := strings.Cut(part, ":")
		if !ok || !hits.ValidDim(k) {
			return nil, fmt.Errorf("invalid filter %q", k)
		}
		val, err := url.QueryUnescape(v)
		if err != nil || val == "" || len(val) > maxValue {
			return nil, fmt.Errorf("invalid value for filter %q", k)
		}
		if _, dup := out[k]; dup {
			return nil, fmt.Errorf("duplicate filter %q", k)
		}
		out[k] = val
	}
	return out, nil
}

func parseTime(raw string, def time.Time) (time.Time, error) {
	if raw == "" {
		return def, nil
	}
	return time.Parse(time.RFC3339, raw)
}

// statsQuery validates the request parameters. The timezone is always the
// site's own.
func statsQuery(r *http.Request, site meta.Site) (hits.Query, error) {
	var q hits.Query
	v := r.URL.Query()
	now := time.Now().UTC()
	to, err := parseTime(v.Get("to"), now)
	if err != nil {
		return q, errors.New("invalid 'to' (use RFC 3339)")
	}
	from, err := parseTime(v.Get("from"), to.AddDate(0, 0, -30))
	if err != nil {
		return q, errors.New("invalid 'from' (use RFC 3339)")
	}
	if !from.Before(to) {
		return q, errors.New("'from' must be before 'to'")
	}
	if to.Sub(from) > maxRange {
		return q, errors.New("range too long (max 5 years)")
	}
	interval := v.Get("interval")
	if interval == "" {
		interval = "day"
		if to.Sub(from) <= 48*time.Hour {
			interval = "hour"
		}
	}
	step, ok := intervalStep[interval]
	if !ok {
		return q, errors.New("interval must be 15min, hour, day, week or month")
	}
	if int(to.Sub(from)/step) > maxPoints {
		return q, errors.New("too many points: choose a larger interval")
	}
	filters, err := parseFilters(v.Get("filters"))
	if err != nil {
		return q, err
	}
	tz, err := time.LoadLocation(site.Timezone)
	if err != nil {
		tz = time.UTC
	}
	return hits.Query{SiteID: uint32(site.ID), From: from.UTC(), To: to.UTC(), Interval: interval, TZ: tz, Filters: filters}, nil
}

func (s *server) fail(w http.ResponseWriter, err error) {
	if errors.Is(err, hits.ErrBadDim) {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	log.Printf("stats: %v", err)
	writeErr(w, http.StatusInternalServerError, "could not compute statistics")
}

func (s *server) summary(w http.ResponseWriter, r *http.Request, site meta.Site) {
	q, err := statsQuery(r, site)
	if err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	res, err := s.Stats.Summary(r.Context(), q)
	if err != nil {
		s.fail(w, err)
		return
	}
	series := make([]map[string]any, 0, len(res.Series))
	for _, p := range res.Series {
		series = append(series, map[string]any{"t": p.T.Format(time.RFC3339), "visitors": p.Visitors, "views": p.Views})
	}
	writeJSON(w, 200, map[string]any{
		"visitors": res.Visitors, "views": res.Views, "series": series, "timezone": site.Timezone,
		"previous": map[string]any{"visitors": res.Previous.Visitors, "views": res.Previous.Views},
	})
}

func (s *server) breakdown(w http.ResponseWriter, r *http.Request, site meta.Site) {
	dim := r.URL.Query().Get("dim")
	if !hits.ValidDim(dim) {
		writeErr(w, http.StatusBadRequest, "unknown or missing dim")
		return
	}
	limit := 10
	if l := r.URL.Query().Get("limit"); l != "" {
		n, err := strconv.Atoi(l)
		if err != nil || n < 1 || n > 500 {
			writeErr(w, http.StatusBadRequest, "limit must be between 1 and 500")
			return
		}
		limit = n
	}
	q, err := statsQuery(r, site)
	if err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	rows, err := s.Stats.Breakdown(r.Context(), q, dim, limit)
	if err != nil {
		s.fail(w, err)
		return
	}
	out := make([]map[string]any, 0, len(rows))
	for _, row := range rows {
		m := map[string]any{"value": row.Value, "visitors": row.Visitors, "views": row.Views}
		if row.Label != "" {
			m["label"] = row.Label
		}
		out = append(out, m)
	}
	writeJSON(w, 200, out)
}

func (s *server) cities(w http.ResponseWriter, r *http.Request, site meta.Site) {
	limit := 100
	if l := r.URL.Query().Get("limit"); l != "" {
		n, err := strconv.Atoi(l)
		if err != nil || n < 1 || n > 500 {
			writeErr(w, http.StatusBadRequest, "limit must be between 1 and 500")
			return
		}
		limit = n
	}
	q, err := statsQuery(r, site)
	if err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	pts, err := s.Stats.Cities(r.Context(), q, limit)
	if err != nil {
		s.fail(w, err)
		return
	}
	out := make([]map[string]any, 0, len(pts))
	for _, p := range pts {
		out = append(out, map[string]any{
			"country": p.Country, "city": p.City, "lat": p.Lat, "lon": p.Lon, "visitors": p.Visitors, "views": p.Views,
		})
	}
	writeJSON(w, 200, out)
}

func (s *server) bots(w http.ResponseWriter, r *http.Request, site meta.Site) {
	q, err := statsQuery(r, site)
	if err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	rows, err := s.Stats.Bots(r.Context(), q.SiteID, q.From, q.To, 500)
	if err != nil {
		s.fail(w, err)
		return
	}
	out := make([]map[string]any, 0, len(rows))
	for _, b := range rows {
		out = append(out, map[string]any{
			"bot": b.Bot, "category": b.Category, "hits": b.Hits, "as_org": b.ASOrg, "user_agent": b.UserAgent,
			"first_seen": b.FirstSeen.UTC().Format(time.RFC3339), "last_seen": b.Last.UTC().Format(time.RFC3339),
		})
	}
	writeJSON(w, 200, out)
}

func (s *server) realtime(w http.ResponseWriter, r *http.Request, site meta.Site) {
	n, err := s.Stats.Realtime(r.Context(), uint32(site.ID))
	if err != nil {
		s.fail(w, err)
		return
	}
	writeJSON(w, 200, map[string]any{"visitors": n})
}

func (s *server) registerStats(mux *http.ServeMux) {
	for name, h := range map[string]func(http.ResponseWriter, *http.Request, meta.Site){
		"summary": s.summary, "breakdown": s.breakdown, "cities": s.cities, "realtime": s.realtime, "live": s.liveHandler, "bots": s.bots,
	} {
		mux.Handle("GET /api/stats/"+name, s.requireSite(h))
		mux.Handle("GET /api/public/{token}/stats/"+name, s.requirePublicSite(h))
	}
}

// liveTTL bounds ClickHouse load: any number of viewers of one site share one
// snapshot per window.
const liveTTL = 2 * time.Second

type liveEntry struct {
	at   time.Time
	body []byte
}

type liveCache struct {
	mu sync.Mutex
	m  map[uint32]liveEntry
}

func (c *liveCache) get(id uint32, now time.Time) ([]byte, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	e, ok := c.m[id]
	if !ok || now.Sub(e.at) >= liveTTL {
		return nil, false
	}
	return e.body, true
}

func (c *liveCache) put(id uint32, now time.Time, body []byte) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.m == nil {
		c.m = map[uint32]liveEntry{}
	}
	for k, e := range c.m { // keep the map bounded by the number of recently viewed sites
		if now.Sub(e.at) > time.Minute {
			delete(c.m, k)
		}
	}
	c.m[id] = liveEntry{at: now, body: body}
}

func (s *server) liveHandler(w http.ResponseWriter, r *http.Request, site meta.Site) {
	id := uint32(site.ID)
	now := time.Now()
	body, ok := s.live.get(id, now)
	if !ok {
		res, err := s.Stats.Live(r.Context(), id, now)
		if err != nil {
			s.fail(w, err)
			return
		}
		body, err = json.Marshal(liveJSON(res, now))
		if err != nil {
			s.fail(w, err)
			return
		}
		s.live.put(id, now, body)
	}
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(http.StatusOK)
	w.Write(body)
}

func liveJSON(res hits.LiveResult, now time.Time) map[string]any {
	rows := func(rs []hits.Row) []map[string]any {
		out := make([]map[string]any, 0, len(rs))
		for _, r := range rs {
			out = append(out, map[string]any{"value": r.Value, "visitors": r.Visitors, "views": r.Views})
		}
		return out
	}
	per := make([]map[string]any, 0, len(res.PerMinute))
	for _, p := range res.PerMinute {
		per = append(per, map[string]any{"t": p.T.UTC().Format(time.RFC3339), "views": p.Views})
	}
	recent := make([]map[string]any, 0, len(res.Recent))
	for _, h := range res.Recent {
		recent = append(recent, map[string]any{
			"t": h.T.UTC().Format(time.RFC3339), "path": h.Path, "referrer": h.Referrer, "country": h.Country,
			"city": h.City, "lat": h.Lat, "lon": h.Lon, "browser": h.Browser, "os": h.OS, "device_type": h.DeviceType,
		})
	}
	return map[string]any{
		"now": now.UTC().Format(time.RFC3339), "online": res.Online, "per_minute": per, "recent": recent,
		"top_pages": rows(res.TopPages), "top_countries": rows(res.TopCountries),
	}
}
