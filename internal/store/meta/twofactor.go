package meta

import (
	"context"
	"database/sql"
	"time"
)

// SetPendingTOTP stores a secret that is not active until EnableTOTP.
func (s *Store) SetPendingTOTP(ctx context.Context, id int64, secret string) error {
	res, err := s.db.ExecContext(ctx,
		`UPDATE accounts SET totp_secret=?, totp_enabled_at=0, totp_last_step=0 WHERE id=? AND totp_enabled_at=0`, secret, id)
	return affected(res, err)
}

// TOTPState returns the account's secret (pending or active), whether it is
// active, and the last accepted time step.
func (s *Store) TOTPState(ctx context.Context, id int64) (secret string, enabled bool, lastStep int64, err error) {
	err = s.db.QueryRowContext(ctx, `SELECT totp_secret,totp_enabled_at>0,totp_last_step FROM accounts WHERE id=?`, id).
		Scan(&secret, &enabled, &lastStep)
	return secret, enabled, lastStep, mapErr(err)
}

// EnableTOTP activates the pending secret and stores the recovery code hashes.
func (s *Store) EnableTOTP(ctx context.Context, id, step int64, codeHashes []string) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	res, err := tx.ExecContext(ctx,
		`UPDATE accounts SET totp_enabled_at=?, totp_last_step=? WHERE id=? AND totp_secret<>'' AND totp_enabled_at=0`, now(), step, id)
	if err := affected(res, err); err != nil {
		return err
	}
	if err := replaceCodes(ctx, tx, id, codeHashes); err != nil {
		return err
	}
	return tx.Commit()
}

func replaceCodes(ctx context.Context, tx *sql.Tx, id int64, hashes []string) error {
	if _, err := tx.ExecContext(ctx, `DELETE FROM recovery_codes WHERE account_id=?`, id); err != nil {
		return err
	}
	for _, h := range hashes {
		if _, err := tx.ExecContext(ctx, `INSERT INTO recovery_codes(account_id,code_hash) VALUES(?,?)`, id, h); err != nil {
			return err
		}
	}
	return nil
}

func (s *Store) DisableTOTP(ctx context.Context, id int64) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if _, err := tx.ExecContext(ctx, `UPDATE accounts SET totp_secret='', totp_enabled_at=0, totp_last_step=0 WHERE id=?`, id); err != nil {
		return err
	}
	if _, err := tx.ExecContext(ctx, `DELETE FROM recovery_codes WHERE account_id=?`, id); err != nil {
		return err
	}
	return tx.Commit()
}

// AdvanceTOTPStep records a used time step; it reports false when that step
// (or a later one) was already used, which stops a code from being replayed.
func (s *Store) AdvanceTOTPStep(ctx context.Context, id, step int64) (bool, error) {
	res, err := s.db.ExecContext(ctx, `UPDATE accounts SET totp_last_step=? WHERE id=? AND totp_last_step<?`, step, id, step)
	if err != nil {
		return false, err
	}
	n, _ := res.RowsAffected()
	return n > 0, nil
}

func (s *Store) UseRecoveryCode(ctx context.Context, id int64, hash string) (bool, error) {
	res, err := s.db.ExecContext(ctx, `UPDATE recovery_codes SET used_at=? WHERE account_id=? AND code_hash=? AND used_at=0`, now(), id, hash)
	if err != nil {
		return false, err
	}
	n, _ := res.RowsAffected()
	return n > 0, nil
}

func (s *Store) RecoveryCodesLeft(ctx context.Context, id int64) (int, error) {
	var n int
	err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM recovery_codes WHERE account_id=? AND used_at=0`, id).Scan(&n)
	return n, err
}

func (s *Store) ReplaceRecoveryCodes(ctx context.Context, id int64, hashes []string) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if err := replaceCodes(ctx, tx, id, hashes); err != nil {
		return err
	}
	return tx.Commit()
}

// CreateTicket issues the short-lived token that links the password step of a
// login to its second factor.
func (s *Store) CreateTicket(ctx context.Context, accountID int64, ttl time.Duration) (string, error) {
	tok, err := newToken()
	if err != nil {
		return "", err
	}
	s.db.ExecContext(ctx, `DELETE FROM login_tickets WHERE expires_at<?`, now())
	_, err = s.db.ExecContext(ctx, `INSERT INTO login_tickets(token_hash,account_id,expires_at) VALUES(?,?,?)`,
		hashToken(tok), accountID, time.Now().Add(ttl).Unix())
	return tok, mapErr(err)
}

// UseTicket counts one attempt on the ticket and returns its account. After
// maxTries attempts the ticket is destroyed.
func (s *Store) UseTicket(ctx context.Context, token string, maxTries int) (int64, error) {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return 0, err
	}
	defer tx.Rollback()
	var id int64
	var tries int
	h := hashToken(token)
	if err := tx.QueryRowContext(ctx, `SELECT account_id,attempts FROM login_tickets WHERE token_hash=? AND expires_at>?`, h, now()).Scan(&id, &tries); err != nil {
		return 0, mapErr(err)
	}
	if tries >= maxTries {
		tx.ExecContext(ctx, `DELETE FROM login_tickets WHERE token_hash=?`, h)
		tx.Commit()
		return 0, ErrNotFound
	}
	if _, err := tx.ExecContext(ctx, `UPDATE login_tickets SET attempts=attempts+1 WHERE token_hash=?`, h); err != nil {
		return 0, err
	}
	return id, tx.Commit()
}

func (s *Store) DeleteTicket(ctx context.Context, token string) error {
	_, err := s.db.ExecContext(ctx, `DELETE FROM login_tickets WHERE token_hash=?`, hashToken(token))
	return err
}
