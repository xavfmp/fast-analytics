// Package web serves the built single-page application embedded in the binary.
package web

import (
	"embed"
	"io/fs"
	"net/http"
	"path"
	"strings"
)

//go:embed all:dist
var dist embed.FS

// Handler serves the UI. Unknown paths fall back to index.html (hash routing
// keeps real routes to "/"), except /api/ and missing files with an extension.
func Handler(o Options) http.Handler {
	if o.SessionCookie == "" {
		o.SessionCookie = "fa_session"
	}
	sub, err := fs.Sub(dist, "dist")
	if err != nil {
		panic(err)
	}
	index, indexErr := fs.ReadFile(sub, "index.html")
	files := http.FileServerFS(sub)
	serveIndex := func(w http.ResponseWriter) {
		if indexErr != nil {
			http.Error(w, "the web interface is not built (run: npm --prefix web run build)", http.StatusServiceUnavailable)
			return
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Header().Set("Cache-Control", "no-cache")
		w.Write(index)
	}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.HasPrefix(r.URL.Path, "/api/") {
			http.NotFound(w, r)
			return
		}
		p := strings.TrimPrefix(path.Clean("/"+r.URL.Path), "/")
		switch p {
		case "robots.txt":
			serveText(w, r, "text/plain; charset=utf-8", o.robots())
			return
		case "sitemap.xml":
			serveText(w, r, "application/xml; charset=utf-8", o.sitemap())
			return
		case "legal", "en/legal", "fr/legal":
			if o.Legal.Name == "" {
				http.NotFound(w, r)
				return
			}
			lang := strings.TrimSuffix(p, "/legal")
			if lang == "legal" {
				lang = acceptLang(r.Header.Get("Accept-Language"))
				w.Header().Add("Vary", "Accept-Language")
			}
			page, err := o.legalHTML(lang)
			if err != nil {
				http.Error(w, "internal error", http.StatusInternalServerError)
				return
			}
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			w.Header().Set("Cache-Control", "no-cache")
			if r.Method != http.MethodHead {
				w.Write(page)
			}
			return
		case "en", "fr":
			if o.NoLanding {
				http.NotFound(w, r)
				return
			}
			fallthrough
		case "":
			w.Header().Add("Vary", "Cookie")
			if c, err := r.Cookie(o.SessionCookie); !o.NoLanding && (err != nil || c.Value == "") {
				// English unless the browser asks for French; /fr and /en are fixed.
				lang := p
				if p == "" {
					lang = acceptLang(r.Header.Get("Accept-Language"))
					w.Header().Add("Vary", "Accept-Language")
				}
				page, err := o.landingHTML(lang)
				if err != nil {
					http.Error(w, "internal error", http.StatusInternalServerError)
					return
				}
				w.Header().Set("Content-Type", "text/html; charset=utf-8")
				w.Header().Set("Cache-Control", "no-cache")
				if r.Method != http.MethodHead {
					w.Write(page)
				}
				return
			}
			serveIndex(w)
			return
		case "index.html":
			serveIndex(w)
			return
		}
		if f, err := sub.Open(p); err == nil {
			f.Close()
			if strings.HasPrefix(p, "assets/") {
				w.Header().Set("Cache-Control", "public, max-age=31536000, immutable")
			}
			files.ServeHTTP(w, r)
			return
		}
		if strings.Contains(path.Base(p), ".") {
			http.NotFound(w, r)
			return
		}
		serveIndex(w)
	})
}

// acceptLang is "fr" when the browser's first language is French, else "en".
func acceptLang(h string) string {
	if strings.HasPrefix(strings.ToLower(strings.TrimSpace(h)), "fr") {
		return "fr"
	}
	return "en"
}
