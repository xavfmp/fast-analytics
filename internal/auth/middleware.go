package auth

import (
	"context"
	"net/http"
	"strings"

	"fastanalytics/internal/store/meta"
)

const (
	SessionCookie = "fa_session"
	csrfHeader    = "X-Requested-With"
	csrfValue     = "fa"
)

type ctxKey struct{}

func FromContext(ctx context.Context) (meta.Account, bool) {
	a, ok := ctx.Value(ctxKey{}).(meta.Account)
	return a, ok
}

func safeMethod(m string) bool {
	return m == http.MethodGet || m == http.MethodHead || m == http.MethodOptions
}

// Middleware identifies the caller (Bearer token or session cookie) and puts
// the account in the request context. Requests that mutate state without a
// Bearer token must carry the X-Requested-With: fa header (CSRF defence).
// It does not reject anonymous requests: use RequireAuth / RequireAdmin.
func Middleware(s *Service) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			r = r.WithContext(WithLang(r.Context(), LangFromHeader(r.Header.Get("Accept-Language"))))
			if h := r.Header.Get("Authorization"); h != "" {
				tok, ok := strings.CutPrefix(h, "Bearer ")
				if !ok {
					deny(w, http.StatusUnauthorized, "invalid authorization header")
					return
				}
				acc, err := s.Meta.APITokenAccount(r.Context(), strings.TrimSpace(tok))
				if err != nil {
					deny(w, http.StatusUnauthorized, "invalid token")
					return
				}
				next.ServeHTTP(w, r.WithContext(context.WithValue(r.Context(), ctxKey{}, acc)))
				return
			}
			if !safeMethod(r.Method) && r.Header.Get(csrfHeader) != csrfValue {
				deny(w, http.StatusForbidden, "missing "+csrfHeader+" header")
				return
			}
			if c, err := r.Cookie(SessionCookie); err == nil && c.Value != "" {
				if acc, err := s.Meta.SessionAccount(r.Context(), c.Value); err == nil {
					r = r.WithContext(context.WithValue(r.Context(), ctxKey{}, acc))
				}
			}
			next.ServeHTTP(w, r)
		})
	}
}

func deny(w http.ResponseWriter, code int, msg string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	w.Write([]byte(`{"error":"` + msg + `"}`))
}

func RequireAuth(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if _, ok := FromContext(r.Context()); !ok {
			deny(w, http.StatusUnauthorized, "authentication required")
			return
		}
		next.ServeHTTP(w, r)
	})
}

func RequireAdmin(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		a, ok := FromContext(r.Context())
		if !ok {
			deny(w, http.StatusUnauthorized, "authentication required")
			return
		}
		if a.Role != "admin" {
			deny(w, http.StatusForbidden, "admin only")
			return
		}
		next.ServeHTTP(w, r)
	})
}
