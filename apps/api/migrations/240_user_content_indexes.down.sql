BEGIN;

DROP INDEX IF EXISTS idx_topic_user_created;
DROP INDEX IF EXISTS idx_topic_reply_user_created;
DROP INDEX IF EXISTS idx_topic_comment_user_created;
DROP INDEX IF EXISTS idx_galgame_resource_user_created;
DROP INDEX IF EXISTS idx_galgame_creator_created;

COMMIT;
