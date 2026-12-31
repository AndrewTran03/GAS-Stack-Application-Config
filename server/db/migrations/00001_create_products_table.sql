-- +goose Up
-- +goose StatementBegin
CREATE TABLE IF NOT EXISTS products (
  id VARCHAR(64) PRIMARY KEY,
  name VARCHAR(255) NOT NULL,
  price DECIMAL(10, 2) NOT NULL,
  is_perishable BOOLEAN NOT NULL DEFAULT TRUE,
  created_at DATETIME(3) NOT NULL,
  last_updated_at DATETIME(3) NOT NULL,
  category ENUM('FRUIT', 'VEGETABLE', 'GRAIN', 'DAIRY', 'MISC.') NOT NULL
);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE IF EXISTS products;
-- +goose StatementEnd
