package collect

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/netip"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"fastanalytics/internal/enrich/bots"
	"fastanalytics/internal/enrich/geo"
	"fastanalytics/internal/enrich/ua"
	"fastanalytics/internal/store/hits"
)

type SiteIndex interface {
	DomainIndex(ctx context.Context) (map[string]int64, error)
}
type SaltSource interface {
	SaltFor(ctx context.Context, day time.Time) ([]byte, error)
}
type GeoLookup interface{ Lookup(ip netip.Addr) geo.Geo }
type UAParser interface {
	Parse(userAgent string) ua.Result
}
type HitSink interface{ Add(hits.Hit) bool }
type BotSink interface{ Add(hits.BotHit) bool }

type Deps struct {
	Sites       SiteIndex
	Salts       SaltSource
	Geo         GeoLookup
	UA          UAParser
	Sink        HitSink
	BotSink     BotSink // optional: where identified robots are recorded
	Trusted     []netip.Prefix
	IPLimiter   *Limiter // optional
	SiteLimiter *Limiter // optional
	Script      []byte
	Now         func() time.Time // defaults to time.Now
}

type Handler struct {
	d     Deps
	mux   *http.ServeMux
	sites atomic.Pointer[map[string]uint32]

	saltMu  sync.Mutex
	saltDay string
	salt    []byte
}

func NewHandler(d Deps) *Handler {
	if d.Now == nil {
		d.Now = time.Now
	}
	h := &Handler{d: d, mux: http.NewServeMux()}
	empty := map[string]uint32{}
	h.sites.Store(&empty)
	h.mux.HandleFunc("POST /api/e", h.collect)
	h.mux.HandleFunc("OPTIONS /api/e", h.preflight)
	h.mux.HandleFunc("GET /px.gif", h.pixel)
	h.mux.HandleFunc("GET /a.js", h.script)
	return h
}

func (h *Handler) ServeHTTP(w http.ResponseWriter, r *http.Request) { h.mux.ServeHTTP(w, r) }

func normDomain(s string) string {
	return strings.TrimPrefix(strings.ToLower(strings.TrimSpace(s)), "www.")
}

// RefreshSites reloads the domain → site id cache.
func (h *Handler) RefreshSites(ctx context.Context) error {
	idx, err := h.d.Sites.DomainIndex(ctx)
	if err != nil {
		return err
	}
	m := make(map[string]uint32, len(idx))
	for dom, id := range idx {
		m[normDomain(dom)] = uint32(id)
	}
	h.sites.Store(&m)
	return nil
}

// Run refreshes the site cache periodically until ctx is done.
func (h *Handler) Run(ctx context.Context) {
	t := time.NewTicker(30 * time.Second)
	defer t.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-t.C:
			h.RefreshSites(ctx)
		}
	}
}

func (h *Handler) saltFor(ctx context.Context, now time.Time) ([]byte, error) {
	day := now.UTC().Format("2006-01-02")
	h.saltMu.Lock()
	defer h.saltMu.Unlock()
	if h.saltDay == day {
		return h.salt, nil
	}
	s, err := h.d.Salts.SaltFor(ctx, now)
	if err != nil {
		return nil, err
	}
	h.saltDay, h.salt = day, s
	return s, nil
}

type payload struct {
	D string `json:"d"`
	U string `json:"u"`
	R string `json:"r"`
	W int    `json:"w"`
}

func screenClass(w int) string {
	switch {
	case w <= 0:
		return ""
	case w < 576:
		return "xs"
	case w < 768:
		return "sm"
	case w < 992:
		return "md"
	case w < 1200:
		return "lg"
	}
	return "xl"
}

// record validates, filters, enriches and queues one hit. It never reports
// why a hit was dropped.
func (h *Handler) record(r *http.Request, p payload) {
	siteID, ok := (*h.sites.Load())[normDomain(p.D)]
	if !ok {
		return
	}
	ip := ClientIP(r, h.d.Trusted)
	if !ip.IsValid() {
		return
	}
	if h.d.IPLimiter != nil && !h.d.IPLimiter.Allow(ip.String()) {
		return
	}
	if h.d.SiteLimiter != nil && !h.d.SiteLimiter.Allow(strconv.Itoa(int(siteID))) {
		return
	}
	path, utm, err := CleanURL(p.U, p.D)
	if err != nil {
		return
	}
	userAgent := r.Header.Get("User-Agent")
	g := h.d.Geo.Lookup(ip)
	res := h.d.UA.Parse(userAgent)
	now := h.d.Now()
	if m, isBot := bots.Identify(res, g, userAgent); isBot {
		if h.d.BotSink != nil {
			h.d.BotSink.Add(hits.BotHit{
				SiteID: siteID, TS: now, Bot: m.Name, Category: m.Category, Path: path,
				Country: g.Country, ASN: g.ASN, ASOrg: g.ASOrg, UserAgent: truncate(userAgent, 300),
			})
		}
		return
	}
	salt, err := h.saltFor(r.Context(), now)
	if err != nil {
		return
	}
	refHost, refPath := CleanReferrer(p.R, p.D)
	h.d.Sink.Add(hits.Hit{
		SiteID: siteID, TS: now, Visitor: VisitorID(salt, siteID, ip, userAgent), Kind: "pageview",
		Path: path, ReferrerHost: refHost, ReferrerPath: refPath,
		UTMSource: utm.Source, UTMMedium: utm.Medium, UTMCampaign: utm.Campaign,
		Country: g.Country, Region: g.Region, City: g.City, Lat: g.Lat, Lon: g.Lon, ASN: g.ASN, ASOrg: g.ASOrg,
		Browser: res.Browser, BrowserVer: res.BrowserVer, OS: res.OS, OSVer: res.OSVer,
		DeviceType: res.DeviceType, ScreenClass: screenClass(p.W),
	})
}

const maxBody = 4096

func (h *Handler) collect(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Access-Control-Allow-Origin", "*")
	defer w.WriteHeader(http.StatusAccepted)
	body, err := io.ReadAll(http.MaxBytesReader(w, r.Body, maxBody))
	if err != nil {
		return
	}
	var p payload
	if json.Unmarshal(body, &p) != nil {
		return
	}
	h.record(r, p)
}

func (h *Handler) preflight(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.Header().Set("Access-Control-Allow-Methods", "POST, OPTIONS")
	w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
	w.Header().Set("Access-Control-Max-Age", "86400")
	w.WriteHeader(http.StatusNoContent)
}

var gif1x1 = []byte("GIF89a\x01\x00\x01\x00\x80\x00\x00\x00\x00\x00\xff\xff\xff!\xf9\x04\x01\x00\x00\x00\x00,\x00\x00\x00\x00\x01\x00\x01\x00\x00\x02\x02D\x01\x00;")

func (h *Handler) pixel(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	width, _ := strconv.Atoi(q.Get("w"))
	h.record(r, payload{D: q.Get("d"), U: q.Get("u"), R: q.Get("r"), W: width})
	w.Header().Set("Content-Type", "image/gif")
	w.Header().Set("Cache-Control", "no-store")
	w.Write(gif1x1)
}

func (h *Handler) script(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/javascript; charset=utf-8")
	w.Header().Set("Cache-Control", "public, max-age=86400")
	w.Write(h.d.Script)
}
