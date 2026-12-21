package collect

import (
	"context"
	"net/http"
	"net/http/httptest"
	"net/netip"
	"reflect"
	"strings"
	"sync"
	"testing"
	"time"

	"fastanalytics/internal/enrich/geo"
	"fastanalytics/internal/enrich/ua"
	"fastanalytics/internal/store/hits"
)

type fakeSink struct {
	mu sync.Mutex
	hs []hits.Hit
}

func (f *fakeSink) Add(h hits.Hit) bool {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.hs = append(f.hs, h)
	return true
}
func (f *fakeSink) all() []hits.Hit {
	f.mu.Lock()
	defer f.mu.Unlock()
	return append([]hits.Hit(nil), f.hs...)
}

type fakeBotSink struct {
	mu sync.Mutex
	bs []hits.BotHit
}

func (f *fakeBotSink) Add(b hits.BotHit) bool {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.bs = append(f.bs, b)
	return true
}

type fakeSites map[string]int64

func (f fakeSites) DomainIndex(context.Context) (map[string]int64, error) { return f, nil }

type fakeSalts struct{}

func (fakeSalts) SaltFor(context.Context, time.Time) ([]byte, error) {
	return []byte("0123456789abcdef"), nil
}

type fakeGeo struct{}

func (fakeGeo) Lookup(netip.Addr) geo.Geo {
	return geo.Geo{Country: "FR", Region: "IDF", City: "Paris", Lat: 48.86, Lon: 2.35, ASN: 3215, ASOrg: "Orange"}
}

type fakeUA struct{}

func (fakeUA) Parse(string) ua.Result {
	return ua.Result{Browser: "Chrome", BrowserVer: "120", OS: "Windows", OSVer: "10", DeviceType: "desktop"}
}

const chromeUA = "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/120.0.0.0 Safari/537.36"

func setup(t *testing.T, mod func(*Deps)) (*Handler, *fakeSink) {
	t.Helper()
	sink := &fakeSink{}
	d := Deps{
		Sites: fakeSites{"a.com": 7}, Salts: fakeSalts{}, Geo: fakeGeo{}, UA: fakeUA{}, Sink: sink,
		Script: []byte("/*js*/"), Now: func() time.Time { return time.Date(2026, 12, 20, 10, 0, 0, 0, time.UTC) },
	}
	if mod != nil {
		mod(&d)
	}
	h := NewHandler(d)
	if err := h.RefreshSites(context.Background()); err != nil {
		t.Fatal(err)
	}
	return h, sink
}

func post(h http.Handler, body, uaStr string) *httptest.ResponseRecorder {
	r := httptest.NewRequest("POST", "/api/e", strings.NewReader(body))
	r.RemoteAddr = "203.0.113.9:5555"
	r.Header.Set("User-Agent", uaStr)
	r.Header.Set("Content-Type", "text/plain")
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)
	return w
}

const goodBody = `{"d":"a.com","u":"https://a.com/blog?utm_source=nl&secret=1#x","r":"https://www.google.com/search?q=z","w":1300}`

func TestHandlerAcceptsKnownSite(t *testing.T) {
	h, sink := setup(t, nil)
	w := post(h, goodBody, chromeUA)
	if w.Code != 202 || w.Body.Len() != 0 {
		t.Fatalf("%d %q", w.Code, w.Body.String())
	}
	hs := sink.all()
	if len(hs) != 1 {
		t.Fatalf("%d hits", len(hs))
	}
	g := hs[0]
	if g.SiteID != 7 || g.Path != "/blog" || g.UTMSource != "nl" || g.ReferrerHost != "google.com" || g.ReferrerPath != "/search" ||
		g.Country != "FR" || g.City != "Paris" || g.Lat != 48.86 || g.Lon != 2.35 || g.ASN != 3215 || g.Browser != "Chrome" || g.ScreenClass != "xl" ||
		g.Kind != "pageview" || g.Visitor == 0 || g.TS.IsZero() {
		t.Fatalf("%+v", g)
	}
	// No field of the stored hit may contain the visitor's IP address.
	v := reflect.ValueOf(g)
	for i := 0; i < v.NumField(); i++ {
		if v.Field(i).Kind() == reflect.String && strings.Contains(v.Field(i).String(), "203.0.113.9") {
			t.Fatalf("IP leaked in field %s", v.Type().Field(i).Name)
		}
	}
}

func TestHandlerAcceptsWwwDomain(t *testing.T) {
	h, sink := setup(t, nil)
	post(h, `{"d":"WWW.A.com","u":"https://www.a.com/","w":400}`, chromeUA)
	if hs := sink.all(); len(hs) != 1 || hs[0].ScreenClass != "xs" {
		t.Fatalf("%+v", hs)
	}
}

func TestHandlerUnknownDomainReturns202NoWrite(t *testing.T) {
	h, sink := setup(t, nil)
	w := post(h, `{"d":"evil.com","u":"https://evil.com/"}`, chromeUA)
	if w.Code != 202 || len(sink.all()) != 0 {
		t.Fatalf("%d, %d hits", w.Code, len(sink.all()))
	}
}

func TestHandlerURLOfOtherHostIsDropped(t *testing.T) {
	h, sink := setup(t, nil)
	w := post(h, `{"d":"a.com","u":"https://evil.com/x"}`, chromeUA)
	if w.Code != 202 || len(sink.all()) != 0 {
		t.Fatalf("%d, %d hits", w.Code, len(sink.all()))
	}
}

func TestHandlerMalformedAndOversizedBody202NoWrite(t *testing.T) {
	h, sink := setup(t, nil)
	for _, body := range []string{"", "not json", `{"d":`, `[1,2]`, `{"d":"a.com","u":"https://a.com/` + strings.Repeat("x", 10000) + `"}`} {
		if w := post(h, body, chromeUA); w.Code != 202 {
			t.Fatalf("body %.20q: %d", body, w.Code)
		}
	}
	if n := len(sink.all()); n != 0 {
		t.Fatalf("%d hits written", n)
	}
}

func TestHandlerRejectsBot(t *testing.T) {
	h, sink := setup(t, nil)
	post(h, goodBody, "Mozilla/5.0 (compatible; Googlebot/2.1; +http://www.google.com/bot.html)")
	post(h, goodBody, "")
	if n := len(sink.all()); n != 0 {
		t.Fatalf("%d hits", n)
	}
}

func TestHandlerIgnoresInternalReferrer(t *testing.T) {
	h, sink := setup(t, nil)
	post(h, `{"d":"a.com","u":"https://a.com/b","r":"https://a.com/a"}`, chromeUA)
	if hs := sink.all(); len(hs) != 1 || hs[0].ReferrerHost != "" {
		t.Fatalf("%+v", hs)
	}
}

func TestHandlerRateLimitedPerIP(t *testing.T) {
	h, sink := setup(t, func(d *Deps) { d.IPLimiter = NewLimiter(0.001, 1) })
	post(h, goodBody, chromeUA)
	post(h, goodBody, chromeUA)
	if n := len(sink.all()); n != 1 {
		t.Fatalf("%d hits", n)
	}
}

func TestHandlerPixelGif(t *testing.T) {
	h, sink := setup(t, nil)
	r := httptest.NewRequest("GET", "/px.gif?d=a.com&u=https%3A%2F%2Fa.com%2Fp", nil)
	r.RemoteAddr = "203.0.113.9:1"
	r.Header.Set("User-Agent", chromeUA)
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)
	if w.Code != 200 || w.Header().Get("Content-Type") != "image/gif" || !strings.HasPrefix(w.Body.String(), "GIF89a") {
		t.Fatalf("%d %s", w.Code, w.Header().Get("Content-Type"))
	}
	if hs := sink.all(); len(hs) != 1 || hs[0].Path != "/p" {
		t.Fatalf("%+v", hs)
	}
}

func TestScriptServedWithLongCache(t *testing.T) {
	h, _ := setup(t, nil)
	w := httptest.NewRecorder()
	h.ServeHTTP(w, httptest.NewRequest("GET", "/a.js", nil))
	if w.Code != 200 || !strings.Contains(w.Header().Get("Content-Type"), "javascript") ||
		!strings.Contains(w.Header().Get("Cache-Control"), "max-age=") || w.Body.String() != "/*js*/" {
		t.Fatalf("%d %v %q", w.Code, w.Header(), w.Body.String())
	}
}

func TestHandlerCORSPreflight(t *testing.T) {
	h, _ := setup(t, nil)
	r := httptest.NewRequest("OPTIONS", "/api/e", nil)
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)
	if w.Code != 204 || w.Header().Get("Access-Control-Allow-Origin") != "*" {
		t.Fatalf("%d %v", w.Code, w.Header())
	}
}

func TestHandlerRecordsBotApartFromHits(t *testing.T) {
	bs := &fakeBotSink{}
	h, sink := setup(t, func(d *Deps) { d.BotSink = bs })
	post(h, goodBody, "Mozilla/5.0 (compatible; GPTBot/1.2; +https://openai.com/gptbot)")
	post(h, goodBody, chromeUA)
	if len(sink.all()) != 1 {
		t.Fatalf("%d visitor hits, want only the browser", len(sink.all()))
	}
	if len(bs.bs) != 1 {
		t.Fatalf("%d bot hits", len(bs.bs))
	}
	b := bs.bs[0]
	if b.SiteID != 7 || b.Bot != "GPTBot" || b.Category != "ai" || b.Path != "/blog" || b.Country != "FR" || b.ASOrg != "Orange" {
		t.Fatalf("%+v", b)
	}
	v := reflect.ValueOf(b)
	for i := 0; i < v.NumField(); i++ {
		if v.Field(i).Kind() == reflect.String && strings.Contains(v.Field(i).String(), "203.0.113.9") {
			t.Fatalf("IP leaked in field %s", v.Type().Field(i).Name)
		}
	}
}
