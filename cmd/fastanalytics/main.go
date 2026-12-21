package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"sync"
	"syscall"
	"time"

	"fastanalytics/internal/api"
	"fastanalytics/internal/auth"
	"fastanalytics/internal/collect"
	"fastanalytics/internal/config"
	"fastanalytics/internal/enrich/geo"
	"fastanalytics/internal/enrich/ua"
	"fastanalytics/internal/mail"
	"fastanalytics/internal/passkey"
	"fastanalytics/internal/store/hits"
	"fastanalytics/internal/store/meta"
	"fastanalytics/script"
	"fastanalytics/web"
)

func main() {
	if handled, err := runCLI(os.Args[1:], os.Stdin); handled {
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		return
	}
	cfg, err := config.Load(os.Getenv)
	if err != nil {
		fmt.Fprintln(os.Stderr, "config:", err)
		os.Exit(2)
	}
	if err := serve(cfg); err != nil {
		log.Fatal(err)
	}
}

func serve(cfg config.Config) error {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	if err := os.MkdirAll(cfg.DataDir, 0o755); err != nil {
		return err
	}
	mdb, err := meta.Open(filepath.Join(cfg.DataDir, "meta.db"))
	if err != nil {
		return err
	}
	defer mdb.Close()

	hdb, err := hits.Open(cfg.ClickHouseDSN, cfg.RetentionMonths)
	if err != nil {
		return err
	}
	defer hdb.Close()
	if err := waitMigrate(ctx, hdb); err != nil {
		return fmt.Errorf("clickhouse: %w", err)
	}

	geoReader, _ := geo.Open(filepath.Join(cfg.DataDir, "geo"))
	uaParser, err := ua.New(10000)
	if err != nil {
		return err
	}
	batcher := collect.NewBatcher(hdb.InsertBatch, 5000, time.Second, 100000)
	botBatcher := collect.NewBatcher(hdb.InsertBotBatch, 2000, 5*time.Second, 20000)
	ch := collect.NewHandler(collect.Deps{
		Sites: mdb, Salts: mdb, Geo: geoReader, UA: uaParser, Sink: batcher, BotSink: botBatcher, Trusted: cfg.TrustedProxies,
		IPLimiter: collect.NewLimiter(10, 30), SiteLimiter: collect.NewLimiter(200, 400), Script: script.JS,
	})
	if err := ch.RefreshSites(ctx); err != nil {
		return err
	}

	var wg sync.WaitGroup
	run := func(f func(context.Context)) { wg.Add(1); go func() { defer wg.Done(); f(ctx) }() }
	run(batcher.Run)
	run(botBatcher.Run)
	run(ch.Run)
	run(func(ctx context.Context) { pruneSalts(ctx, mdb) })
	if cfg.GeoAutoUpdate {
		u := &geo.Updater{Dir: filepath.Join(cfg.DataDir, "geo"), URLs: geo.DBIPURLs, Reader: geoReader}
		run(u.Run)
	}

	authSvc := &auth.Service{Meta: mdb, Registration: cfg.Registration, BaseURL: cfg.BaseURL}
	if cfg.SMTP.Host != "" { // keep Mail a true nil interface when e-mail is off
		authSvc.Mail = &mail.SMTP{Host: cfg.SMTP.Host, Port: cfg.SMTP.Port, User: cfg.SMTP.User, Password: cfg.SMTP.Password, From: cfg.SMTP.From}
	}
	pk, err := passkey.New(cfg.BaseURL, mdb)
	if err != nil {
		log.Printf("passkeys disabled: %v", err)
		pk = nil
	}
	mux := http.NewServeMux()
	mux.Handle("/api/", api.NewRouter(api.Deps{Meta: mdb, Auth: authSvc, BaseURL: cfg.BaseURL, Trusted: cfg.TrustedProxies, Passkeys: pk, MaxSites: cfg.MaxSites, RetentionMonths: cfg.RetentionMonths,
		Hits: hdb, Stats: hdb, OnSitesChanged: func() {
			if err := ch.RefreshSites(context.Background()); err != nil {
				log.Printf("refresh sites: %v", err)
			}
		},
	}))
	mux.Handle("/api/e", ch)
	mux.Handle("/px.gif", ch)
	mux.Handle("/a.js", ch)
	mux.Handle("/", web.Handler(web.Options{BaseURL: cfg.BaseURL, Registration: cfg.Registration, MaxSites: cfg.MaxSites, DemoURL: cfg.DemoURL, SelfSite: cfg.SelfSite, NoLanding: !cfg.Landing, Legal: web.Legal{Name: cfg.LegalName, Publisher: cfg.LegalPublisher, Address: cfg.LegalAddress, Email: cfg.LegalEmail, Host: cfg.LegalHost, Individual: cfg.LegalIndividual}, SessionCookie: auth.SessionCookie}))
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, r *http.Request) {
		hctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
		defer cancel()
		st := map[string]any{"status": "ok", "dropped": batcher.Dropped()}
		code := http.StatusOK
		if err := hdb.Ping(hctx); err != nil {
			st["status"], st["clickhouse"], code = "degraded", err.Error(), http.StatusServiceUnavailable
		}
		if err := batcher.LastError(); err != nil {
			st["last_insert_error"] = err.Error()
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(code)
		json.NewEncoder(w).Encode(st)
	})
	srv := &http.Server{Addr: cfg.Listen, Handler: mux, ReadHeaderTimeout: 10 * time.Second}
	go func() {
		<-ctx.Done()
		sctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		srv.Shutdown(sctx)
	}()
	log.Printf("listening on %s", cfg.Listen)
	if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
		return err
	}
	stop()
	wg.Wait() // lets the batcher flush its last hits
	return nil
}

// waitMigrate retries while ClickHouse is still starting.
func waitMigrate(ctx context.Context, h *hits.Store) error {
	var err error
	for i := 0; i < 30; i++ {
		if err = h.Migrate(ctx); err == nil {
			return nil
		}
		log.Printf("waiting for clickhouse: %v", err)
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(2 * time.Second):
		}
	}
	return err
}

// pruneSalts deletes daily salts older than two days, once a day.
func pruneSalts(ctx context.Context, m *meta.Store) {
	for {
		m.PruneSalts(ctx, time.Now().UTC().AddDate(0, 0, -1))
		select {
		case <-ctx.Done():
			return
		case <-time.After(6 * time.Hour):
		}
	}
}
