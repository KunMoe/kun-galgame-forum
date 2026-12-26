-- 237: one frozen year-end recap per eligible user, and one report for the site.
--
-- The numbers come from five other databases (accounts, catalog, community,
-- moyu and LetMoe) as well as this one, so they cannot be computed when a page
-- is read. cmd/annual-recap merges the exports once after the year has ended
-- and writes one row per user; a user without a row has no recap.
--
--   * share_token is null while the recap is private. Publishing mints a token
--     and withdrawing clears it, so a withdrawn link never works again.
--   * galgame_index is copied out of data for the ranking.
--   * draw_points is what the user drew, drawn_at when it reached their balance.
--     The two are apart because the grant is a call to the account service: a
--     draw whose grant failed keeps its number and only repeats the grant.
--   * feedback is the user's one message to the site, theirs to rewrite.
--
-- Importing again rewrites data and galgame_index and keeps everything the user
-- did. annual_recap_site holds what every recap of the year shows alike: how
-- the site grew and what its open-source repositories received.
--
-- No row is written here. Migrate before the deploy: GET /me reads this table.

BEGIN;

CREATE TABLE IF NOT EXISTS annual_recap (
  user_id       integer NOT NULL,
  year          smallint NOT NULL,
  data          jsonb NOT NULL,
  galgame_index integer NOT NULL DEFAULT 0,
  share_token   text,
  viewed_at     timestamptz,
  draw_points   integer,
  drawn_at      timestamptz,
  feedback      text,
  feedback_at   timestamptz,
  created_at    timestamptz NOT NULL DEFAULT now(),
  updated_at    timestamptz NOT NULL DEFAULT now(),
  PRIMARY KEY (user_id, year),
  CONSTRAINT annual_recap_share_token_key UNIQUE (share_token)
);

CREATE INDEX IF NOT EXISTS idx_annual_recap_ranking
  ON annual_recap (year, galgame_index DESC, user_id);

CREATE TABLE IF NOT EXISTS annual_recap_site (
  year       smallint PRIMARY KEY,
  data       jsonb NOT NULL,
  updated_at timestamptz NOT NULL DEFAULT now()
);

SELECT user_purge_archive_attach();

COMMIT;
