package hits

import (
	"context"
	"time"
)

// BotHit is one request from an automated client. It carries no visitor id and
// no address: only what identifies the robot.
type BotHit struct {
	SiteID    uint32
	TS        time.Time
	Bot       string
	Category  string
	Path      string
	Country   string
	ASN       uint32
	ASOrg     string
	UserAgent string
}

type BotRow struct {
	Bot, Category    string
	Hits             uint64
	FirstSeen, Last  time.Time
	ASOrg, UserAgent string // most frequent network and a sample User-Agent
}

// InsertBotBatch writes all bot hits in one native batch.
func (s *Store) InsertBotBatch(ctx context.Context, bs []BotHit) error {
	if len(bs) == 0 {
		return nil
	}
	b, err := s.conn.PrepareBatch(ctx, "INSERT INTO bot_hits")
	if err != nil {
		return err
	}
	for _, h := range bs {
		if err := b.Append(h.SiteID, h.TS.UTC(), h.Bot, h.Category, h.Path, h.Country, h.ASN, h.ASOrg, h.UserAgent); err != nil {
			b.Abort()
			return err
		}
	}
	return b.Send()
}

// Bots lists the robots seen on a site during [from, to), busiest first.
func (s *Store) Bots(ctx context.Context, siteID uint32, from, to time.Time, limit int) ([]BotRow, error) {
	rows, err := s.conn.Query(ctx, `SELECT bot, category, count(), min(ts), max(ts),
		topK(1)(as_org)[1], any(user_agent)
		FROM bot_hits WHERE site_id = ? AND ts >= ? AND ts < ?
		GROUP BY bot, category ORDER BY count() DESC, bot LIMIT ?`,
		siteID, from.UTC(), to.UTC(), limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []BotRow
	for rows.Next() {
		var r BotRow
		if err := rows.Scan(&r.Bot, &r.Category, &r.Hits, &r.FirstSeen, &r.Last, &r.ASOrg, &r.UserAgent); err != nil {
			return nil, err
		}
		out = append(out, r)
	}
	return out, rows.Err()
}
