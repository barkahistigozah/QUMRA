-- +goose Up
ALTER TABLE users
  ADD COLUMN is_active boolean NOT NULL DEFAULT true;

ALTER TABLE products
  ALTER COLUMN price TYPE bigint;

ALTER TABLE orders
  ALTER COLUMN total_amount TYPE bigint;

ALTER TABLE order_items
  ALTER COLUMN unit_price TYPE bigint,
  ALTER COLUMN subtotal TYPE bigint;

ALTER TABLE payments
  ALTER COLUMN amount TYPE bigint;

ALTER TABLE expenses
  ALTER COLUMN amount TYPE bigint;

CREATE UNIQUE INDEX idx_users_lower_email ON users (lower(email));
CREATE INDEX idx_audit_logs_created_at ON audit_logs(created_at DESC);
CREATE INDEX idx_audit_logs_user_id ON audit_logs(user_id);
CREATE INDEX idx_audit_logs_order_id ON audit_logs(order_id);

CREATE TABLE auth_sessions (
  id uuid PRIMARY KEY,
  user_id uuid NOT NULL REFERENCES users(id) ON DELETE CASCADE,
  expires_at timestamptz NOT NULL,
  revoked_at timestamptz,
  created_at timestamptz NOT NULL DEFAULT now()
);

CREATE INDEX idx_auth_sessions_user_id ON auth_sessions(user_id);
CREATE INDEX idx_auth_sessions_active ON auth_sessions(id, expires_at)
  WHERE revoked_at IS NULL;

-- +goose Down
DROP INDEX IF EXISTS idx_auth_sessions_active;
DROP INDEX IF EXISTS idx_auth_sessions_user_id;
DROP TABLE IF EXISTS auth_sessions;

DROP INDEX IF EXISTS idx_audit_logs_order_id;
DROP INDEX IF EXISTS idx_audit_logs_user_id;
DROP INDEX IF EXISTS idx_audit_logs_created_at;
DROP INDEX IF EXISTS idx_users_lower_email;

ALTER TABLE expenses
  ALTER COLUMN amount TYPE integer;

ALTER TABLE payments
  ALTER COLUMN amount TYPE integer;

ALTER TABLE order_items
  ALTER COLUMN unit_price TYPE integer,
  ALTER COLUMN subtotal TYPE integer;

ALTER TABLE orders
  ALTER COLUMN total_amount TYPE integer;

ALTER TABLE products
  ALTER COLUMN price TYPE integer;

ALTER TABLE users
  DROP COLUMN IF EXISTS is_active;
