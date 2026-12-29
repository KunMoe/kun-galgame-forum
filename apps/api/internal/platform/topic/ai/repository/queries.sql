-- name: ListSectionChoices :many
SELECT s.name, s.label, s.description, s.is_archived
FROM topic_section s JOIN topic_section_group g ON g.id = s.group_id ORDER BY s.position, s.id;

-- name: SaveClassification :exec
INSERT INTO topic_classification (topic_id, section, source, model, reason, created, updated)
VALUES (@topic_id, @section, @source, @model, @reason, now(), now())
ON CONFLICT (topic_id) DO UPDATE SET
	section = EXCLUDED.section, source = EXCLUDED.source, model = EXCLUDED.model,
	reason = EXCLUDED.reason, updated = EXCLUDED.updated;

-- name: GetClassification :one
SELECT * FROM topic_classification WHERE topic_id = @topic_id;

-- name: ListUnverified :many
SELECT t.id, t.user_id, t.title, t.content,
	COALESCE((SELECT s.name FROM topic_section_relation r JOIN topic_section s ON s.id = r.topic_section_id
		WHERE r.topic_id = t.id LIMIT 1), '')::text AS section
FROM topic t JOIN topic_classification c ON c.topic_id = t.id
WHERE c.source = 'fallback' AND c.created < @older_than
ORDER BY c.created LIMIT @batch::int;

-- name: ListNeedingSummary :many
SELECT t.id, t.user_id, t.title, t.content,
	COALESCE((SELECT s.name FROM topic_section_relation r JOIN topic_section s ON s.id = r.topic_section_id
		WHERE r.topic_id = t.id LIMIT 1), '')::text AS section
FROM topic t
WHERE t.status = 0 AND octet_length(t.content) >= @min_bytes::int
	AND ((t.ai_summary IS NULL AND t.ai_summary_at IS NULL AND t.created >= @since) OR t.ai_summary_drift >= @drift)
ORDER BY t.id DESC LIMIT @batch::int;

-- name: SetSummary :exec
UPDATE topic SET ai_summary = @summary, ai_summary_model = @model, ai_summary_at = now(), ai_summary_drift = 0 WHERE id = @id;

-- name: AddSummaryDrift :exec
UPDATE topic SET ai_summary_drift = ai_summary_drift + @runes::int WHERE id = @id;

-- name: HasPendingRequest :one
SELECT EXISTS (SELECT 1 FROM topic_section_request WHERE topic_id = @topic_id AND state = 'pending');

-- name: CreateRequest :one
INSERT INTO topic_section_request (topic_id, requested_by, from_section, to_section, reason, state, created)
VALUES (@topic_id, @requested_by, @from_section, @to_section, @reason, 'pending', now())
RETURNING *;

-- name: ListTopicRequests :many
SELECT * FROM topic_section_request WHERE topic_id = @topic_id ORDER BY id DESC LIMIT @page_limit::int;

-- name: ListRequests :many
SELECT * FROM topic_section_request WHERE state = @state AND (@before_id::int = 0 OR id < @before_id::int)
ORDER BY id DESC LIMIT @page_limit::int;

-- name: GetRequest :one
SELECT * FROM topic_section_request WHERE id = @id;

-- name: LockRequest :one
SELECT * FROM topic_section_request WHERE id = @id FOR UPDATE;

-- name: DecideRequest :exec
UPDATE topic_section_request SET state = @state, decided_by = @decided_by, decided_at = now() WHERE id = @id;
