package api

import (
	"net/http"
	"time"

	"fastanalytics/internal/auth"
	"fastanalytics/internal/store/meta"
)

func (s *server) registerAdmin(mux *http.ServeMux) {
	// API tokens (any authenticated account, own tokens only).
	mux.Handle("GET /api/tokens", auth.RequireAuth(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		acc, _ := auth.FromContext(r.Context())
		ts, err := s.Meta.ListAPITokens(r.Context(), acc.ID)
		if err != nil {
			writeErr(w, 500, "internal error")
			return
		}
		out := make([]map[string]any, 0, len(ts))
		for _, t := range ts {
			m := map[string]any{"id": t.ID, "name": t.Name, "created_at": t.CreatedAt}
			if !t.LastUsedAt.IsZero() {
				m["last_used_at"] = t.LastUsedAt
			}
			out = append(out, m)
		}
		writeJSON(w, 200, out)
	})))
	mux.Handle("POST /api/tokens", auth.RequireAuth(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		acc, _ := auth.FromContext(r.Context())
		var in struct{ Name string }
		if !decode(w, r, &in) {
			return
		}
		if in.Name == "" || len(in.Name) > 100 {
			writeErr(w, 400, "name required (max 100 characters)")
			return
		}
		tok, err := s.Meta.CreateAPIToken(r.Context(), acc.ID, in.Name)
		if err != nil {
			writeErr(w, 500, "internal error")
			return
		}
		writeJSON(w, 201, map[string]string{"name": in.Name, "token": tok}) // the only time the secret is shown
	})))
	mux.Handle("DELETE /api/tokens/{id}", auth.RequireAuth(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		acc, _ := auth.FromContext(r.Context())
		id, ok := pathID(r)
		if !ok {
			writeErr(w, 404, "not found")
			return
		}
		if err := s.Meta.DeleteAPIToken(r.Context(), id, acc.ID); err != nil {
			writeErr(w, 404, "not found")
			return
		}
		w.WriteHeader(http.StatusNoContent)
	})))

	// Admin only.
	adm := func(h http.HandlerFunc) http.Handler { return auth.RequireAdmin(h) }
	mux.Handle("POST /api/admin/invites", adm(func(w http.ResponseWriter, r *http.Request) {
		acc, _ := auth.FromContext(r.Context())
		var in struct{ Role string }
		if r.ContentLength != 0 && !decode(w, r, &in) {
			return
		}
		if in.Role == "" {
			in.Role = "user"
		}
		if in.Role != "user" && in.Role != "admin" {
			writeErr(w, 400, "role must be user or admin")
			return
		}
		ttl := 7 * 24 * time.Hour
		tok, err := s.Meta.CreateInvite(r.Context(), acc.ID, in.Role, ttl)
		if err != nil {
			writeErr(w, 500, "internal error")
			return
		}
		writeJSON(w, 201, map[string]any{"token": tok, "url": s.BaseURL + "/#/register?invite=" + tok,
			"expires_at": time.Now().Add(ttl)})
	}))
	mux.Handle("GET /api/admin/accounts", adm(func(w http.ResponseWriter, r *http.Request) {
		as, err := s.Meta.ListAccounts(r.Context())
		if err != nil {
			writeErr(w, 500, "internal error")
			return
		}
		out := make([]map[string]any, 0, len(as))
		for _, a := range as {
			m := accountJSON(a)
			m["disabled"] = a.Disabled
			out = append(out, m)
		}
		writeJSON(w, 200, out)
	}))
	mux.Handle("POST /api/admin/accounts", adm(func(w http.ResponseWriter, r *http.Request) {
		var in struct{ Email, Password, Role string }
		if !decode(w, r, &in) {
			return
		}
		if in.Role == "" {
			in.Role = "user"
		}
		if in.Role != "user" && in.Role != "admin" {
			writeErr(w, 400, "role must be user or admin")
			return
		}
		a, err := s.Auth.CreateAccount(r.Context(), in.Email, in.Password, in.Role)
		if err != nil {
			s.authError(w, err)
			return
		}
		writeJSON(w, 201, accountJSON(a))
	}))
	mux.Handle("PATCH /api/admin/accounts/{id}", adm(func(w http.ResponseWriter, r *http.Request) {
		me, _ := auth.FromContext(r.Context())
		id, ok := pathID(r)
		if !ok {
			writeErr(w, 404, "not found")
			return
		}
		var in struct {
			Disabled *bool   `json:"disabled"`
			Password *string `json:"password"`
		}
		if !decode(w, r, &in) {
			return
		}
		if in.Disabled != nil {
			if *in.Disabled && id == me.ID {
				writeErr(w, 400, "you cannot disable your own account")
				return
			}
			if err := s.Meta.SetDisabled(r.Context(), id, *in.Disabled); err != nil {
				writeErr(w, 404, "not found")
				return
			}
		}
		if in.Password != nil {
			if err := s.Auth.ResetPassword(r.Context(), id, *in.Password); err != nil {
				if err == meta.ErrNotFound {
					writeErr(w, 404, "not found")
				} else {
					s.authError(w, err)
				}
				return
			}
		}
		w.WriteHeader(http.StatusNoContent)
	}))
}
