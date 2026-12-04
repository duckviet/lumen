-- name: CreateAccount :one
INSERT INTO accounts (workspace_id, email, display_name, password_hash, role)
VALUES ($1, $2, $3, $4, $5)
RETURNING *;

-- name: GetAccountByEmail :one
SELECT * FROM accounts WHERE email = $1;

-- name: GetAccount :one
SELECT * FROM accounts WHERE id = $1 AND workspace_id = $2;

-- name: ListAccounts :many
SELECT * FROM accounts WHERE workspace_id = $1 ORDER BY created_at;

-- name: UpdateAccount :one
UPDATE accounts
SET display_name = coalesce(sqlc.narg('display_name'), display_name),
    role         = coalesce(sqlc.narg('role'), role),
    disabled     = coalesce(sqlc.narg('disabled'), disabled)
WHERE id = $1 AND workspace_id = $2
RETURNING *;

-- name: SetPassword :exec
UPDATE accounts SET password_hash = $2 WHERE id = $1;

-- name: CountActiveAdmins :one
SELECT count(*) FROM accounts WHERE workspace_id = $1 AND role = 'admin' AND NOT disabled;

-- name: CreateSession :exec
INSERT INTO sessions (token_hash, account_id, expires_at) VALUES ($1, $2, $3);

-- name: GetSessionAccount :one
SELECT a.*
FROM sessions s JOIN accounts a ON a.id = s.account_id
WHERE s.token_hash = $1 AND s.expires_at > now() AND NOT a.disabled;

-- name: DeleteSession :exec
DELETE FROM sessions WHERE token_hash = $1;

-- name: DeleteAccountSessions :exec
DELETE FROM sessions WHERE account_id = $1;

-- name: DeleteExpiredSessions :exec
DELETE FROM sessions WHERE expires_at <= now();
