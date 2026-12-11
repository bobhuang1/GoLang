-- name: CreateProduct :one
INSERT INTO products (sku, name, description, price_cents, currency, stock)
VALUES ($1,$2,$3,$4,$5,$6)
RETURNING id, sku, name, description, price_cents, currency, stock, active, created_at;

-- name: GetActiveProduct :one
SELECT id, sku, name, description, price_cents, currency, stock, active, created_at
FROM products WHERE id = $1 AND active = TRUE;

-- name: GetActiveProducts :many
SELECT id, sku, name, description, price_cents, currency, stock, active, created_at
FROM products
WHERE active = TRUE AND (sqlc.arg(search)::text = '' OR name ILIKE sqlc.arg(search) OR sku ILIKE sqlc.arg(search) OR description ILIKE sqlc.arg(search))
ORDER BY id
LIMIT $1 OFFSET $2;

-- name: UpdateProduct :execrows
 UPDATE products SET
sku         = COALESCE(NULLIF(sqlc.arg(sku)::text, ''), sku),
name        = COALESCE(NULLIF(sqlc.arg(name)::text, ''), name),
description = COALESCE(sqlc.narg(description)::text, description),
price_cents = COALESCE(sqlc.narg(price_cents)::bigint, price_cents),
currency    = COALESCE(NULLIF(sqlc.arg(currency)::text, ''), currency),
stock       = COALESCE(sqlc.narg(stock)::int, stock),
updated_at  = now()
WHERE id = sqlc.arg(id);

-- name: SoftDeleteProduct :execrows
UPDATE products SET active = FALSE, updated_at = now() WHERE id = $1;

-- name: ReserveProduct :one
SELECT id, sku, name, price_cents, currency, stock, active
FROM products WHERE id = $1 FOR UPDATE;

-- name: ReserveStockChange :exec
UPDATE products SET stock = stock - $2, updated_at = now() WHERE id = $1;
