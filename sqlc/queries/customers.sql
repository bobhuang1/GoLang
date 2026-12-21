-- name: CreateCustomer :one
INSERT INTO customers (email, password_hash, full_name)
VALUES ($1, $2, $3)
RETURNING id, email, full_name, is_admin, totp_enabled, created_at;

-- name: GetCustomerByEmail :one
SELECT id, email, full_name, password_hash, is_admin, totp_secret, totp_enabled, created_at, deleted_at
FROM customers WHERE email = $1;

-- name: GetCustomerProfile :one
SELECT id, email, full_name, is_admin, totp_enabled, created_at
FROM customers WHERE id = $1 AND deleted_at IS NULL;

-- name: GetCustomerByID :one
SELECT id, email, full_name, password_hash, is_admin, totp_secret, totp_enabled, created_at, deleted_at
FROM customers WHERE id = $1 AND deleted_at IS NULL;

-- name: UpdateCustomerProfile :execrows
UPDATE customers SET full_name = $2, updated_at = now()
WHERE id = $1 AND deleted_at IS NULL;

-- name: SoftDeleteCustomer :execrows
UPDATE customers SET deleted_at = now(), updated_at = now()
WHERE id = $1 AND deleted_at IS NULL;

-- name: UpdateCustomerPassword :execrows
UPDATE customers SET password_hash = $2, updated_at = now()
WHERE email = $1 AND deleted_at IS NULL;

-- name: EnrollCustomer2FA :execrows
UPDATE customers SET totp_secret = $2, totp_enabled = FALSE, updated_at = now()
WHERE id = $1 AND deleted_at IS NULL;

-- name: EnableCustomer2FA :execrows
UPDATE customers SET totp_enabled = TRUE, updated_at = now()
WHERE id = $1;

-- name: DisableCustomer2FA :execrows
UPDATE customers SET totp_enabled = FALSE, updated_at = now()
WHERE id = $1;
