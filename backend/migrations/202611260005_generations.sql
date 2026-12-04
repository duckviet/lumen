-- +goose Up
CREATE TABLE jobs (
    id           uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    workspace_id uuid NOT NULL REFERENCES workspaces (id),
    created_by   uuid REFERENCES accounts (id) ON DELETE SET NULL,
    product_id   uuid NOT NULL REFERENCES products (id) ON DELETE RESTRICT,
    quality      text NOT NULL CHECK (quality IN ('draft', 'final')),
    estimate_usd numeric(10, 4) NOT NULL,
    created_at   timestamptz NOT NULL DEFAULT now()
);

-- One row per image. cache_key = hash(provider, model, prompt, input hashes, quality, size, variant):
-- asking for the same image again never calls the API twice.
CREATE TABLE generations (
    id               uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    workspace_id     uuid NOT NULL REFERENCES workspaces (id),
    job_id           uuid NOT NULL REFERENCES jobs (id),
    product_id       uuid NOT NULL REFERENCES products (id) ON DELETE RESTRICT,
    scene            text NOT NULL,
    variant          int  NOT NULL CHECK (variant BETWEEN 1 AND 10),
    quality          text NOT NULL CHECK (quality IN ('draft', 'final')),
    provider         text NOT NULL,
    model            text NOT NULL,
    width            int  NOT NULL,
    height           int  NOT NULL,
    prompt           text NOT NULL,
    template_version int  NOT NULL,
    input_keys       text[] NOT NULL,
    input_hashes     text[] NOT NULL,
    cache_key        text NOT NULL,
    status           text NOT NULL DEFAULT 'queued' CHECK (status IN ('queued', 'running', 'done', 'failed')),
    error            text NOT NULL DEFAULT '',
    attempts         int  NOT NULL DEFAULT 0,
    output_key       text NOT NULL DEFAULT '',
    estimate_usd     numeric(10, 4) NOT NULL,
    cost_usd         numeric(10, 4) NOT NULL DEFAULT 0,
    cost_estimated   boolean NOT NULL DEFAULT false,
    created_at       timestamptz NOT NULL DEFAULT now(),
    started_at       timestamptz,
    finished_at      timestamptz,
    UNIQUE (workspace_id, cache_key)
);
CREATE INDEX generations_queue_idx ON generations (created_at) WHERE status = 'queued';
CREATE INDEX generations_product_idx ON generations (product_id, scene, quality, created_at DESC);

-- +goose Down
DROP TABLE generations;
DROP TABLE jobs;
