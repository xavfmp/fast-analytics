package meta

import "context"

// Passkey is a stored WebAuthn credential. Data is the credential serialised
// by the passkey package (public key, signature counter, flags).
type Passkey struct {
	ID           int64
	AccountID    int64
	Name         string
	CredentialID []byte
	Data         []byte
	CreatedAt    int64
	LastUsedAt   int64
}

func (s *Store) AddPasskey(ctx context.Context, accountID int64, name string, credentialID, data []byte) (int64, error) {
	res, err := s.db.ExecContext(ctx,
		`INSERT INTO passkeys(account_id,credential_id,data,name,created_at) VALUES(?,?,?,?,?)`,
		accountID, credentialID, string(data), name, now())
	if err != nil {
		return 0, mapErr(err)
	}
	return res.LastInsertId()
}

func (s *Store) ListPasskeys(ctx context.Context, accountID int64) ([]Passkey, error) {
	rows, err := s.db.QueryContext(ctx,
		`SELECT id,account_id,name,credential_id,data,created_at,last_used_at FROM passkeys WHERE account_id=? ORDER BY id`, accountID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Passkey
	for rows.Next() {
		var p Passkey
		var data string
		if err := rows.Scan(&p.ID, &p.AccountID, &p.Name, &p.CredentialID, &data, &p.CreatedAt, &p.LastUsedAt); err != nil {
			return nil, err
		}
		p.Data = []byte(data)
		out = append(out, p)
	}
	return out, rows.Err()
}

func (s *Store) PasskeyByCredentialID(ctx context.Context, credentialID []byte) (Passkey, error) {
	var p Passkey
	var data string
	err := s.db.QueryRowContext(ctx,
		`SELECT id,account_id,name,credential_id,data,created_at,last_used_at FROM passkeys WHERE credential_id=?`, credentialID).
		Scan(&p.ID, &p.AccountID, &p.Name, &p.CredentialID, &data, &p.CreatedAt, &p.LastUsedAt)
	p.Data = []byte(data)
	return p, mapErr(err)
}

func (s *Store) CountPasskeys(ctx context.Context, accountID int64) (int, error) {
	var n int
	err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM passkeys WHERE account_id=?`, accountID).Scan(&n)
	return n, err
}

// TouchPasskey stores the credential's updated state after a login.
func (s *Store) TouchPasskey(ctx context.Context, id int64, data []byte) error {
	res, err := s.db.ExecContext(ctx, `UPDATE passkeys SET data=?, last_used_at=? WHERE id=?`, string(data), now(), id)
	return affected(res, err)
}

func (s *Store) RenamePasskey(ctx context.Context, accountID, id int64, name string) error {
	res, err := s.db.ExecContext(ctx, `UPDATE passkeys SET name=? WHERE id=? AND account_id=?`, name, id, accountID)
	return affected(res, err)
}

func (s *Store) DeletePasskey(ctx context.Context, accountID, id int64) error {
	res, err := s.db.ExecContext(ctx, `DELETE FROM passkeys WHERE id=? AND account_id=?`, id, accountID)
	return affected(res, err)
}
