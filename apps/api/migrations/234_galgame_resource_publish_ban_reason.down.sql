-- Merge snapshots keep the key; jsonb_populate_record ignores it once the
-- column is gone.

ALTER TABLE galgame DROP COLUMN IF EXISTS resource_publish_ban_reason;
