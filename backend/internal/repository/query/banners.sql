-- name: ListBanners :many
SELECT * FROM banners WHERE workspace_id = $1 ORDER BY title;

-- name: GetBanner :one
SELECT * FROM banners WHERE id = $1 AND workspace_id = $2;

-- name: CreateBanner :one
INSERT INTO banners (workspace_id, slug, title, layout, scene, product_ids, text, template_id)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
RETURNING *;

-- name: UpdateBanner :one
UPDATE banners
SET title = $3, layout = $4, scene = $5, product_ids = $6, text = $7, template_id = $8, updated_at = now()
WHERE id = $1 AND workspace_id = $2
RETURNING *;

-- name: DeleteBanner :execrows
DELETE FROM banners WHERE id = $1 AND workspace_id = $2;

-- name: ListBannerGenerations :many
SELECT * FROM generations
WHERE banner_id = $1 AND workspace_id = $2
ORDER BY scene, quality DESC, date_trunc('second', created_at) DESC, variant;

-- name: ListDoneGenerationsOfBanner :many
SELECT * FROM generations WHERE banner_id = $1 AND workspace_id = $2 AND status = 'done' ORDER BY created_at;
