-- Database kungalgame. Ratings opened in October 2025, so they have no last year.
-- One line per metric: what was added per month this year and last year, and how
-- many there are in all. Two files may name one metric; their numbers add up.
WITH item AS (
  SELECT 'topic'::text AS metric, extract(year FROM created AT TIME ZONE 'Asia/Shanghai')::int AS y, extract(month FROM created AT TIME ZONE 'Asia/Shanghai')::int AS m FROM topic WHERE status <> 1
  UNION ALL SELECT 'reply'::text AS metric, extract(year FROM created AT TIME ZONE 'Asia/Shanghai')::int AS y, extract(month FROM created AT TIME ZONE 'Asia/Shanghai')::int AS m FROM topic_reply WHERE status = 0
  UNION ALL SELECT 'comment'::text AS metric, extract(year FROM created AT TIME ZONE 'Asia/Shanghai')::int AS y, extract(month FROM created AT TIME ZONE 'Asia/Shanghai')::int AS m FROM topic_comment WHERE status = 0
  UNION ALL SELECT 'resource'::text AS metric, extract(year FROM created AT TIME ZONE 'Asia/Shanghai')::int AS y, extract(month FROM created AT TIME ZONE 'Asia/Shanghai')::int AS m FROM galgame_resource WHERE true
  UNION ALL SELECT 'resource'::text AS metric, extract(year FROM (payload->>'created')::timestamptz AT TIME ZONE 'Asia/Shanghai')::int AS y, extract(month FROM (payload->>'created')::timestamptz AT TIME ZONE 'Asia/Shanghai')::int AS m FROM galgame_resource_relocation WHERE true
  UNION ALL SELECT 'work'::text AS metric, extract(year FROM created AT TIME ZONE 'Asia/Shanghai')::int AS y, extract(month FROM created AT TIME ZONE 'Asia/Shanghai')::int AS m FROM galgame WHERE published
  UNION ALL SELECT 'rating'::text AS metric, extract(year FROM created AT TIME ZONE 'Asia/Shanghai')::int AS y, extract(month FROM created AT TIME ZONE 'Asia/Shanghai')::int AS m FROM galgame_rating WHERE true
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
  'last_year', CASE WHEN c.metric = 'rating' THEN NULL ELSE json_agg(c.last_year ORDER BY c.m) END,
  'total', (SELECT count(*) FROM item i, y WHERE i.metric = c.metric AND i.y <= y.now))
FROM cell c GROUP BY c.metric;
