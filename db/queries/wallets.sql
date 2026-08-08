-- name: CreateWallet :one
INSERT INTO wallets (user_id, balance)
VALUES ($1, 0)
RETURNING *;

-- name: GetWalletByUserID :one
SELECT * FROM wallets WHERE user_id = $1;

-- name: GetWalletByIDForUpdate :one
SELECT * FROM wallets WHERE id = $1 FOR UPDATE;

-- name: UpdateWalletBalance :one
UPDATE wallets SET balance = $2, updated_at = now()
WHERE id = $1
RETURNING *;
