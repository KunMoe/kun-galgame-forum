-- Database kun_community. Comments left on this forum's works, ratings,
-- resources and so on (topic comments are the forum's own table), and on the
-- two sister sites.
WITH post AS (
  SELECT p.author_id AS uid, t.site, extract(month FROM p.created_at AT TIME ZONE 'Asia/Shanghai')::int AS m, count(*) AS n
  FROM community_post p
  JOIN community_thread t ON t.id = p.thread_id
  WHERE t.site IN ('kungal', 'moyu', 'letmoe') AND p.status = 0
    AND p.created_at >= :'since'::timestamptz AND p.created_at < :'until'::timestamptz
  GROUP BY 1, 2, 3
)
SELECT json_build_object(
  'user_id', uid,
  'wall_comment_count', coalesce(sum(n) FILTER (WHERE site = 'kungal'), 0),
  'wall_months', coalesce(json_object_agg(m, n) FILTER (WHERE site = 'kungal'), '{}'::json),
  'moyu', json_build_object('comment_count', coalesce(sum(n) FILTER (WHERE site = 'moyu'), 0)),
  'letmoe', json_build_object('comment_count', coalesce(sum(n) FILTER (WHERE site = 'letmoe'), 0)))
FROM post
GROUP BY uid;
