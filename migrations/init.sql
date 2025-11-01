-- Init migration for go-url-shortener
CREATE TABLE IF NOT EXISTS urls (
    id SERIAL PRIMARY KEY,
    code TEXT NOT NULL UNIQUE,
    original TEXT NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    expire_at TIMESTAMPTZ NULL,
    visits BIGINT NOT NULL DEFAULT 0
);

CREATE INDEX IF NOT EXISTS idx_urls_code ON urls(code);
