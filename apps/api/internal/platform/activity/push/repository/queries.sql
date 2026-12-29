-- name: ListQueued :many
SELECT type, source_id, backfill, enqueued FROM activity_push_queue ORDER BY enqueued LIMIT @batch::int;

-- name: SaveSent :exec
-- The reconcile and the drainer record accepted writes concurrently, so the
-- older one can land last; it must not overwrite what community holds now.
INSERT INTO activity_push_sent (type, source_id, actor_id, revision, removed, sent_at)
VALUES (@type, @source_id, @actor_id, @revision, @removed, now())
ON CONFLICT (type, source_id) DO UPDATE SET
	actor_id = EXCLUDED.actor_id,
	revision = EXCLUDED.revision,
	removed = EXCLUDED.removed,
	sent_at = EXCLUDED.sent_at
WHERE activity_push_sent.revision < EXCLUDED.revision;

-- name: ListSent :many
SELECT s.type, s.source_id, s.actor_id, s.revision, s.removed FROM activity_push_sent s
JOIN (SELECT unnest(@types::text[]) AS type, unnest(@source_ids::int[]) AS source_id) k ON k.type = s.type AND k.source_id = s.source_id;

-- name: Ack :exec
DELETE FROM activity_push_queue WHERE type = @type AND source_id = @source_id AND enqueued = @enqueued;

-- name: Requeue :exec
UPDATE activity_push_queue SET enqueued = clock_timestamp() WHERE type = @type AND source_id = @source_id;

-- name: Enqueue :exec
INSERT INTO activity_push_queue (type, source_id, backfill) VALUES (@type, @source_id, false) ON CONFLICT DO NOTHING;

-- name: ListQueuedAnchors :many
SELECT anchor_kind, anchor_id, enqueued FROM anchor_presentation_queue ORDER BY enqueued LIMIT @batch::int;

-- name: SaveSentAnchor :exec
-- As SaveSent: an older accepted write landing last must not overwrite a newer one.
INSERT INTO anchor_presentation_sent (anchor_kind, anchor_id, revision, removed, sent_at)
VALUES (@anchor_kind, @anchor_id, @revision, @removed, now())
ON CONFLICT (anchor_kind, anchor_id) DO UPDATE SET
	revision = EXCLUDED.revision,
	removed = EXCLUDED.removed,
	sent_at = EXCLUDED.sent_at
WHERE anchor_presentation_sent.revision < EXCLUDED.revision;

-- name: ListSentAnchors :many
SELECT s.anchor_kind, s.anchor_id, s.revision, s.removed FROM anchor_presentation_sent s
JOIN (SELECT unnest(@kinds::int[]) AS kind, unnest(@ids::text[]) AS id) k ON k.kind = s.anchor_kind AND k.id = s.anchor_id;

-- name: AckAnchor :exec
DELETE FROM anchor_presentation_queue WHERE anchor_kind = @anchor_kind AND anchor_id = @anchor_id AND enqueued = @enqueued;

-- name: EnqueueAnchor :exec
INSERT INTO anchor_presentation_queue (anchor_kind, anchor_id) VALUES (@anchor_kind, @anchor_id) ON CONFLICT DO NOTHING;

-- name: ListAnchors :many
SELECT p.anchor_kind::int AS anchor_kind, p.anchor_id::text AS anchor_id FROM (
	SELECT 1 AS anchor_kind, id::text AS anchor_id FROM galgame
	UNION
	SELECT 1, work_id::text FROM feed_activity WHERE type = 'GALGAME_COMMENT_CREATION' AND work_id > 0
	UNION
	SELECT 2, 'resource:' || id::text FROM galgame_resource
	UNION
	SELECT 2, 'rating:' || id::text FROM galgame_rating
	UNION
	SELECT 2, 'quiz:' || id::text FROM galgame_quiz
	UNION
	SELECT 2, 'walkthrough:' || substring(link FROM '^/galgame-walkthrough/([0-9]{1,18})$')
		FROM feed_activity WHERE type = 'GALGAME_WALKTHROUGH_COMMENT_CREATION' AND link ~ '^/galgame-walkthrough/[0-9]{1,18}$'
	UNION
	SELECT 2, 'toolset:' || id::text FROM galgame_toolset
	UNION
	SELECT 2, 'website:' || id::text FROM galgame_website
) p
WHERE p.anchor_kind > @after_kind::int OR (p.anchor_kind = @after_kind::int AND p.anchor_id > @after_id::text)
ORDER BY p.anchor_kind, p.anchor_id LIMIT @page_limit::int;

-- name: ListResources :many
SELECT id, work_id, user_id FROM galgame_resource WHERE id = ANY(@ids::int[]);

-- name: ListRatings :many
SELECT id, work_id, user_id FROM galgame_rating WHERE id = ANY(@ids::int[]);

-- name: ListQuizzes :many
SELECT id::bigint AS id, user_id, question, hide_galgame FROM galgame_quiz WHERE id = ANY(@ids::bigint[]);

-- name: ListQuizWorks :many
SELECT quiz_id::bigint AS quiz_id, work_id FROM galgame_quiz_galgame WHERE quiz_id = ANY(@ids::bigint[]);

-- name: ListWalkthroughWorks :many
SELECT DISTINCT ON (t.id) t.id::bigint AS id, t.work_id FROM (
	SELECT substring(link FROM '^/galgame-walkthrough/([0-9]{1,18})$')::bigint AS id, work_id, created
	FROM feed_activity WHERE type = 'GALGAME_WALKTHROUGH_COMMENT_CREATION' AND work_id > 0
) t WHERE t.id = ANY(@ids::bigint[]) ORDER BY t.id, t.created DESC;

-- name: ListToolsets :many
SELECT id, name, status, user_id FROM galgame_toolset WHERE id = ANY(@ids::int[]);

-- name: ListWebsites :many
SELECT id, name, url, age_limit FROM galgame_website WHERE id = ANY(@ids::int[]);

-- name: ListPublished :many
SELECT id FROM galgame WHERE id = ANY(@ids::int[]) AND published;
