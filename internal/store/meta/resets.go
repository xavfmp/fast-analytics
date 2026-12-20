package meta

import (
	"context"
	"time"
)

// CreateReset issues a single-use password-reset token for the account and
// invalidates the account's earlier unused ones. Only its hash is stored.
func (s *Store) CreateReset(ctx context.Context, accountID int64, ttl time.Duration) (string, error) {
	tok, err := newToken()
	if err != nil {
		return "", err
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return "", err
	}
	defer tx.Rollback()
	if _, err := tx.ExecContext(ctx, `DELETE FROM password_resets WHERE account_id=? OR expires_at<?`, accountID, now()); err != nil {
		return "", err
	}
	if _, err := tx.ExecContext(ctx, `INSERT INTO password_resets(token_hash,account_id,expires_at) VALUES(?,?,?)`,
		hashToken(tok), accountID, time.Now().Add(ttl).Unix()); err != nil {
		return "", mapErr(err)
	}
	return tok, tx.Commit()
}

// ConsumeReset marks the token used and returns its account. It returns
// ErrNotFound for an unknown, expired or already used token.
func (s *Store) ConsumeReset(ctx context.Context, token string) (int64, error) {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return 0, err
	}
	defer tx.Rollback()
	var id int64
	h := hashToken(token)
	if err := tx.QueryRowContext(ctx, `SELECT account_id FROM password_resets WHERE token_hash=? AND used_at=0 AND expires_at>?`, h, now()).Scan(&id); err != nil {
		return 0, mapErr(err)
	}
	res, err := tx.ExecContext(ctx, `UPDATE password_resets SET used_at=? WHERE token_hash=? AND used_at=0`, now(), h)
	if err := affected(res, err); err != nil {
		return 0, err
	}
	return id, tx.Commit()
}
