-- 235: a record of every galgame resource deleted through the API.
--
-- DELETE /galgame-resources/{id} removed the row and its links and told no
-- one. The only trace was the uploader's content_removed moemoepoint entry,
-- which names neither the work nor who deleted it. On 2026-12-08 all 35
-- resources of work 795 were deleted in one sitting; when an uploader asked
-- why, the work could only be read back from a full prod dump, and who
-- deleted them could not be found at all.
--
-- Each deletion now writes one row in the same transaction: the resource as it
-- was (every column of galgame_resource plus its links, in snapshot), who
-- uploaded it, who deleted it, and the optional reason, which the uploader is
-- also sent when someone else deleted the resource. Nothing is backfilled:
-- earlier deletions left nothing to copy.
--
-- Migrate before the deploy: the new delete writes this table inside its
-- transaction, so without it every resource deletion fails.

BEGIN;

CREATE TABLE IF NOT EXISTS galgame_resource_deletion (
  id          bigserial PRIMARY KEY,
  resource_id integer NOT NULL,
  work_id     integer NOT NULL,
  uploader_id integer NOT NULL,
  actor_id    integer NOT NULL,
  reason      text,
  snapshot    jsonb NOT NULL,
  created_at  timestamptz NOT NULL DEFAULT now()
);

CREATE INDEX IF NOT EXISTS idx_galgame_resource_deletion_created
  ON galgame_resource_deletion (created_at DESC, id DESC);
CREATE INDEX IF NOT EXISTS idx_galgame_resource_deletion_uploader
  ON galgame_resource_deletion (uploader_id, created_at DESC);
CREATE INDEX IF NOT EXISTS idx_galgame_resource_deletion_work
  ON galgame_resource_deletion (work_id, created_at DESC);

SELECT user_purge_archive_attach();

COMMIT;
