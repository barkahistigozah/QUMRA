-- +goose Up
CREATE UNIQUE INDEX IF NOT EXISTS idx_payments_order_id_unique
  ON payments(order_id);

-- +goose Down
DROP INDEX IF EXISTS idx_payments_order_id_unique;
