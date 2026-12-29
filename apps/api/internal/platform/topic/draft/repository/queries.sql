-- name: CountDrafts :one
SELECT COUNT(*) FROM topic_draft WHERE user_id = @user_id;

-- name: CreateDraft :one
INSERT INTO topic_draft (user_id, title, content, category, sections, cover_images, is_nsfw, is_entity_cover_blurred,
	polls, lotteries, prize_image_hashes, created, updated)
VALUES (@user_id, @title, @content, @category, @sections, @cover_images, @is_nsfw, @is_entity_cover_blurred,
	@polls, @lotteries, @prize_image_hashes, now(), now())
RETURNING *;

-- name: GetDraft :one
SELECT * FROM topic_draft WHERE id = @id AND user_id = @user_id;

-- name: DeleteDraft :execrows
DELETE FROM topic_draft WHERE id = @id AND user_id = @user_id;

-- name: ListDrafts :many
-- LEFT() counts characters, not bytes, so the summary is at most 120 code
-- points and the schema's maxLength is in the same unit.
SELECT id, title, LEFT(content, 120)::text AS summary, created, updated FROM topic_draft
WHERE user_id = @user_id
	AND (sqlc.narg(before_updated)::timestamptz IS NULL OR (updated, id) < (sqlc.narg(before_updated)::timestamptz, @before_id::int))
ORDER BY updated DESC, id DESC LIMIT @page_limit::int;
