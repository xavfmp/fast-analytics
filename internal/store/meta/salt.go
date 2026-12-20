package meta

import (
	"context"
	"crypto/rand"
	"time"
)

func dayKey(t time.Time) string { return t.UTC().Format("2006-01-02") }

// SaltFor returns the salt of the given UTC day, creating it if missing.
func (s *Store) SaltFor(ctx context.Context, day time.Time) ([]byte, error) {
	k := dayKey(day)
	b := make([]byte, 16)
	if _, err := rand.Read(b); err != nil {
		return nil, err
	}
	if _, err := s.db.ExecContext(ctx, `INSERT OR IGNORE INTO daily_salt(day,salt) VALUES(?,?)`, k, b); err != nil {
		return nil, err
	}
	var out []byte
	err := s.db.QueryRowContext(ctx, `SELECT salt FROM daily_salt WHERE day=?`, k).Scan(&out)
	return out, mapErr(err)
}

// PruneSalts deletes the salts of all days strictly before the given day.
func (s *Store) PruneSalts(ctx context.Context, before time.Time) error {
	_, err := s.db.ExecContext(ctx, `DELETE FROM daily_salt WHERE day<?`, dayKey(before))
	return err
}
