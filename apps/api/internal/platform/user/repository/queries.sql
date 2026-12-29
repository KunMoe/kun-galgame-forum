-- name: ListReplyRefs :many
SELECT id, topic_id, floor FROM topic_reply WHERE id = ANY(@ids::bigint[]);

-- name: ListUpvoteTopics :many
SELECT id, topic_id FROM topic_upvote WHERE id = ANY(@ids::bigint[]);

-- name: ListRenumbers :many
SELECT old_id, new_id, created FROM galgame_renumber_2026 WHERE old_id = ANY(@old_ids::bigint[]);

-- name: CountProfile :one
-- galgame_website is the website directory, which the profile counts elsewhere.
SELECT
	(SELECT COUNT(*) FROM topic x WHERE x.user_id = @user_id AND x.status != 1) AS topic_count,
	(SELECT COUNT(*) FROM topic_poll x WHERE x.user_id = @user_id) AS poll_count,
	(SELECT COUNT(*) FROM topic_lottery x WHERE x.user_id = @user_id) AS lottery_count,
	(SELECT COUNT(*) FROM topic_reply x WHERE x.user_id = @user_id AND x.status = 0) AS reply_count,
	(SELECT COUNT(*) FROM topic_comment x WHERE x.user_id = @user_id AND x.status = 0) AS topic_comment_count,
	(SELECT COUNT(*) FROM galgame_rating t WHERE t.user_id = @user_id
		AND NOT EXISTS (SELECT 1 FROM galgame g WHERE g.id = t.work_id AND NOT g.catalog_rendered)) AS galgame_rating_count,
	(SELECT COUNT(*) FROM galgame_resource t JOIN galgame g ON g.id = t.work_id
		WHERE t.user_id = @user_id AND g.catalog_rendered) AS galgame_resource_count,
	(SELECT COUNT(*) FROM galgame_toolset x WHERE x.user_id = @user_id) AS toolset_count,
	(SELECT COUNT(*) FROM galgame_toolset_resource x WHERE x.user_id = @user_id) AS toolset_resource_count,
	(SELECT COUNT(*) FROM topic_upvote x WHERE x.topic_id IN (SELECT t.id FROM topic t WHERE t.user_id = @user_id)) AS received_upvote_count,
	(SELECT COUNT(*) FROM topic_reaction x WHERE x.reaction = 'like' AND x.topic_id IN (SELECT t.id FROM topic t WHERE t.user_id = @user_id)) AS received_like_count,
	(SELECT COUNT(*) FROM topic_reaction x WHERE x.reaction = 'dislike' AND x.topic_id IN (SELECT t.id FROM topic t WHERE t.user_id = @user_id)) AS received_dislike_count,
	(SELECT COUNT(*) FROM topic x WHERE x.user_id = @user_id AND x.created >= @today_start) AS topic_today_count;

-- name: CountUnreadMessages :one
SELECT COUNT(*) FROM message
WHERE receiver_id = @receiver_id AND status = 'unread' AND NOT (type = ANY(@muted::text[]));

-- name: CountUnreadChatMessages :one
SELECT COUNT(*) FROM chat_message cm
WHERE cm.sender_id != @user_id
	AND cm.chat_room_id IN (SELECT p.chat_room_id FROM chat_room_participant p WHERE p.user_id = @user_id)
	AND NOT EXISTS (SELECT 1 FROM chat_message_read_by rb WHERE rb.chat_message_id = cm.id AND rb.user_id = @user_id);

-- name: ListLikedPosts :many
SELECT id, post_id FROM galgame_post_like
WHERE user_id = @user_id AND (@before_id::bigint = 0 OR id < @before_id::bigint)
ORDER BY id DESC LIMIT @page_limit::int;
