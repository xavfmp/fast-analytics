package main

import (
	"context"
	"path/filepath"
	"strings"
	"testing"

	"fastanalytics/internal/store/meta"
)

func TestDisableTwoFactorCommand(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("FA_DATA_DIR", dir)
	m, err := meta.Open(filepath.Join(dir, "meta.db"))
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	a, _ := m.CreateAccount(ctx, "a@x.org", "hash", "user")
	m.SetPendingTOTP(ctx, a.ID, "SECRET")
	if err := m.EnableTOTP(ctx, a.ID, 1, []string{"h"}); err != nil {
		t.Fatal(err)
	}
	m.Close()

	handled, err := runCLI([]string{"disable-2fa", "A@x.org"}, strings.NewReader(""))
	if !handled || err != nil {
		t.Fatalf("%v %v", handled, err)
	}
	m, _ = meta.Open(filepath.Join(dir, "meta.db"))
	defer m.Close()
	if got, _ := m.AccountByID(ctx, a.ID); got.TwoFactor {
		t.Fatal("2FA must be off")
	}
	if _, err := runCLI([]string{"disable-2fa", "ghost@x.org"}, strings.NewReader("")); err == nil {
		t.Fatal("unknown account must fail")
	}
}
