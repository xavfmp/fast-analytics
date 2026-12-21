// Package ua parses User-Agent strings into browser, OS and device type using
// the Matomo Device Detector regex database (embedded, loaded at startup).
package ua

import (
	"embed"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	lru "github.com/hashicorp/golang-lru/v2"

	dd "github.com/gamebtc/devicedetector"
)

//go:embed regexes
var regexFS embed.FS

type Result struct {
	Browser    string
	BrowserVer string // major version only
	OS         string
	OSVer      string // major version only
	DeviceType string // desktop | mobile | tablet | tv | other
	IsBot      bool
	// BotName and BotCategory come from the Matomo bot database when the
	// client is a known robot (empty for unknown ones).
	BotName     string
	BotCategory string
}

type Parser struct {
	det   *dd.DeviceDetector
	cache *lru.Cache[string, Result]
}

// New builds a parser with an LRU cache of cacheSize raw user-agent strings.
func New(cacheSize int) (*Parser, error) {
	dir, err := os.MkdirTemp("", "fa-regexes-")
	if err != nil {
		return nil, err
	}
	defer os.RemoveAll(dir) // the library reads every file during construction
	err = fs.WalkDir(regexFS, "regexes", func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		dest := filepath.Join(dir, strings.TrimPrefix(p, "regexes"))
		if d.IsDir() {
			return os.MkdirAll(dest, 0o755)
		}
		b, err := regexFS.ReadFile(p)
		if err != nil {
			return err
		}
		return os.WriteFile(dest, b, 0o644)
	})
	if err != nil {
		return nil, err
	}
	det, err := dd.NewDeviceDetector(dir)
	if err != nil {
		return nil, err
	}
	if cacheSize < 1 {
		cacheSize = 1
	}
	c, _ := lru.New[string, Result](cacheSize)
	return &Parser{det: det, cache: c}, nil
}

func major(v string) string {
	if i := strings.IndexAny(v, "._"); i >= 0 {
		v = v[:i]
	}
	return v
}

func normalizeBrowser(n string) string {
	n = strings.TrimPrefix(n, "Mobile ")
	n = strings.TrimSuffix(n, " Mobile")
	return n
}

var desktopOS = map[string]bool{"Windows": true, "Mac": true, "GNU/Linux": true, "Ubuntu": true, "Fedora": true,
	"Debian": true, "Arch Linux": true, "Chrome OS": true, "FreeBSD": true, "Linux": true, "Mint": true}

func normalizeDevice(t, os string) string {
	switch t {
	case "smartphone", "feature phone", "phablet":
		return "mobile"
	case "tablet":
		return "tablet"
	case "desktop":
		return "desktop"
	case "tv", "smart display":
		return "tv"
	case "":
		if desktopOS[os] {
			return "desktop"
		}
	}
	return "other"
}

// Parse never panics; unparseable input yields a mostly empty Result.
func (p *Parser) Parse(userAgent string) (res Result) {
	if r, ok := p.cache.Get(userAgent); ok {
		return r
	}
	defer func() {
		if recover() != nil {
			res = Result{}
		}
		p.cache.Add(userAgent, res)
	}()
	info := p.det.Parse(userAgent)
	if info == nil {
		return Result{}
	}
	if info.IsBot() {
		r := Result{IsBot: true}
		if b := info.GetBot(); b != nil {
			r.BotName, r.BotCategory = b.Name, b.Category
		}
		return r
	}
	if c := info.GetClient(); c != nil {
		res.Browser = normalizeBrowser(c.Name)
		res.BrowserVer = major(c.Version)
	}
	if o := info.GetOs(); o != nil {
		res.OS = o.Name
		res.OSVer = major(o.Version)
	}
	res.DeviceType = normalizeDevice(info.Type, res.OS)
	return res
}
