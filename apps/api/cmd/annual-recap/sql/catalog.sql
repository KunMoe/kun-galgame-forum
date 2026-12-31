-- Database kun_catalog. What each user did with works this year.
--
-- A folder copied from someone else is not the user's collecting. A rating also
-- writes a done state, so played counts distinct works, never rows. Tags are
-- genre and setting only: character, relationship and adult tags say more about
-- a person than a page they may publish should.
WITH w AS (
  SELECT :'since'::timestamptz AS since, :'until'::timestamptz AS until
), played AS (
  SELECT s.actor_uid AS uid, s.work_id FROM catalog_user_work_state s, w
  WHERE s.state IN (2, 3, 4, 5) AND s.updated_at >= w.since AND s.created_at < w.until
  UNION SELECT r.actor_uid, r.work_id FROM catalog_user_work_rating r, w
  WHERE r.created_at >= w.since AND r.created_at < w.until
  UNION SELECT p.actor_uid, p.work_id FROM catalog_user_playtime p, w
  WHERE p.created_at >= w.since AND p.created_at < w.until
), finished AS (
  SELECT s.actor_uid AS uid, count(*) AS n FROM catalog_user_work_state s, w
  WHERE s.state = 3 AND s.updated_at >= w.since AND s.created_at < w.until GROUP BY 1
), wished AS (
  SELECT s.actor_uid AS uid, count(*) AS n FROM catalog_user_work_state s, w
  WHERE s.state = 1 AND s.created_at >= w.since AND s.created_at < w.until GROUP BY 1
), collected AS (
  SELECT DISTINCT i.owner_uid AS uid, i.work_id
  FROM catalog_user_folder_item i
  JOIN catalog_user_folder f ON f.id = i.folder_id AND f.copied_from_folder_id IS NULL, w
  WHERE i.created_at >= w.since AND i.created_at < w.until
), touched AS (
  SELECT uid, work_id FROM played UNION SELECT uid, work_id FROM collected
), work_tag AS (
  SELECT DISTINCT wt.work_id, t.id AS tag_id, t.name,
    ln((SELECT count(*) FROM catalog_work WHERE deleted_at IS NULL)::numeric / greatest(c.n_all, 1)) AS rarity
  FROM catalog_work_tag wt
  JOIN catalog_tag_source_map m ON m.source_id = wt.source_id AND m.source_name = wt.name
  JOIN catalog_tag t ON t.id = m.tag_id
  JOIN catalog_tag_work_count c ON c.tag_id = t.id
  WHERE t.category_id IN (1, 4) AND NOT t.sexual AND t.kind = 0 AND t.tier < 2 AND c.n_all >= 150
    AND t.name NOT IN ('爱情酒店', '魅魔', 'Q版CG', '附身', '肉体恐怖')
    AND wt.work_id IN (SELECT work_id FROM touched)
), tag_rank AS (
  SELECT t.uid, g.name, count(*) AS n,
    row_number() OVER (PARTITION BY t.uid ORDER BY count(*) * min(g.rarity) DESC, g.name) AS rn
  FROM touched t JOIN work_tag g ON g.work_id = t.work_id
  GROUP BY t.uid, g.tag_id, g.name
  HAVING count(*) >= 2
), tags AS (
  SELECT uid, json_agg(json_build_object('name', name, 'work_count', n) ORDER BY rn) AS top
  FROM tag_rank WHERE rn <= 5 GROUP BY uid
), work_maker AS (
  SELECT DISTINCT ON (wl.work_id) wl.work_id, wl.label_id
  FROM catalog_work_label wl
  WHERE wl.kind IN (0, 2, 3) AND wl.work_id IN (SELECT work_id FROM touched)
  ORDER BY wl.work_id, (wl.kind = 3) DESC, (wl.kind = 2) DESC, wl.label_id
), maker_rank AS (
  SELECT t.uid, k.label_id, count(*) AS n,
    row_number() OVER (PARTITION BY t.uid ORDER BY count(*) DESC, k.label_id) AS rn
  FROM touched t JOIN work_maker k ON k.work_id = t.work_id
  GROUP BY t.uid, k.label_id
  HAVING count(*) >= 2
), maker AS (
  SELECT r.uid, json_build_object('company_id', l.id, 'name', l.display_name, 'work_count', r.n) AS top
  FROM maker_rank r JOIN catalog_label l ON l.id = r.label_id WHERE r.rn = 1
), played_n AS (
  SELECT uid, count(*) AS n FROM played GROUP BY uid
), collected_n AS (
  SELECT uid, count(*) AS n FROM collected GROUP BY uid
), who AS (
  SELECT uid FROM touched UNION SELECT uid FROM wished
)
SELECT json_build_object(
  'user_id', who.uid,
  'played_count', coalesce(p.n, 0),
  'finished_count', coalesce(f.n, 0),
  'wished_count', coalesce(ws.n, 0),
  'collected_count', coalesce(c.n, 0),
  'top_tags', coalesce(tg.top, '[]'::json),
  'top_company', mk.top,
  'is_play_private', coalesce(pr.play_records_private, false))
FROM who
LEFT JOIN played_n p ON p.uid = who.uid
LEFT JOIN collected_n c ON c.uid = who.uid
LEFT JOIN finished f ON f.uid = who.uid
LEFT JOIN wished ws ON ws.uid = who.uid
LEFT JOIN tags tg ON tg.uid = who.uid
LEFT JOIN maker mk ON mk.uid = who.uid
LEFT JOIN catalog_user_privacy pr ON pr.actor_uid = who.uid;
