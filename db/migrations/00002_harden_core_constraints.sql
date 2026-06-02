-- +goose Up
ALTER TABLE orders
  ADD CONSTRAINT orders_status_check
  CHECK (status IN ('pending', 'waiting_payment', 'paid', 'processing', 'completed', 'cancelled'));

ALTER TABLE payments
  ADD CONSTRAINT payments_status_check
  CHECK (status IN ('waiting_payment', 'paid', 'failed', 'expired', 'refunded'));

ALTER TABLE payments
  ADD CONSTRAINT payments_method_check
  CHECK (method IN ('qris'));

CREATE INDEX idx_products_category_active_created_at
  ON products(category_id, is_active, created_at DESC);

-- +goose Down
DROP INDEX IF EXISTS idx_products_category_active_created_at;

ALTER TABLE payments DROP CONSTRAINT IF EXISTS payments_method_check;
ALTER TABLE payments DROP CONSTRAINT IF EXISTS payments_status_check;
ALTER TABLE orders DROP CONSTRAINT IF EXISTS orders_status_check;
