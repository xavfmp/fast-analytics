// Package collect implements the hit collection pipeline.
package collect

import (
	"errors"
	"net/url"
	"strings"
	"unicode/utf8"
)

const (
	maxPath = 512
	maxUTM  = 200
)

type UTM struct{ Source, Medium, Campaign string }

func truncate(s string, n int) string {
	if len(s) <= n {
		return s
	}
	s = s[:n]
	for len(s) > 0 && !utf8.ValidString(s) {
		s = s[:len(s)-1]
	}
	return s
}

func bareHost(u *url.URL) string {
	return strings.TrimPrefix(strings.ToLower(u.Hostname()), "www.")
}

// CleanURL returns the page path (no query, no fragment) and the utm_*
// parameters. It fails if the URL is not http(s) or belongs to another host.
func CleanURL(raw, siteDomain string) (string, UTM, error) {
	u, err := url.Parse(strings.TrimSpace(raw))
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Hostname() == "" {
		return "", UTM{}, errors.New("invalid url")
	}
	if bareHost(u) != strings.TrimPrefix(strings.ToLower(siteDomain), "www.") {
		return "", UTM{}, errors.New("url host does not match site")
	}
	p := u.Path
	if p == "" {
		p = "/"
	}
	q := u.Query()
	utm := UTM{
		Source:   truncate(q.Get("utm_source"), maxUTM),
		Medium:   truncate(q.Get("utm_medium"), maxUTM),
		Campaign: truncate(q.Get("utm_campaign"), maxUTM),
	}
	return truncate(p, maxPath), utm, nil
}

// CleanReferrer reduces a referrer to host + path. Internal, invalid or
// non-http(s) referrers yield empty strings.
func CleanReferrer(raw, siteDomain string) (host, path string) {
	u, err := url.Parse(strings.TrimSpace(raw))
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Hostname() == "" {
		return "", ""
	}
	host = bareHost(u)
	if host == strings.TrimPrefix(strings.ToLower(siteDomain), "www.") {
		return "", ""
	}
	return host, truncate(u.Path, maxPath)
}
