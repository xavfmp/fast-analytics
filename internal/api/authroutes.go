package api

import (
	"errors"
	"net/http"
	"time"

	"fastanalytics/internal/auth"
	"fastanalytics/internal/collect"
	"fastanalytics/internal/store/meta"
)

type credentials struct {
	Email    string `json:"email"`
	Password string `json:"password"`
	Invite   string `json:"invite"`
}

func accountJSON(a meta.Account) map[string]any {
	return map[string]any{"id": a.ID, "email": a.Email, "role": a.Role, "two_factor": a.TwoFactor}
}

func (s *server) setCookie(w http.ResponseWriter, token string, maxAge int) {
	http.SetCookie(w, &http.Cookie{
		Name: auth.SessionCookie, Value: token, Path: "/", HttpOnly: true,
		SameSite: http.SameSiteLaxMode, Secure: s.secureCookie, MaxAge: maxAge,
	})
}

func (s *server) authError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, auth.ErrInvalidCredentials), errors.Is(err, auth.ErrInvalidCode), errors.Is(err, auth.ErrTicketExpired):
		writeErr(w, http.StatusUnauthorized, err.Error())
	case errors.Is(err, auth.ErrTwoFactorState):
		writeErr(w, http.StatusConflict, err.Error())
	case errors.Is(err, auth.ErrTooManyAttempts):
		w.Header().Set("Retry-After", "60")
		writeErr(w, http.StatusTooManyRequests, err.Error())
	case errors.Is(err, auth.ErrSetupDone), errors.Is(err, auth.ErrEmailTaken), errors.Is(err, auth.ErrSetupRequired):
		writeErr(w, http.StatusConflict, err.Error())
	case errors.Is(err, auth.ErrRegistrationClosed):
		writeErr(w, http.StatusForbidden, err.Error())
	case errors.Is(err, auth.ErrInvalidInvite), errors.Is(err, auth.ErrInvalidEmail), errors.Is(err, auth.ErrWeakPassword), errors.Is(err, auth.ErrSamePassword), errors.Is(err, auth.ErrInvalidResetToken), errors.Is(err, auth.ErrDisposableEmail), errors.Is(err, auth.ErrInvalidVerifyToken):
		writeErr(w, http.StatusBadRequest, err.Error())
	default:
		writeErr(w, http.StatusInternalServerError, "internal error")
	}
}

func (s *server) startSession(w http.ResponseWriter, r *http.Request, acc meta.Account, code int) {
	tok, err := s.Auth.NewSession(r.Context(), acc, r.UserAgent())
	if err != nil {
		writeErr(w, http.StatusInternalServerError, "internal error")
		return
	}
	s.setCookie(w, tok, int((30 * 24 * time.Hour).Seconds()))
	writeJSON(w, code, accountJSON(acc))
}

func (s *server) registerAuth(mux *http.ServeMux) {
	mux.HandleFunc("GET /api/auth/status", func(w http.ResponseWriter, r *http.Request) {
		n, err := s.Meta.CountAccounts(r.Context())
		if err != nil {
			writeErr(w, 500, "internal error")
			return
		}
		writeJSON(w, 200, map[string]any{"needs_setup": n == 0, "registration": s.Auth.Registration, "mail": s.Auth.Mail != nil, "passkeys": s.Passkeys != nil, "max_sites": s.MaxSites})
	})
	mux.HandleFunc("POST /api/auth/setup", func(w http.ResponseWriter, r *http.Request) {
		var c credentials
		if !decode(w, r, &c) {
			return
		}
		acc, err := s.Auth.Setup(r.Context(), c.Email, c.Password)
		if err != nil {
			s.authError(w, err)
			return
		}
		s.startSession(w, r, acc, http.StatusCreated)
	})
	mux.HandleFunc("POST /api/auth/register", func(w http.ResponseWriter, r *http.Request) {
		var c credentials
		if !decode(w, r, &c) {
			return
		}
		if s.Auth.NeedsVerification() {
			if err := s.Auth.RequestRegistration(r.Context(), c.Email, c.Password, collect.ClientIP(r, s.Trusted).String()); err != nil {
				s.authError(w, err)
				return
			}
			writeJSON(w, http.StatusAccepted, map[string]any{"verify": true})
			return
		}
		acc, err := s.Auth.Register(r.Context(), c.Email, c.Password, c.Invite)
		if err != nil {
			s.authError(w, err)
			return
		}
		s.startSession(w, r, acc, http.StatusCreated)
	})
	mux.HandleFunc("POST /api/auth/verify", func(w http.ResponseWriter, r *http.Request) {
		var in struct {
			Token string `json:"token"`
		}
		if !decode(w, r, &in) {
			return
		}
		acc, err := s.Auth.VerifyRegistration(r.Context(), in.Token)
		if err != nil {
			s.authError(w, err)
			return
		}
		s.startSession(w, r, acc, http.StatusCreated)
	})
	mux.HandleFunc("POST /api/auth/login", func(w http.ResponseWriter, r *http.Request) {
		var c credentials
		if !decode(w, r, &c) {
			return
		}
		ip := collect.ClientIP(r, s.Trusted).String()
		tok, acc, err := s.Auth.Login(r.Context(), c.Email, c.Password, r.UserAgent(), ip)
		if errors.Is(err, auth.ErrTwoFactorRequired) {
			ticket, err := s.Auth.NewTicket(r.Context(), acc)
			if err != nil {
				writeErr(w, http.StatusInternalServerError, "internal error")
				return
			}
			writeJSON(w, 200, map[string]any{"two_factor": true, "ticket": ticket})
			return
		}
		if err != nil {
			s.authError(w, err)
			return
		}
		s.setCookie(w, tok, int((30 * 24 * time.Hour).Seconds()))
		writeJSON(w, 200, accountJSON(acc))
	})
	mux.HandleFunc("POST /api/auth/forgot", func(w http.ResponseWriter, r *http.Request) {
		if s.Auth.Mail == nil {
			writeErr(w, http.StatusNotFound, "e-mail is not configured on this instance")
			return
		}
		var in struct {
			Email string `json:"email"`
		}
		if !decode(w, r, &in) {
			return
		}
		s.Auth.RequestReset(r.Context(), in.Email, collect.ClientIP(r, s.Trusted).String())
		writeJSON(w, http.StatusAccepted, map[string]any{"ok": true})
	})
	mux.HandleFunc("POST /api/auth/reset", func(w http.ResponseWriter, r *http.Request) {
		var in struct {
			Token    string `json:"token"`
			Password string `json:"password"`
		}
		if !decode(w, r, &in) {
			return
		}
		if err := s.Auth.ResetWithToken(r.Context(), in.Token, in.Password); err != nil {
			s.authError(w, err)
			return
		}
		w.WriteHeader(http.StatusNoContent)
	})
	mux.HandleFunc("POST /api/auth/logout", func(w http.ResponseWriter, r *http.Request) {
		if c, err := r.Cookie(auth.SessionCookie); err == nil {
			s.Meta.DeleteSession(r.Context(), c.Value)
		}
		s.setCookie(w, "", -1)
		w.WriteHeader(http.StatusNoContent)
	})
	// Changing the password needs a browser session: an API token must not be able to lock its owner out.
	mux.Handle("POST /api/auth/password", sessionOnly(func(w http.ResponseWriter, r *http.Request, acc meta.Account) {
		var in struct {
			Current string `json:"current"`
			New     string `json:"new"`
		}
		if !decode(w, r, &in) {
			return
		}
		keep := ""
		if c, err := r.Cookie(auth.SessionCookie); err == nil {
			keep = c.Value
		}
		if err := s.Auth.ChangePassword(r.Context(), acc, in.Current, in.New, keep); err != nil {
			s.authError(w, err)
			return
		}
		w.WriteHeader(http.StatusNoContent)
	}))
	s.registerTwoFactor(mux)
	s.registerPasskeys(mux)
	mux.Handle("GET /api/auth/me", auth.RequireAuth(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		acc, _ := auth.FromContext(r.Context())
		writeJSON(w, 200, accountJSON(acc))
	})))
}
