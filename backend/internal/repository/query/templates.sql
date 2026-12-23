-- name: EnsureDefaultTemplate :exec
-- Workspaces created after the template migration get their default template on first use.
INSERT INTO templates (workspace_id, name, is_default, kind) VALUES ($1, 'Mặc định', true, $2)
ON CONFLICT (workspace_id, kind) WHERE is_default DO NOTHING;

-- name: DefaultTemplate :one
SELECT * FROM templates WHERE workspace_id = $1 AND kind = $2 AND is_default;

-- name: GetTemplate :one
SELECT * FROM templates WHERE id = $1 AND workspace_id = $2;

-- name: ListTemplates :many
-- Library: each template with its latest version and how many products and banners use it.
SELECT t.*,
       coalesce((SELECT max(version) FROM template_versions v WHERE v.template_id = t.id), 0)::int AS version,
       (SELECT count(*) FROM products p WHERE p.workspace_id = t.workspace_id
          AND (p.template_id = t.id OR (p.template_id IS NULL AND t.is_default AND t.kind = 'product')))::int AS products,
       (SELECT count(*) FROM banners b WHERE b.workspace_id = t.workspace_id
          AND (b.template_id = t.id OR (b.template_id IS NULL AND t.is_default AND t.kind = 'banner')))::int AS banners
FROM templates t
WHERE t.workspace_id = $1
ORDER BY t.kind DESC, t.archived, t.is_default DESC, t.name;

-- name: CreateTemplate :one
INSERT INTO templates (workspace_id, name, tags, brand_kit_id, kind) VALUES ($1, $2, $3, $4, $5) RETURNING *;

-- name: UpdateTemplateMeta :one
UPDATE templates SET name = $3, tags = $4, brand_kit_id = $5, archived = $6
WHERE id = $1 AND workspace_id = $2 RETURNING *;

-- name: SetTemplateCover :exec
UPDATE templates SET cover_key = $3 WHERE id = $1 AND workspace_id = $2;

-- name: ClearDefaultTemplate :exec
UPDATE templates SET is_default = false WHERE workspace_id = $1 AND kind = $2 AND is_default;

-- name: MarkDefaultTemplate :execrows
UPDATE templates SET is_default = true WHERE id = $1 AND workspace_id = $2 AND NOT archived;

-- name: CurrentTemplateVersion :one
SELECT * FROM template_versions WHERE template_id = $1 ORDER BY version DESC LIMIT 1;

-- name: GetTemplateVersion :one
SELECT * FROM template_versions WHERE template_id = $1 AND version = $2;

-- name: ListTemplateVersions :many
SELECT tv.id, tv.version, tv.note, tv.created_at, coalesce(a.display_name, '') AS author
FROM template_versions tv LEFT JOIN accounts a ON a.id = tv.author_id
WHERE tv.template_id = $1
ORDER BY tv.version DESC;

-- name: AppendTemplateVersion :one
-- The version number is computed in the insert; the unique constraint rejects a concurrent duplicate.
INSERT INTO template_versions (workspace_id, template_id, version, body, note, author_id)
SELECT $1, $2, coalesce(max(version), 0) + 1, $3, $4, $5 FROM template_versions WHERE template_id = $2
RETURNING *;

-- name: ListBrandKits :many
SELECT k.*, coalesce((SELECT max(version) FROM brand_kit_versions v WHERE v.brand_kit_id = k.id), 0)::int AS version,
       (SELECT count(*) FROM templates t WHERE t.brand_kit_id = k.id AND NOT t.archived)::int AS templates
FROM brand_kits k WHERE k.workspace_id = $1 ORDER BY k.created_at;

-- name: GetBrandKit :one
SELECT * FROM brand_kits WHERE id = $1 AND workspace_id = $2;

-- name: CreateBrandKit :one
INSERT INTO brand_kits (workspace_id, name) VALUES ($1, $2) RETURNING *;

-- name: RenameBrandKit :one
UPDATE brand_kits SET name = $3 WHERE id = $1 AND workspace_id = $2 RETURNING *;

-- name: CurrentBrandKitVersion :one
SELECT * FROM brand_kit_versions WHERE brand_kit_id = $1 ORDER BY version DESC LIMIT 1;

-- name: GetBrandKitVersion :one
SELECT * FROM brand_kit_versions WHERE brand_kit_id = $1 AND version = $2;

-- name: ListBrandKitVersions :many
SELECT v.id, v.version, v.note, v.created_at, coalesce(a.display_name, '') AS author
FROM brand_kit_versions v LEFT JOIN accounts a ON a.id = v.author_id
WHERE v.brand_kit_id = $1 ORDER BY v.version DESC;

-- name: AppendBrandKitVersion :one
INSERT INTO brand_kit_versions (brand_kit_id, version, body, note, author_id)
SELECT $1, coalesce(max(version), 0) + 1, $2, $3, $4 FROM brand_kit_versions WHERE brand_kit_id = $1
RETURNING *;

-- name: TemplatesOfBrandKit :many
SELECT id, name FROM templates WHERE brand_kit_id = $1 AND NOT archived ORDER BY name;

-- name: GetSettings :one
SELECT * FROM workspace_settings WHERE workspace_id = $1;

-- name: UpsertSettings :one
INSERT INTO workspace_settings (workspace_id, provider, model, budget_usd, concurrency, updated_by)
VALUES ($1, $2, $3, $4, $5, $6)
ON CONFLICT (workspace_id) DO UPDATE
SET provider = excluded.provider, model = excluded.model, budget_usd = excluded.budget_usd,
    concurrency = excluded.concurrency, updated_by = excluded.updated_by, updated_at = now()
RETURNING *;
