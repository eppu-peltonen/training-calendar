// Command training-calendar serves the training diary as server-rendered HTML and syncs it
// from Garmin.
//
// Usage:
//
//	training-calendar [serve]   serve the diary on ADDR (default localhost:8080)
//	training-calendar sync      fetch activities from Garmin into the database
//
// DB_PATH names the database file (default training-calendar.db). sync needs GARMIN_API_KEY,
// the personal API key from Garmin Connect's settings.
package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"net/http"
	"os"
	"time"
	_ "time/tzdata" // the user's zone works on any host

	"training-calendar/internal/diary"
	"training-calendar/internal/garmin"
	"training-calendar/internal/garminsync"
	"training-calendar/internal/store"
	"training-calendar/internal/web"
)

// homeZone is where the user lives; it decides what "today" is.
const homeZone = "Europe/Helsinki"

func main() {
	if err := run(context.Background(), os.Args[1:]); err != nil {
		log.Fatal(err)
	}
}

func run(ctx context.Context, args []string) error {
	cmd := "serve"
	if len(args) > 0 {
		cmd = args[0]
	}
	if cmd != "serve" && cmd != "sync" {
		return fmt.Errorf("unknown command %q; use serve or sync", cmd)
	}
	home, err := time.LoadLocation(homeZone)
	if err != nil {
		return err
	}
	today := func() diary.Date { return diary.DateOf(time.Now().In(home)) }
	db, err := store.Open(ctx, envOr("DB_PATH", "training-calendar.db"))
	if err != nil {
		return err
	}
	defer func() { _ = db.Close() }()
	if cmd == "sync" {
		return syncNow(ctx, db, today())
	}
	return serve(db, today)
}

func syncNow(ctx context.Context, db *store.Store, today diary.Date) error {
	key := os.Getenv("GARMIN_API_KEY")
	if key == "" {
		return errors.New("set GARMIN_API_KEY to the personal API key from Garmin Connect's settings")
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

func serve(db *store.Store, today func() diary.Date) error {
	addr := envOr("ADDR", "localhost:8080")
	srv := &http.Server{
		Addr:              addr,
		Handler:           web.New(db, today),
		ReadHeaderTimeout: 10 * time.Second,
	}
	log.Printf("listening on http://%s", addr)
	return srv.ListenAndServe()
}

func envOr(name, fallback string) string {
	if v := os.Getenv(name); v != "" {
		return v
	}
	return fallback
}
