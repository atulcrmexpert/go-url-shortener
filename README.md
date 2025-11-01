# go-url-shortener

A simple URL shortener written in Go using Gorilla Mux and PostgreSQL.

## Features
- Shorten URLs with generated short codes
- Optional custom code
- Redirect using short code
- Visit counting
- PostgreSQL backend

## Requirements
- Go 1.20+
- PostgreSQL
- `DATABASE_URL` environment variable (e.g. `postgres://user:pass@localhost:5432/dbname?sslmode=disable`)

## Quick start
1. Create a PostgreSQL database.
2. Set `DATABASE_URL` environment variable:
   ```bash
   export DATABASE_URL="postgres://user:pass@localhost:5432/go_shortener?sslmode=disable"
   ```
3. Run the DB migration:
   ```bash
   psql "$DATABASE_URL" -f migrations/init.sql
   ```
4. Build and run:
   ```bash
   go build -o bin/server .
   ./bin/server
   ```
5. API
   - POST `/api/shorten` JSON body: `{ "url": "https://example.com", "custom": "mycode" }`
   - GET `/{code}` will redirect to original URL.

## Notes
- This project is intended as a learning/demo project. Do not use it as-is in production without security/hardening and rate-limiting.
