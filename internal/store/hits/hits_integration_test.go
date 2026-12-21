//go:build integration

package hits

import (
	"context"
	"fmt"
	"net/url"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/ClickHouse/clickhouse-go/v2"
)

// newStore creates a throwaway database and returns a migrated Store on it.
func newStore(t *testing.T) *Store {
	t.Helper()
	base := os.Getenv("FA_TEST_CLICKHOUSE_DSN")
	if base == "" {
		t.Skip("FA_TEST_CLICKHOUSE_DSN not set")
	}
	ctx := context.Background()
	opts, err := clickhouse.ParseDSN(base)
	if err != nil {
		t.Fatal(err)
	}
	admin, err := clickhouse.Open(opts)
	if err != nil {
		t.Fatal(err)
	}
	db := fmt.Sprintf("fa_test_%d", time.Now().UnixNano())
	if err := admin.Exec(ctx, "CREATE DATABASE "+db); err != nil {
		t.Fatal(err)
	}
	u, _ := url.Parse(base)
	u.Path = "/" + db
	s, err := Open(u.String(), 12)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		s.Close()
		admin.Exec(ctx, "DROP DATABASE "+db)
		admin.Close()
	})
	if err := s.Migrate(ctx); err != nil {
		t.Fatal(err)
	}
	return s
}

func hit(site uint32, visitor uint64, path string, ts time.Time) Hit {
	return Hit{SiteID: site, TS: ts, Visitor: visitor, Kind: "pageview", Path: path, Country: "FR", Browser: "Firefox"}
}

func scalar(t *testing.T, s *Store, q string, dest ...any) {
	t.Helper()
	if err := s.conn.QueryRow(context.Background(), q).Scan(dest...); err != nil {
		t.Fatal(err)
	}
}

func TestMigrateIdempotent(t *testing.T) {
	s := newStore(t)
	if err := s.Migrate(context.Background()); err != nil {
		t.Fatal(err)
	}
	if err := s.Ping(context.Background()); err != nil {
		t.Fatal(err)
	}
}

func TestInsertBatchFillsRollups(t *testing.T) {
	s := newStore(t)
	ctx := context.Background()
	ts := time.Now().UTC().Truncate(time.Hour).Add(10 * time.Minute)
	err := s.InsertBatch(ctx, []Hit{hit(1, 1, "/a", ts), hit(1, 1, "/b", ts.Add(time.Minute)), hit(1, 2, "/a", ts.Add(2*time.Minute))})
	if err != nil {
		t.Fatal(err)
	}
	var views, vis uint64
	scalar(t, s, `SELECT sum(views), uniqCombined64Merge(visitors) FROM rollup_hour WHERE site_id=1 AND dim='total'`, &views, &vis)
	if views != 3 || vis != 2 {
		t.Fatalf("total: views=%d visitors=%d", views, vis)
	}
	scalar(t, s, `SELECT sum(views), uniqCombined64Merge(visitors) FROM rollup_hour WHERE site_id=1 AND dim='path' AND value='/a'`, &views, &vis)
	if views != 2 || vis != 2 {
		t.Fatalf("path /a: views=%d visitors=%d", views, vis)
	}
	scalar(t, s, `SELECT sum(views) FROM rollup_hour WHERE site_id=1 AND dim='country' AND value='FR'`, &views)
	if views != 3 {
		t.Fatalf("country: %d", views)
	}
}

func TestEventsAreNotCountedAsPageviews(t *testing.T) {
	s := newStore(t)
	h := hit(1, 1, "/a", time.Now())
	h.Kind = "event"
	if err := s.InsertBatch(context.Background(), []Hit{h}); err != nil {
		t.Fatal(err)
	}
	var n uint64
	scalar(t, s, `SELECT count() FROM rollup_hour`, &n)
	if n != 0 {
		t.Fatalf("rollup rows: %d", n)
	}
}

func TestRollupsSurviveHitTTLDrop(t *testing.T) {
	s := newStore(t)
	ctx := context.Background()
	if err := s.InsertBatch(ctx, []Hit{hit(1, 1, "/a", time.Now()), hit(1, 2, "/a", time.Now())}); err != nil {
		t.Fatal(err)
	}
	if err := s.conn.Exec(ctx, `ALTER TABLE hits DELETE WHERE 1 SETTINGS mutations_sync = 2`); err != nil {
		t.Fatal(err)
	}
	var raw, views uint64
	scalar(t, s, `SELECT count() FROM hits`, &raw)
	scalar(t, s, `SELECT sum(views) FROM rollup_hour WHERE dim='total'`, &views)
	if raw != 0 || views != 2 {
		t.Fatalf("raw=%d views=%d", raw, views)
	}
}

func TestDeleteSiteRemovesHitsAndRollups(t *testing.T) {
	s := newStore(t)
	ctx := context.Background()
	if err := s.InsertBatch(ctx, []Hit{hit(1, 1, "/a", time.Now()), hit(2, 1, "/a", time.Now())}); err != nil {
		t.Fatal(err)
	}
	if err := s.DeleteSite(ctx, 1); err != nil {
		t.Fatal(err)
	}
	var h1, r1, h2, r2 uint64
	scalar(t, s, `SELECT count() FROM hits WHERE site_id=1`, &h1)
	scalar(t, s, `SELECT count() FROM rollup_hour WHERE site_id=1`, &r1)
	scalar(t, s, `SELECT count() FROM hits WHERE site_id=2`, &h2)
	scalar(t, s, `SELECT count() FROM rollup_hour WHERE site_id=2`, &r2)
	if h1 != 0 || r1 != 0 || h2 != 1 || r2 == 0 {
		t.Fatalf("site1 hits=%d rollups=%d, site2 hits=%d rollups=%d", h1, r1, h2, r2)
	}
}

func hitsTTL(t *testing.T, s *Store) string {
	t.Helper()
	var ddl string
	scalar(t, s, "SELECT create_table_query FROM system.tables WHERE database = currentDatabase() AND name = 'hits'", &ddl)
	return ddl
}

func TestMigrateAppliesRetentionOnEveryStart(t *testing.T) {
	s := newStore(t) // created with 12 months
	if ddl := hitsTTL(t, s); !strings.Contains(ddl, "toIntervalMonth(12)") {
		t.Fatalf("initial TTL: %s", ddl)
	}
	s.retention = 60 // FA_RETENTION_MONTHS raised, then restart
	if err := s.Migrate(context.Background()); err != nil {
		t.Fatal(err)
	}
	if ddl := hitsTTL(t, s); !strings.Contains(ddl, "toIntervalMonth(60)") {
		t.Fatalf("TTL not updated after restart: %s", ddl)
	}
}

func TestBotsAreStoredApartAndGrouped(t *testing.T) {
	s := newStore(t)
	ctx := context.Background()
	t0 := time.Date(2026, 12, 20, 10, 0, 0, 0, time.UTC)
	err := s.InsertBotBatch(ctx, []BotHit{
		{SiteID: 1, TS: t0, Bot: "Googlebot", Category: "search", Path: "/a", ASOrg: "Google LLC", UserAgent: "Googlebot/2.1"},
		{SiteID: 1, TS: t0.Add(time.Hour), Bot: "Googlebot", Category: "search", Path: "/b", ASOrg: "Google LLC", UserAgent: "Googlebot/2.1"},
		{SiteID: 1, TS: t0, Bot: "GPTBot", Category: "ai", Path: "/", UserAgent: "GPTBot/1.2"},
		{SiteID: 2, TS: t0, Bot: "Shodan", Category: "scanner", Path: "/", UserAgent: "Shodan"},
	})
	if err != nil {
		t.Fatal(err)
	}
	rows, err := s.Bots(ctx, 1, t0.Add(-time.Hour), t0.Add(24*time.Hour), 10)
	if err != nil {
		t.Fatal(err)
	}
	if len(rows) != 2 || rows[0].Bot != "Googlebot" || rows[0].Hits != 2 || !rows[0].FirstSeen.Equal(t0) || !rows[0].Last.Equal(t0.Add(time.Hour)) || rows[0].ASOrg != "Google LLC" || rows[1].Bot != "GPTBot" {
		t.Fatalf("%+v", rows)
	}
	if rows, _ := s.Bots(ctx, 1, t0.Add(2*time.Hour), t0.Add(24*time.Hour), 10); len(rows) != 0 {
		t.Fatalf("period not respected: %+v", rows)
	}
	var n uint64
	scalar(t, s, `SELECT count() FROM hits`, &n)
	if n != 0 {
		t.Fatalf("bots leaked into hits: %d", n)
	}
	if err := s.DeleteSite(ctx, 1); err != nil {
		t.Fatal(err)
	}
	scalar(t, s, `SELECT count() FROM bot_hits`, &n)
	if n != 1 {
		t.Fatalf("DeleteSite left %d bot rows, want only site 2's", n)
	}
}
