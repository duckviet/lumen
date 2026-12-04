-- name: GetWorkspaceBySlug :one
SELECT * FROM workspaces WHERE slug = $1;
