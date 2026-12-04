-- +goose Up
CREATE TABLE banners (
    id           uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    workspace_id uuid NOT NULL REFERENCES workspaces (id),
    slug         text NOT NULL CHECK (slug ~ '^[a-z0-9][a-z0-9-]{1,80}$'),
    title        text NOT NULL CHECK (title <> ''),
    layout       text NOT NULL,                 -- template layout name
    scene        text NOT NULL DEFAULT '',      -- what the image shows (free text, English works best)
    product_ids  uuid[] NOT NULL DEFAULT '{}',  -- reference products: their photos guide the model
    text         jsonb NOT NULL DEFAULT '{}',   -- tagline, headline, subline, cta, note (drawn by overlay)
    created_at   timestamptz NOT NULL DEFAULT now(),
    updated_at   timestamptz NOT NULL DEFAULT now(),
    UNIQUE (workspace_id, slug)
);

-- A generation belongs to exactly one product or one banner (scene = layout for banners).
ALTER TABLE generations ALTER COLUMN product_id DROP NOT NULL,
    ADD COLUMN banner_id uuid REFERENCES banners (id) ON DELETE RESTRICT,
    ADD CONSTRAINT generations_owner CHECK ((product_id IS NULL) <> (banner_id IS NULL));
ALTER TABLE jobs ALTER COLUMN product_id DROP NOT NULL,
    ADD COLUMN banner_id uuid REFERENCES banners (id) ON DELETE RESTRICT;
CREATE INDEX generations_banner_idx ON generations (banner_id, created_at DESC) WHERE banner_id IS NOT NULL;

-- +goose Down
DROP INDEX generations_banner_idx;
ALTER TABLE jobs DROP COLUMN banner_id;
ALTER TABLE generations DROP CONSTRAINT generations_owner, DROP COLUMN banner_id;
DROP TABLE banners;
