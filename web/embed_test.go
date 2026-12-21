package web

import (
	"net/http"
	"net/http/httptest"
	"regexp"
	"strings"
	"testing"
)

func serve(o Options, path string, cookie bool, method string) *httptest.ResponseRecorder {
	if o.BaseURL == "" {
		o.BaseURL = "https://stats.example.org"
	}
	if o.Registration == "" {
		o.Registration = "invite"
	}
	r := httptest.NewRequest(method, path, nil)
	r.Header.Set("Accept-Language", "fr-FR") // the page tests below read the French wording
	if cookie {
		r.AddCookie(&http.Cookie{Name: "fa_session", Value: "stale"})
	}
	w := httptest.NewRecorder()
	Handler(o).ServeHTTP(w, r)
	return w
}

func get(path string) *httptest.ResponseRecorder { return serve(Options{}, path, true, "GET") }

func TestAPIPathsAreNeverServedByTheUI(t *testing.T) {
	if w := get("/api/nope"); w.Code != http.StatusNotFound {
		t.Fatalf("got %d", w.Code)
	}
}

func TestMissingAssetIs404(t *testing.T) {
	if w := get("/assets/missing.js"); w.Code != http.StatusNotFound {
		t.Fatalf("got %d", w.Code)
	}
}

func TestRootWithSessionCookieServesTheApp(t *testing.T) {
	w := get("/")
	if w.Code != http.StatusOK && w.Code != http.StatusServiceUnavailable {
		t.Fatalf("got %d", w.Code)
	}
	if strings.Contains(w.Body.String(), "data-landing") {
		t.Fatal("the landing page must not be shown with a session cookie")
	}
	if w.Code == http.StatusOK && w.Header().Get("Cache-Control") != "no-cache" {
		t.Fatal("index.html must not be cached")
	}
	if !strings.Contains(w.Header().Get("Vary"), "Cookie") {
		t.Fatal("/ must vary on Cookie")
	}
}

func TestRootWithoutCookieServesTheLandingPage(t *testing.T) {
	w := serve(Options{}, "/", false, "GET")
	b := w.Body.String()
	if w.Code != 200 || !strings.Contains(w.Header().Get("Content-Type"), "text/html") || !strings.Contains(b, "data-landing") {
		t.Fatalf("%d %q", w.Code, w.Header().Get("Content-Type"))
	}
	if !strings.Contains(w.Header().Get("Vary"), "Cookie") {
		t.Fatal("/ must vary on Cookie")
	}
	if !strings.Contains(b, `<link rel="canonical" href="https://stats.example.org/fr">`) {
		t.Fatal("missing canonical")
	}
	if !strings.Contains(b, `href="/app#/login"`) {
		t.Fatal("missing login link")
	}
	if !strings.Contains(b, "location.hash") {
		t.Fatal("old /#/… links must be forwarded to the app")
	}
}

func TestIndexHTMLIsNeverTheLandingPage(t *testing.T) {
	if strings.Contains(serve(Options{}, "/index.html", false, "GET").Body.String(), "data-landing") {
		t.Fatal("/index.html must be the app")
	}
}

func TestHeadRootWorks(t *testing.T) {
	if w := serve(Options{}, "/", false, "HEAD"); w.Code != 200 || w.Body.Len() != 0 {
		t.Fatalf("%d %d", w.Code, w.Body.Len())
	}
}

func TestInviteAndClosedNeverPromiseTheCloud(t *testing.T) {
	for _, reg := range []string{"invite", "closed"} {
		b := serve(Options{Registration: reg, MaxSites: 5}, "/", false, "GET").Body.String()
		for _, bad := range []string{"Créer un compte", "5 sites", "data-cloud"} {
			if strings.Contains(b, bad) {
				t.Fatalf("%s mode shows %q", reg, bad)
			}
		}
		if !strings.Contains(b, "data-selfhost") {
			t.Fatalf("%s mode lost the self-host option", reg)
		}
	}
}

func TestOpenShowsTheCloudOfferWithTheConfiguredLimit(t *testing.T) {
	b := serve(Options{Registration: "open", MaxSites: 5}, "/", false, "GET").Body.String()
	for _, want := range []string{"data-cloud", "Créer un compte", "5 sites", `href="/app#/register"`, "data-selfhost"} {
		if !strings.Contains(b, want) {
			t.Fatalf("missing %q", want)
		}
	}
	if b2 := serve(Options{Registration: "open", MaxSites: 0}, "/", false, "GET").Body.String(); strings.Contains(b2, "jusqu'à") {
		t.Fatal("an unlimited instance must not advertise a limit")
	}
}

func TestBaseURLTrailingSlashAndPath(t *testing.T) {
	b := serve(Options{BaseURL: "https://x.org/stats/"}, "/", false, "GET").Body.String()
	if !strings.Contains(b, `href="https://x.org/stats/">`) || strings.Contains(b, "stats//") {
		t.Fatal("bad canonical")
	}
}

func TestRobotsAndSitemap(t *testing.T) {
	r := serve(Options{}, "/robots.txt", false, "GET")
	if r.Code != 200 || !strings.Contains(r.Body.String(), "Disallow: /api/") || !strings.Contains(r.Body.String(), "Sitemap: https://stats.example.org/sitemap.xml") {
		t.Fatalf("%d %s", r.Code, r.Body)
	}
	s := serve(Options{}, "/sitemap.xml", false, "GET")
	if s.Code != 200 || !strings.Contains(s.Body.String(), "<loc>https://stats.example.org/</loc>") || !strings.Contains(s.Header().Get("Content-Type"), "xml") {
		t.Fatalf("%d %s", s.Code, s.Body)
	}
}

func TestAppPathServesTheAppEvenWithoutCookie(t *testing.T) {
	w := serve(Options{}, "/app", false, "GET")
	if strings.Contains(w.Body.String(), "data-landing") {
		t.Fatal("/app must be the app")
	}
}

func TestLandingMentionsGDPRInEveryMode(t *testing.T) {
	for _, reg := range []string{"open", "invite", "closed"} {
		if !strings.Contains(serve(Options{Registration: reg}, "/", false, "GET").Body.String(), "data-rgpd") {
			t.Fatalf("%s: missing GDPR note", reg)
		}
	}
}

func TestLandingLinksToTheRepository(t *testing.T) {
	for _, reg := range []string{"open", "invite", "closed"} {
		b := serve(Options{Registration: reg}, "/", false, "GET").Body.String()
		if !strings.Contains(b, `href="https://github.com/xavfmp/fast-analytics"`) || !strings.Contains(b, `aria-label="Code source sur GitHub"`) {
			t.Fatalf("%s: missing GitHub link", reg)
		}
	}
}

func TestDemoButtonOnlyWhenConfigured(t *testing.T) {
	if b := serve(Options{}, "/", false, "GET").Body.String(); strings.Contains(b, "Voir la démo") {
		t.Fatal("no demo configured: no button")
	}
	b := serve(Options{DemoURL: "https://stats.example.org/#/public/tok"}, "/", false, "GET").Body.String()
	// The link goes straight to the app (no landing-page redirect needed) and
	// opens in a new tab.
	for _, want := range []string{"data-demo", "Voir la démo", `href="https://stats.example.org/app#/public/tok"`, `target="_blank"`, `rel="noopener"`} {
		if !strings.Contains(b, want) {
			t.Fatalf("missing %q", want)
		}
	}
	if strings.Contains(b, `href="https://stats.example.org/#/public/tok"`) {
		t.Fatal("the demo link must not go through the landing page")
	}
}

func TestLandingForwardsHashLinksClickedWithoutReload(t *testing.T) {
	// A link such as /#/public/<token> clicked from the landing page only
	// changes the hash: the page does not reload, so the redirect must also
	// run on hashchange.
	b := serve(Options{}, "/", false, "GET").Body.String()
	if !strings.Contains(b, "hashchange") {
		t.Fatal("hash-only navigation from the landing page must be forwarded to the app")
	}
}

func TestLandingTracksItselfOnlyWhenConfigured(t *testing.T) {
	if b := serve(Options{BaseURL: "https://stats.example.org"}, "/", false, "GET").Body.String(); strings.Contains(b, `data-domain="stats.example.org"`) {
		t.Fatal("no self site configured: no tracking tag")
	}
	b := serve(Options{BaseURL: "https://stats.example.org", SelfSite: "stats.example.org"}, "/", false, "GET").Body.String()
	if !strings.Contains(b, `<script defer data-domain="stats.example.org" src="https://stats.example.org/a.js"></script>`) {
		t.Fatal("missing tracking tag")
	}
}

func TestEnglishLandingPage(t *testing.T) {
	w := serve(Options{}, "/en", false, "GET")
	b := w.Body.String()
	if w.Code != 200 || !strings.Contains(b, `<html lang="en"`) || !strings.Contains(b, "data-landing") {
		t.Fatalf("%d %.120q", w.Code, b)
	}
	for _, want := range []string{"Your site statistics, with no cookie and no banner.", "Sign in", `rel="canonical" href="https://stats.example.org/en"`, `hreflang="fr" href="https://stats.example.org/fr"`, `og:locale" content="en_GB"`, "Français", "9,840", "/pricing"} {
		if !strings.Contains(b, want) {
			t.Errorf("English page lacks %q", want)
		}
	}
	for _, french := range []string{"Se connecter", "Respecter vos visiteurs", "sans cookie ni bandeau", "9 840"} {
		if strings.Contains(b, french) {
			t.Errorf("English page still has %q", french)
		}
	}
}

func landingFor(path, acceptLanguage string) string {
	r := httptest.NewRequest("GET", path, nil)
	if acceptLanguage != "" {
		r.Header.Set("Accept-Language", acceptLanguage)
	}
	w := httptest.NewRecorder()
	Handler(Options{BaseURL: "https://stats.example.org", Registration: "invite"}).ServeHTTP(w, r)
	return w.Body.String()
}

func TestRootIsEnglishUnlessTheBrowserAsksForFrench(t *testing.T) {
	for in, want := range map[string]string{"": `<html lang="en"`, "de-DE,de;q=0.9": `<html lang="en"`, "en-GB,en;q=0.9": `<html lang="en"`, "fr-FR,fr;q=0.9,en;q=0.8": `<html lang="fr"`} {
		if b := landingFor("/", in); !strings.Contains(b, want) {
			t.Errorf("Accept-Language %q: want %s", in, want)
		}
	}
	w := serve(Options{}, "/", false, "GET")
	if !strings.Contains(strings.Join(w.Header().Values("Vary"), ","), "Accept-Language") {
		t.Error("/ must vary on Accept-Language")
	}
}

func TestFrenchLandingPageAtFr(t *testing.T) {
	b := landingFor("/fr", "en")
	for _, want := range []string{`<html lang="fr"`, "Se connecter", `rel="canonical" href="https://stats.example.org/fr"`, `hreflang="en" href="https://stats.example.org/en"`, `hreflang="x-default" href="https://stats.example.org/"`, `og:locale" content="fr_FR"`, "9 840", "English"} {
		if !strings.Contains(b, want) {
			t.Errorf("French page lacks %q", want)
		}
	}
}

func TestEnglishLandingWithSessionCookieServesTheApp(t *testing.T) {
	if b := serve(Options{}, "/en", true, "GET").Body.String(); strings.Contains(b, "data-landing") {
		t.Fatal("a signed-in browser must get the app, as on /")
	}
}

func TestEnglishLandingFormatsTheCloudOffer(t *testing.T) {
	b := serve(Options{Registration: "open", MaxSites: 5}, "/en", false, "GET").Body.String()
	for _, want := range []string{"Free up to 5 sites", "Up to 5 sites per account", "Create an account"} {
		if !strings.Contains(b, want) {
			t.Errorf("lacks %q", want)
		}
	}
}

func TestEveryLandingTextHasAnEnglishWording(t *testing.T) {
	re := regexp.MustCompile(`\{\{(?:t|th) "((?:[^"\\]|\\.)*)"`)
	used := map[string]bool{}
	for _, src := range []string{landingSrc, legalSrc} {
		for _, m := range re.FindAllStringSubmatch(src, -1) {
			used[strings.ReplaceAll(m[1], `\"`, `"`)] = true
		}
	}
	for _, f := range landingFAQ {
		used[f.Q], used[f.A] = true, true
	}
	for k := range used {
		if _, ok := enLanding[k]; !ok {
			t.Errorf("no English wording for %q", k)
		}
	}
	for k := range enLanding {
		if !used[k] {
			t.Errorf("English wording for a text that is gone: %q", k)
		}
	}
}

func TestSitemapListsBothLanguages(t *testing.T) {
	b := serve(Options{}, "/sitemap.xml", false, "GET").Body.String()
	for _, want := range []string{"<loc>https://stats.example.org/</loc>", "<loc>https://stats.example.org/en</loc>", "<loc>https://stats.example.org/fr</loc>", `hreflang="en"`, `hreflang="fr"`, "xmlns:xhtml"} {
		if !strings.Contains(b, want) {
			t.Errorf("sitemap lacks %q: %s", want, b)
		}
	}
}

func TestLandingCarriesSearchMetadata(t *testing.T) {
	b := landingFor("/en", "")
	for _, want := range []string{`name="robots" content="index, follow`, `og:locale:alternate" content="fr_FR"`, `name="twitter:title"`, `"inLanguage":["fr","en"]`, `"license":"https://www.gnu.org/licenses/agpl-3.0.html"`} {
		if !strings.Contains(b, want) {
			t.Errorf("lacks %q", want)
		}
	}
	if !strings.Contains(landingFor("/fr", ""), `og:locale:alternate" content="en_GB"`) {
		t.Error("French page must point at en_GB")
	}
}

func TestLandingSharesAnImageThatIsServed(t *testing.T) {
	b := landingFor("/en", "")
	for _, want := range []string{`og:image" content="https://stats.example.org/og.png"`, `twitter:card" content="summary_large_image"`, `twitter:image" content="https://stats.example.org/og.png"`} {
		if !strings.Contains(b, want) {
			t.Errorf("lacks %q", want)
		}
	}
	if w := get("/og.png"); w.Code != 200 || w.Header().Get("Content-Type") != "image/png" {
		t.Fatalf("og.png: %d %q", w.Code, w.Header().Get("Content-Type"))
	}
}

func TestWithoutLandingTheRootIsTheApp(t *testing.T) {
	o := Options{NoLanding: true}
	for _, withCookie := range []bool{false, true} {
		w := serve(o, "/", withCookie, "GET")
		if strings.Contains(w.Body.String(), "data-landing") {
			t.Fatalf("cookie=%v: the landing page must not be served", withCookie)
		}
	}
	for _, p := range []string{"/en", "/fr"} {
		if w := serve(o, p, false, "GET"); w.Code != http.StatusNotFound {
			t.Errorf("%s: got %d", p, w.Code)
		}
	}
	if r := serve(o, "/robots.txt", false, "GET").Body.String(); strings.Contains(r, "Sitemap") || !strings.Contains(r, "Disallow: /") {
		t.Errorf("robots: %q", r)
	}
	if s := serve(o, "/sitemap.xml", false, "GET").Body.String(); strings.Contains(s, "<loc>") {
		t.Errorf("sitemap lists pages: %s", s)
	}
}

func legalPage(path, accept string) *httptest.ResponseRecorder {
	r := httptest.NewRequest("GET", path, nil)
	if accept != "" {
		r.Header.Set("Accept-Language", accept)
	}
	w := httptest.NewRecorder()
	Handler(Options{BaseURL: "https://stats.example.org", Legal: Legal{Name: "Jane Doe", Email: "jane@example.org", Host: "Acme Hosting, Paris"}}).ServeHTTP(w, r)
	return w
}

func TestLegalNoticeIsOnlyServedWhenConfigured(t *testing.T) {
	if w := get("/legal"); w.Code != http.StatusNotFound {
		t.Fatalf("got %d", w.Code)
	}
	if strings.Contains(landingFor("/en", ""), "/en/legal") {
		t.Fatal("the landing page must not link to a legal notice that does not exist")
	}
}

func TestLegalNoticeShowsThePublisherInBothLanguages(t *testing.T) {
	en := legalPage("/en/legal", "").Body.String()
	for _, want := range []string{`<html lang="en"`, "Legal notice", "Jane Doe", "jane@example.org", "Acme Hosting, Paris", "Publication director", `hreflang="fr" href="https://stats.example.org/fr/legal"`} {
		if !strings.Contains(en, want) {
			t.Errorf("English notice lacks %q", want)
		}
	}
	if fr := legalPage("/legal", "fr-FR").Body.String(); !strings.Contains(fr, "Mentions légales") || !strings.Contains(fr, "Directeur de la publication") {
		t.Error("/legal must follow a French browser")
	}
	if en := legalPage("/legal", "de").Body.String(); !strings.Contains(en, "Legal notice") {
		t.Error("/legal must default to English")
	}
}

func TestLandingLinksToTheLegalNoticeWhenConfigured(t *testing.T) {
	r := httptest.NewRequest("GET", "/en", nil)
	w := httptest.NewRecorder()
	Handler(Options{BaseURL: "https://stats.example.org", Legal: Legal{Name: "Jane Doe"}}).ServeHTTP(w, r)
	if !strings.Contains(w.Body.String(), `href="/en/legal"`) {
		t.Fatal("no link to the legal notice")
	}
}

func TestLegalNoticeCanSayThePublisherIsAPrivateIndividual(t *testing.T) {
	for lang, want := range map[string]string{"fr": "identité a été communiquée à l'hébergeur", "en": "identity has been given to the hosting provider"} {
		r := httptest.NewRequest("GET", "/"+lang+"/legal", nil)
		w := httptest.NewRecorder()
		Handler(Options{BaseURL: "https://x.example", Legal: Legal{Name: "xj1.fr", Individual: true}}).ServeHTTP(w, r)
		if !strings.Contains(strings.ReplaceAll(w.Body.String(), "&#39;", "'"), want) {
			t.Errorf("%s: lacks %q", lang, want)
		}
	}
	if strings.Contains(legalPage("/en/legal", "").Body.String(), "identity has been given") {
		t.Error("the note is only for private individuals")
	}
}

func TestLandingHasAFAQWithStructuredData(t *testing.T) {
	for lang, want := range map[string][]string{"en": {"Do I need a cookie banner?", `"@type":"FAQPage"`, `"inLanguage":"en"`, "<details>"}, "fr": {"Faut-il afficher un bandeau de cookies ?", `"inLanguage":"fr"`}} {
		b := landingFor("/"+lang, "")
		for _, w := range want {
			if !strings.Contains(b, w) {
				t.Errorf("%s: lacks %q", lang, w)
			}
		}
	}
	if strings.Contains(landingFor("/en", ""), "bandeau de cookies") {
		t.Error("the English page must not carry the French FAQ")
	}
}
