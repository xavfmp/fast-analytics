package mail

import (
	"bufio"
	"context"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/tls"
	"crypto/x509"
	"crypto/x509/pkix"
	"fmt"
	"math/big"
	"net"
	"strings"
	"testing"
	"time"
)

// fakeServer is a minimal SMTP server. With startTLS it offers STARTTLS and
// records the commands seen before and after the upgrade.
type fakeServer struct {
	addr     string
	pool     *x509.CertPool
	startTLS bool
	got      chan []string // all lines received, delivered when the session ends
}

func newFakeServer(t *testing.T, startTLS bool) *fakeServer {
	t.Helper()
	key, _ := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	tpl := &x509.Certificate{
		SerialNumber: big.NewInt(1), Subject: pkix.Name{CommonName: "localhost"},
		DNSNames: []string{"localhost"}, NotBefore: time.Now().Add(-time.Hour), NotAfter: time.Now().Add(time.Hour),
		KeyUsage: x509.KeyUsageDigitalSignature, ExtKeyUsage: []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth},
	}
	der, _ := x509.CreateCertificate(rand.Reader, tpl, tpl, &key.PublicKey, key)
	cert := tls.Certificate{Certificate: [][]byte{der}, PrivateKey: key}
	leaf, _ := x509.ParseCertificate(der)
	pool := x509.NewCertPool()
	pool.AddCert(leaf)
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { ln.Close() })
	s := &fakeServer{addr: ln.Addr().String(), pool: pool, startTLS: startTLS, got: make(chan []string, 1)}
	go func() {
		c, err := ln.Accept()
		if err != nil {
			return
		}
		defer c.Close()
		var lines []string
		defer func() { s.got <- lines }()
		var rw = bufio.NewReadWriter(bufio.NewReader(c), bufio.NewWriter(c))
		say := func(f string, a ...any) { fmt.Fprintf(rw, f+"\r\n", a...); rw.Flush() }
		say("220 localhost ready")
		inData := false
		for {
			l, err := rw.ReadString('\n')
			if err != nil {
				return
			}
			l = strings.TrimRight(l, "\r\n")
			lines = append(lines, l)
			if inData {
				if l == "." {
					inData = false
					say("250 queued")
				}
				continue
			}
			switch cmd := strings.ToUpper(strings.Fields(l + " x")[0]); cmd {
			case "EHLO":
				if startTLS {
					say("250-localhost\r\n250-STARTTLS\r\n250 AUTH PLAIN")
				} else {
					say("250-localhost\r\n250 AUTH PLAIN")
				}
			case "STARTTLS":
				say("220 go ahead")
				tc := tls.Server(c, &tls.Config{Certificates: []tls.Certificate{cert}})
				if err := tc.Handshake(); err != nil {
					return
				}
				rw = bufio.NewReadWriter(bufio.NewReader(tc), bufio.NewWriter(tc))
				lines = append(lines, "<<TLS>>")
			case "AUTH":
				say("235 ok")
			case "MAIL", "RCPT":
				say("250 ok")
			case "DATA":
				inData = true
				say("354 go")
			case "QUIT":
				say("221 bye")
				return
			default:
				say("250 ok")
			}
		}
	}()
	return s
}

func (s *fakeServer) client(host string) *SMTP {
	h, p, _ := net.SplitHostPort(s.addr)
	var port int
	fmt.Sscan(p, &port)
	if host == "" {
		host = h
	}
	return &SMTP{Host: host, Port: port, User: "user", Password: "s3cret-pass", From: "noreply@example.org", TLS: &tls.Config{RootCAs: s.pool, ServerName: "localhost"}, dial: s.addr}
}

func TestSendDeliversOverStartTLSBeforeAuth(t *testing.T) {
	s := newFakeServer(t, true)
	err := s.client("localhost").Send(context.Background(), "dest@example.org", "Réinitialisation", "Bonjour é\nlien")
	if err != nil {
		t.Fatal(err)
	}
	lines := <-s.got
	all := strings.Join(lines, "\n")
	tlsAt, authAt := strings.Index(all, "<<TLS>>"), strings.Index(all, "AUTH")
	if tlsAt < 0 || authAt < 0 || authAt < tlsAt {
		t.Fatalf("AUTH must come after the TLS upgrade:\n%s", all)
	}
	for _, want := range []string{"MAIL FROM:<noreply@example.org>", "RCPT TO:<dest@example.org>", "Subject: =?utf-8?q?R=C3=A9initialisation?=", "Content-Type: text/plain; charset=utf-8", "Bonjour"} {
		if !strings.Contains(all, want) {
			t.Fatalf("missing %q in:\n%s", want, all)
		}
	}
}

func TestSendRefusesServerWithoutStartTLS(t *testing.T) {
	s := newFakeServer(t, false)
	if err := s.client("localhost").Send(context.Background(), "dest@example.org", "x", "y"); err == nil {
		t.Fatal("must refuse a server without STARTTLS")
	}
	if all := strings.Join(<-s.got, "\n"); strings.Contains(all, "AUTH") || strings.Contains(all, "s3cret") {
		t.Fatalf("credentials must never be sent in clear:\n%s", all)
	}
}

func TestSendRejectsUntrustedCertificate(t *testing.T) {
	s := newFakeServer(t, true)
	c := s.client("localhost")
	c.TLS = &tls.Config{ServerName: "localhost"} // system roots only: the self-signed cert is not trusted
	if err := c.Send(context.Background(), "dest@example.org", "x", "y"); err == nil {
		t.Fatal("must reject an untrusted certificate")
	}
}

func TestSendRejectsHeaderInjection(t *testing.T) {
	s := newFakeServer(t, true)
	if err := s.client("localhost").Send(context.Background(), "a@example.org\r\nBcc: x@example.org", "x", "y"); err == nil {
		t.Fatal("must reject a recipient with line breaks")
	}
}
