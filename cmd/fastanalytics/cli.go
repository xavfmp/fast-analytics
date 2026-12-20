package main

import (
	"bufio"
	"context"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"fastanalytics/internal/auth"
	"fastanalytics/internal/config"
	"fastanalytics/internal/store/meta"
)

const usage = `usage:
  fastanalytics [serve]                 run the server
  fastanalytics create-admin <email>    create an admin account (password read from stdin)
  fastanalytics reset-password <email>  set a new password (read from stdin)
  fastanalytics disable-2fa <email>     turn off two-factor authentication for an account
`

// runCLI executes an offline administration command. It returns false when
// args does not name one (the server should start instead).
func runCLI(args []string, in io.Reader) (bool, error) {
	if len(args) == 0 || args[0] == "serve" {
		return false, nil
	}
	switch args[0] {
	case "create-admin", "reset-password", "disable-2fa":
		if len(args) != 2 {
			return true, fmt.Errorf("%s", usage)
		}
	default:
		return true, fmt.Errorf("unknown command %q\n%s", args[0], usage)
	}
	pw := ""
	if args[0] != "disable-2fa" {
		fmt.Fprintln(os.Stderr, "New password (read from stdin, at least 10 characters):")
		pw, _ = bufio.NewReader(in).ReadString('\n')
		pw = strings.TrimRight(pw, "\r\n")
	}

	dir := config.DataDir(os.Getenv)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return true, err
	}
	m, err := meta.Open(filepath.Join(dir, "meta.db"))
	if err != nil {
		return true, err
	}
	defer m.Close()
	svc := &auth.Service{Meta: m}
	ctx := context.Background()
	switch args[0] {
	case "create-admin":
		a, err := svc.CreateAccount(ctx, args[1], pw, "admin")
		if err != nil {
			return true, err
		}
		fmt.Printf("admin %s created\n", a.Email)
	case "disable-2fa":
		a, _, err := m.AccountByEmail(ctx, strings.ToLower(strings.TrimSpace(args[1])))
		if err != nil {
			return true, fmt.Errorf("no account with that email")
		}
		if err := m.DisableTOTP(ctx, a.ID); err != nil {
			return true, err
		}
		fmt.Printf("two-factor authentication disabled for %s\n", a.Email)
	case "reset-password":
		a, _, err := m.AccountByEmail(ctx, strings.ToLower(strings.TrimSpace(args[1])))
		if err != nil {
			return true, fmt.Errorf("no account with that email")
		}
		if err := svc.ResetPassword(ctx, a.ID, pw); err != nil {
			return true, err
		}
		fmt.Printf("password updated for %s\n", a.Email)
	}
	return true, nil
}
