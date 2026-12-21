-- +goose Up

-- A flower can only be watered once per day regardless of who does it.
CREATE UNIQUE INDEX idx_waterings_flower_date_unique ON waterings(user_flower_id, watered_date);

-- +goose Down

DROP INDEX IF EXISTS idx_waterings_flower_date_unique;
