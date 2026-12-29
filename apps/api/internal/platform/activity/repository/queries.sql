-- name: ListUpvoteTopics :many
SELECT id, topic_id FROM topic_upvote WHERE id = ANY(@ids::int[]);

-- name: ListTodoStatuses :many
SELECT id, status FROM todo WHERE id = ANY(@ids::int[]);

-- name: ListUpdateLogVersions :many
SELECT id, version FROM update_log WHERE id = ANY(@ids::int[]);

-- name: ListResources :many
SELECT id, type, languages, platforms, size, note, like_count FROM galgame_resource WHERE id = ANY(@ids::int[]);

-- name: ListTopicSections :many
SELECT tsr.topic_id, ts.name FROM topic_section_relation tsr
JOIN topic_section ts ON ts.id = tsr.topic_section_id WHERE tsr.topic_id = ANY(@topic_ids::int[]);

-- name: ListEditRevisions :many
SELECT id, COALESCE(wiki_revision_id, 0)::int AS revision_id, COALESCE(wiki_revision_number, 0)::int AS revision_number, edit_changed_fields
FROM galgame_activity WHERE id = ANY(@ids::int[]);

-- name: ListRatings :many
SELECT id, overall, author_state, author_completion, recommend, short_summary_text,
	short_summary_has_spoiler, spoiler_level, like_count, user_id
FROM galgame_rating WHERE id = ANY(@ids::int[]);

-- name: ListQuizzes :many
SELECT id::int AS id, category, type, difficulty, answer_count, correct_count, favorite_count,
	(CASE WHEN CHAR_LENGTH(description) > 200 THEN LEFT(description, 200) || '…' ELSE description END)::text AS description
FROM galgame_quiz WHERE id = ANY(@ids::bigint[]);

-- name: ListTopicTimes :many
SELECT id, status_update_time, edited FROM topic WHERE id = ANY(@ids::int[]);

-- name: ListTopReplies :many
SELECT DISTINCT ON (topic_id) topic_id, id, floor, SUBSTRING(content, 1, 200)::text AS content, like_count, user_id, created
FROM topic_reply
WHERE topic_id = ANY(@topic_ids::int[]) AND status = 0 AND like_count > 0
ORDER BY topic_id, like_count DESC, id DESC;

-- name: ListBestAnswers :many
SELECT t.id AS topic_id, rp.id, rp.floor, SUBSTRING(rp.content, 1, 200)::text AS content, rp.like_count, rp.user_id, rp.created
FROM topic t JOIN topic_reply rp ON rp.id = t.best_answer_id
WHERE t.id = ANY(@topic_ids::int[]) AND rp.status = 0;

-- name: ListLatestReplyOrComment :many
SELECT DISTINCT ON (x.topic_id) x.topic_id, x.kind::text AS kind, x.id, x.floor::int AS floor, x.content::text AS content, x.like_count::int AS like_count, x.user_id, x.created
FROM (
	SELECT r.topic_id, 'reply' AS kind, r.id, r.floor, SUBSTRING(r.content, 1, 200) AS content, r.like_count, r.user_id, r.created
		FROM topic_reply r WHERE r.topic_id = ANY(@topic_ids::int[]) AND r.status = 0
	UNION ALL
	SELECT c.topic_id, 'comment' AS kind, c.id, 0 AS floor, SUBSTRING(c.content, 1, 200) AS content, 0 AS like_count, c.user_id, c.created
		FROM topic_comment c WHERE c.topic_id = ANY(@topic_ids::int[]) AND c.status = 0
) x
ORDER BY x.topic_id, x.created DESC, x.id DESC;

-- name: ListLatestUpvotes :many
SELECT DISTINCT ON (topic_id) topic_id, user_id, COALESCE(description, '')::text AS description, created
FROM topic_upvote WHERE topic_id = ANY(@topic_ids::int[])
ORDER BY topic_id, created DESC, id DESC;

-- name: SampleReactions :many
SELECT t.topic_id, t.reaction, t.user_id, t.count::int AS count FROM (
	SELECT r.topic_id, r.reaction, r.user_id, r.id,
		COUNT(*) OVER (PARTITION BY r.topic_id, r.reaction) AS count,
		MIN(r.id) OVER (PARTITION BY r.topic_id, r.reaction) AS first_id,
		ROW_NUMBER() OVER (PARTITION BY r.topic_id, r.reaction ORDER BY r.id) AS rn
	FROM topic_reaction r WHERE r.topic_id = ANY(@topic_ids::int[])
) t WHERE t.rn <= 8 ORDER BY t.topic_id, t.first_id, t.rn;

-- name: ListReplyContexts :many
SELECT rp.id, rp.topic_id, t.title AS topic_title, rp.floor
FROM topic_reply rp JOIN topic t ON t.id = rp.topic_id WHERE rp.id = ANY(@ids::int[]);

-- name: ListVisibleReplies :many
SELECT id, floor, SUBSTRING(content, 1, 200)::text AS content, user_id FROM topic_reply WHERE id = ANY(@ids::int[]) AND status = 0;

-- name: ListCommentContexts :many
SELECT c.id, c.topic_id, t.title AS topic_title, c.topic_reply_id AS reply_id
FROM topic_comment c JOIN topic t ON t.id = c.topic_id WHERE c.id = ANY(@ids::int[]);

-- name: ListBestAnswerContexts :many
SELECT t.id AS topic_id, t.title AS topic_title, rp.id AS reply_id, rp.floor
FROM topic t LEFT JOIN topic_reply rp ON rp.id = t.best_answer_id AND rp.status = 0
WHERE t.id = ANY(@topic_ids::int[]);

-- name: ListPublishedWorks :many
SELECT id, resource_count, like_count, favorite_count, creator_user_id FROM galgame WHERE id = ANY(@ids::int[]) AND published;

-- name: ListToolsetParents :many
SELECT c.id, p.id AS toolset_id, p.name
FROM galgame_toolset_resource c JOIN galgame_toolset p ON p.id = c.toolset_id WHERE c.id = ANY(@ids::int[]);
