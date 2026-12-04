-- +goose Up
-- The deliverable of a generation: cropped, finished WebP. render_finish records the template
-- finish used, so a stale render (finish changed since) can be detected and redone for free.
ALTER TABLE generations
    ADD COLUMN render_key    text NOT NULL DEFAULT '',
    ADD COLUMN render_sha256 text NOT NULL DEFAULT '',
    ADD COLUMN render_finish text NOT NULL DEFAULT '',
    ADD COLUMN render_error  text NOT NULL DEFAULT '',
    ADD COLUMN rendered_at   timestamptz;

-- +goose Down
ALTER TABLE generations
    DROP COLUMN render_key, DROP COLUMN render_sha256, DROP COLUMN render_finish,
    DROP COLUMN render_error, DROP COLUMN rendered_at;
