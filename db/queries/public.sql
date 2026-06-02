-- name: GetPublicStore :one
SELECT store_name, tagline, seller_whatsapp, logo_url, favicon_url, address
FROM store_settings
ORDER BY created_at ASC
LIMIT 1;

-- name: ListPublicProducts :many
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
WHERE p.is_active = true
  AND (sqlc.narg('search')::text IS NULL OR p.name ILIKE '%' || sqlc.narg('search')::text || '%' OR p.description ILIKE '%' || sqlc.narg('search')::text || '%' OR p.tasting_notes ILIKE '%' || sqlc.narg('search')::text || '%')
  AND (sqlc.narg('category_slug')::text IS NULL OR c.slug = sqlc.narg('category_slug')::text)
ORDER BY p.created_at DESC
LIMIT $1 OFFSET $2;

-- name: GetPublicProductBySlug :one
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
WHERE p.slug = $1 AND p.is_active = true
LIMIT 1;

-- name: GetPublicOrderByCode :one
SELECT id, order_code, customer_name, customer_whatsapp, address, notes, total_amount, status, created_at, updated_at
FROM orders
WHERE order_code = $1
LIMIT 1;

-- name: GetPublicOrderStatusByCode :one
SELECT o.order_code, o.total_amount, o.status, COALESCE(p.status, '') AS payment_status, o.created_at, o.updated_at
FROM orders o
LEFT JOIN payments p ON p.order_id = o.id
WHERE o.order_code = $1
LIMIT 1;

-- name: GetPaymentByOrderID :one
SELECT id, order_id, method, amount, status, qris_payload, created_at, updated_at
FROM payments
WHERE order_id = $1
LIMIT 1;

-- name: ListPublicPageSections :many
SELECT section_key, title, body, sort_order
FROM page_sections
WHERE is_active = true
ORDER BY sort_order ASC, section_key ASC;
