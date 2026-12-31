-- name: GetTopic :one
SELECT * FROM topic WHERE id = @id;

-- name: ListTopicsByIDs :many
SELECT * FROM topic WHERE id = ANY(@ids::int[]);

-- name: ListTopicTitles :many
SELECT id, title FROM topic WHERE id = ANY(@ids::int[]);

-- name: BumpTopicView :exec
UPDATE topic SET view = view + 1 WHERE id = @id;

-- name: CountTopicsSince :one
SELECT COUNT(*) FROM topic WHERE user_id = @user_id AND created >= @since;

-- name: CreateTopic :one
INSERT INTO topic (
	title, content, is_nsfw, is_entity_cover_blurred, access_scope, category, cover_images, user_id,
	status_update_time, created, updated
) VALUES (@title, @content, @is_nsfw, @is_entity_cover_blurred, @access_scope, @category, @cover_images, @user_id,
	now(), now(), now())
RETURNING *;

-- name: TouchTopic :exec
-- Only a topic young enough goes back to the top of the lists.
UPDATE topic SET status_update_time = @at, updated = now() WHERE id = @id AND created > @cutoff;

-- name: ApplyUpvote :exec
UPDATE topic SET
	upvote_count = upvote_count + 1,
	upvote_time = @at,
	status_update_time = CASE WHEN created > @cutoff THEN @at::timestamptz ELSE status_update_time END,
	updated = now()
WHERE id = @id;

-- name: SetBestAnswer :exec
UPDATE topic SET best_answer_id = sqlc.narg(reply_id) WHERE id = @id;

-- name: SetBestAnswerAndBump :exec
UPDATE topic SET
	best_answer_id = @reply_id,
	status_update_time = CASE WHEN created > @cutoff THEN @at::timestamptz ELSE status_update_time END
WHERE id = @id;

-- name: SetPinnedReply :exec
UPDATE topic SET pinned_reply_id = sqlc.narg(reply_id) WHERE id = @id;

-- name: RecountTopic :exec
UPDATE topic t SET
	reply_count = (SELECT COUNT(*) FROM topic_reply r WHERE r.topic_id = t.id AND r.status = 0),
	comment_count = (SELECT COUNT(*) FROM topic_comment c WHERE c.topic_id = t.id AND c.status = 0)
WHERE t.id = @id;

-- name: NextReplyFloor :one
UPDATE topic t SET last_reply_floor = GREATEST(t.last_reply_floor,
	(SELECT COALESCE(MAX(r.floor), 0) FROM topic_reply r WHERE r.topic_id = t.id)) + 1
WHERE t.id = @id RETURNING t.last_reply_floor;

-- name: ListGrants :many
SELECT * FROM topic_access_grant WHERE topic_id = @topic_id ORDER BY subject_type, subject_value;

-- name: ListGrantsInOrder :many
-- User ids sort as numbers.
SELECT * FROM topic_access_grant WHERE topic_id = @topic_id
ORDER BY subject_type, CASE WHEN subject_type = 'user' THEN LPAD(subject_value, 20, '0') ELSE subject_value END;

-- name: ListGrantsForTopics :many
SELECT * FROM topic_access_grant WHERE topic_id = ANY(@topic_ids::int[]) ORDER BY topic_id, subject_type, subject_value;

-- name: DeleteGrants :exec
DELETE FROM topic_access_grant WHERE topic_id = @topic_id;

-- name: AddGrant :exec
INSERT INTO topic_access_grant (topic_id, subject_type, subject_value) VALUES (@topic_id, @subject_type, @subject_value);

-- name: HasFavorited :one
SELECT EXISTS (SELECT 1 FROM topic_favorite WHERE user_id = @user_id AND topic_id = @topic_id);

-- name: HasUpvoted :one
SELECT EXISTS (SELECT 1 FROM topic_upvote WHERE user_id = @user_id AND topic_id = @topic_id);

-- name: ListFavoritedTopics :many
SELECT topic_id FROM topic_favorite WHERE user_id = @user_id AND topic_id = ANY(@topic_ids::int[]);

-- name: ListUserTopicReactions :many
-- Ordered by id so the tokens come back in the order the caller reacted, which
-- is the order every other reaction face in v1 uses.
SELECT topic_id, reaction FROM topic_reaction WHERE user_id = @user_id AND topic_id = ANY(@topic_ids::int[]) ORDER BY id;

-- name: ListUserReplyReactions :many
SELECT topic_reply_id, reaction FROM topic_reply_reaction
WHERE user_id = @user_id AND topic_reply_id = ANY(@reply_ids::int[]) ORDER BY id;

-- name: AddTopicReaction :many
INSERT INTO topic_reaction (topic_id, user_id, reaction) VALUES (@topic_id, @user_id, @reaction)
ON CONFLICT (topic_id, user_id, reaction) DO NOTHING RETURNING id;

-- name: RemoveTopicReaction :many
DELETE FROM topic_reaction WHERE topic_id = @topic_id AND user_id = @user_id AND reaction = @reaction RETURNING id;

-- name: AddReplyReaction :many
INSERT INTO topic_reply_reaction (topic_reply_id, user_id, reaction) VALUES (@reply_id, @user_id, @reaction)
ON CONFLICT (topic_reply_id, user_id, reaction) DO NOTHING RETURNING id;

-- name: RemoveReplyReaction :many
DELETE FROM topic_reply_reaction WHERE topic_reply_id = @reply_id AND user_id = @user_id AND reaction = @reaction RETURNING id;

-- name: AddFavorite :many
INSERT INTO topic_favorite (topic_id, user_id, updated) VALUES (@topic_id, @user_id, now())
ON CONFLICT (topic_id, user_id) DO NOTHING RETURNING id;

-- name: RemoveFavorite :many
DELETE FROM topic_favorite WHERE topic_id = @topic_id AND user_id = @user_id RETURNING id;

-- name: AddUpvote :one
INSERT INTO topic_upvote (topic_id, user_id, description, updated) VALUES (@topic_id, @user_id, @description, now())
RETURNING id, created;

-- name: ListTopicReactions :many
SELECT id, user_id, reaction, ''::text AS description, created FROM topic_reaction
WHERE topic_id = @topic_id
	AND (sqlc.narg(before_created)::timestamptz IS NULL OR (created, id) < (sqlc.narg(before_created)::timestamptz, @before_id::int))
ORDER BY created DESC, id DESC LIMIT @page_limit::int;

-- name: ListTopicUpvotes :many
SELECT id, user_id, ''::text AS reaction, description, created FROM topic_upvote
WHERE topic_id = @topic_id
	AND (sqlc.narg(before_created)::timestamptz IS NULL OR (created, id) < (sqlc.narg(before_created)::timestamptz, @before_id::int))
ORDER BY created DESC, id DESC LIMIT @page_limit::int;

-- name: ListReplyReactions :many
SELECT id, user_id, reaction, ''::text AS description, created FROM topic_reply_reaction
WHERE topic_reply_id = @reply_id
	AND (sqlc.narg(before_created)::timestamptz IS NULL OR (created, id) < (sqlc.narg(before_created)::timestamptz, @before_id::int))
ORDER BY created DESC, id DESC LIMIT @page_limit::int;

-- name: LockBalance :one
SELECT moemoepoint FROM kungal_user_state WHERE user_id = @user_id FOR UPDATE;

-- name: ListBalances :many
SELECT user_id, moemoepoint FROM kungal_user_state WHERE user_id = ANY(@user_ids::int[]);

-- name: GetReply :one
SELECT * FROM topic_reply WHERE id = @id;

-- name: ListVisibleReplies :many
SELECT * FROM topic_reply WHERE id = ANY(@ids::int[]) AND status = 0;

-- name: GetReplyFloor :one
SELECT floor FROM topic_reply WHERE id = @id;

-- name: SetReplyStatus :exec
UPDATE topic_reply SET status = @status, updated = now() WHERE id = @id;

-- name: CreateReply :one
INSERT INTO topic_reply (content, floor, user_id, topic_id, created, updated)
VALUES (@content, @floor, @user_id, @topic_id, now(), now())
RETURNING *;

-- name: DeleteReplies :exec
DELETE FROM topic_reply WHERE id = ANY(@ids::int[]);

-- name: DeleteCommentsOfReplies :exec
DELETE FROM topic_comment WHERE topic_reply_id = ANY(@reply_ids::int[]);

-- name: DeleteCommentLikesOfReplies :exec
DELETE FROM topic_comment_like l USING topic_comment c WHERE c.id = l.topic_comment_id AND c.topic_reply_id = ANY(@reply_ids::int[]);

-- name: ListBestReplies :many
SELECT * FROM topic_reply
WHERE topic_id = @topic_id AND status = 0 AND (like_count > 0 OR id = @best_id)
ORDER BY (id = @best_id) DESC, like_count DESC, floor ASC LIMIT @page_limit::int;

-- name: GetComment :one
SELECT * FROM topic_comment WHERE id = @id;

-- name: SetCommentStatus :exec
UPDATE topic_comment SET status = @status, updated = now() WHERE id = @id;

-- name: ListLikedComments :many
SELECT topic_comment_id FROM topic_comment_like WHERE user_id = @user_id AND topic_comment_id = ANY(@comment_ids::int[]);

-- name: CountCommentLikes :one
SELECT COUNT(*) FROM topic_comment_like WHERE topic_comment_id = @comment_id;

-- name: ListCommentsOfReplies :many
SELECT c.id, c.topic_reply_id, c.topic_id, c.content, c.user_id, c.target_user_id, c.parent_comment_id,
	(SELECT COUNT(*) FROM topic_comment_like l WHERE l.topic_comment_id = c.id)::int AS like_count, c.created, c.edited
FROM topic_comment c WHERE c.topic_reply_id = ANY(@reply_ids::int[]) AND c.status = 0
ORDER BY c.created ASC, c.id ASC;

-- name: GetVisibleComment :one
SELECT c.id, c.topic_reply_id, c.topic_id, c.content, c.user_id, c.target_user_id, c.parent_comment_id,
	(SELECT COUNT(*) FROM topic_comment_like l WHERE l.topic_comment_id = c.id)::int AS like_count, c.created, c.edited
FROM topic_comment c WHERE c.id = @id AND c.status = 0;

-- name: CreateComment :one
-- updated is NOT NULL with no default here and on every like, favorite and vote
-- table: left out of a raw INSERT it answered 500 with SQLSTATE 23502.
INSERT INTO topic_comment (content, topic_id, topic_reply_id, user_id, target_user_id, parent_comment_id, created, updated)
VALUES (@content, @topic_id, @reply_id, @user_id, @target_user_id, @parent_comment_id, now(), now())
RETURNING id, created;

-- name: EditComment :exec
UPDATE topic_comment SET content = @content, edited = @edited, updated = now() WHERE id = @id;

-- name: DeleteComment :exec
DELETE FROM topic_comment WHERE id = @id;

-- name: DeleteCommentLikes :exec
DELETE FROM topic_comment_like WHERE topic_comment_id = @comment_id;

-- name: AddCommentLike :many
INSERT INTO topic_comment_like (topic_comment_id, user_id, created, updated) VALUES (@comment_id, @user_id, now(), now())
ON CONFLICT (topic_comment_id, user_id) DO NOTHING RETURNING id;

-- name: RemoveCommentLike :many
DELETE FROM topic_comment_like WHERE topic_comment_id = @comment_id AND user_id = @user_id RETURNING id;

-- name: ListSectionNames :many
SELECT r.topic_id, s.name FROM topic_section_relation r JOIN topic_section s ON s.id = r.topic_section_id
WHERE r.topic_id = ANY(@topic_ids::int[]) ORDER BY r.topic_id, r.position, r.topic_section_id;

-- name: ListSectionLabels :many
SELECT name, label FROM topic_section;

-- name: ListSectionRules :many
SELECT s.id, s.name, s.is_archived, s.costs_moemoepoint, g.legacy_category
FROM topic_section s JOIN topic_section_group g ON g.id = s.group_id WHERE s.name = ANY(@names::text[]);

-- name: DeleteSectionRelations :exec
DELETE FROM topic_section_relation WHERE topic_id = @topic_id;

-- name: AddSectionRelation :exec
INSERT INTO topic_section_relation (topic_id, topic_section_id, position, created, updated)
VALUES (@topic_id, @section_id, @position, now(), now()) ON CONFLICT DO NOTHING;

-- name: GetSubscription :one
SELECT * FROM topic_subscription WHERE user_id = @user_id AND topic_id = @topic_id;

-- name: LastVisibleFloor :one
SELECT COALESCE(MAX(floor), 0)::int FROM topic_reply WHERE topic_id = @topic_id AND status = 0;

-- name: Unsubscribe :exec
DELETE FROM topic_subscription WHERE user_id = @user_id AND topic_id = @topic_id;

-- name: Watch :exec
INSERT INTO topic_subscription (user_id, topic_id, notification_level, last_read_floor, activity_at)
VALUES (@user_id, @topic_id, 'watching', @last_read_floor, now())
ON CONFLICT (user_id, topic_id) DO UPDATE SET
	notification_level = 'watching',
	last_read_floor = EXCLUDED.last_read_floor,
	activity_at = EXCLUDED.activity_at,
	notice_message_id = NULL,
	notice_from_floor = NULL,
	updated = now()
WHERE topic_subscription.notification_level <> 'watching';

-- name: Mute :exec
INSERT INTO topic_subscription (user_id, topic_id, notification_level) VALUES (@user_id, @topic_id, 'muted')
ON CONFLICT (user_id, topic_id) DO UPDATE SET notification_level = 'muted', updated = now()
WHERE topic_subscription.notification_level <> 'muted';

-- name: WatchOwnTopic :exec
INSERT INTO topic_subscription (user_id, topic_id, notification_level) VALUES (@user_id, @topic_id, 'watching')
ON CONFLICT (user_id, topic_id) DO NOTHING;

-- name: AdvanceReader :exec
UPDATE topic_subscription SET last_read_floor = @floor, updated = now()
WHERE user_id = @user_id AND topic_id = @topic_id AND notification_level = 'watching' AND last_read_floor < @floor;

-- name: CloseNotice :exec
UPDATE message SET status = 'read', updated = now() WHERE id = @id AND receiver_id = @receiver_id AND status = 'unread';

-- name: ListLevels :many
SELECT user_id, notification_level FROM topic_subscription WHERE topic_id = @topic_id AND user_id = ANY(@user_ids::int[]);

-- name: MarkTopicActive :exec
UPDATE topic_subscription SET activity_at = now() WHERE topic_id = @topic_id AND notification_level = 'watching';

-- name: ListWatchers :many
SELECT user_id FROM topic_subscription
WHERE topic_id = @topic_id AND notification_level = 'watching' AND NOT (user_id = ANY(@exclude::int[]));

-- name: ContinueNotices :many
UPDATE message m SET
	sender_id = @sender_id, content = @content, item_count = m.item_count + 1,
	subject_kind = 'reply', subject_id = @reply_id, root_kind = 'topic', root_id = s.topic_id,
	actor_count = (SELECT COUNT(DISTINCT r.user_id) FROM topic_reply r
		WHERE r.topic_id = s.topic_id AND r.status = 0
			AND r.floor >= s.notice_from_floor AND r.floor <= @floor AND r.user_id <> m.receiver_id),
	created = now(), updated = now()
FROM topic_subscription s
WHERE s.topic_id = @topic_id AND s.user_id = ANY(@recipients::int[]) AND s.notice_message_id = m.id
	AND m.receiver_id = s.user_id AND m.type = @type AND m.status = 'unread'
RETURNING m.receiver_id;

-- name: OpenNotices :exec
WITH opened AS (
	INSERT INTO message (sender_id, receiver_id, type, content, link, status, item_count, actor_count,
		subject_kind, subject_id, root_kind, root_id, created, updated)
	SELECT @sender_id::int, w.user_id, @type::text, @content::text, @link::text, 'unread', 1, 1,
		'reply', @reply_id::bigint, 'topic', @topic_id::int, now(), now()
	FROM topic_subscription w WHERE w.topic_id = @topic_id::int AND w.user_id = ANY(@recipients::int[])
	RETURNING id, receiver_id
)
UPDATE topic_subscription s SET notice_message_id = opened.id, notice_from_floor = @floor
FROM opened WHERE s.topic_id = @topic_id::int AND s.user_id = opened.receiver_id;

-- name: GetHiddenTopic :one
SELECT id, title, status, hidden_by, reply_count, status_update_time, created, user_id FROM topic WHERE id = @id;

-- name: LockHiddenTopic :one
SELECT id, title, status, hidden_by, reply_count, status_update_time, created, user_id FROM topic WHERE id = @id FOR UPDATE;

-- name: CountDependents :one
SELECT
	(SELECT COUNT(*) FROM topic_reply x WHERE x.topic_id = @topic_id) AS replies,
	(SELECT COUNT(*) FROM topic_comment x WHERE x.topic_id = @topic_id) AS comments,
	(SELECT COUNT(*) FROM topic_poll x WHERE x.topic_id = @topic_id) AS polls,
	(SELECT COUNT(*) FROM topic_lottery x WHERE x.topic_id = @topic_id) AS lotteries,
	(SELECT COUNT(*) FROM topic_lottery x WHERE x.topic_id = @topic_id AND x.status = 'drawn') AS drawn_lotteries,
	(SELECT COUNT(*) FROM topic_favorite x WHERE x.topic_id = @topic_id) AS favorites;

-- name: LockLotteries :many
-- Taken FOR UPDATE, so the minute sweep, which claims with SKIP LOCKED, leaves
-- them alone until the purge ends.
SELECT id, user_id, status, point_escrow FROM topic_lottery WHERE topic_id = @topic_id ORDER BY id FOR UPDATE;

-- name: SumOpenEscrow :one
SELECT COALESCE(SUM(point_escrow), 0)::int FROM topic_lottery WHERE topic_id = @topic_id AND status = 'open';

-- name: DeleteViewDays :exec
-- topic_view_daily has no foreign key to topic, so the cascade cannot reach it.
DELETE FROM topic_view_daily WHERE entity_id = @topic_id;

-- name: DeleteTopicNotices :exec
-- Links are '/topic/<id>' and '/topic/<id>?...'; LIKE '/topic/<id>%' would also
-- match topic 1234 when deleting 123.
DELETE FROM message WHERE link = @link::text OR link LIKE @link::text || '?%';

-- name: DeleteTopic :exec
DELETE FROM topic WHERE id = @id;

-- name: CountReplyComments :one
SELECT COUNT(*)::int FROM topic_comment WHERE topic_reply_id = @reply_id AND status = 0;

-- name: GetTopicAuthor :one
SELECT user_id FROM topic WHERE id = @id;

-- name: GetTopicSection :many
SELECT s.name FROM topic_section_relation r JOIN topic_section s ON s.id = r.topic_section_id
WHERE r.topic_id = @topic_id ORDER BY r.position, r.topic_section_id LIMIT 1;

-- name: SetTopicCategory :exec
UPDATE topic SET category = @category WHERE id = @id;

-- name: HasTopicTitled :one
SELECT EXISTS (SELECT 1 FROM topic WHERE user_id = @user_id AND title = @title);
