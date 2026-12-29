-- name: ListOnHiddenWorks :many
SELECT 'game' AS source, g.id::bigint AS id FROM galgame g WHERE g.id = ANY(@game::int[]) AND NOT g.catalog_rendered
UNION ALL
SELECT 'resource', t.id::bigint FROM galgame_resource t JOIN galgame g ON g.id = t.work_id
WHERE t.id = ANY(@resource::int[]) AND NOT g.catalog_rendered
UNION ALL
SELECT 'rating', t.id::bigint FROM galgame_rating t JOIN galgame g ON g.id = t.work_id
WHERE t.id = ANY(@rating::int[]) AND NOT g.catalog_rendered
UNION ALL
SELECT DISTINCT 'quiz', t.quiz_id::bigint FROM galgame_quiz_galgame t JOIN galgame g ON g.id = t.work_id
WHERE t.quiz_id = ANY(@quiz::int[]) AND NOT g.catalog_rendered
UNION ALL
SELECT DISTINCT 'walkthrough', t.id FROM (
	SELECT substring(fa.link FROM '^/galgame-walkthrough/([0-9]{1,18})$')::bigint AS id, fa.work_id
	FROM feed_activity fa WHERE fa.type = 'GALGAME_WALKTHROUGH_COMMENT_CREATION'
) t JOIN galgame g ON g.id = t.work_id
WHERE t.id = ANY(@walkthrough::bigint[]) AND NOT g.catalog_rendered;

-- name: ListWebsiteHosts :many
SELECT id, url FROM galgame_website WHERE id = ANY(@ids::int[]) AND url <> '';
