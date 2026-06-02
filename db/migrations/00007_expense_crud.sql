-- +goose Up
ALTER TABLE expenses
ADD COLUMN IF NOT EXISTS updated_at timestamptz NOT NULL DEFAULT now(),
ADD COLUMN IF NOT EXISTS deleted_at timestamptz;

-- +goose Down
ALTER TABLE expenses
DROP COLUMN IF EXISTS deleted_at,
DROP COLUMN IF EXISTS updated_at;
