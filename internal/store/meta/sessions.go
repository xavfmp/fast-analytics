package meta

import (
	"context"
	"time"
)

func (s *Store) CreateSession(ctx context.Context, accountID int64, ua string, ttl time.Duration) (string, error) {
	tok, err := newToken()
	if err != nil {
		return "", err
	}
	_, err = s.db.ExecContext(ctx,
		`INSERT INTO sessions(token_hash,account_id,created_at,expires_at,user_agent) VALUES(?,?,?,?,?)`,
		hashToken(tok), accountID, now(), time.Now().Add(ttl).Unix(), ua)
	return tok, mapErr(err)
}

func (s *Store) SessionAccount(ctx context.Context, token string) (Account, error) {
	var a Account
	var dis int
	err := s.db.QueryRowContext(ctx,
		`SELECT a.id,a.email,a.role,a.disabled,a.totp_enabled_at>0 FROM sessions s JOIN accounts a ON a.id=s.account_id
		 WHERE s.token_hash=? AND s.expires_at>? AND a.disabled=0`, hashToken(token), now()).
		Scan(&a.ID, &a.Email, &a.Role, &dis, &a.TwoFactor)
	return a, mapErr(err)
}

func (s *Store) DeleteSession(ctx context.Context, token string) error {
	_, err := s.db.ExecContext(ctx, `DELETE FROM sessions WHERE token_hash=?`, hashToken(token))
	return err
}

// DeleteOtherSessions ends every session of the account except the one whose
// clear-text token is keepToken; an empty keepToken ends them all.
func (s *Store) DeleteOtherSessions(ctx context.Context, accountID int64, keepToken string) error {
	if keepToken == "" {
		_, err := s.db.ExecContext(ctx, `DELETE FROM sessions WHERE account_id=?`, accountID)
		return err
	}
	_, err := s.db.ExecContext(ctx, `DELETE FROM sessions WHERE account_id=? AND token_hash<>?`, accountID, hashToken(keepToken))
	return err
}

func (s *Store) CreateAPIToken(ctx context.Context, accountID int64, name string) (string, error) {
	tok, err := newToken()
	if err != nil {
		return "", err
	}
	_, err = s.db.ExecContext(ctx,
		`INSERT INTO api_tokens(account_id,name,token_hash,created_at) VALUES(?,?,?,?)`,
		accountID, name, hashToken(tok), now())
	return tok, mapErr(err)
}

func (s *Store) APITokenAccount(ctx context.Context, token string) (Account, error) {
	var a Account
	var dis int
	h := hashToken(token)
	err := s.db.QueryRowContext(ctx,
		`SELECT a.id,a.email,a.role,a.disabled FROM api_tokens t JOIN accounts a ON a.id=t.account_id
		 WHERE t.token_hash=? AND a.disabled=0`, h).Scan(&a.ID, &a.Email, &a.Role, &dis)
	if err != nil {
		return a, mapErr(err)
	}
	s.db.ExecContext(ctx, `UPDATE api_tokens SET last_used_at=? WHERE token_hash=?`, now(), h)
	return a, nil
}

func (s *Store) ListAPITokens(ctx context.Context, accountID int64) ([]APIToken, error) {
	rows, err := s.db.QueryContext(ctx,
		`SELECT id,name,created_at,last_used_at FROM api_tokens WHERE account_id=? ORDER BY id`, accountID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []APIToken
	for rows.Next() {
		var t APIToken
		var c, l int64
		if err := rows.Scan(&t.ID, &t.Name, &c, &l); err != nil {
			return nil, err
		}
		t.CreatedAt = time.Unix(c, 0)
		if l > 0 {
			t.LastUsedAt = time.Unix(l, 0)
		}
		out = append(out, t)
	}
	return out, rows.Err()
}

func (s *Store) DeleteAPIToken(ctx context.Context, id, accountID int64) error {
	res, err := s.db.ExecContext(ctx, `DELETE FROM api_tokens WHERE id=? AND account_id=?`, id, accountID)
	return affected(res, err)
}
