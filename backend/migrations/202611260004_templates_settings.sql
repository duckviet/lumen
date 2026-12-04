-- +goose Up
-- Every save appends a version; the highest version is current. Jobs record the version they used.
CREATE TABLE template_versions (
    id           uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    workspace_id uuid NOT NULL REFERENCES workspaces (id),
    version      int  NOT NULL CHECK (version > 0),
    body         jsonb NOT NULL,
    note         text NOT NULL DEFAULT '',
    author_id    uuid REFERENCES accounts (id) ON DELETE SET NULL,
    created_at   timestamptz NOT NULL DEFAULT now(),
    UNIQUE (workspace_id, version)
);

CREATE TABLE workspace_settings (
    workspace_id uuid PRIMARY KEY REFERENCES workspaces (id),
    provider     text NOT NULL,
    model        text NOT NULL,
    budget_usd   numeric(10, 2) NOT NULL CHECK (budget_usd >= 0),
    concurrency  int NOT NULL CHECK (concurrency BETWEEN 1 AND 10),
    updated_at   timestamptz NOT NULL DEFAULT now(),
    updated_by   uuid REFERENCES accounts (id) ON DELETE SET NULL
);

-- +goose Down
DROP TABLE workspace_settings;
DROP TABLE template_versions;
