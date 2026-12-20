package meta

import (
	"context"
	"strings"
	"time"
)

func (s *Store) CreateAccount(ctx context.Context, email, hash, role string) (Account, error) {
	email = strings.TrimSpace(email)
	res, err := s.db.ExecContext(ctx,
		`INSERT INTO accounts(email,password_hash,role,created_at) VALUES(?,?,?,?)`, email, hash, role, now())
	if err != nil {
		return Account{}, mapErr(err)
	}
	id, _ := res.LastInsertId()
	return Account{ID: id, Email: email, Role: role}, nil
}

func (s *Store) AccountByEmail(ctx context.Context, email string) (Account, string, error) {
	var a Account
	var hash string
	var dis int
	err := s.db.QueryRowContext(ctx,
		`SELECT id,email,role,disabled,password_hash,totp_enabled_at>0 FROM accounts WHERE email=?`, strings.TrimSpace(email)).
		Scan(&a.ID, &a.Email, &a.Role, &dis, &hash, &a.TwoFactor)
	a.Disabled = dis != 0
	return a, hash, mapErr(err)
}

func (s *Store) AccountByID(ctx context.Context, id int64) (Account, error) {
	var a Account
	var dis int
	err := s.db.QueryRowContext(ctx, `SELECT id,email,role,disabled,totp_enabled_at>0 FROM accounts WHERE id=?`, id).
		Scan(&a.ID, &a.Email, &a.Role, &dis, &a.TwoFactor)
	a.Disabled = dis != 0
	return a, mapErr(err)
}

func (s *Store) CountAccounts(ctx context.Context) (int, error) {
	var n int
	err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM accounts`).Scan(&n)
	return n, err
}

func (s *Store) ListAccounts(ctx context.Context) ([]Account, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT id,email,role,disabled FROM accounts ORDER BY id`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Account
	for rows.Next() {
		var a Account
		var dis int
		if err := rows.Scan(&a.ID, &a.Email, &a.Role, &dis); err != nil {
			return nil, err
		}
		a.Disabled = dis != 0
		out = append(out, a)
	}
	return out, rows.Err()
}

func (s *Store) SetPasswordHash(ctx context.Context, id int64, hash string) error {
	res, err := s.db.ExecContext(ctx, `UPDATE accounts SET password_hash=? WHERE id=?`, hash, id)
	return affected(res, err)
}

func (s *Store) SetDisabled(ctx context.Context, id int64, v bool) error {
	res, err := s.db.ExecContext(ctx, `UPDATE accounts SET disabled=? WHERE id=?`, b2i(v), id)
	return affected(res, err)
}

func affected(res interface{ RowsAffected() (int64, error) }, err error) error {
	if err != nil {
		return mapErr(err)
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return ErrNotFound
	}
	return nil
}

// Invitations.

func (s *Store) CreateInvite(ctx context.Context, createdBy int64, role string, ttl time.Duration) (string, error) {
	tok, err := newToken()
	if err != nil {
		return "", err
	}
	_, err = s.db.ExecContext(ctx,
		`INSERT INTO invites(token_hash,created_by,role,expires_at) VALUES(?,?,?,?)`,
		hashToken(tok), createdBy, role, time.Now().Add(ttl).Unix())
	return tok, mapErr(err)
}

// ConsumeInvite marks the invite used. It fails with ErrNotFound when the
// token is unknown, already used or expired.
func (s *Store) ConsumeInvite(ctx context.Context, token string, accountID int64) error {
	res, err := s.db.ExecContext(ctx,
		`UPDATE invites SET used_by=? WHERE token_hash=? AND used_by IS NULL AND expires_at>?`,
		accountID, hashToken(token), now())
	return affected(res, err)
}

// InviteRole returns the role attached to a still-valid invite.
func (s *Store) InviteRole(ctx context.Context, token string) (string, error) {
	var role string
	err := s.db.QueryRowContext(ctx,
		`SELECT role FROM invites WHERE token_hash=? AND used_by IS NULL AND expires_at>?`,
		hashToken(token), now()).Scan(&role)
	return role, mapErr(err)
}
