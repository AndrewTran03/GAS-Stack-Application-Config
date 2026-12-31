-- +goose Up
-- +goose StatementBegin
INSERT IGNORE INTO products (id, name, price, is_perishable, created_at, last_updated_at, category) VALUES
  ('prod-1', 'Honeycrisp Apples', 2.99, TRUE, '2026-12-01 09:00:00.000', '2026-12-01 09:00:00.000', 'FRUIT'),
  ('prod-2', 'Organic Baby Spinach', 3.49, TRUE, '2026-12-01 09:00:00.000', '2026-12-01 09:00:00.000', 'VEGETABLE'),
  ('prod-3', 'Whole Wheat Sourdough', 4.99, TRUE, '2026-12-01 09:00:00.000', '2026-12-01 09:00:00.000', 'GRAIN'),
  ('prod-4', 'Greek Plain Yogurt', 5.49, TRUE, '2026-12-01 09:00:00.000', '2026-12-01 09:00:00.000', 'DAIRY'),
  ('prod-5', 'Extra Virgin Olive Oil', 12.99, FALSE, '2026-12-01 09:00:00.000', '2026-12-01 09:00:00.000', 'MISC.');
-- +goose StatementEnd

-- +goose StatementBegin
INSERT IGNORE INTO space_rows (id, mission, company, location, date, time, rocket, price, successful) VALUES
  ('space-1', 'Starlink-15 (v1.0)', 'SpaceX', 'Cape Canaveral, FL, USA', '2020-10-24 00:00:00.000', '15:31:00 UTC', 'Falcon 9', 50000000.00, TRUE),
  ('space-2', 'Artemis I', 'NASA', 'Kennedy Space Center, FL, USA', '2022-11-16 00:00:00.000', '06:47:44 UTC', 'SLS Block 1', 2000000000.00, TRUE),
  ('space-3', 'CAPSTONE', 'Rocket Lab', 'Mahia Peninsula, New Zealand', '2022-06-28 00:00:00.000', '09:55:52 UTC', 'Electron', 7500000.00, TRUE),
  ('space-4', 'NS-23', 'Blue Origin', 'Van Horn, TX, USA', '2022-09-12 00:00:00.000', '14:27:00 UTC', 'New Shepard', 28000000.00, FALSE);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DELETE FROM products WHERE id IN ('prod-1', 'prod-2', 'prod-3', 'prod-4', 'prod-5');
-- +goose StatementEnd

-- +goose StatementBegin
DELETE FROM space_rows WHERE id IN ('space-1', 'space-2', 'space-3', 'space-4');
-- +goose StatementEnd
