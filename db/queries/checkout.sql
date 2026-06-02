-- name: GetCheckoutProductForUpdate :one
SELECT id, name, price, stock
FROM products
WHERE id = $1 AND is_active = true
LIMIT 1
FOR UPDATE;

-- name: GetCheckoutStoreSettings :one
SELECT seller_whatsapp, static_qris_payload
FROM store_settings
ORDER BY created_at ASC
LIMIT 1;

-- name: DecrementProductStock :exec
UPDATE products
SET stock = stock - $2,
    updated_at = now()
WHERE id = $1
  AND stock >= $2;

-- name: CreateOrder :one
INSERT INTO orders (order_code, customer_name, customer_whatsapp, address, notes, total_amount, status)
VALUES ($1, $2, $3, $4, $5, $6, 'waiting_payment')
RETURNING id, order_code, customer_name, customer_whatsapp, address, notes, total_amount, status, created_at, updated_at;

-- name: CreateOrderItem :exec
INSERT INTO order_items (order_id, product_id, product_name, unit_price, quantity, subtotal)
VALUES ($1, $2, $3, $4, $5, $6);

-- name: CreatePayment :one
INSERT INTO payments (order_id, method, amount, status, qris_payload)
VALUES ($1, 'qris', $2, 'waiting_payment', $3)
RETURNING id, order_id, method, amount, status, qris_payload, created_at, updated_at;
