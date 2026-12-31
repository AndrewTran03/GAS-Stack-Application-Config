-- +goose Up
-- +goose StatementBegin
CREATE TABLE IF NOT EXISTS space_rows (
  id VARCHAR(64) PRIMARY KEY,
  mission VARCHAR(255) NOT NULL,
  company VARCHAR(255) NOT NULL,
  location VARCHAR(255) NOT NULL,
  date DATETIME(3) NOT NULL,
  time VARCHAR(64) NOT NULL,
  rocket VARCHAR(255) NOT NULL,
  price DECIMAL(15, 2) NOT NULL,
  successful BOOLEAN NOT NULL DEFAULT FALSE
);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE IF EXISTS space_rows;
-- +goose StatementEnd
