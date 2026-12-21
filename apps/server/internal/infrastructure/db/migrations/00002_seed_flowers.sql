-- +goose Up

INSERT INTO flowers (season, image_path, created_at) VALUES
    (1, 'flowers/season1_rose.png', '1970-01-01T00:00:00Z'),
    (1, 'flowers/season1_tulip.png', '1970-01-01T00:00:00Z'),
    (1, 'flowers/season1_daisy.png', '1970-01-01T00:00:00Z');

-- +goose Down

DELETE FROM flowers WHERE season = 1;
