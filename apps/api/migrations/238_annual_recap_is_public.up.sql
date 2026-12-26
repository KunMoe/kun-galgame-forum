-- 238: a published recap is found by its owner instead of by a random token.
--
-- The public address becomes /annual-recap/share/<user id>, so what has to be
-- stored is only whether the recap is published. Recaps that hold a token now
-- stay published; the token itself stops working, and nothing reads the column
-- after this release.
--
-- share_token stays for one release: the API that runs until the deploy has
-- finished still selects it. The next migration drops it.

BEGIN;

ALTER TABLE annual_recap ADD COLUMN IF NOT EXISTS is_public boolean NOT NULL DEFAULT false;

UPDATE annual_recap SET is_public = true WHERE share_token IS NOT NULL AND NOT is_public;

COMMIT;
