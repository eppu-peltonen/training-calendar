// Command training-calendar serves the training diary as server-rendered HTML and syncs it
// from Garmin.
//
// Usage:
//
//	training-calendar [serve]        serve the diary and sync it every 30 minutes
//	training-calendar sync           fetch activities from Garmin into the database once
//	training-calendar hash-password  read a password on standard input and print its hash
//
// DB_PATH names the database file (default training-calendar.db). serve and sync need
// GARMIN_API_KEY, the personal API key from Garmin Connect's settings. serve also needs the
// variables described in serveConfigFromEnv; docs/deploy.md shows them in use.
package main

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"io"
	"log"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"
	_ "time/tzdata" // the user's zone works on any host

	"training-calendar/internal/auth"
	"training-calendar/internal/diary"
	"training-calendar/internal/garmin"
	"training-calendar/internal/garminsync"
	"training-calendar/internal/store"
)

// homeZone is where the user lives; it decides what "today" is.
const homeZone = "Europe/Helsinki"

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	err := run(ctx, os.Args[1:])
	stop()
	if err != nil {
		log.Fatal(err)
	}
}

func run(ctx context.Context, args []string) error {
	cmd := "serve"
	if len(args) > 0 {
		cmd = args[0]
	}
	var cfg serveConfig
	switch cmd {
	case "hash-password":
		return hashPassword(os.Stdin, os.Stdout)
	case "serve":
		var err error
		if cfg, err = serveConfigFromEnv(); err != nil {
			return err
		}
	case "sync":
	default:
		return fmt.Errorf("unknown command %q; use serve, sync or hash-password", cmd)
	}
	home, err := time.LoadLocation(homeZone)
	if err != nil {
		return err
	}
	clock := diary.Clock{Now: time.Now, Home: home}
	db, err := store.Open(ctx, dbPath())
	if err != nil {
		return err
	}
	defer func() { _ = db.Close() }()
	if cmd == "sync" {
		return syncNow(ctx, db, clock.Today())
	}
	return serve(ctx, db, clock, cfg)
}

func syncNow(ctx context.Context, db *store.Store, today diary.Date) error {
	key, err := garminKey()
	if err != nil {
		return err
	}
	client := garmin.New(garmin.Config{BaseURL: garmin.BaseURL, Key: key})
	res, err := garminsync.Run(ctx, client, db, today)
	if err != nil {
		return err
	}
	log.Printf("synced %d activities from %s to %s; the oldest is from %s",
		res.Fetched, res.Window.From, res.Window.To, res.Oldest)
	return nil
}

// hashPassword reads one line from in and writes its hash, for LOGIN_PASSWORD_HASH, to out.
func hashPassword(in io.Reader, out io.Writer) error {
	line, err := bufio.NewReader(in).ReadString('\n')
	if err != nil && !errors.Is(err, io.EOF) {
		return err
	}
	h, err := auth.NewHash(strings.TrimRight(line, "\r\n"))
	if err != nil {
		return err
	}
	_, err = fmt.Fprintln(out, h)
	return err
}

func garminKey() (string, error) {
	key := os.Getenv("GARMIN_API_KEY")
	if key == "" {
		return "", errors.New("set GARMIN_API_KEY to the personal API key from Garmin Connect's settings")
	}
	return key, nil
}

func dbPath() string { return envOr("DB_PATH", "training-calendar.db") }

func envOr(name, fallback string) string {
	if v := os.Getenv(name); v != "" {
		return v
	}
	return fallback
}
