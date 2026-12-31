-- Database kun_community. Comments on this forum's walls.
-- One line per metric: what was added per month this year and last year, and how
-- many there are in all. Two files may name one metric; their numbers add up.
WITH item AS (
  SELECT 'comment'::text AS metric, extract(year FROM p.created_at AT TIME ZONE 'Asia/Shanghai')::int AS y, extract(month FROM p.created_at AT TIME ZONE 'Asia/Shanghai')::int AS m FROM community_post p JOIN community_thread t ON t.id = p.thread_id WHERE t.site = 'kungal' AND p.status = 0
), y AS (
  SELECT extract(year FROM :'since'::timestamptz AT TIME ZONE 'Asia/Shanghai')::int AS now
), cell AS (
  SELECT q.metric, g.m,
    count(i.m) FILTER (WHERE i.y = y.now) AS this_year, count(i.m) FILTER (WHERE i.y = y.now - 1) AS last_year
  FROM (SELECT DISTINCT metric FROM item) q CROSS JOIN y CROSS JOIN generate_series(1, 12) AS g(m)
  LEFT JOIN item i ON i.metric = q.metric AND i.m = g.m
  GROUP BY q.metric, g.m
)
SELECT json_build_object(
  'metric', c.metric,
  'this_year', json_agg(c.this_year ORDER BY c.m),
  'last_year', CASE WHEN false THEN NULL ELSE json_agg(c.last_year ORDER BY c.m) END,
  'total', (SELECT count(*) FROM item i, y WHERE i.metric = c.metric AND i.y <= y.now))
FROM cell c GROUP BY c.metric;
