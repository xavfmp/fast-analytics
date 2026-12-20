package meta

import (
	"strconv"
)

var migrations = []string{
	`CREATE TABLE accounts (
		id INTEGER PRIMARY KEY,
		email TEXT NOT NULL UNIQUE COLLATE NOCASE,
		password_hash TEXT NOT NULL,
		role TEXT NOT NULL CHECK (role IN ('admin','user')),
		created_at INTEGER NOT NULL,
		disabled INTEGER NOT NULL DEFAULT 0
	);
	CREATE TABLE sessions (
		token_hash TEXT PRIMARY KEY,
		account_id INTEGER NOT NULL REFERENCES accounts(id) ON DELETE CASCADE,
		created_at INTEGER NOT NULL,
		expires_at INTEGER NOT NULL,
		user_agent TEXT NOT NULL DEFAULT ''
	);
	CREATE TABLE api_tokens (
		id INTEGER PRIMARY KEY,
		account_id INTEGER NOT NULL REFERENCES accounts(id) ON DELETE CASCADE,
		name TEXT NOT NULL,
		token_hash TEXT NOT NULL UNIQUE,
		created_at INTEGER NOT NULL,
		last_used_at INTEGER NOT NULL DEFAULT 0
	);
	CREATE TABLE invites (
		id INTEGER PRIMARY KEY,
		token_hash TEXT NOT NULL UNIQUE,
		created_by INTEGER NOT NULL REFERENCES accounts(id) ON DELETE CASCADE,
		role TEXT NOT NULL CHECK (role IN ('admin','user')),
		expires_at INTEGER NOT NULL,
		used_by INTEGER REFERENCES accounts(id) ON DELETE SET NULL
	);
	CREATE TABLE sites (
		id INTEGER PRIMARY KEY,
		owner_id INTEGER NOT NULL REFERENCES accounts(id) ON DELETE CASCADE,
		domain TEXT NOT NULL UNIQUE COLLATE NOCASE,
		timezone TEXT NOT NULL,
		public_token TEXT UNIQUE,
		created_at INTEGER NOT NULL
	);
	CREATE TABLE daily_salt (day TEXT PRIMARY KEY, salt BLOB NOT NULL);`,
	`CREATE TABLE password_resets (
		token_hash TEXT PRIMARY KEY,
		account_id INTEGER NOT NULL REFERENCES accounts(id) ON DELETE CASCADE,
		expires_at INTEGER NOT NULL,
		used_at INTEGER NOT NULL DEFAULT 0
	);
	CREATE INDEX password_resets_account ON password_resets(account_id);`,
	`ALTER TABLE accounts ADD COLUMN totp_secret TEXT NOT NULL DEFAULT '';
	ALTER TABLE accounts ADD COLUMN totp_enabled_at INTEGER NOT NULL DEFAULT 0;
	ALTER TABLE accounts ADD COLUMN totp_last_step INTEGER NOT NULL DEFAULT 0;
	CREATE TABLE recovery_codes (
		account_id INTEGER NOT NULL REFERENCES accounts(id) ON DELETE CASCADE,
		code_hash TEXT NOT NULL,
		used_at INTEGER NOT NULL DEFAULT 0,
		PRIMARY KEY (account_id, code_hash)
	);
	CREATE TABLE login_tickets (
		token_hash TEXT PRIMARY KEY,
		account_id INTEGER NOT NULL REFERENCES accounts(id) ON DELETE CASCADE,
		expires_at INTEGER NOT NULL,
		attempts INTEGER NOT NULL DEFAULT 0
	);`,
	`CREATE TABLE passkeys (
		id INTEGER PRIMARY KEY,
		account_id INTEGER NOT NULL REFERENCES accounts(id) ON DELETE CASCADE,
		credential_id BLOB NOT NULL UNIQUE,
		data TEXT NOT NULL,
		name TEXT NOT NULL,
		created_at INTEGER NOT NULL,
		last_used_at INTEGER NOT NULL DEFAULT 0
	);
	CREATE INDEX passkeys_account ON passkeys(account_id);`,
	`CREATE TABLE pending_registrations (
		token_hash TEXT PRIMARY KEY,
		email TEXT NOT NULL UNIQUE,
		password_hash TEXT NOT NULL,
		expires_at INTEGER NOT NULL
	);`,
}

func (s *Store) migrate() error {
	if _, err := s.db.Exec(`CREATE TABLE IF NOT EXISTS settings (key TEXT PRIMARY KEY, value TEXT NOT NULL)`); err != nil {
		return err
	}
	cur := 0
	var v string
	if err := s.db.QueryRow(`SELECT value FROM settings WHERE key='schema_version'`).Scan(&v); err == nil {
		cur, _ = strconv.Atoi(v)
	}
	for i := cur; i < len(migrations); i++ {
		tx, err := s.db.Begin()
		if err != nil {
			return err
		}
		if _, err := tx.Exec(migrations[i]); err != nil {
			tx.Rollback()
			return err
		}
		if _, err := tx.Exec(`INSERT INTO settings(key,value) VALUES('schema_version',?)
			ON CONFLICT(key) DO UPDATE SET value=excluded.value`, strconv.Itoa(i+1)); err != nil {
			tx.Rollback()
			return err
		}
		if err := tx.Commit(); err != nil {
			return err
		}
	}
	return nil
}
