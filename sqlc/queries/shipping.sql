-- name: GetStatusVersionById :one
SELECT status, version FROM orders WHERE id = $1 FOR UPDATE;

-- name: InsertIntoShippment :one
INSERT INTO shipments (order_id, tracking_code, courier, status)
VALUES ($1,$2,$3,'pending')
RETURNING id::text, order_id, tracking_code, courier, status, created_at, updated_at;

-- name: UpdateOrder :exec
UPDATE orders SET status = 'shipped', version = version + 1, updated_at = now()
WHERE id = $1 AND status = $2 AND version = $3;

-- name: CheckShippment :one
SELECT id::text, order_id, tracking_code, courier, status, created_at, updated_at
FROM shipments WHERE id = $1::text::uuid FOR UPDATE;

-- name: UpdateShippment :exec
UPDATE shipments SET status = sqlc.arg(status)::shipment_status, tracking_code = sqlc.arg(tracking_code),
updated_at = now()
WHERE id = sqlc.arg(id)::text::uuid;

-- name: UpdateOrdersToDelivered :exec
UPDATE orders SET status = 'delivered', version = version + 1, updated_at = now()
WHERE id = $1 AND status = 'shipped';

-- name: GetShippmentByOrderId :one
SELECT id::text, order_id, tracking_code, courier, status, created_at, updated_at
FROM shipments WHERE order_id = $1;

-- name: GetOrdersById :many
SELECT s.id::text, s.order_id, s.tracking_code, s.courier, s.status, s.created_at, s.updated_at
FROM shipments s JOIN orders o ON o.id = s.order_id
WHERE o.customer_id = $1 ORDER BY s.created_at DESC;

-- name: TrackOrderById :one
SELECT id::text, order_id, tracking_code, courier, status, created_at, updated_at
FROM shipments WHERE tracking_code = $1;