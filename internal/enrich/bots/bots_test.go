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
