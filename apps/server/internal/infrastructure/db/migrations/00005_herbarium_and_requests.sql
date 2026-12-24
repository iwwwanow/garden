-- +goose Up

ALTER TABLE user_flowers ADD COLUMN dried_at TEXT;
ALTER TABLE user_flowers ADD COLUMN is_hidden INTEGER NOT NULL DEFAULT 0;

CREATE TABLE watering_requests (
    id                   INTEGER PRIMARY KEY AUTOINCREMENT,
    user_flower_id       INTEGER NOT NULL REFERENCES user_flowers(id),
    requested_by_user_id INTEGER NOT NULL REFERENCES users(id),
    requested_date       TEXT NOT NULL,
    created_at           TEXT NOT NULL,
    UNIQUE (user_flower_id, requested_by_user_id, requested_date)
);

-- +goose Down

DROP TABLE IF EXISTS watering_requests;
ALTER TABLE user_flowers DROP COLUMN is_hidden;
ALTER TABLE user_flowers DROP COLUMN dried_at;
