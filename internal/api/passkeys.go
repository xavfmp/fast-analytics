package api

import (
	"errors"
	"net/http"
	"strings"
	"time"

	"fastanalytics/internal/passkey"
	"fastanalytics/internal/store/meta"
)

func (s *server) passkeyError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, passkey.ErrExpired):
		writeErr(w, http.StatusBadRequest, err.Error())
	case errors.Is(err, passkey.ErrFailed):
		writeErr(w, http.StatusUnauthorized, "passkey verification failed")
	case errors.Is(err, passkey.ErrTooMany):
		writeErr(w, http.StatusConflict, err.Error())
	case errors.Is(err, meta.ErrNotFound):
		writeErr(w, http.StatusNotFound, "not found")
	default:
		writeErr(w, http.StatusInternalServerError, "internal error")
	}
}

func (s *server) registerPasskeys(mux *http.ServeMux) {
	if s.Passkeys == nil {
		return
	}
	// Login: no e-mail needed, the browser offers the passkeys it holds.
	mux.HandleFunc("POST /api/auth/passkey/begin", func(w http.ResponseWriter, r *http.Request) {
		id, opts, err := s.Passkeys.BeginLogin()
		if err != nil {
			s.passkeyError(w, err)
			return
		}
		writeJSON(w, 200, map[string]any{"session": id, "options": opts})
	})
	mux.HandleFunc("POST /api/auth/passkey/finish", func(w http.ResponseWriter, r *http.Request) {
		acc, err := s.Passkeys.FinishLogin(r.Context(), r.URL.Query().Get("session"), r)
		if err != nil {
			s.passkeyError(w, err)
			return
		}
		s.startSession(w, r, acc, http.StatusOK)
	})

	// Management: browser session only.
	mux.Handle("GET /api/auth/passkeys", sessionOnly(func(w http.ResponseWriter, r *http.Request, acc meta.Account) {
		list, err := s.Meta.ListPasskeys(r.Context(), acc.ID)
		if err != nil {
			s.passkeyError(w, err)
			return
		}
		out := make([]map[string]any, 0, len(list))
		for _, p := range list {
			m := map[string]any{"id": p.ID, "name": p.Name, "created_at": time.Unix(p.CreatedAt, 0).UTC()}
			if p.LastUsedAt > 0 {
				m["last_used_at"] = time.Unix(p.LastUsedAt, 0).UTC()
			}
			out = append(out, m)
		}
		writeJSON(w, 200, out)
	}))
	mux.Handle("POST /api/auth/passkeys/begin", sessionOnly(func(w http.ResponseWriter, r *http.Request, acc meta.Account) {
		id, opts, err := s.Passkeys.BeginRegistration(r.Context(), acc)
		if err != nil {
			s.passkeyError(w, err)
			return
		}
		writeJSON(w, 200, map[string]any{"session": id, "options": opts})
	}))
	mux.Handle("POST /api/auth/passkeys/finish", sessionOnly(func(w http.ResponseWriter, r *http.Request, acc meta.Account) {
		q := r.URL.Query()
		name := strings.TrimSpace(q.Get("name"))
		if err := s.Passkeys.FinishRegistration(r.Context(), acc, q.Get("session"), name, r); err != nil {
			s.passkeyError(w, err)
			return
		}
		list, _ := s.Meta.ListPasskeys(r.Context(), acc.ID)
		if len(list) == 0 {
			writeJSON(w, http.StatusCreated, map[string]any{})
			return
		}
		last := list[len(list)-1]
		writeJSON(w, http.StatusCreated, map[string]any{"id": last.ID, "name": last.Name})
	}))
	mux.Handle("PATCH /api/auth/passkeys/{id}", sessionOnly(func(w http.ResponseWriter, r *http.Request, acc meta.Account) {
		id, ok := pathID(r)
		var in struct {
			Name string `json:"name"`
		}
		if !ok || !decode(w, r, &in) {
			if !ok {
				writeErr(w, http.StatusNotFound, "not found")
			}
			return
		}
		name := strings.TrimSpace(in.Name)
		if name == "" || len([]rune(name)) > 60 {
			writeErr(w, http.StatusBadRequest, "name must be 1 to 60 characters")
			return
		}
		if err := s.Meta.RenamePasskey(r.Context(), acc.ID, id, name); err != nil {
			s.passkeyError(w, err)
			return
		}
		w.WriteHeader(http.StatusNoContent)
	}))
	mux.Handle("DELETE /api/auth/passkeys/{id}", sessionOnly(func(w http.ResponseWriter, r *http.Request, acc meta.Account) {
		id, ok := pathID(r)
		if !ok {
			writeErr(w, http.StatusNotFound, "not found")
			return
		}
		if err := s.Meta.DeletePasskey(r.Context(), acc.ID, id); err != nil {
			s.passkeyError(w, err)
			return
		}
		w.WriteHeader(http.StatusNoContent)
	}))
}
