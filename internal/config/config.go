// Package config loads runtime configuration from environment variables.
package config

import (
	"fmt"
	"net/netip"
	"regexp"
	"strconv"
	"strings"
)

// SMTP holds the outgoing mail settings; an empty Host disables e-mail.
type SMTP struct {
	Host     string
	Port     int
	User     string
	Password string
	From     string
}

type Config struct {
	SMTP            SMTP
	Listen          string
	BaseURL         string
	DataDir         string
	ClickHouseDSN   string
	TrustedProxies  []netip.Prefix
	Registration    string // invite | open | closed
	MaxSites        int    // per-account site limit, 0 = unlimited
	LegalName       string // FA_LEGAL_NAME: publisher of the instance; empty = no legal notice page
	LegalPublisher  string // FA_LEGAL_PUBLISHER: publication director (default: the publisher)
	LegalAddress    string // FA_LEGAL_ADDRESS
	LegalEmail      string // FA_LEGAL_EMAIL
	LegalIndividual bool   // FA_LEGAL_INDIVIDUAL: private person, identity given to the host only
	LegalHost       string // FA_LEGAL_HOST: hosting provider
	Landing         bool   // serve the public landing page at / (FA_LANDING, default true)
	DemoURL         string // optional public demo link shown on the landing page
	SelfSite        string // optional host name of a site of this instance that tracks the landing page
	RetentionMonths int
	GeoAutoUpdate   bool
}

var selfSiteRe = regexp.MustCompile(`^[A-Za-z0-9]([A-Za-z0-9.-]*[A-Za-z0-9])?$`)

func Load(getenv func(string) string) (Config, error) {
	def := func(k, d string) string {
		if v := strings.TrimSpace(getenv(k)); v != "" {
			return v
		}
		return d
	}
	c := Config{
		Listen:          def("FA_LISTEN", ":8080"),
		BaseURL:         def("FA_BASE_URL", "http://localhost:8080"),
		DataDir:         def("FA_DATA_DIR", "./data"),
		ClickHouseDSN:   strings.TrimSpace(getenv("FA_CLICKHOUSE_DSN")),
		Registration:    def("FA_REGISTRATION", "invite"),
		Landing:         true,
		RetentionMonths: 12,
		GeoAutoUpdate:   true,
	}
	if c.ClickHouseDSN == "" {
		return c, fmt.Errorf("FA_CLICKHOUSE_DSN is required")
	}
	switch c.Registration {
	case "invite", "open", "closed":
	default:
		return c, fmt.Errorf("FA_REGISTRATION must be invite, open or closed, got %q", c.Registration)
	}
	if v := strings.TrimSpace(getenv("FA_RETENTION_MONTHS")); v != "" {
		n, err := strconv.Atoi(v)
		if err != nil || n < 1 {
			return c, fmt.Errorf("FA_RETENTION_MONTHS must be a positive integer, got %q", v)
		}
		c.RetentionMonths = n
	}
	if v := strings.TrimSpace(getenv("FA_MAX_SITES")); v != "" {
		n, err := strconv.Atoi(v)
		if err != nil || n < 0 {
			return c, fmt.Errorf("FA_MAX_SITES must be a non-negative integer, got %q", v)
		}
		c.MaxSites = n
	}
	if v := strings.TrimSpace(getenv("FA_DEMO_URL")); v != "" {
		if !strings.HasPrefix(v, "https://") && !strings.HasPrefix(v, "http://") {
			return c, fmt.Errorf("FA_DEMO_URL must start with http:// or https://, got %q", v)
		}
		c.DemoURL = v
	}
	if v := strings.TrimSpace(getenv("FA_SELF_SITE")); v != "" {
		if !selfSiteRe.MatchString(v) {
			return c, fmt.Errorf("FA_SELF_SITE must be a bare host name such as example.com, got %q", v)
		}
		c.SelfSite = v
	}
	c.LegalName = strings.TrimSpace(getenv("FA_LEGAL_NAME"))
	c.LegalPublisher = strings.TrimSpace(getenv("FA_LEGAL_PUBLISHER"))
	c.LegalAddress = strings.TrimSpace(getenv("FA_LEGAL_ADDRESS"))
	c.LegalEmail = strings.TrimSpace(getenv("FA_LEGAL_EMAIL"))
	c.LegalHost = strings.TrimSpace(getenv("FA_LEGAL_HOST"))
	if v := strings.TrimSpace(getenv("FA_LEGAL_INDIVIDUAL")); v != "" {
		b, err := strconv.ParseBool(v)
		if err != nil {
			return c, fmt.Errorf("FA_LEGAL_INDIVIDUAL: %w", err)
		}
		c.LegalIndividual = b
	}
	if v := strings.TrimSpace(getenv("FA_LANDING")); v != "" {
		b, err := strconv.ParseBool(v)
		if err != nil {
			return c, fmt.Errorf("FA_LANDING: %w", err)
		}
		c.Landing = b
	}
	if v := strings.TrimSpace(getenv("FA_GEO_AUTO_UPDATE")); v != "" {
		b, err := strconv.ParseBool(v)
		if err != nil {
			return c, fmt.Errorf("FA_GEO_AUTO_UPDATE: %w", err)
		}
		c.GeoAutoUpdate = b
	}
	c.SMTP = SMTP{Host: strings.TrimSpace(getenv("FA_SMTP_HOST")), Port: 587, User: strings.TrimSpace(getenv("FA_SMTP_USER")),
		Password: getenv("FA_SMTP_PASSWORD"), From: strings.TrimSpace(getenv("FA_SMTP_FROM"))}
	if v := strings.TrimSpace(getenv("FA_SMTP_PORT")); v != "" {
		n, err := strconv.Atoi(v)
		if err != nil || n < 1 || n > 65535 {
			return c, fmt.Errorf("FA_SMTP_PORT must be a port number, got %q", v)
		}
		c.SMTP.Port = n
	}
	if c.SMTP.Host != "" && c.SMTP.From == "" {
		return c, fmt.Errorf("FA_SMTP_FROM is required when FA_SMTP_HOST is set")
	}
	for _, part := range strings.Split(getenv("FA_TRUSTED_PROXIES"), ",") {
		part = strings.TrimSpace(part)
		if part == "" {
			continue
		}
		if p, err := netip.ParsePrefix(part); err == nil {
			c.TrustedProxies = append(c.TrustedProxies, p)
			continue
		}
		a, err := netip.ParseAddr(part)
		if err != nil {
			return c, fmt.Errorf("FA_TRUSTED_PROXIES: invalid entry %q", part)
		}
		c.TrustedProxies = append(c.TrustedProxies, netip.PrefixFrom(a, a.BitLen()))
	}
	return c, nil
}

// DataDir returns the data directory without requiring the rest of the
// configuration (used by offline CLI commands).
func DataDir(getenv func(string) string) string {
	if v := strings.TrimSpace(getenv("FA_DATA_DIR")); v != "" {
		return v
	}
	return "./data"
}
