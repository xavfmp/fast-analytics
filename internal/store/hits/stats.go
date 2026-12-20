package hits

import (
	"context"
	"errors"
	"fmt"
	"regexp"
	"sort"
	"strings"
	"time"
)

var ErrBadDim = errors.New("unknown dimension")

// Dimensions (and filter keys) → SQL expression over the hits table. The rollup
// table uses the same names in its `dim` column.
var dimExpr = map[string]string{
	"path": "path", "referrer": "referrer_host", "country": "country", "region": "region", "city": "city",
	"asn": "toString(asn)", "browser": "browser", "os": "os", "device_type": "device_type",
	"utm_source": "utm_source", "utm_medium": "utm_medium", "utm_campaign": "utm_campaign",
}

// ValidDim reports whether name is a known dimension / filter key.
func ValidDim(name string) bool { _, ok := dimExpr[name]; return ok }

// Query describes a statistics request. The period is [From, To); rollup-based
// queries round From down to a whole hour.
type Query struct {
	SiteID   uint32
	From, To time.Time
	Interval string // 15min | hour | day | week | month ('15min' always reads the raw hits: the rollup is hourly)
	TZ       *time.Location
	Filters  map[string]string
}

type KPI struct{ Visitors, Views uint64 }

type Point struct {
	T        time.Time
	Visitors uint64
	Views    uint64
}

type SummaryResult struct {
	Visitors, Views uint64
	Series          []Point
	Previous        KPI
}

type Row struct {
	Value    string
	Label    string // human name when the value is an id (ASN → organisation)
	Visitors uint64
	Views    uint64
}

var tzRE = regexp.MustCompile(`^[A-Za-z0-9_+\-/]+$`)

func (q Query) tz() (string, error) {
	if q.TZ == nil {
		return "UTC", nil
	}
	n := q.TZ.String()
	if !tzRE.MatchString(n) {
		return "", fmt.Errorf("invalid timezone %q", n)
	}
	return n, nil
}

// bucketExpr returns a SQL expression yielding the local start of the bucket
// containing column `col`, formatted '%Y-%m-%d %H:%i:%S'.
func bucketExpr(interval, col, tz string) (string, error) {
	local := fmt.Sprintf("toTimeZone(%s, '%s')", col, tz)
	var f string
	switch interval {
	case "15min":
		f = "toStartOfFifteenMinutes(" + local + ")"
	case "hour":
		f = "toStartOfHour(" + local + ")"
	case "day":
		f = "toStartOfDay(" + local + ")"
	case "week":
		f = "toMonday(" + local + ")"
	case "month":
		f = "toStartOfMonth(" + local + ")"
	default:
		return "", fmt.Errorf("unknown interval %q", interval)
	}
	return "formatDateTime(" + f + ", '%Y-%m-%d %H:%i:%S')", nil
}

const labelLayout = "2006-01-02 15:04:05"

// bucketStarts lists the local bucket starts covering [from, to).
func bucketStarts(from, to time.Time, interval string, tz *time.Location) []time.Time {
	f := from.In(tz)
	var cur time.Time
	switch interval {
	case "15min":
		cur = time.Date(f.Year(), f.Month(), f.Day(), f.Hour(), f.Minute()/15*15, 0, 0, tz)
	case "hour":
		cur = time.Date(f.Year(), f.Month(), f.Day(), f.Hour(), 0, 0, 0, tz)
	case "day":
		cur = time.Date(f.Year(), f.Month(), f.Day(), 0, 0, 0, 0, tz)
	case "week":
		d := time.Date(f.Year(), f.Month(), f.Day(), 0, 0, 0, 0, tz)
		cur = d.AddDate(0, 0, -((int(d.Weekday()) + 6) % 7))
	default:
		cur = time.Date(f.Year(), f.Month(), 1, 0, 0, 0, 0, tz)
	}
	var out []time.Time
	for i := 0; cur.Before(to) && i < 100000; i++ {
		out = append(out, cur)
		switch interval {
		case "15min":
			cur = cur.Add(15 * time.Minute)
		case "hour":
			cur = cur.Add(time.Hour)
		case "day":
			cur = cur.AddDate(0, 0, 1)
		case "week":
			cur = cur.AddDate(0, 0, 7)
		default:
			cur = cur.AddDate(0, 1, 0)
		}
	}
	return out
}

func floorHour(t time.Time) time.Time { return t.UTC().Truncate(time.Hour) }

// rawWhere builds the WHERE clause on the hits table, including filters.
func rawWhere(q Query, from, to time.Time) (string, []any, error) {
	conds := []string{"site_id = ?", "kind = 'pageview'", "ts >= ?", "ts < ?"}
	args := []any{q.SiteID, from.UTC(), to.UTC()}
	keys := make([]string, 0, len(q.Filters))
	for k := range q.Filters {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for _, k := range keys {
		e, ok := dimExpr[k]
		if !ok {
			return "", nil, ErrBadDim
		}
		conds = append(conds, "("+e+") = ?")
		args = append(args, q.Filters[k])
	}
	return strings.Join(conds, " AND "), args, nil
}

func (s *Store) kpi(ctx context.Context, q Query, from, to time.Time) (KPI, error) {
	var k KPI
	if len(q.Filters) > 0 {
		w, args, err := rawWhere(q, from, to)
		if err != nil {
			return k, err
		}
		err = s.conn.QueryRow(ctx, "SELECT count(), uniqCombined64(visitor) FROM hits WHERE "+w, args...).Scan(&k.Views, &k.Visitors)
		return k, err
	}
	err := s.conn.QueryRow(ctx,
		`SELECT sum(views), uniqCombined64Merge(visitors) FROM rollup_hour
		 WHERE site_id = ? AND dim = 'total' AND bucket >= ? AND bucket < ?`,
		q.SiteID, floorHour(from), to.UTC()).Scan(&k.Views, &k.Visitors)
	return k, err
}

// Summary returns period totals, a gap-free time series and the totals of the
// preceding period of the same length.
func (s *Store) Summary(ctx context.Context, q Query) (SummaryResult, error) {
	var res SummaryResult
	tzName, err := q.tz()
	if err != nil {
		return res, err
	}
	tz := q.TZ
	if tz == nil {
		tz = time.UTC
	}
	k, err := s.kpi(ctx, q, q.From, q.To)
	if err != nil {
		return res, err
	}
	res.Views, res.Visitors = k.Views, k.Visitors
	span := q.To.Sub(q.From)
	if res.Previous, err = s.kpi(ctx, q, q.From.Add(-span), q.From); err != nil {
		return res, err
	}

	var query string
	var args []any
	if len(q.Filters) > 0 || q.Interval == "15min" {
		b, err := bucketExpr(q.Interval, "ts", tzName)
		if err != nil {
			return res, err
		}
		w, wargs, err := rawWhere(q, q.From, q.To)
		if err != nil {
			return res, err
		}
		query = "SELECT " + b + " AS t, count(), uniqCombined64(visitor) FROM hits WHERE " + w + " GROUP BY t"
		args = wargs
	} else {
		b, err := bucketExpr(q.Interval, "bucket", tzName)
		if err != nil {
			return res, err
		}
		query = "SELECT " + b + ` AS t, sum(views), uniqCombined64Merge(visitors) FROM rollup_hour
			WHERE site_id = ? AND dim = 'total' AND bucket >= ? AND bucket < ? GROUP BY t`
		args = []any{q.SiteID, floorHour(q.From), q.To.UTC()}
	}
	rows, err := s.conn.Query(ctx, query, args...)
	if err != nil {
		return res, err
	}
	defer rows.Close()
	byLabel := map[string]Point{}
	for rows.Next() {
		var label string
		var p Point
		if err := rows.Scan(&label, &p.Views, &p.Visitors); err != nil {
			return res, err
		}
		byLabel[label] = p
	}
	if err := rows.Err(); err != nil {
		return res, err
	}
	for _, start := range bucketStarts(q.From, q.To, q.Interval, tz) {
		p := byLabel[start.Format(labelLayout)]
		p.T = start
		res.Series = append(res.Series, p)
	}
	return res, nil
}

// Breakdown returns the top values of one dimension ordered by visitors, then
// views. With filters it reads raw hits; otherwise the hourly rollups.
func (s *Store) Breakdown(ctx context.Context, q Query, dim string, limit int) ([]Row, error) {
	expr, ok := dimExpr[dim]
	if !ok {
		return nil, ErrBadDim
	}
	if limit < 1 {
		limit = 10
	}
	if limit > 500 {
		limit = 500
	}
	var query string
	var args []any
	if len(q.Filters) > 0 {
		w, wargs, err := rawWhere(q, q.From, q.To)
		if err != nil {
			return nil, err
		}
		query = "SELECT " + expr + " AS value, count() AS v, uniqCombined64(visitor) AS u FROM hits WHERE " + w +
			" GROUP BY value ORDER BY u DESC, v DESC, value ASC LIMIT ?"
		args = append(wargs, limit)
	} else {
		query = `SELECT value, sum(views) AS v, uniqCombined64Merge(visitors) AS u FROM rollup_hour
			WHERE site_id = ? AND dim = ? AND bucket >= ? AND bucket < ?
			GROUP BY value ORDER BY u DESC, v DESC, value ASC LIMIT ?`
		args = []any{q.SiteID, dim, floorHour(q.From), q.To.UTC(), limit}
	}
	rs, err := s.conn.Query(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rs.Close()
	var out []Row
	for rs.Next() {
		var r Row
		if err := rs.Scan(&r.Value, &r.Views, &r.Visitors); err != nil {
			return nil, err
		}
		out = append(out, r)
	}
	if err := rs.Err(); err != nil {
		return nil, err
	}
	if dim == "asn" && len(out) > 0 {
		s.labelASNs(ctx, q.SiteID, out)
	}
	return out, nil
}

// CityPoint is one located city: the average coordinates of its hits.
type CityPoint struct {
	Country, City string
	Lat, Lon      float32
	Visitors      uint64
	Views         uint64
}

// Cities returns the busiest cities that have coordinates, ordered by visitors.
// It reads raw hits (rollups carry no coordinates); hits recorded before
// coordinates were stored, and hits without a city, are left out.
func (s *Store) Cities(ctx context.Context, q Query, limit int) ([]CityPoint, error) {
	if limit < 1 {
		limit = 100
	}
	if limit > 500 {
		limit = 500
	}
	w, args, err := rawWhere(q, q.From, q.To)
	if err != nil {
		return nil, err
	}
	rs, err := s.conn.Query(ctx, `SELECT country, city, avg(lat), avg(lon), count() AS v, uniqCombined64(visitor) AS u FROM hits
		WHERE `+w+` AND city != '' AND (lat != 0 OR lon != 0)
		GROUP BY country, city ORDER BY u DESC, v DESC, city ASC LIMIT ?`, append(args, limit)...)
	if err != nil {
		return nil, err
	}
	defer rs.Close()
	var out []CityPoint
	for rs.Next() {
		var p CityPoint
		var lat, lon float64
		if err := rs.Scan(&p.Country, &p.City, &lat, &lon, &p.Views, &p.Visitors); err != nil {
			return nil, err
		}
		p.Lat, p.Lon = float32(lat), float32(lon)
		out = append(out, p)
	}
	return out, rs.Err()
}

// labelASNs fills Row.Label with the organisation name, best effort: names
// come from raw hits, so ASNs older than the retention keep an empty label.
func (s *Store) labelASNs(ctx context.Context, siteID uint32, rows []Row) {
	ids := make([]string, len(rows))
	for i, r := range rows {
		ids[i] = r.Value
	}
	rs, err := s.conn.Query(ctx, `SELECT toString(asn), any(as_org) FROM hits
		WHERE site_id = ? AND toString(asn) IN (?) AND as_org != '' GROUP BY asn`, siteID, ids)
	if err != nil {
		return
	}
	defer rs.Close()
	names := map[string]string{}
	for rs.Next() {
		var id, org string
		if rs.Scan(&id, &org) == nil {
			names[id] = org
		}
	}
	for i := range rows {
		rows[i].Label = names[rows[i].Value]
	}
}

// Realtime counts distinct visitors seen in the last five minutes.
func (s *Store) Realtime(ctx context.Context, siteID uint32) (uint64, error) {
	var n uint64
	err := s.conn.QueryRow(ctx, `SELECT uniqCombined64(visitor) FROM hits
		WHERE site_id = ? AND kind = 'pageview' AND ts >= now() - INTERVAL 5 MINUTE`, siteID).Scan(&n)
	return n, err
}

const (
	liveMinutes = 30
	liveRecent  = 30
	liveTop     = 5
)

// MinutePoint is one minute of the live chart (T is the start of the minute, UTC).
type MinutePoint struct {
	T     time.Time
	Views uint64
}

// LiveHit is one entry of the live feed. It deliberately carries no visitor
// identifier and no IP address.
type LiveHit struct {
	T                                                      time.Time
	Path, Referrer, Country, City, Browser, OS, DeviceType string
	Lat, Lon                                               float32 // city centre, ~1 km precision; 0,0 when unknown
}

// LiveResult is a bounded snapshot of what is happening on a site right now.
type LiveResult struct {
	Online       uint64
	PerMinute    []MinutePoint // liveMinutes entries ending at the current minute, zeros included
	Recent       []LiveHit     // newest first, at most liveRecent
	TopPages     []Row         // last five minutes
	TopCountries []Row
}

// Live returns the snapshot as of now. Only pageviews count.
func (s *Store) Live(ctx context.Context, siteID uint32, now time.Time) (LiveResult, error) {
	now = now.UTC()
	endMinute := now.Truncate(time.Minute)
	start := endMinute.Add(-(liveMinutes - 1) * time.Minute)
	recentFrom := now.Add(-5 * time.Minute)
	out := LiveResult{Recent: []LiveHit{}, TopPages: []Row{}, TopCountries: []Row{}}

	if err := s.conn.QueryRow(ctx, `SELECT uniqCombined64(visitor) FROM hits
		WHERE site_id = ? AND kind = 'pageview' AND ts >= ?`, siteID, recentFrom).Scan(&out.Online); err != nil {
		return out, err
	}

	counts := map[int64]uint64{}
	rows, err := s.conn.Query(ctx, `SELECT toStartOfMinute(ts) AS m, count() FROM hits
		WHERE site_id = ? AND kind = 'pageview' AND ts >= ? GROUP BY m`, siteID, start)
	if err != nil {
		return out, err
	}
	for rows.Next() {
		var m time.Time
		var n uint64
		if err := rows.Scan(&m, &n); err != nil {
			rows.Close()
			return out, err
		}
		counts[m.Unix()] = n
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return out, err
	}
	for i := 0; i < liveMinutes; i++ {
		t := start.Add(time.Duration(i) * time.Minute)
		out.PerMinute = append(out.PerMinute, MinutePoint{T: t, Views: counts[t.Unix()]})
	}

	rows, err = s.conn.Query(ctx, `SELECT ts, path, referrer_host, country, city, lat, lon, browser, os, device_type FROM hits
		WHERE site_id = ? AND kind = 'pageview' AND ts >= ? ORDER BY ts DESC LIMIT ?`, siteID, start, liveRecent)
	if err != nil {
		return out, err
	}
	for rows.Next() {
		var h LiveHit
		if err := rows.Scan(&h.T, &h.Path, &h.Referrer, &h.Country, &h.City, &h.Lat, &h.Lon, &h.Browser, &h.OS, &h.DeviceType); err != nil {
			rows.Close()
			return out, err
		}
		out.Recent = append(out.Recent, h)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return out, err
	}

	if out.TopPages, err = s.liveTop(ctx, siteID, "path", recentFrom); err != nil {
		return out, err
	}
	out.TopCountries, err = s.liveTop(ctx, siteID, "country", recentFrom)
	return out, err
}

// liveTop ranks a fixed column (never user input) over the recent window.
func (s *Store) liveTop(ctx context.Context, siteID uint32, col string, from time.Time) ([]Row, error) {
	rows, err := s.conn.Query(ctx, `SELECT `+col+` AS v, uniqCombined64(visitor) AS u, count() AS c FROM hits
		WHERE site_id = ? AND kind = 'pageview' AND ts >= ? AND `+col+` != ''
		GROUP BY v ORDER BY u DESC, c DESC, v ASC LIMIT ?`, siteID, from, liveTop)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []Row{}
	for rows.Next() {
		var r Row
		if err := rows.Scan(&r.Value, &r.Visitors, &r.Views); err != nil {
			return nil, err
		}
		out = append(out, r)
	}
	return out, rows.Err()
}
