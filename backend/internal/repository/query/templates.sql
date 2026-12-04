-- name: CurrentTemplate :one
SELECT * FROM template_versions WHERE workspace_id = $1 ORDER BY version DESC LIMIT 1;

-- name: GetTemplateVersion :one
SELECT * FROM template_versions WHERE workspace_id = $1 AND version = $2;

-- name: ListTemplateVersions :many
SELECT tv.id, tv.version, tv.note, tv.created_at, coalesce(a.display_name, '') AS author
FROM template_versions tv LEFT JOIN accounts a ON a.id = tv.author_id
WHERE tv.workspace_id = $1
ORDER BY tv.version DESC;

-- name: AppendTemplateVersion :one
-- The version number is computed in the insert; the unique constraint rejects a concurrent duplicate.
INSERT INTO template_versions (workspace_id, version, body, note, author_id)
SELECT $1, coalesce(max(version), 0) + 1, $2, $3, $4 FROM template_versions WHERE workspace_id = $1
RETURNING *;

-- name: GetSettings :one
SELECT * FROM workspace_settings WHERE workspace_id = $1;

-- name: UpsertSettings :one
INSERT INTO workspace_settings (workspace_id, provider, model, budget_usd, concurrency, updated_by)
VALUES ($1, $2, $3, $4, $5, $6)
ON CONFLICT (workspace_id) DO UPDATE
SET provider = excluded.provider, model = excluded.model, budget_usd = excluded.budget_usd,
    concurrency = excluded.concurrency, updated_by = excluded.updated_by, updated_at = now()
RETURNING *;
