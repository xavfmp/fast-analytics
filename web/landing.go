package web

import (
	"bytes"
	_ "embed"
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
	SessionCookie string // cookie that marks a (possibly stale) signed-in browser
}

type landingData struct {
	BaseURL  string // always ends with "/"
	Cloud    bool   // sign-ups are open: show the hosted offer
	MaxSites int
	DemoURL  string // empty: no demo button
	SelfSite string // empty: no tracking tag
}

var landingTmpl = template.Must(template.New("landing").Parse(landingSrc))

func (o Options) landingHTML() ([]byte, error) {
	var b bytes.Buffer
	err := landingTmpl.Execute(&b, landingData{BaseURL: o.base(), Cloud: o.Registration == "open", MaxSites: o.MaxSites, DemoURL: o.demoHref(), SelfSite: o.SelfSite})
	return b.Bytes(), err
}

// demoHref points the demo link straight at the app: "/#/…" on this host
// would only change the fragment of the landing page and rely on a script to
// forward it.
func (o Options) demoHref() string { return strings.Replace(o.DemoURL, "/#/", "/app#/", 1) }

func (o Options) base() string { return strings.TrimRight(o.BaseURL, "/") + "/" }

func (o Options) robots() string {
	return "User-agent: *\nAllow: /\nDisallow: /api/\n\nSitemap: " + o.base() + "sitemap.xml\n"
}

func (o Options) sitemap() string {
	return `<?xml version="1.0" encoding="UTF-8"?>` + "\n" +
		`<urlset xmlns="http://www.sitemaps.org/schemas/sitemap/0.9"><url><loc>` + template.HTMLEscapeString(o.base()) + `</loc></url></urlset>` + "\n"
}

func serveText(w http.ResponseWriter, r *http.Request, ctype, body string) {
	w.Header().Set("Content-Type", ctype)
	w.Header().Set("Cache-Control", "public, max-age=3600")
	if r.Method != http.MethodHead {
		w.Write([]byte(body))
	}
}
