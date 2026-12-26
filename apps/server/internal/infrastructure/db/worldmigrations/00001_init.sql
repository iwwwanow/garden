-- +goose Up

CREATE TABLE world_flowers (
    id             INTEGER PRIMARY KEY AUTOINCREMENT,
    user_flower_id INTEGER NOT NULL UNIQUE,
    position_x     REAL NOT NULL,
    position_z     REAL NOT NULL,
    created_at     TEXT NOT NULL
);

CREATE TABLE world_meta (
    key   TEXT PRIMARY KEY,
    value TEXT NOT NULL
);

-- +goose Down

DROP TABLE IF EXISTS world_meta;
DROP TABLE IF EXISTS world_flowers;
