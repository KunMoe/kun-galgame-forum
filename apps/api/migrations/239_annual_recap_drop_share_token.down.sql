-- The tokens are not restored; is_public decides who may read a recap.

BEGIN;

ALTER TABLE annual_recap ADD COLUMN IF NOT EXISTS share_token text;
ALTER TABLE annual_recap DROP CONSTRAINT IF EXISTS annual_recap_share_token_key;
ALTER TABLE annual_recap ADD CONSTRAINT annual_recap_share_token_key UNIQUE (share_token);

COMMIT;
