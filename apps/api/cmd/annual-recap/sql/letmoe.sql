-- Database kun_letmoe. A resource imported from this forum is one the uploader
-- published here, and the forum export counts it already.
WITH w AS (
  SELECT :'since'::timestamptz AS since, :'until'::timestamptz AS until
), res AS (
  SELECT r.user_id AS uid, count(*) AS n, sum(r.download_count) AS downloads FROM resource r, w
  WHERE r.created >= w.since AND r.created < w.until AND r.status NOT IN ('rejected', 'takedown')
    AND NOT EXISTS (SELECT 1 FROM resource_import i WHERE i.resource_id = r.id)
  GROUP BY 1
), favs AS (
  SELECT uid, count(*) AS n FROM (
    SELECT f.user_id AS uid FROM favorite f, w WHERE f.created >= w.since AND f.created < w.until
    UNION ALL SELECT f.user_id FROM resource_favorite f, w WHERE f.created >= w.since AND f.created < w.until
  ) q GROUP BY uid
), who AS (
  SELECT uid FROM res UNION SELECT uid FROM favs
)
SELECT json_build_object(
  'user_id', who.uid,
  'has_visited_letmoe', true,
  'letmoe', json_build_object(
    'resource_count', coalesce(res.n, 0),
    'download_count', coalesce(res.downloads, 0),
    'favorite_count', coalesce(favs.n, 0)))
FROM who LEFT JOIN res USING (uid) LEFT JOIN favs USING (uid);
