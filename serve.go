package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"log/slog"
	"net/http"
	"os"
	"path/filepath"
	"time"

	"golang.org/x/crypto/acme/autocert"

	"training-calendar/internal/auth"
	"training-calendar/internal/backup"
	"training-calendar/internal/diary"
	"training-calendar/internal/garmin"
	"training-calendar/internal/garminsync"
	"training-calendar/internal/store"
	"training-calendar/internal/web"
)

const (
	syncInterval = 30 * time.Minute
	// backupCheck is how often the server checks whether today's snapshot is taken.
	backupCheck = time.Hour
)

// serveConfig is what serve reads from the environment.
type serveConfig struct {
	password    auth.Hash  // LOGIN_PASSWORD_HASH, from hash-password
	garminKey   string     // GARMIN_API_KEY
	keyExpires  diary.Date // GARMIN_KEY_EXPIRES, YYYY-MM-DD as Garmin Connect shows it
	domain      string     // DOMAIN: serve HTTPS for it on :443 and :80; unset serves HTTP on addr
	addr        string     // ADDR, without DOMAIN (default localhost:8080)
	snapshotDir string     // SNAPSHOT_DIR (default "snapshots" next to the database)
	certDir     string     // where autocert keeps certificates: "autocert" next to the database
}

func serveConfigFromEnv() (serveConfig, error) {
	var cfg serveConfig
	var err error
	if cfg.garminKey, err = garminKey(); err != nil {
		return cfg, err
	}
	if cfg.password, err = auth.ParseHash(os.Getenv("LOGIN_PASSWORD_HASH")); err != nil {
		return cfg, fmt.Errorf("set LOGIN_PASSWORD_HASH to what `training-calendar hash-password` prints: %w", err)
	}
	if cfg.keyExpires, err = diary.ParseDate(os.Getenv("GARMIN_KEY_EXPIRES")); err != nil {
		return cfg, fmt.Errorf("set GARMIN_KEY_EXPIRES to the date the Garmin key expires, as Garmin Connect's settings show it: %w", err)
	}
	dir := filepath.Dir(dbPath())
	cfg.domain = os.Getenv("DOMAIN")
	cfg.addr = envOr("ADDR", "localhost:8080")
	cfg.snapshotDir = envOr("SNAPSHOT_DIR", filepath.Join(dir, "snapshots"))
	cfg.certDir = filepath.Join(dir, "autocert")
	return cfg, nil
}

// serve syncs and snapshots on schedule and serves the app until ctx is done.
func serve(ctx context.Context, db *store.Store, clock diary.Clock, cfg serveConfig) error {
	if err := db.SetKeyExpiry(ctx, cfg.keyExpires); err != nil {
		return fmt.Errorf("record the key expiry: %w", err)
	}
	client := garmin.New(garmin.Config{BaseURL: garmin.BaseURL, Key: cfg.garminKey})
	syncer := garminsync.NewSyncer(client, db, clock)
	go every(ctx, syncInterval, func(ctx context.Context) {
		if err := syncer.Sync(ctx); err != nil {
			slog.Warn("scheduled sync from Garmin", "err", err)
		}
	})
	go every(ctx, backupCheck, func(ctx context.Context) {
		if err := backup.SnapshotIfDue(ctx, db, cfg.snapshotDir, clock.Now()); err != nil {
			slog.Error("daily snapshot", "dir", cfg.snapshotDir, "err", err)
		}
	})
	app := web.New(web.Config{Store: db, Clock: clock, Password: cfg.password, Sync: syncer.Sync})
	if cfg.domain == "" {
		log.Printf("listening on http://%s", cfg.addr)
		return listen(ctx, server(cfg.addr, app), nil)
	}
	certs := &autocert.Manager{
		Prompt:     autocert.AcceptTOS,
		HostPolicy: autocert.HostWhitelist(cfg.domain),
		Cache:      autocert.DirCache(cfg.certDir),
	}
	https := server(":443", app)
	https.TLSConfig = certs.TLSConfig()
	log.Printf("listening on https://%s", cfg.domain)
	// Port 80 answers Let's Encrypt's challenges and sends everything else to HTTPS.
	return listen(ctx, https, server(":80", certs.HTTPHandler(nil)))
}

// every calls do at once and then every interval until ctx is done.
func every(ctx context.Context, interval time.Duration, do func(context.Context)) {
	tick := time.NewTicker(interval)
	defer tick.Stop()
	for {
		do(ctx)
		select {
		case <-ctx.Done():
			return
		case <-tick.C:
		}
	}
}

func server(addr string, h http.Handler) *http.Server {
	return &http.Server{Addr: addr, Handler: h, ReadHeaderTimeout: 10 * time.Second, IdleTimeout: 2 * time.Minute}
}

// listen serves app, over TLS when it has a TLS config, and also plain when plain is not nil,
// until one of them fails or ctx is done; then it shuts both down.
func listen(ctx context.Context, app, plain *http.Server) error {
	servers := []*http.Server{app}
	failed := make(chan error, 2)
	go func() {
		if app.TLSConfig != nil {
			failed <- app.ListenAndServeTLS("", "")
		} else {
			failed <- app.ListenAndServe()
		}
	}()
	if plain != nil {
		servers = append(servers, plain)
		go func() { failed <- plain.ListenAndServe() }()
	}
	var err error
	select {
	case err = <-failed:
		err = fmt.Errorf("serve (check that the port is free and, for 80 and 443, that the service may bind it as docs/deploy.md shows): %w", err)
	case <-ctx.Done():
	}
	shutdown, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	for _, s := range servers {
		err = errors.Join(err, s.Shutdown(shutdown))
	}
	return err
}
