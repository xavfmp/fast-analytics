package meta

import (
	"context"
	"time"
)

// CreatePending stores a sign-up awaiting e-mail confirmation and returns its
// single-use token (only the hash is kept). An earlier pending sign-up for the
// same address, and any expired one, is dropped.
func (s *Store) CreatePending(ctx context.Context, email, passwordHash string, ttl time.Duration) (string, error) {
	tok, err := newToken()
	if err != nil {
		return "", err
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return "", err
	}
	defer tx.Rollback()
	if _, err := tx.ExecContext(ctx, `DELETE FROM pending_registrations WHERE email=? OR expires_at<?`, email, now()); err != nil {
		return "", err
	}
	if _, err := tx.ExecContext(ctx, `INSERT INTO pending_registrations(token_hash,email,password_hash,expires_at) VALUES(?,?,?,?)`,
		hashToken(tok), email, passwordHash, time.Now().Add(ttl).Unix()); err != nil {
		return "", mapErr(err)
	}
	return tok, tx.Commit()
}

// ConsumePending removes the pending sign-up for the token and returns its
// address and password hash. It returns ErrNotFound for an unknown, expired or
// already used token.
func (s *Store) ConsumePending(ctx context.Context, token string) (email, passwordHash string, err error) {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return "", "", err
	}
	defer tx.Rollback()
	h := hashToken(token)
	if err := tx.QueryRowContext(ctx, `SELECT email,password_hash FROM pending_registrations WHERE token_hash=? AND expires_at>?`, h, now()).Scan(&email, &passwordHash); err != nil {
		return "", "", mapErr(err)
	}
	res, err := tx.ExecContext(ctx, `DELETE FROM pending_registrations WHERE token_hash=?`, h)
	if err := affected(res, err); err != nil {
		return "", "", err
	}
	return email, passwordHash, tx.Commit()
}
