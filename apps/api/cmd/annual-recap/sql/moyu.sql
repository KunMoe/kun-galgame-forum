-- Database kungalgame_patch. Who signed in to moyu this year, and what they did.
-- last_login_time is text: older rows hold epoch milliseconds, newer ones RFC 3339.
WITH w AS (
  SELECT :'since'::timestamptz AS since, :'until'::timestamptz AS until
), visit AS (
  SELECT u.id AS uid FROM "user" u, w
  WHERE u.created >= w.since
     OR CASE
          WHEN u.last_login_time ~ '^[0-9]+$' THEN to_timestamp(u.last_login_time::bigint / 1000.0)
          WHEN u.last_login_time ~ '^[0-9]{4}-' THEN u.last_login_time::timestamptz
        END >= w.since
), resource AS (
  SELECT r.user_id AS uid, count(*) AS n, sum(r.download) AS downloads FROM patch_resource r, w
  WHERE r.created >= w.since AND r.created < w.until GROUP BY 1
), favorite AS (
  SELECT f.user_id AS uid, count(*) AS n FROM user_patch_resource_favorite_relation f, w
  WHERE f.created >= w.since AND f.created < w.until GROUP BY 1
), who AS (
  SELECT uid FROM visit UNION SELECT uid FROM resource UNION SELECT uid FROM favorite
)
SELECT json_build_object(
  'user_id', who.uid,
  'has_visited_moyu', true,
  'moyu', json_build_object(
    'resource_count', coalesce(r.n, 0),
    'download_count', coalesce(r.downloads, 0),
    'favorite_count', coalesce(f.n, 0)))
FROM who LEFT JOIN resource r USING (uid) LEFT JOIN favorite f USING (uid);
