package config

import (
	"net/netip"
	"testing"
)

func env(m map[string]string) func(string) string {
	return func(k string) string { return m[k] }
}

func TestLoadDefaults(t *testing.T) {
	c, err := Load(env(map[string]string{"FA_CLICKHOUSE_DSN": "clickhouse://x"}))
	if err != nil {
		t.Fatal(err)
	}
	if c.Listen != ":8080" || c.Registration != "invite" || c.RetentionMonths != 12 || !c.GeoAutoUpdate {
		t.Fatalf("bad defaults: %+v", c)
	}
}

func TestLoadRejectsBadRegistration(t *testing.T) {
	_, err := Load(env(map[string]string{"FA_CLICKHOUSE_DSN": "x", "FA_REGISTRATION": "foo"}))
	if err == nil {
		t.Fatal("expected error")
	}
}

func TestLoadParsesTrustedProxies(t *testing.T) {
	c, err := Load(env(map[string]string{"FA_CLICKHOUSE_DSN": "x", "FA_TRUSTED_PROXIES": "10.0.0.0/8,192.168.1.1"}))
	if err != nil {
		t.Fatal(err)
	}
	if len(c.TrustedProxies) != 2 {
		t.Fatalf("got %d", len(c.TrustedProxies))
	}
	if c.TrustedProxies[1] != netip.MustParsePrefix("192.168.1.1/32") {
		t.Fatalf("got %v", c.TrustedProxies[1])
	}
}

func TestLoadRequiresClickHouseDSN(t *testing.T) {
	if _, err := Load(env(nil)); err == nil {
		t.Fatal("expected error")
	}
}

func TestSMTPDisabledByDefault(t *testing.T) {
	c, err := Load(env(map[string]string{"FA_CLICKHOUSE_DSN": "x"}))
	if err != nil || c.SMTP.Host != "" {
		t.Fatalf("%+v %v", c.SMTP, err)
	}
}

func TestSMTPConfig(t *testing.T) {
	base := map[string]string{"FA_CLICKHOUSE_DSN": "x", "FA_SMTP_HOST": "smtp.example.org", "FA_SMTP_FROM": "a@example.org", "FA_SMTP_USER": "u", "FA_SMTP_PASSWORD": "p"}
	c, err := Load(env(base))
	if err != nil || c.SMTP.Port != 587 || c.SMTP.User != "u" || c.SMTP.Password != "p" || c.SMTP.From != "a@example.org" {
		t.Fatalf("%+v %v", c.SMTP, err)
	}
	noFrom := map[string]string{"FA_CLICKHOUSE_DSN": "x", "FA_SMTP_HOST": "smtp.example.org"}
	if _, err := Load(env(noFrom)); err == nil {
		t.Fatal("FA_SMTP_FROM must be required with a host")
	}
	base["FA_SMTP_PORT"] = "abc"
	if _, err := Load(env(base)); err == nil {
		t.Fatal("invalid port must fail")
	}
}

func TestLoadMaxSites(t *testing.T) {
	for in, want := range map[string]int{"": 0, "5": 5, "0": 0} {
		c, err := Load(env(map[string]string{"FA_CLICKHOUSE_DSN": "x", "FA_MAX_SITES": in}))
		if err != nil || c.MaxSites != want {
			t.Fatalf("%q: %v %d", in, err, c.MaxSites)
		}
	}
	for _, bad := range []string{"x", "-1", "2.5"} {
		if _, err := Load(env(map[string]string{"FA_CLICKHOUSE_DSN": "x", "FA_MAX_SITES": bad})); err == nil {
			t.Fatalf("%q accepted", bad)
		}
	}
}

func TestLoadDemoURL(t *testing.T) {
	c, err := Load(env(map[string]string{"FA_CLICKHOUSE_DSN": "x", "FA_DEMO_URL": " https://s.example.org/#/public/abc "}))
	if err != nil || c.DemoURL != "https://s.example.org/#/public/abc" {
		t.Fatalf("%v %q", err, c.DemoURL)
	}
	if c, err := Load(env(map[string]string{"FA_CLICKHOUSE_DSN": "x"})); err != nil || c.DemoURL != "" {
		t.Fatalf("default: %v %q", err, c.DemoURL)
	}
	for _, bad := range []string{"javascript:alert(1)", "demo.example.org", "/relative"} {
		if _, err := Load(env(map[string]string{"FA_CLICKHOUSE_DSN": "x", "FA_DEMO_URL": bad})); err == nil {
			t.Fatalf("%q accepted", bad)
		}
	}
}

func TestLoadSelfSite(t *testing.T) {
	c, err := Load(env(map[string]string{"FA_CLICKHOUSE_DSN": "x", "FA_SELF_SITE": " stats.example.org "}))
	if err != nil || c.SelfSite != "stats.example.org" {
		t.Fatalf("%v %q", err, c.SelfSite)
	}
	if c, err := Load(env(map[string]string{"FA_CLICKHOUSE_DSN": "x"})); err != nil || c.SelfSite != "" {
		t.Fatalf("default: %v %q", err, c.SelfSite)
	}
	for _, bad := range []string{"https://stats.example.org", "stats.example.org/x", "a b"} {
		if _, err := Load(env(map[string]string{"FA_CLICKHOUSE_DSN": "x", "FA_SELF_SITE": bad})); err == nil {
			t.Fatalf("%q should be rejected", bad)
		}
	}
}

func TestLandingIsOnByDefaultAndCanBeTurnedOff(t *testing.T) {
	base := map[string]string{"FA_CLICKHOUSE_DSN": "x"}
	if c, err := Load(env(base)); err != nil || !c.Landing {
		t.Fatalf("default: %v %+v", err, c)
	}
	base["FA_LANDING"] = "false"
	if c, err := Load(env(base)); err != nil || c.Landing {
		t.Fatalf("off: %v %+v", err, c)
	}
	base["FA_LANDING"] = "maybe"
	if _, err := Load(env(base)); err == nil {
		t.Fatal("expected an error")
	}
}

func TestLoadReadsTheLegalNotice(t *testing.T) {
	c, err := Load(env(map[string]string{"FA_CLICKHOUSE_DSN": "x", "FA_LEGAL_NAME": " Jane Doe ", "FA_LEGAL_EMAIL": "j@example.org", "FA_LEGAL_HOST": "Acme"}))
	if err != nil || c.LegalName != "Jane Doe" || c.LegalEmail != "j@example.org" || c.LegalHost != "Acme" || c.LegalPublisher != "" {
		t.Fatalf("%v %+v", err, c)
	}
}
