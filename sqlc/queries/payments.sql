-- name: FindChargeByKey :one
SELECT id::text, order_id, customer_id, amount_cents, currency, status, provider_charge_id,
failure_reason, idempotency_key, created_at
FROM charges WHERE idempotency_key = $1 AND customer_id = $2;

-- name: GetPaymentByCustomerandOrderId :one
SELECT status, total_cents, currency FROM orders
WHERE id = $1 AND customer_id = $2 FOR UPDATE;

-- name: InsetIntoCharges :one
INSERT INTO charges (order_id, customer_id, amount_cents, currency, idempotency_key)
VALUES ($1,$2,$3,$4,$5)
RETURNING id::text;

-- name: UpdateChargesToSuccess :exec
UPDATE charges SET status = 'succeeded', provider_charge_id = $2, updated_at = now()
WHERE id = $1::uuid AND status = 'pending';

-- name: UpdateChargersPaid :execrows
UPDATE orders SET status = 'paid', version = version + 1, updated_at = now()
WHERE id = $1 AND status = 'pending';

-- name: MarkChargeProvider :exec
UPDATE charges SET status = $2::charge_status, provider_charge_id = $3, updated_at = now()
WHERE id = $1::uuid;

-- name: UpdateStatusFailed :exec
UPDATE charges SET status = 'failed', failure_reason = $2, updated_at = now()
WHERE id = $1::uuid;

-- name: GetChargesList :many
SELECT id::text, order_id, customer_id, amount_cents, currency, status, provider_charge_id,
failure_reason, idempotency_key, created_at
FROM charges WHERE customer_id = $1 ORDER BY created_at DESC;

-- name: UpdateChargeTransient :exec
UPDATE charges SET failure_reason = $2, updated_at = now()
WHERE id = $1::uuid AND status = 'pending';

-- name: FindChargeById :one
SELECT id::text, order_id, customer_id, amount_cents, currency, status, provider_charge_id,
failure_reason, idempotency_key, created_at
FROM charges WHERE id = $1::uuid;

-- name: FindChargeByOrder :one
SELECT id::text, order_id, customer_id, amount_cents, currency, status, provider_charge_id,
failure_reason, idempotency_key, created_at
FROM charges WHERE order_id = $1; 

-- name: GetStatusForRefund :one
SELECT status FROM orders WHERE id = $1;

-- name: GetRefundsList :many
SELECT r.id::text, r.charge_id::text, c.order_id, r.customer_id, r.amount_cents, r.status,
r.provider_refund_id, r.failure_reason, r.idempotency_key, r.created_at
FROM refunds r JOIN charges c ON c.id = r.charge_id
WHERE r.customer_id = $1 ORDER BY r.created_at DESC;

-- name: LockChargeForRefund :exec
SELECT 1 FROM charges WHERE id = $1::uuid FOR UPDATE;

-- name: GetCommittedRefundTotal :one
SELECT COALESCE(SUM(amount_cents) FILTER (WHERE status IN ('succeeded','pending')), 0)::bigint AS committed
FROM refunds WHERE charge_id = $1::uuid;

-- name: InsertIntoRefunds :one
INSERT INTO refunds (charge_id, customer_id, amount_cents, idempotency_key)
VALUES ($1::uuid, $2, $3, $4)
RETURNING id::text;

-- name: UpdateRefundToSuccess :exec
UPDATE refunds SET status = 'succeeded', provider_refund_id = $2, updated_at = now()
WHERE id = $1::uuid;

-- name: MarkChargeRefundedIfCovered :exec
UPDATE charges SET
	status = CASE WHEN (
		COALESCE((SELECT SUM(amount_cents) FILTER (WHERE status = 'succeeded') FROM refunds WHERE charge_id = $1::uuid), 0)
		>= amount_cents
	) THEN 'refunded' ELSE status END,
	updated_at = now()
WHERE id = $1::uuid;

-- name: UpdateRefundTransient :exec
UPDATE refunds SET failure_reason = $2, updated_at = now()
WHERE id = $1::uuid AND status = 'pending';

-- name: UpdateRefundFailed :exec
UPDATE refunds SET status = 'failed', failure_reason = $2, updated_at = now()
WHERE id = $1::uuid;

-- name: GetSucceededRefundTotal :one
SELECT COALESCE(SUM(amount_cents) FILTER (WHERE status = 'succeeded'), 0)::bigint AS total
FROM refunds WHERE charge_id = $1::uuid;

-- name: FindRefundByKey :one
SELECT r.id::text, r.charge_id::text, c.order_id, r.customer_id, r.amount_cents, r.status,
r.provider_refund_id, r.failure_reason, r.idempotency_key, r.created_at
FROM refunds r JOIN charges c ON c.id = r.charge_id
WHERE r.idempotency_key = $1 AND r.customer_id = $2;


