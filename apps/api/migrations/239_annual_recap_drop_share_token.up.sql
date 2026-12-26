-- 239: drop annual_recap.share_token.
--
-- Migration 238 replaced it with is_public, and the API released with 238 was
-- the first that no longer selects it, so this must not reach a database before
-- that release has been deployed. The unique constraint goes with the column.
-- No recap existed in production while tokens were in use.

BEGIN;

ALTER TABLE annual_recap DROP COLUMN IF EXISTS share_token;

COMMIT;
