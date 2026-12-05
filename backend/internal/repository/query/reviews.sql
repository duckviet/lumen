-- name: ListReviewItems :many
-- Final, done images with their product, scene source thumbnail and review (if any).
SELECT g.id, g.product_id, g.banner_id, g.template_id, g.scene, g.variant, g.render_key, g.render_sha256, g.render_error, g.output_key,
       g.prompt, g.model, g.cost_usd, g.created_at,
       coalesce(p.name, b.title)::text AS title, coalesce(p.sku, b.slug)::text AS slug,
       coalesce(src.thumb_key, '')::text AS source_thumb_key,
       coalesce(src.key, '')::text AS source_key,
       coalesce(r.status, '')::text AS review_status,
       coalesce(r.checks, '{}')::text[] AS review_checks,
       coalesce(r.render_sha256, '')::text AS review_sha256,
       coalesce(r.export_key, '')::text AS export_key,
       coalesce(a.display_name, '')::text AS reviewer,
       r.reviewed_at
FROM generations g
LEFT JOIN products p ON p.id = g.product_id
LEFT JOIN banners b ON b.id = g.banner_id
LEFT JOIN LATERAL (SELECT ps.key, ps.thumb_key FROM product_sources ps
                   WHERE ps.product_id = g.product_id AND ps.scene IN (g.scene, 'source')
                   ORDER BY ps.scene = g.scene DESC LIMIT 1) src ON true
LEFT JOIN reviews r ON r.generation_id = g.id
LEFT JOIN accounts a ON a.id = r.reviewer_id
WHERE g.workspace_id = $1 AND g.status = 'done' AND g.quality = 'final' AND g.preview_template_id IS NULL
ORDER BY g.banner_id IS NOT NULL, coalesce(p.name, b.title), g.scene, date_trunc('second', g.created_at) DESC, g.variant;

-- name: GetGenerationForReview :one
SELECT g.*, coalesce(p.sku, b.slug)::text AS slug FROM generations g
LEFT JOIN products p ON p.id = g.product_id
LEFT JOIN banners b ON b.id = g.banner_id
WHERE g.id = $1 AND g.workspace_id = $2;

-- name: FindApprovedExport :one
-- Another valid approval already exported under this name.
SELECT r.generation_id FROM reviews r JOIN generations g ON g.id = r.generation_id
WHERE r.workspace_id = $1 AND r.status = 'approved' AND r.export_key = $2
  AND r.generation_id <> $3 AND r.render_sha256 = g.render_sha256
LIMIT 1;

-- name: GetReview :one
SELECT * FROM reviews WHERE generation_id = $1;

-- name: UpsertReview :one
INSERT INTO reviews (generation_id, workspace_id, status, checks, render_sha256, export_key, reviewer_id)
VALUES ($1, $2, $3, $4, $5, $6, $7)
ON CONFLICT (generation_id) DO UPDATE
SET status = excluded.status, checks = excluded.checks, render_sha256 = excluded.render_sha256,
    export_key = excluded.export_key, reviewer_id = excluded.reviewer_id, reviewed_at = now()
RETURNING *;

-- name: DeleteReview :exec
DELETE FROM reviews WHERE generation_id = $1;
