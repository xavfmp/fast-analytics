package web

import (
	"bytes"
	_ "embed"
	"fmt"
	"html/template"
	"net/http"
	"strings"
)

//go:embed landing.html
var landingSrc string

// Options configures the handler.
type Options struct {
	BaseURL       string // public URL of the instance
	Registration  string // invite | open | closed
	MaxSites      int    // per-account site limit, 0 = unlimited
	DemoURL       string // optional link to a public demo dashboard
	SelfSite      string // optional: host name of a site of this instance that measures the landing page
	NoLanding     bool   // serve the app at / (straight to the sign-in page) instead of the landing page
	SessionCookie string // cookie that marks a (possibly stale) signed-in browser
}

type landingData struct {
	BaseURL   string // always ends with "/"
	PageURL   string // URL of this language's page
	Lang      string // fr | en
	OtherLang string
	OtherName string // name of the other language, in that language
	OtherURL  string
	OGLocale  string
	OGAlt     string // og:locale of the other language
	Cloud     bool   // sign-ups are open: show the hosted offer
	MaxSites  int
	DemoURL   string // empty: no demo button
	SelfSite  string // empty: no tracking tag
}

// landingTmpl is parsed once; the translation functions are bound per render.
var landingTmpl = template.Must(template.New("landing").Funcs(template.FuncMap{
	"t": func(string, ...any) string { return "" }, "th": func(string, ...any) template.HTML { return "" }, "n": func(string) string { return "" },
}).Parse(landingSrc))

// translate returns key in French (the source) or its English wording, with
// "{n}" replaced by the first argument.
func translate(lang, key string, args ...any) string {
	s := key
	if lang == "en" {
		if v, ok := enLanding[key]; ok {
			s = v
		}
	}
	if len(args) > 0 {
		s = strings.ReplaceAll(s, "{n}", fmt.Sprint(args[0]))
	}
	return s
}

// number rewrites a French-formatted sample number ("12 480", "+8,2 %") for English readers.
func number(lang, s string) string {
	if lang != "en" {
		return s
	}
	s = strings.ReplaceAll(s, ",", ".")
	s = strings.ReplaceAll(s, " %", "%")
	return strings.ReplaceAll(s, " ", ",")
}

func (o Options) landingHTML(lang string) ([]byte, error) {
	tm, err := landingTmpl.Clone()
	if err != nil {
		return nil, err
	}
	tm.Funcs(template.FuncMap{
		"t":  func(k string, a ...any) string { return translate(lang, k, a...) },
		"th": func(k string, a ...any) template.HTML { return template.HTML(translate(lang, k, a...)) }, // our own markup, never user input
		"n":  func(s string) string { return number(lang, s) },
	})
	d := landingData{
		BaseURL: o.base(), Cloud: o.Registration == "open", MaxSites: o.MaxSites, DemoURL: o.demoHref(), SelfSite: o.SelfSite,
		Lang: lang, PageURL: o.base() + lang, OtherLang: "en", OtherName: "English", OtherURL: o.base() + "en", OGLocale: "fr_FR", OGAlt: "en_GB",
	}
	if lang == "en" {
		d.OtherLang, d.OtherName, d.OtherURL, d.OGLocale, d.OGAlt = "fr", "Français", o.base()+"fr", "en_GB", "fr_FR"
	}
	var b bytes.Buffer
	err = tm.Execute(&b, d)
	return b.Bytes(), err
}

// demoHref points the demo link straight at the app: "/#/…" on this host
// would only change the fragment of the landing page and rely on a script to
// forward it.
func (o Options) demoHref() string { return strings.Replace(o.DemoURL, "/#/", "/app#/", 1) }

func (o Options) root() string { return template.HTMLEscapeString(o.base()) }

func (o Options) base() string { return strings.TrimRight(o.BaseURL, "/") + "/" }

func (o Options) robots() string {
	if o.NoLanding {
		return "User-agent: *\nDisallow: /\n"
	}
	return "User-agent: *\nAllow: /\nDisallow: /api/\n\nSitemap: " + o.base() + "sitemap.xml\n"
}

// sitemap lists both language versions of the landing page, each pointing at the other.
func (o Options) sitemap() string {
	if o.NoLanding {
		return `<?xml version="1.0" encoding="UTF-8"?>` + "\n" + `<urlset xmlns="http://www.sitemaps.org/schemas/sitemap/0.9"></urlset>` + "\n"
	}
	fr, en := template.HTMLEscapeString(o.base()+"fr"), template.HTMLEscapeString(o.base()+"en")
	alt := `<xhtml:link rel="alternate" hreflang="fr" href="` + fr + `"/><xhtml:link rel="alternate" hreflang="en" href="` + en + `"/><xhtml:link rel="alternate" hreflang="x-default" href="` + o.root() + `"/>`
	return `<?xml version="1.0" encoding="UTF-8"?>` + "\n" +
		`<urlset xmlns="http://www.sitemaps.org/schemas/sitemap/0.9" xmlns:xhtml="http://www.w3.org/1999/xhtml">` +
		`<url><loc>` + o.root() + `</loc>` + alt + `</url>` +
		`<url><loc>` + fr + `</loc>` + alt + `</url>` +
		`<url><loc>` + en + `</loc>` + alt + `</url></urlset>` + "\n"
}

func serveText(w http.ResponseWriter, r *http.Request, ctype, body string) {
	w.Header().Set("Content-Type", ctype)
	w.Header().Set("Cache-Control", "public, max-age=3600")
	if r.Method != http.MethodHead {
		w.Write([]byte(body))
	}
}
