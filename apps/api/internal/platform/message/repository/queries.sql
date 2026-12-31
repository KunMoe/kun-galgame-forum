-- name: InsertOnce :exec
INSERT INTO message (
	sender_id, receiver_id, type, content, link, status,
	subject_kind, subject_id, root_kind, root_id, created, updated
)
SELECT @sender_id::int, @receiver_id::int, @type::text, @content::text, @link::text, 'unread',
	NULLIF(@subject_kind::text, ''), NULLIF(@subject_id::bigint, 0),
	NULLIF(@root_kind::text, ''), NULLIF(@root_id::bigint, 0),
	COALESCE(sqlc.narg(created)::timestamptz, now()), now()
WHERE NOT EXISTS (
	SELECT 1 FROM message m
	WHERE m.sender_id = @sender_id::int AND m.receiver_id = @receiver_id::int AND m.type = @type::text
		AND m.subject_kind = @subject_kind::text AND m.subject_id = @subject_id::bigint);

-- name: Insert :exec
INSERT INTO message (
	sender_id, receiver_id, type, content, link, status,
	subject_kind, subject_id, root_kind, root_id, created, updated
) VALUES (@sender_id, @receiver_id, @type, @content, @link, 'unread',
	NULLIF(@subject_kind::text, ''), NULLIF(@subject_id::bigint, 0),
	NULLIF(@root_kind::text, ''), NULLIF(@root_id::bigint, 0), now(), now());

-- name: HasLink :one
SELECT EXISTS (SELECT 1 FROM message WHERE receiver_id = @receiver_id AND type = @type AND link = @link);

-- name: UpsertCommunityMirror :exec
-- The seq guard makes a replayed page (cursor lost, two replicas) a no-op,
-- so it cannot flip a read row back to unread.
INSERT INTO message (
	content, link, status, type, sender_id, receiver_id, created, updated,
	community_notification_id, community_seq, community_thread_id, community_post_number,
	item_count, actor_count, subject_kind, subject_id, root_kind, root_id
) VALUES (@content, @link, @status, @type, @sender_id, @receiver_id, @created, now(),
	@community_notification_id, @community_seq, @community_thread_id, @community_post_number,
	@item_count, @actor_count, NULLIF(@subject_kind::text, ''), NULLIF(@subject_id::bigint, 0),
	NULLIF(@root_kind::text, ''), NULLIF(@root_id::bigint, 0))
ON CONFLICT (community_notification_id) WHERE community_notification_id IS NOT NULL
DO UPDATE SET
	content = EXCLUDED.content,
	link = EXCLUDED.link,
	status = EXCLUDED.status,
	type = EXCLUDED.type,
	sender_id = EXCLUDED.sender_id,
	receiver_id = EXCLUDED.receiver_id,
	created = EXCLUDED.created,
	community_seq = EXCLUDED.community_seq,
	community_thread_id = EXCLUDED.community_thread_id,
	community_post_number = EXCLUDED.community_post_number,
	item_count = EXCLUDED.item_count,
	actor_count = EXCLUDED.actor_count,
	subject_kind = EXCLUDED.subject_kind,
	subject_id = EXCLUDED.subject_id,
	root_kind = EXCLUDED.root_kind,
	root_id = EXCLUDED.root_id,
	updated = now()
WHERE message.community_seq < EXCLUDED.community_seq;

-- name: DeleteCommunityMirror :exec
DELETE FROM message WHERE community_notification_id = @community_notification_id AND community_seq < @seq;

-- name: MaxCommunitySeq :one
SELECT COALESCE(MAX(community_seq), 0)::bigint FROM message;

-- name: MarkCommunityThreadRead :exec
UPDATE message SET status = 'read', updated = now()
WHERE receiver_id = @receiver_id
	AND community_thread_id = @thread_id
	AND status = 'unread'
	AND type IN ('replied', 'commented', 'mentioned', 'followed')
	AND community_post_number <= @last_read;

-- name: DeleteReadBefore :execrows
-- trg_feed_message deletes the best_answer_set activity of a deleted solution
-- row, so expiring one would erase that activity from the public feed.
DELETE FROM message WHERE id IN (
	SELECT m.id FROM message m
	WHERE m.status = 'read' AND m.created < @cutoff AND m.type <> 'solution'
	LIMIT @batch::int);

-- name: ListMutedTypes :one
SELECT muted_notification_types FROM kungal_user_state WHERE user_id = @user_id;

-- name: ListNotifications :many
-- is_muted picks one half of the inbox: the types the reader muted, or the rest.
SELECT id, sender_id, link, content, status, type, created, item_count, actor_count, community_notification_id
FROM message
WHERE receiver_id = @receiver_id
	AND (type = ANY(@muted_types::text[])) = @is_muted::bool
	AND (@only_type::text = '' OR type = @only_type::text)
	AND (sqlc.narg(before_created)::timestamptz IS NULL
		OR (created, id) < (sqlc.narg(before_created)::timestamptz, @before_id::int))
ORDER BY created DESC, id DESC LIMIT @page_limit::int;

-- name: CountUnread :one
SELECT COUNT(*)::int FROM message
WHERE receiver_id = @receiver_id AND status = 'unread' AND (type = ANY(@muted_types::text[])) = @is_muted::bool;

-- name: MarkReadUpTo :many
UPDATE message SET status = 'read', updated = now()
WHERE receiver_id = @receiver_id AND status = 'unread' AND id <= @up_to_id
	AND (type = ANY(@muted_types::text[])) = @is_muted::bool
RETURNING community_notification_id;

-- name: GetNotification :one
SELECT id, sender_id, link, content, status, type, created, item_count, actor_count, community_notification_id
FROM message WHERE id = @id AND receiver_id = @receiver_id;

-- name: DeleteNotification :one
DELETE FROM message WHERE id = @id AND receiver_id = @receiver_id
RETURNING status, community_notification_id;

-- name: GetRoomID :one
SELECT id FROM chat_room WHERE name = @name;

-- name: EnsureRoom :exec
INSERT INTO chat_room (name, type, created, updated) VALUES (@name, 'private', now(), now())
ON CONFLICT (name) DO NOTHING;

-- name: EnsureParticipants :exec
INSERT INTO chat_room_participant (chat_room_id, user_id, created, updated)
SELECT @room_id::int, x.id, now(), now() FROM unnest(@user_ids::int[]) AS x(id)
ON CONFLICT (chat_room_id, user_id) DO NOTHING;

-- name: ListDirectMessages :many
SELECT id, chat_room_id, chatroom_name, sender_id, receiver_id, content, is_recall, recall_time, created
FROM chat_message
WHERE chat_room_id = @room_id AND (@before_id::int = 0 OR id < @before_id::int)
ORDER BY id DESC LIMIT @page_limit::int;

-- name: GetDirectMessage :one
SELECT id, chat_room_id, chatroom_name, sender_id, receiver_id, content, is_recall, recall_time, created
FROM chat_message WHERE id = @id AND chat_room_id = @room_id;

-- name: SendMessage :one
INSERT INTO chat_message (chat_room_id, chatroom_name, sender_id, receiver_id, content, created, updated)
VALUES (@room_id, @room_name, @sender_id, @receiver_id, @content, now(), now())
RETURNING id, chat_room_id, chatroom_name, sender_id, receiver_id, content, is_recall, recall_time, created;

-- name: SetRoomLast :exec
UPDATE chat_room SET last_message_content = @content, last_message_time = @sent,
	last_message_sender_id = @sender_id, last_message_sender_name = @sender_name, updated = now()
WHERE id = @room_id;

-- name: RecallMessage :exec
UPDATE chat_message SET is_recall = TRUE, recall_time = @recall_time, updated = @recall_time
WHERE id = @id AND chat_room_id = @room_id;

-- name: BlankRoomLast :exec
UPDATE chat_room cr SET last_message_content = '', updated = now()
WHERE cr.id = @room_id
	AND @message_id::int = (SELECT MAX(cm.id) FROM chat_message cm WHERE cm.chat_room_id = cr.id);

-- name: MarkDirectRead :execrows
INSERT INTO chat_message_read_by (chat_message_id, user_id, created, updated, read_time)
SELECT cm.id, @user_id::int, now(), now(), now()
FROM chat_message cm
WHERE cm.chat_room_id = @room_id AND cm.sender_id <> @user_id::int AND cm.id <= @up_to_id
ON CONFLICT DO NOTHING;

-- name: CountUnreadDirect :one
SELECT COUNT(*)::int FROM chat_message cm
WHERE cm.chat_room_id = @room_id AND cm.sender_id <> @user_id::int
	AND NOT EXISTS (SELECT 1 FROM chat_message_read_by rb WHERE rb.chat_message_id = cm.id AND rb.user_id = @user_id::int);
