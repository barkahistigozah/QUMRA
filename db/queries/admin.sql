-- name: ListCategories :many
SELECT id, name, slug, description, is_active, created_at, updated_at
FROM categories
ORDER BY name ASC;

-- name: CreateCategory :one
INSERT INTO categories (name, slug, description, is_active)
VALUES ($1, $2, $3, $4)
RETURNING id, name, slug, description, is_active, created_at, updated_at;

-- name: UpdateCategory :one
UPDATE categories
SET name = $2,
    slug = $3,
    description = $4,
    is_active = $5,
    updated_at = now()
WHERE id = $1
RETURNING id, name, slug, description, is_active, created_at, updated_at;

-- name: DeleteCategory :exec
UPDATE categories
SET is_active = false, updated_at = now()
WHERE id = $1;

-- name: ListAdminProducts :many
SELECT
  p.id, p.category_id, c.name AS category_name, p.name, p.slug, p.description,
  p.tasting_notes, p.size_label, p.price, p.stock, p.is_active, p.created_at, p.updated_at,
  COALESCE(pi.image_url, '') AS image_url,
  COALESCE(pi.alt_text, '') AS image_alt
FROM products p
LEFT JOIN categories c ON c.id = p.category_id
LEFT JOIN LATERAL (
  SELECT image_url, alt_text
  FROM product_images
  WHERE product_id = p.id
  ORDER BY sort_order ASC, created_at ASC
  LIMIT 1
) pi ON true
ORDER BY p.created_at DESC;

-- name: GetAdminProductByID :one
SELECT
  p.id, p.category_id, c.name AS category_name, p.name, p.slug, p.description,
  p.tasting_notes, p.size_label, p.price, p.stock, p.is_active, p.created_at, p.updated_at,
  COALESCE(pi.image_url, '') AS image_url,
  COALESCE(pi.alt_text, '') AS image_alt
FROM products p
LEFT JOIN categories c ON c.id = p.category_id
LEFT JOIN LATERAL (
  SELECT image_url, alt_text
  FROM product_images
  WHERE product_id = p.id
  ORDER BY sort_order ASC, created_at ASC
  LIMIT 1
) pi ON true
WHERE p.id = $1
LIMIT 1;

-- name: CreateProduct :one
INSERT INTO products (category_id, name, slug, description, tasting_notes, size_label, price, stock, is_active)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
RETURNING id, category_id, name, slug, description, tasting_notes, size_label, price, stock, is_active, created_at, updated_at;

-- name: UpdateProduct :one
UPDATE products
SET category_id = $2,
    name = $3,
    slug = $4,
    description = $5,
    tasting_notes = $6,
    size_label = $7,
    price = $8,
    stock = $9,
    is_active = $10,
    updated_at = now()
WHERE id = $1
RETURNING id, category_id, name, slug, description, tasting_notes, size_label, price, stock, is_active, created_at, updated_at;

-- name: DeleteProduct :exec
UPDATE products
SET is_active = false, updated_at = now()
WHERE id = $1;

-- name: UpsertPrimaryProductImage :one
INSERT INTO product_images (product_id, image_url, alt_text, sort_order)
VALUES ($1, $2, $3, 0)
ON CONFLICT (product_id, sort_order)
DO UPDATE SET image_url = EXCLUDED.image_url, alt_text = EXCLUDED.alt_text
RETURNING id, product_id, image_url, alt_text, sort_order, created_at;

-- name: DeleteProductImages :exec
DELETE FROM product_images WHERE product_id = $1;

-- name: GetPrimaryProductImage :one
SELECT id, product_id, image_url, alt_text, sort_order, created_at
FROM product_images
WHERE product_id = $1
ORDER BY sort_order ASC, created_at ASC
LIMIT 1;

-- name: ListAdminOrders :many
SELECT id, order_code, customer_name, customer_whatsapp, address, notes, total_amount, status, created_at, updated_at
FROM orders
ORDER BY created_at DESC;

-- name: GetOrderByID :one
SELECT id, order_code, customer_name, customer_whatsapp, address, notes, total_amount, status, created_at, updated_at
FROM orders
WHERE id = $1;

-- name: GetPaymentByID :one
SELECT id, order_id, method, amount, status, qris_payload, created_at, updated_at
FROM payments
WHERE id = $1;

-- name: ListOrderItemsByOrderID :many
SELECT id, order_id, product_id, product_name, unit_price, quantity, subtotal, created_at
FROM order_items
WHERE order_id = $1
ORDER BY created_at ASC;

-- name: UpdateOrderStatus :one
UPDATE orders
SET status = $2, updated_at = now()
WHERE id = $1
RETURNING id, order_code, customer_name, customer_whatsapp, address, notes, total_amount, status, created_at, updated_at;

-- name: UpdatePaymentStatus :one
UPDATE payments
SET status = $2, updated_at = now()
WHERE id = $1
RETURNING id, order_id, method, amount, status, qris_payload, created_at, updated_at;

-- name: GetAdminStoreSettings :one
SELECT id, store_name, tagline, seller_whatsapp, static_qris_payload, logo_url, favicon_url, address, created_at, updated_at
FROM store_settings
ORDER BY created_at ASC
LIMIT 1;

-- name: UpdateStoreSettings :one
UPDATE store_settings
SET store_name = $1,
    tagline = $2,
    logo_url = $3,
    favicon_url = $4,
    address = $5,
    updated_at = now()
WHERE id = (SELECT id FROM store_settings ORDER BY created_at ASC LIMIT 1)
RETURNING id, store_name, tagline, seller_whatsapp, static_qris_payload, logo_url, favicon_url, address, created_at, updated_at;

-- name: UpdateStoreQRIS :one
UPDATE store_settings
SET static_qris_payload = $1, updated_at = now()
WHERE id = (SELECT id FROM store_settings ORDER BY created_at ASC LIMIT 1)
RETURNING id, store_name, tagline, seller_whatsapp, static_qris_payload, logo_url, favicon_url, address, created_at, updated_at;

-- name: UpdateStoreWhatsApp :one
UPDATE store_settings
SET seller_whatsapp = $1, updated_at = now()
WHERE id = (SELECT id FROM store_settings ORDER BY created_at ASC LIMIT 1)
RETURNING id, store_name, tagline, seller_whatsapp, static_qris_payload, logo_url, favicon_url, address, created_at, updated_at;

-- name: UpsertPageSection :one
INSERT INTO page_sections (section_key, title, body, sort_order, is_active)
VALUES ($1, $2, $3, $4, $5)
ON CONFLICT (section_key)
DO UPDATE SET title = EXCLUDED.title,
              body = EXCLUDED.body,
              sort_order = EXCLUDED.sort_order,
              is_active = EXCLUDED.is_active,
              updated_at = now()
RETURNING id, section_key, title, body, sort_order, is_active, created_at, updated_at;

-- name: ListAdminPageSections :many
SELECT id, section_key, title, body, sort_order, is_active, created_at, updated_at
FROM page_sections
ORDER BY sort_order ASC, section_key ASC;

-- name: GetDashboardSummary :one
SELECT
  COALESCE(SUM(CASE WHEN orders.created_at >= date_trunc('day', now()) AND EXISTS (
    SELECT 1 FROM payments WHERE payments.order_id = orders.id AND payments.status = 'paid'
  ) THEN orders.total_amount ELSE 0 END), 0)::bigint AS today_revenue,
  COALESCE(SUM(CASE WHEN orders.created_at >= date_trunc('week', now()) AND EXISTS (
    SELECT 1 FROM payments WHERE payments.order_id = orders.id AND payments.status = 'paid'
  ) THEN orders.total_amount ELSE 0 END), 0)::bigint AS week_revenue,
  COALESCE(SUM(CASE WHEN orders.created_at >= date_trunc('month', now()) AND EXISTS (
    SELECT 1 FROM payments WHERE payments.order_id = orders.id AND payments.status = 'paid'
  ) THEN orders.total_amount ELSE 0 END), 0)::bigint AS month_revenue,
  COUNT(*)::bigint AS total_orders,
  COUNT(*) FILTER (WHERE EXISTS (
    SELECT 1 FROM payments WHERE payments.order_id = orders.id AND payments.status = 'waiting_payment'
  ))::bigint AS waiting_payment_orders,
  COUNT(*) FILTER (WHERE EXISTS (
    SELECT 1 FROM payments WHERE payments.order_id = orders.id AND payments.status = 'paid'
  ))::bigint AS paid_orders,
  COUNT(*) FILTER (WHERE orders.status = 'processing')::bigint AS processing_orders,
  COUNT(*) FILTER (WHERE orders.status = 'completed')::bigint AS completed_orders
FROM orders;

-- name: GetRevenueReport :one
SELECT
  COALESCE(SUM(orders.total_amount) FILTER (WHERE EXISTS (
    SELECT 1 FROM payments WHERE payments.order_id = orders.id AND payments.status = 'paid'
  )), 0)::bigint AS total_revenue,
  COUNT(*) FILTER (WHERE EXISTS (
    SELECT 1 FROM payments WHERE payments.order_id = orders.id AND payments.status = 'paid'
  ))::bigint AS order_count,
  COALESCE(AVG(orders.total_amount) FILTER (WHERE EXISTS (
    SELECT 1 FROM payments WHERE payments.order_id = orders.id AND payments.status = 'paid'
  )), 0)::bigint AS average_order_value
FROM orders
WHERE orders.created_at >= $1 AND orders.created_at < $2;

-- name: GetPaymentStatusSummary :many
SELECT payments.status, COUNT(*)::bigint AS count
FROM payments
JOIN orders ON orders.id = payments.order_id
WHERE orders.created_at >= $1 AND orders.created_at < $2
GROUP BY payments.status
ORDER BY payments.status ASC;

-- name: GetTopProductsReport :many
SELECT
  order_items.product_id,
  order_items.product_name,
  SUM(order_items.quantity)::bigint AS quantity_sold,
  SUM(order_items.subtotal)::bigint AS revenue
FROM order_items
JOIN orders ON orders.id = order_items.order_id
WHERE orders.created_at >= $1
  AND orders.created_at < $2
  AND EXISTS (SELECT 1 FROM payments WHERE payments.order_id = orders.id AND payments.status = 'paid')
GROUP BY order_items.product_id, order_items.product_name
ORDER BY quantity_sold DESC, revenue DESC
LIMIT 20;

-- name: CreateExpense :one
INSERT INTO expenses (title, amount, expense_date, notes)
VALUES ($1, $2, $3, $4)
RETURNING id, title, amount, expense_date, notes, created_at, updated_at;

-- name: ListExpenses :many
SELECT id, title, amount, expense_date, notes, created_at, updated_at
FROM expenses
WHERE deleted_at IS NULL
ORDER BY expense_date DESC, created_at DESC;

-- name: UpdateExpense :one
UPDATE expenses
SET title = $2,
    amount = $3,
    expense_date = $4,
    notes = $5,
    updated_at = now()
WHERE id = $1 AND deleted_at IS NULL
RETURNING id, title, amount, expense_date, notes, created_at, updated_at;

-- name: DeleteExpense :one
UPDATE expenses
SET deleted_at = now(), updated_at = now()
WHERE id = $1 AND deleted_at IS NULL
RETURNING id, title, amount, expense_date, notes, created_at, updated_at;

-- name: ListReportExportRows :many
SELECT
  orders.order_code,
  orders.created_at,
  orders.total_amount,
  orders.status AS order_status,
  COALESCE(payments.status, '') AS payment_status
FROM orders
LEFT JOIN payments ON payments.order_id = orders.id
WHERE orders.created_at >= $1 AND orders.created_at < $2
ORDER BY orders.created_at ASC;
