-- name: CreateAccount :exec
INSERT INTO accounts (id, kind, owner_id, name, currency, normal_balance, created_at)
VALUES (@id, @kind, @owner_id, @name, @currency, @normal_balance, @created_at);

-- name: GetAccount :one
SELECT * FROM accounts
WHERE id = @id;

-- name: ListAccountsByOwner :many
SELECT * FROM accounts
WHERE owner_id = @owner_id
ORDER BY created_at;


-- name: GetSystemAccount :one
SELECT * FROM accounts
WHERE kind = 'system' AND name = @name AND currency = @currency;

-- name: GetAccountBalance :one
SELECT * FROM account_balances
WHERE account_id = @id;

-- name: LockAccounts :many
-- Locks an account's row until the end of the transaction. Anyone else who
-- locks it waits until we commit or roll back.
SELECT id FROM accounts
WHERE id IN (@srcid, @dstid)
ORDER BY id
FOR UPDATE;
