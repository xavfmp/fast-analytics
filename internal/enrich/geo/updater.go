package geo

import (
	"compress/gzip"
	"context"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/url"
	"os"
	"path"
	"path/filepath"
	"strings"
	"time"

	"github.com/oschwald/maxminddb-golang"
)

// Updater keeps the DB-IP files in Dir up to date. URLs returns the download
// URLs (gzip-compressed .mmdb) for the month containing `now`.
type Updater struct {
	Dir    string
	Client *http.Client
	URLs   func(now time.Time) []string
	Reader *Reader // reloaded after a successful download; may be nil
}

// DBIPURLs is the default URL builder for the free DB-IP Lite databases.
func DBIPURLs(now time.Time) []string {
	m := now.UTC().Format("2006-01")
	return []string{
		"https://download.db-ip.com/free/dbip-city-lite-" + m + ".mmdb.gz",
		"https://download.db-ip.com/free/dbip-asn-lite-" + m + ".mmdb.gz",
	}
}

// Update downloads every file that is not already present. A failed download
// leaves existing files untouched; all errors are joined.
func (u *Updater) Update(ctx context.Context, now time.Time) error {
	if err := os.MkdirAll(u.Dir, 0o755); err != nil {
		return err
	}
	var errs []error
	changed := false
	for _, raw := range u.URLs(now) {
		name := strings.TrimSuffix(path.Base(mustPath(raw)), ".gz")
		dest := filepath.Join(u.Dir, name)
		if _, err := os.Stat(dest); err == nil {
			continue
		}
		if err := u.fetch(ctx, raw, dest); err != nil {
			errs = append(errs, fmt.Errorf("%s: %w", raw, err))
			continue
		}
		changed = true
		u.removeOlder(name)
	}
	if changed && u.Reader != nil {
		u.Reader.Reload()
	}
	return errors.Join(errs...)
}

func mustPath(raw string) string {
	p, err := url.Parse(raw)
	if err != nil {
		return raw
	}
	return p.Path
}

func (u *Updater) fetch(ctx context.Context, raw, dest string) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, raw, nil)
	if err != nil {
		return err
	}
	c := u.Client
	if c == nil {
		c = &http.Client{Timeout: 5 * time.Minute}
	}
	resp, err := c.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("http %d", resp.StatusCode)
	}
	tmp, err := os.CreateTemp(u.Dir, filepath.Base(dest)+".tmp*")
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name())
	zr, err := gzip.NewReader(resp.Body)
	if err != nil {
		tmp.Close()
		return err
	}
	if _, err := io.Copy(tmp, zr); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	db, err := maxminddb.Open(tmp.Name()) // validate before publishing
	if err != nil {
		return fmt.Errorf("invalid database: %w", err)
	}
	db.Close()
	return os.Rename(tmp.Name(), dest)
}

// removeOlder deletes older monthly files of the same family as `keep`.
func (u *Updater) removeOlder(keep string) {
	family := keep
	if i := strings.LastIndex(keep, "-lite-"); i >= 0 {
		family = keep[:i+len("-lite-")]
	}
	m, _ := filepath.Glob(filepath.Join(u.Dir, family+"*.mmdb"))
	for _, f := range m {
		if filepath.Base(f) < keep {
			os.Remove(f)
		}
	}
}

// Run updates immediately, then once a day (a no-op until the month changes).
func (u *Updater) Run(ctx context.Context) {
	t := time.NewTicker(24 * time.Hour)
	defer t.Stop()
	for {
		if err := u.Update(ctx, time.Now()); err != nil {
			log.Printf("geo update: %v", err)
		}
		select {
		case <-ctx.Done():
			return
		case <-t.C:
		}
	}
}
