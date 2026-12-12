-- 232: poll options get an explicit display order.
--
-- Options were shown in id order, so an author could not move one. position is
-- the index in the poll's option list, written by createPoll and updatePoll.
--
-- Existing rows take their id order within the poll, which is the order every
-- reader showed until now, so no poll looks different after the migration.

BEGIN;

ALTER TABLE topic_poll_option
  ADD COLUMN IF NOT EXISTS position integer NOT NULL DEFAULT 0;

UPDATE topic_poll_option o
   SET position = r.rn
  FROM (
    SELECT id, (ROW_NUMBER() OVER (PARTITION BY poll_id ORDER BY id) - 1)::int AS rn
      FROM topic_poll_option
  ) r
 WHERE o.id = r.id
   AND o.position IS DISTINCT FROM r.rn;

CREATE INDEX IF NOT EXISTS idx_topic_poll_option_poll_position
  ON topic_poll_option (poll_id, position, id);

COMMIT;
