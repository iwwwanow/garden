-- +goose Up

CREATE TABLE users (
    id            INTEGER PRIMARY KEY AUTOINCREMENT,
    username      TEXT NOT NULL UNIQUE,
    password_hash TEXT NOT NULL,
    first_name    TEXT NOT NULL DEFAULT '',
    telegram_id   TEXT UNIQUE,
    fd_balance    INTEGER NOT NULL DEFAULT 0,
    created_at    TEXT NOT NULL
);

CREATE TABLE flowers (
    id         INTEGER PRIMARY KEY AUTOINCREMENT,
    season     INTEGER NOT NULL DEFAULT 1,
    image_path TEXT NOT NULL,
    created_at TEXT NOT NULL
);

CREATE TABLE user_flowers (
    id              INTEGER PRIMARY KEY AUTOINCREMENT,
    user_id         INTEGER NOT NULL REFERENCES users(id),
    flower_id       INTEGER NOT NULL REFERENCES flowers(id),
    day             INTEGER NOT NULL DEFAULT 1,
    last_watered_at TEXT,
    is_dried        INTEGER NOT NULL DEFAULT 0,
    created_at      TEXT NOT NULL
);

CREATE TABLE waterings (
    id                   INTEGER PRIMARY KEY AUTOINCREMENT,
    user_flower_id       INTEGER NOT NULL REFERENCES user_flowers(id),
    watered_by_user_id   INTEGER NOT NULL REFERENCES users(id),
    watered_date         TEXT NOT NULL,
    UNIQUE (user_flower_id, watered_by_user_id, watered_date)
);

CREATE TABLE seeds (
    id        INTEGER PRIMARY KEY AUTOINCREMENT,
    user_id   INTEGER NOT NULL REFERENCES users(id),
    flower_id INTEGER NOT NULL REFERENCES flowers(id),
    quantity  INTEGER NOT NULL DEFAULT 0,
    UNIQUE (user_id, flower_id)
);

CREATE TABLE notifications (
    id         INTEGER PRIMARY KEY AUTOINCREMENT,
    user_id    INTEGER NOT NULL REFERENCES users(id),
    type       TEXT NOT NULL,
    payload    TEXT NOT NULL DEFAULT '{}',
    is_read    INTEGER NOT NULL DEFAULT 0,
    created_at TEXT NOT NULL
);

CREATE INDEX idx_user_flowers_user_id ON user_flowers(user_id);
CREATE INDEX idx_waterings_user_flower_date ON waterings(user_flower_id, watered_date);
CREATE INDEX idx_notifications_user_id ON notifications(user_id, is_read);

-- +goose Down

DROP TABLE IF EXISTS notifications;
DROP TABLE IF EXISTS seeds;
DROP TABLE IF EXISTS waterings;
DROP TABLE IF EXISTS user_flowers;
DROP TABLE IF EXISTS flowers;
DROP TABLE IF EXISTS users;
