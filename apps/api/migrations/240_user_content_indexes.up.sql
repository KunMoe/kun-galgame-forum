-- 240: indexes for "what did this user post".
--
-- None of these four tables had one, so every profile page read all of them:
-- 79,000 resources, 18,000 replies, 4,000 topics and 4,000 comments, 7.2 million
-- times by 2026-12-26 and the forum's most expensive query. At that evening's
-- peak, with no CPU left on the host, one such read took 250 ms.
-- galgame.creator_user_id is read the same way on the same page.
--
-- No row changes. The tables are small, so the builds hold their locks for well
-- under a second each.

BEGIN;

CREATE INDEX IF NOT EXISTS idx_topic_user_created ON topic (user_id, created DESC);
CREATE INDEX IF NOT EXISTS idx_topic_reply_user_created ON topic_reply (user_id, created DESC);
CREATE INDEX IF NOT EXISTS idx_topic_comment_user_created ON topic_comment (user_id, created DESC);
CREATE INDEX IF NOT EXISTS idx_galgame_resource_user_created ON galgame_resource (user_id, created DESC);
CREATE INDEX IF NOT EXISTS idx_galgame_creator_created ON galgame (creator_user_id, created DESC);

COMMIT;
