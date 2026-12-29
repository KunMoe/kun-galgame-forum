-- name: GetLink :one
SELECT id, category, array_position(ARRAY['official','galgame','others']::text[], category::text)::int AS rank,
	name, link, description, banner_image_hash, status, sort_order
FROM friend_link WHERE id = @id;

-- name: LockLinks :exec
LOCK TABLE friend_link IN SHARE ROW EXCLUSIVE MODE;

-- name: NextPosition :one
SELECT (COALESCE(MAX(sort_order), -1) + 1)::int FROM friend_link WHERE category = @category;

-- name: CreateLink :one
INSERT INTO friend_link (category, name, link, description, banner, banner_image_hash, status, sort_order, created, updated)
VALUES (@category, @name, @link, @description, '', @banner_image_hash, @status, @sort_order, now(), now())
RETURNING id;

-- name: DeleteLink :execrows
DELETE FROM friend_link WHERE id = @id;

-- name: LockShelf :many
SELECT id FROM friend_link WHERE category = @category ORDER BY id FOR UPDATE;

-- name: MoveLink :exec
UPDATE friend_link SET sort_order = @sort_order WHERE id = @id;
