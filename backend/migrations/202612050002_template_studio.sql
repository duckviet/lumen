-- +goose Up
-- Brand kits: colours, logo, fonts and button drawn by the overlay, plus the brand's look in words.
-- Every save appends a version; the highest version is current.
CREATE TABLE brand_kits (
    id           uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    workspace_id uuid NOT NULL REFERENCES workspaces (id),
    name         text NOT NULL CHECK (name <> ''),
    created_at   timestamptz NOT NULL DEFAULT now()
);
CREATE TABLE brand_kit_versions (
    id           uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    brand_kit_id uuid NOT NULL REFERENCES brand_kits (id) ON DELETE CASCADE,
    version      int  NOT NULL CHECK (version > 0),
    body         jsonb NOT NULL,
    note         text NOT NULL DEFAULT '',
    author_id    uuid REFERENCES accounts (id) ON DELETE SET NULL,
    created_at   timestamptz NOT NULL DEFAULT now(),
    UNIQUE (brand_kit_id, version)
);

-- Many templates per workspace; exactly one is the default for products and banners without their own.
CREATE TABLE templates (
    id           uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    workspace_id uuid NOT NULL REFERENCES workspaces (id),
    name         text NOT NULL CHECK (name <> ''),
    tags         text[] NOT NULL DEFAULT '{}',
    brand_kit_id uuid REFERENCES brand_kits (id) ON DELETE SET NULL, -- NULL = built-in brand
    cover_key    text NOT NULL DEFAULT '',
    is_default   boolean NOT NULL DEFAULT false,
    archived     boolean NOT NULL DEFAULT false,
    created_at   timestamptz NOT NULL DEFAULT now(),
    CHECK (NOT (is_default AND archived))
);
CREATE UNIQUE INDEX templates_one_default ON templates (workspace_id) WHERE is_default;

INSERT INTO templates (workspace_id, name, is_default) SELECT id, 'Mặc định', true FROM workspaces;

ALTER TABLE template_versions ADD COLUMN template_id uuid REFERENCES templates (id) ON DELETE CASCADE;
UPDATE template_versions tv SET template_id = t.id FROM templates t WHERE t.workspace_id = tv.workspace_id;
ALTER TABLE template_versions ALTER COLUMN template_id SET NOT NULL,
    DROP CONSTRAINT template_versions_workspace_id_version_key,
    ADD CONSTRAINT template_versions_template_version_key UNIQUE (template_id, version);

ALTER TABLE products ADD COLUMN template_id uuid REFERENCES templates (id) ON DELETE SET NULL;
ALTER TABLE banners  ADD COLUMN template_id uuid REFERENCES templates (id) ON DELETE SET NULL;

-- Each image records the template that made it; renders follow that template, not the workspace's.
-- A template preview ("Minh hoạ") belongs to the template instead of a product or banner.
ALTER TABLE generations ADD COLUMN template_id uuid REFERENCES templates (id) ON DELETE RESTRICT,
    ADD COLUMN preview_template_id uuid REFERENCES templates (id) ON DELETE RESTRICT;
UPDATE generations g SET template_id = t.id FROM templates t WHERE t.workspace_id = g.workspace_id AND t.is_default;
ALTER TABLE generations ALTER COLUMN template_id SET NOT NULL,
    DROP CONSTRAINT generations_owner,
    ADD CONSTRAINT generations_owner CHECK (num_nonnulls(product_id, banner_id, preview_template_id) = 1);
CREATE INDEX generations_preview_idx ON generations (preview_template_id, created_at DESC) WHERE preview_template_id IS NOT NULL;

-- +goose Down
DROP INDEX generations_preview_idx;
DELETE FROM generations WHERE preview_template_id IS NOT NULL;
ALTER TABLE generations DROP CONSTRAINT generations_owner,
    ADD CONSTRAINT generations_owner CHECK ((product_id IS NULL) <> (banner_id IS NULL)),
    DROP COLUMN preview_template_id, DROP COLUMN template_id;
ALTER TABLE banners DROP COLUMN template_id;
ALTER TABLE products DROP COLUMN template_id;
DELETE FROM template_versions tv USING templates t WHERE t.id = tv.template_id AND NOT t.is_default;
ALTER TABLE template_versions DROP CONSTRAINT template_versions_template_version_key,
    ADD CONSTRAINT template_versions_workspace_id_version_key UNIQUE (workspace_id, version),
    DROP COLUMN template_id;
DROP TABLE templates;
DROP TABLE brand_kit_versions;
DROP TABLE brand_kits;
