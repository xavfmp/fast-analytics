// Package api exposes the JSON HTTP API used by the web interface.
package api

import (
	"context"
	"encoding/json"
	"net/http"
	"net/netip"
	"time"

	"fastanalytics/internal/auth"
	"fastanalytics/internal/passkey"
	"fastanalytics/internal/store/hits"
	"fastanalytics/internal/store/meta"
)

type Deps struct {
	Meta    *meta.Store
	Auth    *auth.Service
	BaseURL string
	Trusted []netip.Prefix
	// Passkeys enables passkey (WebAuthn) login and management (optional).
	Passkeys *passkey.Manager
	// Hits removes a site's analytics data when the site is deleted (optional).
	Hits SiteDataDeleter
	// OnSitesChanged is called after sites are created, renamed or deleted so
	// the collector can refresh its domain cache (optional).
	OnSitesChanged func()
	// MaxSites caps the sites a non-admin account may own (0 = unlimited).
	MaxSites int
	// Stats serves the analytics queries.
	Stats StatsStore
	// RetentionMonths is how long raw hits are kept; the UI offers periods up to it.
	RetentionMonths int
}

type StatsStore interface {
	Summary(ctx context.Context, q hits.Query) (hits.SummaryResult, error)
	Breakdown(ctx context.Context, q hits.Query, dim string, limit int) ([]hits.Row, error)
	Cities(ctx context.Context, q hits.Query, limit int) ([]hits.CityPoint, error)
	Realtime(ctx context.Context, siteID uint32) (uint64, error)
	Live(ctx context.Context, siteID uint32, now time.Time) (hits.LiveResult, error)
	Bots(ctx context.Context, siteID uint32, from, to time.Time, limit int) ([]hits.BotRow, error)
}

type SiteDataDeleter interface {
	DeleteSite(ctx context.Context, siteID uint32) error
}

type server struct {
	Deps
	secureCookie bool
	live         liveCache
}

// NewRouter returns the API handler (all routes live under /api/).
func NewRouter(d Deps) http.Handler {
	s := &server{Deps: d, secureCookie: len(d.BaseURL) >= 8 && d.BaseURL[:8] == "https://"}
	mux := http.NewServeMux()
	s.registerAuth(mux)
	s.registerAdmin(mux)
	s.registerSites(mux)
	s.registerStats(mux)
	mux.HandleFunc("GET /api/config", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]int{"retention_months": s.RetentionMonths})
	})
	return auth.Middleware(d.Auth)(mux)
}
