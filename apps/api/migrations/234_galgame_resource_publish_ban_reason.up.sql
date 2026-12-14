-- 234: a moderator can say why a work is closed to download resources.
--
-- The resource tab showed one fixed sentence for every banned work, so readers
-- could not tell a copyright-holder notice from any other cause. The reason is
-- written by PUT /works/{work_id}/resource-publish-ban and cleared by DELETE.
-- NULL means no reason was given; readers then see the generic sentence.
--
-- Existing banned works keep NULL: no reason was ever recorded for them.

ALTER TABLE galgame ADD COLUMN IF NOT EXISTS resource_publish_ban_reason text;
