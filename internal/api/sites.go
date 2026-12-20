package api

import (
	"crypto/rand"
	"encoding/base64"
	"errors"
	"log"
	"net/http"
	"regexp"
	"strconv"
	"strings"
	"time"
	_ "time/tzdata" // timezone names must resolve on minimal images too

	"fastanalytics/internal/auth"
	"fastanalytics/internal/store/meta"
)

var domainRE = regexp.MustCompile(`^([a-z0-9]([a-z0-9-]{0,61}[a-z0-9])?\.)+[a-z0-9]([a-z0-9-]{0,61}[a-z0-9])?$`)

func normalizeDomain(d string) (string, bool) {
	d = strings.TrimPrefix(strings.ToLower(strings.TrimSpace(d)), "www.")
	if d == "localhost" {
		return d, true
	}
	return d, len(d) <= 253 && domainRE.MatchString(d)
}

func siteJSON(st meta.Site) map[string]any {
	m := map[string]any{"id": st.ID, "owner_id": st.OwnerID, "domain": st.Domain, "timezone": st.Timezone}
	if st.PublicToken != "" {
		m["public_token"] = st.PublicToken
	}
	return m
}

func (s *server) changed() {
	if s.OnSitesChanged != nil {
		s.OnSitesChanged()
	}
}

// RequireSite resolves the site named by the {id} path value or the ?site=
// query parameter for the authenticated account. Anything the account may not
// see (missing, someone else's) answers 404, so ids cannot be probed.
func (s *server) requireSite(next func(w http.ResponseWriter, r *http.Request, site meta.Site)) http.Handler {
	return auth.RequireAuth(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		acc, _ := auth.FromContext(r.Context())
		raw := r.PathValue("id")
		if raw == "" {
			raw = r.URL.Query().Get("site")
		}
		id, err := strconv.ParseInt(raw, 10, 64)
		if err != nil || id <= 0 {
			writeErr(w, http.StatusNotFound, "not found")
			return
		}
		site, err := s.Meta.SiteForAccount(r.Context(), id, acc)
		if err != nil {
			if !errors.Is(err, meta.ErrNotFound) {
				log.Printf("site lookup: %v", err)
			}
			writeErr(w, http.StatusNotFound, "not found")
			return
		}
		next(w, r, site)
	}))
}

// requirePublicSite resolves a site from its {token} path value (read-only
// sharing, no session needed). Only GET and HEAD are served.
func (s *server) requirePublicSite(next func(w http.ResponseWriter, r *http.Request, site meta.Site)) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet && r.Method != http.MethodHead {
			writeErr(w, http.StatusNotFound, "not found")
			return
		}
		site, err := s.Meta.SiteByPublicToken(r.Context(), r.PathValue("token"))
		if err != nil {
			writeErr(w, http.StatusNotFound, "not found")
			return
		}
		next(w, r, site)
	})
}

func validTimezone(tz string) bool {
	_, err := time.LoadLocation(tz)
	return err == nil && tz != "Local"
}

func (s *server) registerSites(mux *http.ServeMux) {
	mux.Handle("GET /api/sites", auth.RequireAuth(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		acc, _ := auth.FromContext(r.Context())
		sites, err := s.Meta.ListSites(r.Context(), acc)
		if err != nil {
			writeErr(w, 500, "internal error")
			return
		}
		out := make([]map[string]any, 0, len(sites))
		for _, st := range sites {
			out = append(out, siteJSON(st))
		}
		writeJSON(w, 200, out)
	})))

	mux.Handle("POST /api/sites", auth.RequireAuth(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		acc, _ := auth.FromContext(r.Context())
		var in struct{ Domain, Timezone string }
		if !decode(w, r, &in) {
			return
		}
		dom, ok := normalizeDomain(in.Domain)
		if !ok {
			writeErr(w, 400, "invalid domain (use a bare host name such as example.com)")
			return
		}
		if in.Timezone == "" {
			in.Timezone = "UTC"
		}
		if !validTimezone(in.Timezone) {
			writeErr(w, 400, "unknown timezone")
			return
		}
		if s.MaxSites > 0 && acc.Role != "admin" {
			n, err := s.Meta.CountOwnedSites(r.Context(), acc.ID)
			if err != nil {
				writeErr(w, 500, "internal error")
				return
			}
			if n >= s.MaxSites {
				writeErr(w, 403, "site limit reached")
				return
			}
		}
		st, err := s.Meta.CreateSite(r.Context(), acc.ID, dom, in.Timezone)
		if errors.Is(err, meta.ErrConflict) {
			writeErr(w, 409, "this domain is already registered")
			return
		} else if err != nil {
			writeErr(w, 500, "internal error")
			return
		}
		s.changed()
		writeJSON(w, 201, siteJSON(st))
	})))

	mux.Handle("GET /api/sites/{id}", s.requireSite(func(w http.ResponseWriter, r *http.Request, st meta.Site) {
		writeJSON(w, 200, siteJSON(st))
	}))

	mux.Handle("PATCH /api/sites/{id}", s.requireSite(func(w http.ResponseWriter, r *http.Request, st meta.Site) {
		var in struct{ Domain, Timezone *string }
		if !decode(w, r, &in) {
			return
		}
		if in.Domain != nil {
			d, ok := normalizeDomain(*in.Domain)
			if !ok {
				writeErr(w, 400, "invalid domain")
				return
			}
			st.Domain = d
		}
		if in.Timezone != nil {
			if !validTimezone(*in.Timezone) {
				writeErr(w, 400, "unknown timezone")
				return
			}
			st.Timezone = *in.Timezone
		}
		if err := s.Meta.UpdateSite(r.Context(), st.ID, st.Domain, st.Timezone); errors.Is(err, meta.ErrConflict) {
			writeErr(w, 409, "this domain is already registered")
			return
		} else if err != nil {
			writeErr(w, 500, "internal error")
			return
		}
		s.changed()
		writeJSON(w, 200, siteJSON(st))
	}))

	mux.Handle("DELETE /api/sites/{id}", s.requireSite(func(w http.ResponseWriter, r *http.Request, st meta.Site) {
		if err := s.Meta.DeleteSite(r.Context(), st.ID); err != nil {
			writeErr(w, 500, "internal error")
			return
		}
		s.changed() // stop accepting hits for this site first, then purge its data
		if s.Hits != nil {
			if err := s.Hits.DeleteSite(r.Context(), uint32(st.ID)); err != nil {
				log.Printf("delete hits of site %d: %v", st.ID, err)
				writeErr(w, 500, "site removed but its analytics data could not be purged")
				return
			}
		}
		w.WriteHeader(http.StatusNoContent)
	}))

	mux.Handle("POST /api/sites/{id}/share", s.requireSite(func(w http.ResponseWriter, r *http.Request, st meta.Site) {
		b := make([]byte, 24)
		if _, err := rand.Read(b); err != nil {
			writeErr(w, 500, "internal error")
			return
		}
		tok := base64.RawURLEncoding.EncodeToString(b)
		if err := s.Meta.SetPublicToken(r.Context(), st.ID, tok); err != nil {
			writeErr(w, 500, "internal error")
			return
		}
		writeJSON(w, 200, map[string]string{"public_token": tok})
	}))

	mux.Handle("DELETE /api/sites/{id}/share", s.requireSite(func(w http.ResponseWriter, r *http.Request, st meta.Site) {
		if err := s.Meta.SetPublicToken(r.Context(), st.ID, ""); err != nil {
			writeErr(w, 500, "internal error")
			return
		}
		w.WriteHeader(http.StatusNoContent)
	}))

	// Read-only public view (no session): the stats routes of Task 9 hang here too.
	mux.Handle("/api/public/{token}/site", s.requirePublicSite(func(w http.ResponseWriter, r *http.Request, st meta.Site) {
		writeJSON(w, 200, map[string]any{"domain": st.Domain, "timezone": st.Timezone})
	}))
}
