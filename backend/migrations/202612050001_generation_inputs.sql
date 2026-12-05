-- +goose Up
-- Snapshot of the owner's form when the image was queued (product or banner fields), so the UI can
-- show what produced an image and copy it back into the form. '{}' for images made before this.
ALTER TABLE generations ADD COLUMN inputs jsonb NOT NULL DEFAULT '{}';

-- +goose Down
ALTER TABLE generations DROP COLUMN inputs;
