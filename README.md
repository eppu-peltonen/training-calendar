# training-calendar

A personal web app that pulls data from the Garmin Personal API into SQLite
and shows it as day, week, month and year views with totals since Garmin doesn't give you a simple week-view. It keeps planned sessions and matches them to the
activities that completed them.

## Screenshots

The screenshots show made-up training, not anyone's real data.

The week on a desktop, with time in heart rate zones, the week's sessions and its plans:

![The week view on a desktop](docs/screenshots/week-desktop.png)

On the phone, the week, the month and a day:

<p>
  <img src="docs/screenshots/week-phone.png" alt="The week view on a phone" width="260">
  <img src="docs/screenshots/month-phone.png" alt="The month view on a phone" width="260">
  <img src="docs/screenshots/day-phone.png" alt="A day on a phone, with its session, plan and night" width="260">
</p>

The month and the year on a desktop:

![The month view on a desktop](docs/screenshots/month-desktop.png)

![The year view on a desktop](docs/screenshots/year-desktop.png)

## Features

- Opens on this week; move between weeks, months and years, and refresh to sync now.
- Week totals (sessions done and planned, distance, duration, calories) with time in heart rate
  zones 1–5; a month grid with a summary per week; a year of twelve monthly totals with a bar
  per month. The per-sport breakdown of a week or month is one tap away.
- A day view with its sessions done and planned, and that night's sleep, HRV and resting heart
  rate.
- Session details: sport, start time, duration, distance, heart rate, pace or speed, ascent,
  calories, zones, training effect and an effort mark of five dots.
- A free-text note on a completed session, and excluding a bad activity from totals (it stays
  visible, marked as excluded).
- Planned sessions: add, edit, move (drag by touch or mouse, or pick a date) and delete, and
  copy a whole week of plans to another week.
- Plans are matched automatically to activities of the same sport on the same day; a match can
  be changed or removed by hand. Past plans with no match show as missed.
- Sync status with the time and reason of a failed sync, and a warning before the Garmin key
  expires.
- Finnish or English, and a light, dark or system theme.
- Installs on the iPhone home screen; a long-lived login means logging in once.
- A daily database snapshot, taken without anything to do.

## How it's built

Go only, built as one static binary with the templates, CSS, JavaScript and migrations
embedded. The server uses the standard library's `net/http` and `html/template` and renders
HTML for [htmx](https://htmx.org), the only frontend dependency, vendored as one file. The CSS
is hand-written and follows Material Design 3. Data lives in SQLite through
`modernc.org/sqlite` (pure Go, no cgo), and `golang.org/x/crypto` provides argon2id for the
password and autocert for HTTPS certificates. Those are the only two direct Go dependencies.
Keeping dependencies this few is deliberate; the reasons are in the Decisions section of
[`docs/plan.md`](docs/plan.md#decisions).

## Status: Garmin data

The Garmin field mapping and the fixtures in `testdata/garmin/` are synthetic: they have not
yet been checked against the real Personal API. [`docs/garmin-fields.md`](docs/garmin-fields.md)
records what is assumed and what still has to be measured.

## Requirements

- Go at the version in `go.mod` (1.24 or newer).
- [golangci-lint](https://golangci-lint.run), only to contribute.
- A Garmin Personal API key, created in Garmin Connect's settings.

## Running locally

```sh
go build -o training-calendar .
./training-calendar hash-password
```

`hash-password` reads one line, the login password (at least 16 characters), on standard input
and prints its hash. Set the environment and start the server:

```sh
export GARMIN_API_KEY=replace-with-the-key
export GARMIN_KEY_EXPIRES=2027-11-30
export LOGIN_PASSWORD_HASH='<what hash-password printed>'
./training-calendar        # or: ./training-calendar serve
```

With `DOMAIN` unset the app serves plain HTTP on `ADDR`, by default
`http://localhost:8080`. It syncs from Garmin at start and every 30 minutes; the pages work
without reaching Garmin, and a failed sync shows in the app.

To fetch activities into the database once and exit:

```sh
GARMIN_API_KEY=replace-with-the-key ./training-calendar sync
```

`sync` needs only `GARMIN_API_KEY` and, optionally, `DB_PATH`.

## Configuration

| Variable | Required | Default | What it does |
| --- | --- | --- | --- |
| `GARMIN_API_KEY` | `serve` and `sync` | none | The personal API key from Garmin Connect's settings. |
| `LOGIN_PASSWORD_HASH` | `serve` | none | The login password's hash, as `hash-password` prints it. |
| `GARMIN_KEY_EXPIRES` | `serve` | none | The date the Garmin key expires, `YYYY-MM-DD`; the app warns before it. |
| `DOMAIN` | no | unset | When set, serve HTTPS for this name on :443 (and :80 for Let's Encrypt and redirects). |
| `ADDR` | no | `localhost:8080` | Where to serve plain HTTP when `DOMAIN` is unset. |
| `DB_PATH` | no | `training-calendar.db` | The SQLite database file. |
| `SNAPSHOT_DIR` | no | `snapshots/` next to the database | Where daily snapshots go. |

Certificates from Let's Encrypt are kept in `autocert/` next to the database.
[`deploy/env.example`](deploy/env.example) shows a server's settings with placeholder values.

## Deploying

The app runs as one binary under systemd on a VPS. With `DOMAIN` set it serves HTTPS itself
with certificates from Let's Encrypt. It writes a database snapshot once a day and keeps 30,
and the provider's backup copies them off the host. [`docs/deploy.md`](docs/deploy.md) covers
installing, rotating the Garmin key and restoring a snapshot.

## Development

Run these before calling a change done:

```sh
go test ./...
golangci-lint run
golangci-lint fmt --diff
```

The tests use a fake Garmin server and the fixtures in `testdata/garmin/`, with no network.
What has to be checked by hand on the iPhone is listed in
[`docs/manual-checks.md`](docs/manual-checks.md).

`main.go` and `serve.go` hold the commands and the wiring. `internal/garmin` is the Personal API
client, `internal/garminsync` syncs it into the database, and `internal/store` is SQLite with
its migrations. `internal/diary` decides dates, periods, totals, plan matching and the effort
mark. `internal/web` holds the handlers, templates and static files. `internal/auth` handles
the password, sessions and CSRF tokens, `internal/backup` the daily snapshots, and
`internal/locale` number, duration and date formats.

Changes are built from GitHub issues labelled `factory`, as [`CLAUDE.md`](CLAUDE.md) describes.

## Documentation

- [`docs/plan.md`](docs/plan.md): who the app is for, what the first version does, what is out
  of scope, and each decision with who made it and why.
- [`docs/spec.md`](docs/spec.md): the starting spec, with the views, data, sync rules and build
  order.
- [`docs/deploy.md`](docs/deploy.md): installing on the VPS, running behind a reverse proxy,
  rotating the Garmin key and restoring a snapshot.
- [`docs/garmin-fields.md`](docs/garmin-fields.md): what a Garmin activity carries and what is
  still to be measured.
- [`docs/manual-checks.md`](docs/manual-checks.md): the checks done by hand on the iPhone.
