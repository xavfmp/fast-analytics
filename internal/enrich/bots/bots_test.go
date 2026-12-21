package bots

import (
	"testing"

	"fastanalytics/internal/enrich/geo"
	"fastanalytics/internal/enrich/ua"
)

const normalUA = "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/120.0.0.0 Safari/537.36"

func TestRejectEmptyUA(t *testing.T) {
	if !Reject(ua.Result{}, geo.Geo{}, "") {
		t.Fatal("empty UA must be rejected")
	}
}

func TestRejectDatacenterASN(t *testing.T) {
	if !Reject(ua.Result{}, geo.Geo{ASN: 16509}, normalUA) {
		t.Fatal("AWS ASN must be rejected")
	}
	if !IsDatacenterASN(24940) || IsDatacenterASN(3215) {
		t.Fatal("asn list wrong")
	}
}

func TestRejectUADetectedBot(t *testing.T) {
	if !Reject(ua.Result{IsBot: true}, geo.Geo{}, normalUA) {
		t.Fatal("bot result must be rejected")
	}
}

func TestRejectHeadlessAndToolUAs(t *testing.T) {
	for _, s := range []string{
		"Mozilla/5.0 (X11; Linux x86_64) AppleWebKit/537.36 (KHTML, like Gecko) HeadlessChrome/120.0.0.0 Safari/537.36",
		"python-requests/2.31.0", "curl/8.4.0", "Go-http-client/1.1", "SomeCrawler/1.0", "Mozilla/5.0 (compatible; AhrefsBot/7.0)",
	} {
		if !Reject(ua.Result{}, geo.Geo{}, s) {
			t.Fatalf("%q must be rejected", s)
		}
	}
}

func TestRejectAllowsNormalVisitor(t *testing.T) {
	if Reject(ua.Result{Browser: "Chrome"}, geo.Geo{ASN: 3215, ASOrg: "Orange"}, normalUA) {
		t.Fatal("normal visitor rejected")
	}
}

func TestRejectDoesNotFlagPhoneBrandsContainingBot(t *testing.T) {
	cubot := "Mozilla/5.0 (Linux; Android 11; CUBOT_X30) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/120.0.0.0 Mobile Safari/537.36"
	if Reject(ua.Result{Browser: "Chrome"}, geo.Geo{}, cubot) {
		t.Fatal("Cubot phone flagged as bot")
	}
}

func TestIdentifyNamesKnownRobots(t *testing.T) {
	for ua_, want := range map[string]Match{
		"Mozilla/5.0 (compatible; Googlebot/2.1; +http://www.google.com/bot.html)":                                  {"Googlebot", Search},
		"Mozilla/5.0 (compatible; bingbot/2.0; +http://www.bing.com/bingbot.htm)":                                   {"Bingbot", Search},
		"Mozilla/5.0 AppleWebKit/537.36 (KHTML, like Gecko; compatible; GPTBot/1.2; +https://openai.com/gptbot)":    {"GPTBot", AI},
		"Mozilla/5.0 AppleWebKit/537.36 (KHTML, like Gecko); compatible; ChatGPT-User/1.0; +https://openai.com/bot": {"ChatGPT-User", AI},
		"meta-externalagent/1.1 (+https://developers.facebook.com/docs/sharing/webmasters/crawler)":                 {"Meta AI", AI},
		"Mozilla/5.0 (compatible; ClaudeBot/1.0; +claudebot@anthropic.com)":                                         {"ClaudeBot", AI},
		"Mozilla/5.0 (compatible; Censys-Inspect/1.1; +https://about.censys.io/)":                                   {"Censys", Scanner},
		"Mozilla/5.0 (compatible; Shodan/1.0)":                                                                      {"Shodan", Scanner},
		"Mozilla/5.0 (compatible; AhrefsBot/7.0; +http://ahrefs.com/robot/)":                                        {"AhrefsBot", SEO},
		"facebookexternalhit/1.1 (+http://www.facebook.com/externalhit_uatext.php)":                                 {"Facebook", Social},
		"Mozilla/5.0 (compatible; UptimeRobot/2.0; http://www.uptimerobot.com/)":                                    {"UptimeRobot", Monitor},
		"curl/8.4.0": {"curl", Tool},
		"Mozilla/5.0 (compatible; Yahoo! Slurp; http://help.yahoo.com/help/us/ysearch/slurp)":    {"Yahoo Slurp", Search},
		"Mozilla/5.0 (compatible; YandexBot/3.0; +http://yandex.com/bots)":                       {"YandexBot", Search},
		"Mozilla/5.0 (compatible; Baiduspider/2.0; +http://www.baidu.com/search/spider.html)":    {"Baiduspider", Search},
		"Mozilla/5.0 (compatible; DuckDuckBot-Https/1.1; https://duckduckgo.com/duckduckbot)":    {"DuckDuckBot", Search},
		"Mozilla/5.0 (compatible; PerplexityBot/1.0; +https://perplexity.ai/perplexitybot)":      {"PerplexityBot", AI},
		"Mozilla/5.0 (compatible; Bytespider; spider-feedback@bytedance.com) AppleWebKit/537.36": {"Bytespider (ByteDance)", AI},
	} {
		got, ok := Identify(ua.Result{}, geo.Geo{}, ua_)
		if !ok || got != want {
			t.Errorf("%q: got %+v (%v), want %+v", ua_, got, ok, want)
		}
	}
}

func TestIdentifyFallsBackOnMatomoDatabase(t *testing.T) {
	got, ok := Identify(ua.Result{IsBot: true, BotName: "Pingdom", BotCategory: "Site Monitor"}, geo.Geo{}, "SomethingUnknown/1.0")
	if !ok || got.Name != "Pingdom" || got.Category != Monitor {
		t.Fatalf("%+v %v", got, ok)
	}
	got, _ = Identify(ua.Result{IsBot: true}, geo.Geo{}, "Mystery/1.0")
	if got.Category != Unknown {
		t.Fatalf("%+v", got)
	}
}

func TestIdentifyDatacenterAndEmptyUA(t *testing.T) {
	got, ok := Identify(ua.Result{}, geo.Geo{ASN: 24940, ASOrg: "Hetzner Online"}, normalUA)
	if !ok || got.Category != Datacenter || got.Name != "Datacenter · Hetzner Online" {
		t.Fatalf("%+v %v", got, ok)
	}
	if got, ok := Identify(ua.Result{}, geo.Geo{}, ""); !ok || got.Category != Unknown {
		t.Fatalf("%+v %v", got, ok)
	}
	// A named robot keeps its name even when it comes from a datacenter.
	if got, _ := Identify(ua.Result{}, geo.Geo{ASN: 15169}, "Mozilla/5.0 (compatible; Googlebot/2.1)"); got.Name != "Googlebot" {
		t.Fatalf("%+v", got)
	}
}

func TestIdentifyLeavesRealBrowsersAlone(t *testing.T) {
	for _, s := range []string{
		normalUA,
		"Mozilla/5.0 (iPhone; CPU iPhone OS 17_0 like Mac OS X) AppleWebKit/605.1.15 (KHTML, like Gecko) Mobile/15E148 NAVER(inapp; search; 1000; 12.0)",
		"Mozilla/5.0 (Linux; Android 13; SM-S918B) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/120.0.0.0 Mobile Safari/537.36 DaumApps/1.0",
		"Mozilla/5.0 (iPhone; CPU iPhone OS 17_0 like Mac OS X) AppleWebKit/605.1.15 (KHTML, like Gecko) Mobile/15E148 Snapchat/12.0 Pinterest/12",
	} {
		if m, ok := Identify(ua.Result{Browser: "Chrome"}, geo.Geo{ASN: 3215}, s); ok {
			t.Errorf("%q flagged as %+v", s, m)
		}
	}
}
