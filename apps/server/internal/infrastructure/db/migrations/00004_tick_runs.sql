-- +goose Up

CREATE TABLE tick_runs (
    date         TEXT PRIMARY KEY,
    processed_at TEXT NOT NULL
);

-- +goose Down

DROP TABLE IF EXISTS tick_runs;
