// Package mail sends transactional e-mail over SMTP with mandatory STARTTLS.
package mail

import (
	"context"
	"crypto/rand"
	"crypto/tls"
	"encoding/hex"
	"errors"
	"fmt"
	"mime"
	"net"
	"net/smtp"
	"strconv"
	"strings"
	"time"
)

// Sender delivers one plain-text message.
type Sender interface {
	Send(ctx context.Context, to, subject, body string) error
}

const timeout = 10 * time.Second

// SMTP is a Sender talking to a submission server (typically port 587).
// Credentials are only sent after the connection is upgraded with STARTTLS;
// a server that does not offer it is refused.
type SMTP struct {
	Host     string
	Port     int
	User     string
	Password string
	From     string
	TLS      *tls.Config // optional; the server name defaults to Host

	dial string // test hook: address to connect to instead of Host:Port
}

func clean(s string) bool { return !strings.ContainsAny(s, "\r\n") }

func (m *SMTP) Send(ctx context.Context, to, subject, body string) error {
	if !clean(to) || !clean(m.From) || !clean(subject) || to == "" {
		return errors.New("mail: invalid header value")
	}
	addr := m.dial
	if addr == "" {
		addr = net.JoinHostPort(m.Host, strconv.Itoa(m.Port))
	}
	d := net.Dialer{Timeout: timeout}
	conn, err := d.DialContext(ctx, "tcp", addr)
	if err != nil {
		return err
	}
	defer conn.Close()
	conn.SetDeadline(time.Now().Add(timeout))
	c, err := smtp.NewClient(conn, m.Host)
	if err != nil {
		return err
	}
	defer c.Close()
	if ok, _ := c.Extension("STARTTLS"); !ok {
		return errors.New("mail: server does not offer STARTTLS")
	}
	cfg := &tls.Config{ServerName: m.Host, MinVersion: tls.VersionTLS12}
	if m.TLS != nil {
		cfg = m.TLS.Clone()
		if cfg.ServerName == "" {
			cfg.ServerName = m.Host
		}
	}
	if err := c.StartTLS(cfg); err != nil {
		return err
	}
	if m.User != "" {
		if err := c.Auth(smtp.PlainAuth("", m.User, m.Password, m.Host)); err != nil {
			return err
		}
	}
	if err := c.Mail(m.From); err != nil {
		return err
	}
	if err := c.Rcpt(to); err != nil {
		return err
	}
	w, err := c.Data()
	if err != nil {
		return err
	}
	id := make([]byte, 8)
	rand.Read(id)
	var b strings.Builder
	fmt.Fprintf(&b, "From: %s\r\nTo: %s\r\nSubject: %s\r\nDate: %s\r\nMessage-ID: <%s@fastanalytics>\r\n",
		m.From, to, mime.QEncoding.Encode("utf-8", subject), time.Now().Format(time.RFC1123Z), hex.EncodeToString(id))
	b.WriteString("MIME-Version: 1.0\r\nContent-Type: text/plain; charset=utf-8\r\nContent-Transfer-Encoding: 8bit\r\n\r\n")
	b.WriteString(strings.ReplaceAll(strings.ReplaceAll(body, "\r\n", "\n"), "\n", "\r\n"))
	if _, err := w.Write([]byte(b.String())); err != nil {
		return err
	}
	if err := w.Close(); err != nil {
		return err
	}
	return c.Quit()
}
