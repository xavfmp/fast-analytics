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

func TestParseCurrentDevices(t *testing.T) {
	p := newParser(t)
	for ua, want := range map[string]struct{ browser, os, device string }{
		"Mozilla/5.0 (Linux; Android 14; SM-X710) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/131.0.0.0 Safari/537.36":                {"Chrome", "Android", "tablet"},
		"Mozilla/5.0 (Linux; Android 15; Pixel 9 Pro XL) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/131.0.0.0 Mobile Safari/537.36":  {"Chrome", "Android", "mobile"},
		"Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/131.0.0.0 Safari/537.36 Edg/131.0.0.0": {"Microsoft Edge", "Windows", "desktop"},
	} {
		if r := p.Parse(ua); r.Browser != want.browser || r.OS != want.os || r.DeviceType != want.device {
			t.Errorf("%q: %+v", ua, r)
		}
	}
}

func TestParseNamesRecentBots(t *testing.T) {
	p := newParser(t)
	for ua, name := range map[string]string{
		"Mozilla/5.0 AppleWebKit/537.36 (KHTML, like Gecko; compatible; GPTBot/1.2; +https://openai.com/gptbot)": "GPTBot",
		"meta-externalagent/1.1 (+https://developers.facebook.com/docs/sharing/webmasters/crawler)":              "Meta-ExternalAgent",
	} {
		if r := p.Parse(ua); !r.IsBot || r.BotName != name {
			t.Errorf("%q: %+v", ua, r)
		}
	}
}
