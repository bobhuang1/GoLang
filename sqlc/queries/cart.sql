-- name: GetCartItems :many
SELECT product_id, qty FROM cart_items
WHERE customer_id = $1 ORDER BY product_id;

-- name: UpsertCartItem :exec
INSERT INTO cart_items (customer_id, product_id, qty)
VALUES ($1, $2, $3)
ON CONFLICT (customer_id, product_id)
DO UPDATE SET qty = excluded.qty, updated_at = now();

-- name: UpdateCartItemQty :execrows
UPDATE cart_items SET qty = $3, updated_at = now()
WHERE customer_id = $1 AND product_id = $2;

-- name: RemoveCartItem :exec
DELETE FROM cart_items WHERE customer_id = $1 AND product_id = $2;

-- name: ClearCart :exec
DELETE FROM cart_items WHERE customer_id = $1;

-- name: ReplayCheckoutOrder :one
SELECT id, customer_id, status, total_cents, currency, version, created_at, updated_at
FROM orders WHERE idempotency_key = $1 AND customer_id = $2;
