package meta

import (
	"context"
	"strings"
)

const siteCols = `id,owner_id,domain,timezone,COALESCE(public_token,'')`

func scanSite(r interface{ Scan(...any) error }) (Site, error) {
	var st Site
	err := r.Scan(&st.ID, &st.OwnerID, &st.Domain, &st.Timezone, &st.PublicToken)
	return st, mapErr(err)
}

func (s *Store) CreateSite(ctx context.Context, ownerID int64, domain, tz string) (Site, error) {
	domain = strings.ToLower(strings.TrimSpace(domain))
	res, err := s.db.ExecContext(ctx,
		`INSERT INTO sites(owner_id,domain,timezone,created_at) VALUES(?,?,?,?)`, ownerID, domain, tz, now())
	if err != nil {
		return Site{}, mapErr(err)
	}
	id, _ := res.LastInsertId()
	return Site{ID: id, OwnerID: ownerID, Domain: domain, Timezone: tz}, nil
}

// CountOwnedSites returns how many sites the account owns.
func (s *Store) CountOwnedSites(ctx context.Context, ownerID int64) (int, error) {
	var n int
	err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM sites WHERE owner_id=?`, ownerID).Scan(&n)
	return n, mapErr(err)
}

// SiteForAccount returns the site if the account owns it or is an admin;
// otherwise ErrNotFound (never reveals that the site exists).
func (s *Store) SiteForAccount(ctx context.Context, siteID int64, acc Account) (Site, error) {
	q := `SELECT ` + siteCols + ` FROM sites WHERE id=?`
	args := []any{siteID}
	if acc.Role != "admin" {
		q += ` AND owner_id=?`
		args = append(args, acc.ID)
	}
	return scanSite(s.db.QueryRowContext(ctx, q, args...))
}

func (s *Store) ListSites(ctx context.Context, acc Account) ([]Site, error) {
	q := `SELECT ` + siteCols + ` FROM sites`
	var args []any
	if acc.Role != "admin" {
		q += ` WHERE owner_id=?`
		args = append(args, acc.ID)
	}
	rows, err := s.db.QueryContext(ctx, q+` ORDER BY id`, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Site
	for rows.Next() {
		st, err := scanSite(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, st)
	}
	return out, rows.Err()
}

func (s *Store) UpdateSite(ctx context.Context, siteID int64, domain, tz string) error {
	res, err := s.db.ExecContext(ctx, `UPDATE sites SET domain=?,timezone=? WHERE id=?`,
		strings.ToLower(strings.TrimSpace(domain)), tz, siteID)
	return affected(res, err)
}

func (s *Store) DeleteSite(ctx context.Context, siteID int64) error {
	res, err := s.db.ExecContext(ctx, `DELETE FROM sites WHERE id=?`, siteID)
	return affected(res, err)
}

func (s *Store) SetPublicToken(ctx context.Context, siteID int64, token string) error {
	var v any
	if token != "" {
		v = token
	}
	res, err := s.db.ExecContext(ctx, `UPDATE sites SET public_token=? WHERE id=?`, v, siteID)
	return affected(res, err)
}

func (s *Store) SiteByPublicToken(ctx context.Context, token string) (Site, error) {
	if token == "" {
		return Site{}, ErrNotFound
	}
	return scanSite(s.db.QueryRowContext(ctx, `SELECT `+siteCols+` FROM sites WHERE public_token=?`, token))
}

// DomainIndex maps every known domain to its site id (collector cache source).
func (s *Store) DomainIndex(ctx context.Context) (map[string]int64, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT domain,id FROM sites`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	m := map[string]int64{}
	for rows.Next() {
		var d string
		var id int64
		if err := rows.Scan(&d, &id); err != nil {
			return nil, err
		}
		m[d] = id
	}
	return m, rows.Err()
}
