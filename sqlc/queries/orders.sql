-- name: CreateNewOrders :one
INSERT INTO orders (customer_id, total_cents, currency, idempotency_key)
VALUES ($1,$2,$3,$4)
RETURNING id, customer_id, status, total_cents, currency, version, created_at, updated_at;

-- name: AddNewItems :exec
INSERT INTO order_items (order_id, product_id, product_name, unit_price_cents, qty)
VALUES ($1,$2,$3,$4,$5) ;

-- name: FindOrderByIDkey :one
SELECT id, customer_id, status, total_cents, currency, version, created_at, updated_at
FROM orders WHERE idempotency_key = $1;

-- name: FindByID :one
SELECT id, customer_id, status, total_cents, currency, version, created_at, updated_at
FROM orders WHERE id = $1;

-- name: LoadItems :many
SELECT product_id, product_name, unit_price_cents, qty
FROM order_items WHERE order_id = $1 ORDER BY product_id;

-- name: ListByCustomerId :many
SELECT id, customer_id, status, total_cents, currency, version, created_at, updated_at
FROM orders WHERE customer_id = $1 ORDER BY id DESC;

-- name: ListThroughAdmin :many
SELECT id, customer_id, status, total_cents, currency, version, created_at, updated_at
FROM orders
WHERE sqlc.arg(status)::text = '' OR status = sqlc.arg(status)::order_status
ORDER BY id DESC
LIMIT $1 OFFSET $2;

-- name: AdminLevelChange :one
SELECT id, customer_id, status, total_cents, currency, version, created_at, updated_at
FROM orders WHERE id = $1 FOR UPDATE;

-- name: ProcessUpdate :exec
UPDATE orders SET status = $2, version = version + 1, updated_at = now()
WHERE id = $1 AND version = $3;

-- name: OrderPaymentSummary :one
SELECT id::text, status::text, amount_cents, idempotency_key
FROM charges WHERE order_id = $1;

-- name: ShipmentTracking :one
SELECT id::text, tracking_code, courier, status::text
FROM shipments WHERE order_id = $1;