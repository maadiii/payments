-- name: CreateTransaction :exec
INSERT INTO transactions (id, description, created_at)
VALUES (@id, @description, @created_at);

-- name: CreateEntry :exec
INSERT INTO entries (id, transaction_id, account_id, direction, amount, currency, created_at)
VALUES (@id, @transaction_id, @account_id, @direction, @amount, @currency, @created_at);

-- name: ListEntriesByAccount :many
-- Newest first, one page at a time: pass the last id you was as before_id.
SELECT * FROM entries
WHERE account_id = @account_id
	AND id < @last_id::uuid
ORDER BY id DESC
LIMIT @page_size;
