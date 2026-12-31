-- Database kungalgame. What each user did on the forum this year.
--
-- Resources that moved to LetMoe left galgame_resource, so their rows are read
-- back from galgame_resource_relocation; otherwise the uploaders who moved lose
-- most of their year. A quiz's own author has an answer row too (role author).
WITH w AS (
  SELECT :'since'::timestamptz AS since, :'until'::timestamptz AS until
), post AS (
  SELECT t.user_id AS uid, 'topic' AS what, t.id AS topic_id, t.created AS at FROM topic t, w
  WHERE t.status <> 1 AND t.created >= w.since AND t.created < w.until
  UNION ALL SELECT r.user_id, 'reply', r.topic_id, r.created FROM topic_reply r, w
  WHERE r.status = 0 AND r.created >= w.since AND r.created < w.until
  UNION ALL SELECT c.user_id, 'comment', c.topic_id, c.created FROM topic_comment c, w
  WHERE c.status = 0 AND c.created >= w.since AND c.created < w.until
), resource AS (
  SELECT r.user_id AS uid, r.created AS at, r.download FROM galgame_resource r, w
  WHERE r.created >= w.since AND r.created < w.until
  UNION ALL
  SELECT m.uploader_id, (m.payload->>'created')::timestamptz, coalesce((m.payload->>'download')::int, 0)
  FROM galgame_resource_relocation m, w
  WHERE (m.payload->>'created')::timestamptz >= w.since AND (m.payload->>'created')::timestamptz < w.until
), rating AS (
  SELECT r.user_id AS uid, r.work_id, r.overall, r.created AS at FROM galgame_rating r, w
  WHERE r.created >= w.since AND r.created < w.until
), given AS (
  SELECT x.user_id AS uid, x.created AS at FROM topic_reaction x, w WHERE x.created >= w.since AND x.created < w.until
  UNION ALL SELECT x.user_id, x.created FROM topic_reply_reaction x, w WHERE x.created >= w.since AND x.created < w.until
  UNION ALL SELECT x.user_id, x.created FROM topic_comment_like x, w WHERE x.created >= w.since AND x.created < w.until
  UNION ALL SELECT x.user_id, x.created FROM galgame_resource_like x, w WHERE x.created >= w.since AND x.created < w.until
  UNION ALL SELECT x.user_id, x.created FROM galgame_rating_like x, w WHERE x.created >= w.since AND x.created < w.until
  UNION ALL SELECT x.user_id, x.created FROM topic_upvote x, w WHERE x.created >= w.since AND x.created < w.until
), received AS (
  SELECT t.user_id AS uid, x.user_id AS by_id, false AS up FROM topic_reaction x JOIN topic t ON t.id = x.topic_id, w
  WHERE x.reaction <> 'dislike' AND x.created >= w.since AND x.created < w.until
  UNION ALL SELECT r.user_id, x.user_id, false FROM topic_reply_reaction x JOIN topic_reply r ON r.id = x.topic_reply_id, w
  WHERE x.reaction <> 'dislike' AND x.created >= w.since AND x.created < w.until
  UNION ALL SELECT c.user_id, x.user_id, false FROM topic_comment_like x JOIN topic_comment c ON c.id = x.topic_comment_id, w
  WHERE x.created >= w.since AND x.created < w.until
  UNION ALL SELECT r.user_id, x.user_id, false FROM galgame_resource_like x JOIN galgame_resource r ON r.id = x.galgame_resource_id, w
  WHERE x.created >= w.since AND x.created < w.until
  UNION ALL SELECT r.user_id, x.user_id, false FROM galgame_rating_like x JOIN galgame_rating r ON r.id = x.galgame_rating_id, w
  WHERE x.created >= w.since AND x.created < w.until
  UNION ALL SELECT t.user_id, x.user_id, true FROM topic_upvote x JOIN topic t ON t.id = x.topic_id, w
  WHERE x.created >= w.since AND x.created < w.until
), work_like AS (
  SELECT l.user_id AS uid, l.created AS at FROM galgame_like l, w WHERE l.created >= w.since AND l.created < w.until
), topic_fav AS (
  SELECT f.user_id AS uid, f.created AS at FROM topic_favorite f, w WHERE f.created >= w.since AND f.created < w.until
), answer AS (
  SELECT a.user_id AS uid, a.is_correct, a.created AS at FROM galgame_quiz_answer a, w
  WHERE a.role = 'answerer' AND a.created >= w.since AND a.created < w.until
), quiz AS (
  SELECT q.user_id AS uid, q.created AS at FROM galgame_quiz q, w WHERE q.created >= w.since AND q.created < w.until
), edit AS (
  SELECT g.user_id AS uid, g.created AS at FROM galgame_activity g, w WHERE g.created >= w.since AND g.created < w.until
), act AS (
  SELECT uid, at FROM post UNION ALL SELECT uid, at FROM resource UNION ALL SELECT uid, at FROM rating
  UNION ALL SELECT uid, at FROM given UNION ALL SELECT uid, at FROM work_like UNION ALL SELECT uid, at FROM topic_fav
  UNION ALL SELECT uid, at FROM answer UNION ALL SELECT uid, at FROM quiz UNION ALL SELECT uid, at FROM edit
), month AS (
  SELECT uid, json_object_agg(m, n) AS months
  FROM (SELECT uid, extract(month FROM at AT TIME ZONE 'Asia/Shanghai')::int AS m, count(*) AS n FROM act GROUP BY 1, 2) q
  GROUP BY uid
), posts AS (
  SELECT uid, count(*) FILTER (WHERE what = 'topic') AS topics, count(*) FILTER (WHERE what = 'reply') AS replies,
    count(*) FILTER (WHERE what = 'comment') AS comments
  FROM post GROUP BY uid
), night AS (
  SELECT DISTINCT ON (uid) uid, at FROM post
  WHERE extract(hour FROM at AT TIME ZONE 'Asia/Shanghai') < 6
  ORDER BY uid, (at AT TIME ZONE 'Asia/Shanghai')::time DESC
), hot AS (
  SELECT DISTINCT ON (t.user_id) t.user_id AS uid, t.id FROM topic t, w
  WHERE t.status <> 1 AND t.created >= w.since AND t.created < w.until
  ORDER BY t.user_id, t.like_count * 3 + t.reply_count + t.favorite_count * 2 DESC, t.view DESC, t.id
), rated AS (
  SELECT uid, count(*) AS n, round(avg(overall), 2) AS average FROM rating GROUP BY uid
), best AS (
  SELECT DISTINCT ON (uid) uid, work_id, overall FROM rating ORDER BY uid, overall DESC, at DESC
), site AS (
  SELECT round(avg(overall), 2) AS average FROM rating
), res AS (SELECT uid, count(*) AS n, sum(download) AS downloads FROM resource GROUP BY uid)
, giv AS (SELECT uid, count(*) AS n FROM given GROUP BY uid)
, rec AS (SELECT uid, count(*) FILTER (WHERE NOT up) AS likes, count(*) FILTER (WHERE up) AS upvotes
          FROM received WHERE uid <> by_id GROUP BY uid)
, wl AS (SELECT uid, count(*) AS n FROM work_like GROUP BY uid)
, tf AS (SELECT uid, count(*) AS n FROM topic_fav GROUP BY uid)
, ans AS (SELECT uid, count(*) AS n, count(*) FILTER (WHERE is_correct) AS correct FROM answer GROUP BY uid)
, qz AS (SELECT uid, count(*) AS n FROM quiz GROUP BY uid)
, ed AS (SELECT uid, count(*) AS n FROM edit GROUP BY uid)
, who AS (SELECT uid FROM act UNION SELECT uid FROM rec)
SELECT json_build_object(
  'user_id', who.uid,
  'months', coalesce(month.months, '{}'::json),
  'topic_count', coalesce(posts.topics, 0),
  'reply_count', coalesce(posts.replies, 0),
  'topic_comment_count', coalesce(posts.comments, 0),
  'hottest_topic_id', hot.id,
  'latest_night_at', night.at,
  'resource_count', coalesce(res.n, 0),
  'download_count', coalesce(res.downloads, 0),
  'edit_count', coalesce(ed.n, 0),
  'quiz_count', coalesce(qz.n, 0),
  'rating_count', coalesce(rated.n, 0),
  'average_overall', rated.average,
  'site_average_overall', site.average,
  'best_work_id', best.work_id,
  'best_work_overall', best.overall,
  'liked_work_count', coalesce(wl.n, 0),
  'favorited_topic_count', coalesce(tf.n, 0),
  'given_reaction_count', coalesce(giv.n, 0),
  'received_like_count', coalesce(rec.likes, 0),
  'received_upvote_count', coalesce(rec.upvotes, 0),
  'answer_count', coalesce(ans.n, 0),
  'correct_count', coalesce(ans.correct, 0))
FROM who CROSS JOIN site
LEFT JOIN month USING (uid) LEFT JOIN posts USING (uid) LEFT JOIN hot USING (uid) LEFT JOIN night USING (uid)
LEFT JOIN rated USING (uid) LEFT JOIN best USING (uid) LEFT JOIN res USING (uid) LEFT JOIN ed USING (uid)
LEFT JOIN qz USING (uid) LEFT JOIN wl USING (uid) LEFT JOIN tf USING (uid) LEFT JOIN giv USING (uid)
LEFT JOIN rec USING (uid) LEFT JOIN ans USING (uid);
