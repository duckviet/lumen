-- name: GetWorkspace :one
SELECT * FROM workspaces WHERE id = $1;

-- name: ListProducts :many
SELECT * FROM products WHERE workspace_id = $1 ORDER BY name;

-- name: GetProduct :one
SELECT * FROM products WHERE id = $1 AND workspace_id = $2;

-- name: CreateProduct :one
INSERT INTO products (workspace_id, sku, name, subject, type, locks, accessories, scenes, template_id)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
RETURNING *;

-- name: UpdateProduct :one
UPDATE products
SET name = $3, subject = $4, type = $5, locks = $6, accessories = $7, scenes = $8, template_id = $9, updated_at = now()
WHERE id = $1 AND workspace_id = $2
RETURNING *;

-- name: DeleteProduct :execrows
DELETE FROM products WHERE id = $1 AND workspace_id = $2;

-- name: ListProductSources :many
SELECT ps.* FROM product_sources ps
JOIN products p ON p.id = ps.product_id
WHERE p.workspace_id = $1
ORDER BY ps.product_id, ps.scene;

-- name: ListSourcesOfProduct :many
SELECT * FROM product_sources WHERE product_id = $1 ORDER BY scene;

-- name: UpsertProductSource :one
INSERT INTO product_sources (product_id, scene, key, thumb_key, mime, width, height, bytes, sha256)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
ON CONFLICT (product_id, scene) DO UPDATE
SET key = excluded.key, thumb_key = excluded.thumb_key, mime = excluded.mime, width = excluded.width,
    height = excluded.height, bytes = excluded.bytes, sha256 = excluded.sha256, created_at = now()
RETURNING *;

-- name: DeleteProductSource :execrows
DELETE FROM product_sources WHERE product_id = $1 AND scene = $2;
