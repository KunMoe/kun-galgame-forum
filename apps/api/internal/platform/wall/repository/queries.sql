-- name: IsWorkHidden :one
SELECT EXISTS (SELECT 1 FROM galgame WHERE id = @id AND NOT catalog_rendered);

-- name: GetQuiz :one
SELECT user_id, hide_galgame, spoiler_level FROM galgame_quiz WHERE id = @id;

-- name: HasAnswered :one
SELECT EXISTS (SELECT 1 FROM galgame_quiz_answer WHERE quiz_id = @quiz_id AND user_id = @user_id);

-- name: GetWebsite :one
SELECT url, age_limit FROM galgame_website WHERE id = @id;

-- name: CountLikes :many
SELECT post_id, COUNT(*)::int AS n FROM galgame_post_like WHERE post_id = ANY(@post_ids::bigint[]) GROUP BY post_id;

-- name: ListLiked :many
SELECT post_id FROM galgame_post_like WHERE user_id = @user_id AND post_id = ANY(@post_ids::bigint[]);

-- name: AddLike :exec
INSERT INTO galgame_post_like (post_id, user_id, created) VALUES (@post_id, @user_id, now()) ON CONFLICT DO NOTHING;

-- name: RemoveLike :exec
DELETE FROM galgame_post_like WHERE post_id = @post_id AND user_id = @user_id;

-- name: EnsureWork :exec
INSERT INTO galgame (id, updated) VALUES (@id, now()) ON CONFLICT (id) DO NOTHING;

-- name: BumpWorkComments :exec
UPDATE galgame SET comment_count = GREATEST(comment_count + @delta::int, 0) WHERE id = @id;

-- name: UpsertFeed :exec
SELECT feed_upsert(@type::text, @source_id::int, @user_id::int, @work_id::int, @content::text, @link::text, @is_nsfw::bool, @created::timestamptz);

-- name: DeleteFeed :exec
SELECT feed_delete(@type::text, @source_id::int);

-- name: GetLegacyGalgameComment :one
SELECT old_comment_id FROM galgame_comment_community_map WHERE post_id = @post_id LIMIT 1;

-- name: GetLegacyResourceComment :one
SELECT old_id FROM resource_comment_community_map WHERE source = @source AND post_id = @post_id LIMIT 1;
