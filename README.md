# Watari

## Architecture
<div align="center">
    <picture>
        <!-- <source media="(prefers-color-scheme: light)" srcset="./docs/architecture-light.png"> -->
        <!-- <source media="(prefers-color-scheme: dark)" srcset="./docs/architecture-dark.png"> -->
        <img src="./docs/architecture-light.png" style="max-width: 100%;">
    </picture>
</div>

## Layout
```
cmd/
    pipeline/   one-shot scrape, then exit (for schedulers)
    daemon/     long-running process (scrapes on fixed intervals)
    scrape/     dev tool: scrape and print results (no db)
internal/
    backoff/    retry with exponential backoff + jitter
    daemon/     interval task scheduling
    models/     leaderboard, user and site types
    parser/     html parsing helpers
    pipeline/   config + env loading, scrape + store runs
    scraper/    http client and leaderboard scrapers
    sqlcgen/    sqlc-generated queries
    store/      db connection and writes
    testdb/     postgres test container for integration tests
db/queries.sql            sqlc query source
supabase/migrations/      schema migrations
```

## Usage

```bash
go run ./cmd/pipeline
go run ./cmd/daemon [-global-interval duration] [-monthly-interval duration]
go run ./cmd/scrape [-v] [-iters int]
```
