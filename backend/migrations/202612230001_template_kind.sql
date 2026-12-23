-- +goose Up
-- A template is for product photos or for banners, chosen when it is made; each kind has its own default.
ALTER TABLE templates ADD COLUMN kind text NOT NULL DEFAULT 'product' CHECK (kind IN ('product', 'banner')),
    ADD COLUMN copied_from uuid;
DROP INDEX templates_one_default;
CREATE UNIQUE INDEX templates_one_default ON templates (workspace_id, kind) WHERE is_default;

-- Existing templates served both. The default, and any template a banner uses, gets a banner copy
-- with the same versions; banners move to the copy. Old images keep pointing at the original, which still renders them.
INSERT INTO templates (workspace_id, name, tags, brand_kit_id, cover_key, is_default, archived, created_at, kind, copied_from)
SELECT t.workspace_id, t.name, t.tags, t.brand_kit_id, t.cover_key, t.is_default, t.archived, t.created_at, 'banner', t.id
FROM templates t
WHERE t.is_default OR EXISTS (SELECT 1 FROM banners b WHERE b.template_id = t.id);
INSERT INTO template_versions (workspace_id, template_id, version, body, note, author_id, created_at)
SELECT tv.workspace_id, t.id, tv.version, tv.body, tv.note, tv.author_id, tv.created_at
FROM template_versions tv JOIN templates t ON t.copied_from = tv.template_id;
UPDATE banners b SET template_id = t.id FROM templates t WHERE t.copied_from = b.template_id;
ALTER TABLE templates DROP COLUMN copied_from;

-- +goose Down
-- Banners and images go back to the workspace's product default; banner templates are dropped.
UPDATE banners SET template_id = NULL WHERE template_id IN (SELECT id FROM templates WHERE kind = 'banner');
UPDATE generations g SET template_id = d.id
FROM templates bt, templates d
WHERE bt.id = g.template_id AND bt.kind = 'banner' AND d.workspace_id = bt.workspace_id AND d.kind = 'product' AND d.is_default;
DELETE FROM generations WHERE preview_template_id IN (SELECT id FROM templates WHERE kind = 'banner');
DELETE FROM templates WHERE kind = 'banner';
DROP INDEX templates_one_default;
CREATE UNIQUE INDEX templates_one_default ON templates (workspace_id) WHERE is_default;
ALTER TABLE templates DROP COLUMN kind;
