-- +goose Up
-- A review is valid only while render_sha256 equals the generation's current render.
CREATE TABLE reviews (
    generation_id uuid PRIMARY KEY REFERENCES generations (id) ON DELETE CASCADE,
    workspace_id  uuid NOT NULL REFERENCES workspaces (id),
    status        text NOT NULL CHECK (status IN ('approved', 'rejected')),
    checks        text[] NOT NULL DEFAULT '{}',
    render_sha256 text NOT NULL,
    export_key    text NOT NULL DEFAULT '',
    reviewer_id   uuid REFERENCES accounts (id) ON DELETE SET NULL,
    reviewed_at   timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX reviews_export_idx ON reviews (workspace_id, export_key) WHERE status = 'approved';

-- +goose Down
DROP TABLE reviews;
