-- Options fall back to id order. Archived rows keep their position key, which
-- jsonb_populate_record ignores once the column is gone.

BEGIN;

DROP INDEX IF EXISTS idx_topic_poll_option_poll_position;

ALTER TABLE topic_poll_option DROP COLUMN IF EXISTS position;

COMMIT;
