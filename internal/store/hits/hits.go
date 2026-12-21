// Package hits stores raw hits and hourly rollups in ClickHouse.
package hits

import (
	"context"
	"fmt"
	"io/fs"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/ClickHouse/clickhouse-go/v2"
	"github.com/ClickHouse/clickhouse-go/v2/lib/driver"

	"fastanalytics/migrations"
)

type Hit struct {
	SiteID       uint32
	TS           time.Time
	Visitor      uint64
	Kind         string
	Path         string
	ReferrerHost string
	ReferrerPath string
	UTMSource    string
	UTMMedium    string
	UTMCampaign  string
	Country      string
	Region       string
	City         string
	Lat, Lon     float32 // city-level coordinates (about 1 km), 0 when unknown
	ASN          uint32
	ASOrg        string
	Browser      string
	BrowserVer   string
	OS           string
	OSVer        string
	DeviceType   string
	ScreenClass  string
	EventName    string
	Props        string
}

type Store struct {
	conn      driver.Conn
	retention int
}

func Open(dsn string, retentionMonths int) (*Store, error) {
	opts, err := clickhouse.ParseDSN(dsn)
	if err != nil {
		return nil, fmt.Errorf("clickhouse dsn: %w", err)
	}
	opts.DialTimeout = 5 * time.Second
	conn, err := clickhouse.Open(opts)
	if err != nil {
		return nil, err
	}
	return &Store{conn: conn, retention: retentionMonths}, nil
}

func (s *Store) Close() error { return s.conn.Close() }

func (s *Store) Ping(ctx context.Context) error { return s.conn.Ping(ctx) }

// Migrate applies the embedded DDL files in order, once each.
func (s *Store) Migrate(ctx context.Context) error {
	if err := s.conn.Exec(ctx, `CREATE TABLE IF NOT EXISTS schema_migrations (version String) ENGINE = MergeTree ORDER BY version`); err != nil {
		return err
	}
	applied := map[string]bool{}
	rows, err := s.conn.Query(ctx, `SELECT version FROM schema_migrations`)
	if err != nil {
		return err
	}
	for rows.Next() {
		var v string
		if err := rows.Scan(&v); err != nil {
			rows.Close()
			return err
		}
		applied[v] = true
	}
	rows.Close()

	entries, err := fs.ReadDir(migrations.ClickHouse, "clickhouse")
	if err != nil {
		return err
	}
	names := make([]string, 0, len(entries))
	for _, e := range entries {
		names = append(names, e.Name())
	}
	sort.Strings(names)
	for _, name := range names {
		if applied[name] {
			continue
		}
		b, err := fs.ReadFile(migrations.ClickHouse, "clickhouse/"+name)
		if err != nil {
			return err
		}
		sql := strings.ReplaceAll(string(b), "{{retention_months}}", strconv.Itoa(s.retention))
		for _, stmt := range strings.Split(sql, ";") {
			if strings.TrimSpace(stmt) == "" {
				continue
			}
			if err := s.conn.Exec(ctx, stmt); err != nil {
				return fmt.Errorf("migration %s: %w", name, err)
			}
		}
		if err := s.conn.Exec(ctx, `INSERT INTO schema_migrations (version) VALUES (?)`, name); err != nil {
			return err
		}
	}
	return s.applyRetention(ctx)
}

// applyRetention makes the TTL of the raw tables follow FA_RETENTION_MONTHS on
// every start: the migrations only set it when a table is first created.
func (s *Store) applyRetention(ctx context.Context) error {
	if s.retention < 1 {
		return nil
	}
	for _, table := range []string{"hits", "bot_hits"} {
		var ddl string
		if err := s.conn.QueryRow(ctx, `SELECT create_table_query FROM system.tables WHERE database = currentDatabase() AND name = ?`, table).Scan(&ddl); err != nil {
			return err
		}
		if strings.Contains(ddl, "TTL ts + toIntervalMonth("+strconv.Itoa(s.retention)+")") {
			continue // already in place: avoid a needless ALTER
		}
		if err := s.conn.Exec(ctx, fmt.Sprintf("ALTER TABLE %s MODIFY TTL ts + INTERVAL %d MONTH", table, s.retention)); err != nil {
			return err
		}
	}
	return nil
}

// InsertBatch writes all hits in one native batch.
func (s *Store) InsertBatch(ctx context.Context, hs []Hit) error {
	if len(hs) == 0 {
		return nil
	}
	b, err := s.conn.PrepareBatch(ctx, "INSERT INTO hits")
	if err != nil {
		return err
	}
	for _, h := range hs {
		if err := b.Append(h.SiteID, h.TS.UTC(), h.Visitor, h.Kind, h.Path, h.ReferrerHost, h.ReferrerPath,
			h.UTMSource, h.UTMMedium, h.UTMCampaign, h.Country, h.Region, h.City, h.ASN, h.ASOrg,
			h.Browser, h.BrowserVer, h.OS, h.OSVer, h.DeviceType, h.ScreenClass, h.EventName, h.Props, h.Lat, h.Lon); err != nil {
			b.Abort()
			return err
		}
	}
	return b.Send()
}

// DeleteSite removes every hit and rollup row of a site (synchronous mutation).
func (s *Store) DeleteSite(ctx context.Context, siteID uint32) error {
	for _, t := range []string{"hits", "rollup_hour", "bot_hits"} {
		q := fmt.Sprintf("ALTER TABLE %s DELETE WHERE site_id = %d SETTINGS mutations_sync = 2", t, siteID)
		if err := s.conn.Exec(ctx, q); err != nil {
			return err
		}
	}
	return nil
}
