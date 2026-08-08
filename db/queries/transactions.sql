-- name: CreateTransaction :one
INSERT INTO transactions (type, status, from_wallet_id, to_wallet_id, amount, failure_reason)
VALUES ($1, $2, $3, $4, $5, $6)
RETURNING *;

-- name: ListTransactionsByWalletID :many
SELECT * FROM transactions
WHERE from_wallet_id = $1 OR to_wallet_id = $1
ORDER BY created_at DESC
LIMIT $2 OFFSET $3;

-- name: CountTransactionsByWalletID :one
SELECT COUNT(*) FROM transactions
WHERE from_wallet_id = $1 OR to_wallet_id = $1;
