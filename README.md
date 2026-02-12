# Go Scrapper

Production-ready web scraping skeleton in Go with Colly, Chromedp, Postgres, Redis, and Gin.

## Quick start

1. Copy env file:

```
cp .env.example .env
```

2. Start dependencies:

```
docker compose up -d
```

3. Apply migrations (use your preferred tool):

- Run the SQL in [db/migrations/001_init.sql](db/migrations/001_init.sql)

4. Run the API:

```
go run ./cmd/api
```

5. Run the scraper worker:

```
go run ./cmd/scraper
```

## Notes

- Scraping runs on a schedule, not via API requests.
- Sources are pluggable. Add new ones under [internal/scraper/sources](internal/scraper/sources).
- Deduplication uses Redis SETNX with TTL.
