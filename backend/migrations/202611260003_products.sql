-- +goose Up
CREATE TABLE products (
    id           uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    workspace_id uuid NOT NULL REFERENCES workspaces (id),
    sku          text NOT NULL CHECK (sku ~ '^[a-z0-9][a-z0-9-]{1,80}$'),
    name         text NOT NULL CHECK (name <> ''),
    subject      text NOT NULL DEFAULT '',        -- English noun phrase used in prompts
    type         text NOT NULL DEFAULT '',        -- free label, e.g. song / dong_lanh
    locks        text[] NOT NULL DEFAULT '{}',    -- fidelity locks, one sentence each
    accessories  text NOT NULL DEFAULT '',
    scenes       text[] NOT NULL DEFAULT '{}',    -- scenes this product may be generated in
    created_at   timestamptz NOT NULL DEFAULT now(),
    updated_at   timestamptz NOT NULL DEFAULT now(),
    UNIQUE (workspace_id, sku)
);

-- Current source photo per product and scene ('source' = fallback for every scene).
-- Older objects stay in R2 so past generations remain reproducible.
CREATE TABLE product_sources (
    product_id uuid NOT NULL REFERENCES products (id) ON DELETE CASCADE,
    scene      text NOT NULL CHECK (scene ~ '^[a-z0-9_-]{1,40}$'),
    key        text NOT NULL,
    thumb_key  text NOT NULL,
    mime       text NOT NULL,
    width      int  NOT NULL,
    height     int  NOT NULL,
    bytes      bigint NOT NULL,
    sha256     text NOT NULL,
    created_at timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (product_id, scene)
);

-- +goose Down
DROP TABLE product_sources;
DROP TABLE products;
