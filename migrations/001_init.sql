-- +goose Up
CREATE TABLE IF NOT EXISTS links (
    code VARCHAR(10) PRIMARY KEY,
    original_url TEXT NOT NULL UNIQUE
);

-- +goose Down
DROP TABLE IF EXISTS links;
