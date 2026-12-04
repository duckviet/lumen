-- +goose Up
CREATE TABLE workspaces (
    id         uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    slug       text NOT NULL UNIQUE CHECK (slug ~ '^[a-z0-9][a-z0-9-]{1,62}$'),
    name       text NOT NULL,
    created_at timestamptz NOT NULL DEFAULT now()
);

-- Single workspace until multi-tenant UI exists.
INSERT INTO workspaces (slug, name) VALUES ('tran-vang', 'Trần Vàng');

-- +goose Down
DROP TABLE workspaces;
