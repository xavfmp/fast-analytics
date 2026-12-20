package ua

import "testing"

const (
	chromeWin = "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/120.0.0.0 Safari/537.36"
	iphone    = "Mozilla/5.0 (iPhone; CPU iPhone OS 17_2 like Mac OS X) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/17.2 Mobile/15E148 Safari/604.1"
	googlebot = "Mozilla/5.0 (compatible; Googlebot/2.1; +http://www.google.com/bot.html)"
	firefoxLx = "Mozilla/5.0 (X11; Linux x86_64; rv:121.0) Gecko/20100101 Firefox/121.0"
)

func newParser(t *testing.T) *Parser {
	t.Helper()
	p, err := New(100)
	if err != nil {
		t.Fatal(err)
	}
	return p
}

func TestParseChromeDesktop(t *testing.T) {
	r := newParser(t).Parse(chromeWin)
	if r.Browser != "Chrome" || r.BrowserVer != "120" || r.OS != "Windows" || r.DeviceType != "desktop" || r.IsBot {
		t.Fatalf("%+v", r)
	}
}

func TestParseIPhoneSafari(t *testing.T) {
	r := newParser(t).Parse(iphone)
	if r.Browser != "Safari" || r.OS != "iOS" || r.DeviceType != "mobile" || r.IsBot {
		t.Fatalf("%+v", r)
	}
}

func TestParseFirefoxLinuxIsDesktop(t *testing.T) {
	r := newParser(t).Parse(firefoxLx)
	if r.Browser != "Firefox" || r.DeviceType != "desktop" {
		t.Fatalf("%+v", r)
	}
}

func TestParseCachesResult(t *testing.T) {
	p := newParser(t)
	a := p.Parse(chromeWin)
	b := p.Parse(chromeWin)
	if a != b || p.cache.Len() != 1 {
		t.Fatalf("cache len %d", p.cache.Len())
	}
}

func TestParseGooglebotIsBot(t *testing.T) {
	if !newParser(t).Parse(googlebot).IsBot {
		t.Fatal("expected bot")
	}
}

func TestParseGarbageDoesNotPanic(t *testing.T) {
	p := newParser(t)
	for _, s := range []string{"", "x", "\x00\xff", string(make([]byte, 5000))} {
		_ = p.Parse(s)
	}
}
