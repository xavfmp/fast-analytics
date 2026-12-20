package api

import (
	"net/http"
	"time"

	"fastanalytics/internal/auth"
	"fastanalytics/internal/collect"
	"fastanalytics/internal/store/meta"
)

// sessionOnly serves routes that manage a login method: they need a browser
// session, so an API token can neither weaken nor lock out its owner.
func sessionOnly(h func(w http.ResponseWriter, r *http.Request, acc meta.Account)) http.Handler {
	return auth.RequireAuth(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "" {
			writeErr(w, http.StatusForbidden, "use the web interface for this")
			return
		}
		acc, _ := auth.FromContext(r.Context())
		h(w, r, acc)
	}))
}

func (s *server) registerTwoFactor(mux *http.ServeMux) {
	mux.HandleFunc("POST /api/auth/login/2fa", func(w http.ResponseWriter, r *http.Request) {
		var in struct {
			Ticket string `json:"ticket"`
			Code   string `json:"code"`
		}
		if !decode(w, r, &in) {
			return
		}
		ip := collect.ClientIP(r, s.Trusted).String()
		tok, acc, err := s.Auth.LoginTwoFactor(r.Context(), in.Ticket, in.Code, r.UserAgent(), ip)
		if err != nil {
			s.authError(w, err)
			return
		}
		s.setCookie(w, tok, int((30 * 24 * time.Hour).Seconds()))
		writeJSON(w, 200, accountJSON(acc))
	})
	mux.Handle("POST /api/auth/2fa/setup", sessionOnly(func(w http.ResponseWriter, r *http.Request, acc meta.Account) {
		secret, uri, err := s.Auth.TwoFactorSetup(r.Context(), acc)
		if err != nil {
			s.authError(w, err)
			return
		}
		writeJSON(w, 200, map[string]any{"secret": secret, "uri": uri})
	}))
	mux.Handle("POST /api/auth/2fa/enable", sessionOnly(func(w http.ResponseWriter, r *http.Request, acc meta.Account) {
		var in struct {
			Code string `json:"code"`
		}
		if !decode(w, r, &in) {
			return
		}
		codes, err := s.Auth.TwoFactorEnable(r.Context(), acc, in.Code)
		if err != nil {
			s.authError(w, err)
			return
		}
		writeJSON(w, 200, map[string]any{"recovery_codes": codes})
	}))
	mux.Handle("POST /api/auth/2fa/disable", sessionOnly(func(w http.ResponseWriter, r *http.Request, acc meta.Account) {
		var in struct {
			Password string `json:"password"`
			Code     string `json:"code"`
		}
		if !decode(w, r, &in) {
			return
		}
		if err := s.Auth.TwoFactorDisable(r.Context(), acc, in.Password, in.Code); err != nil {
			s.authError(w, err)
			return
		}
		w.WriteHeader(http.StatusNoContent)
	}))
	mux.Handle("POST /api/auth/2fa/recovery", sessionOnly(func(w http.ResponseWriter, r *http.Request, acc meta.Account) {
		var in struct {
			Password string `json:"password"`
		}
		if !decode(w, r, &in) {
			return
		}
		codes, err := s.Auth.RegenerateRecovery(r.Context(), acc, in.Password)
		if err != nil {
			s.authError(w, err)
			return
		}
		writeJSON(w, 200, map[string]any{"recovery_codes": codes})
	}))
}
