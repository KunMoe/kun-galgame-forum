-- name: ListKinds :many
SELECT DISTINCT topic_id, 'poll' AS kind FROM topic_poll WHERE topic_id = ANY(@topic_ids::int[])
UNION ALL
SELECT DISTINCT topic_id, 'lottery' AS kind FROM topic_lottery WHERE topic_id = ANY(@topic_ids::int[]);
