-- +goose Up
CREATE UNIQUE INDEX IF NOT EXISTS idx_product_images_primary_order
ON product_images(product_id, sort_order);

CREATE INDEX IF NOT EXISTS idx_expenses_expense_date
ON expenses(expense_date);

-- +goose Down
DROP INDEX IF EXISTS idx_expenses_expense_date;
DROP INDEX IF EXISTS idx_product_images_primary_order;
