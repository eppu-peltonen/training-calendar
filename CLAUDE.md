# training-calendar

## What this is

A personal web app that pulls the author's training from the Garmin Personal API into SQLite and shows it as day, week, month and year views with totals, modelled on Polar Flow's diary, used mostly as an installed app on an iPhone. It is built in Go only: the server renders HTML for htmx, styled with hand-written CSS that follows Material Design 3, and uses very few dependencies. It keeps planned sessions and matches them to the activities that completed them, and it puts accurate synced data and correct totals ahead of polish. Who uses it, what the first version does, what is out of scope and each decision, with who made it and why, are in [`docs/plan.md`](docs/plan.md).

## Working with Paja

Paja builds changes here from GitHub issues labelled `factory`: an agent writes the change, Vasara runs the commands in `.paja/checks`, and independent reviewer agents decide whether it lands. Paja's settings for this repository are in `.paja/`, read from the default branch.

Run these before saying a change is done:

```sh
go test ./...
golangci-lint run
golangci-lint fmt --diff
```

`golangci-lint run` holds the function budgets: `funlen` for lines and statements, `gocognit` and `gocyclo` for complexity, with the thresholds in `.golangci.yml`. A function that goes over gets split, not a `//nolint` or a higher threshold.
