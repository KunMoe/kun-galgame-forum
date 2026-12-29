-- name: BumpView :exec
-- updated stays: stamped here, the page's 更新于 and JSON-LD dateModified were
-- the last time anyone viewed it.
UPDATE galgame_website SET view = view + 1 WHERE id = @id;

-- name: ListWebsiteTagIDs :many
SELECT galgame_website_tag_id FROM galgame_website_tag_relation
WHERE galgame_website_id = @website_id ORDER BY galgame_website_tag_id;

-- name: ListWebsiteTags :many
SELECT t.* FROM galgame_website_tag t
JOIN galgame_website_tag_relation r ON r.galgame_website_tag_id = t.id
LEFT JOIN galgame_website_tag_group g ON g.id = t.group_id
WHERE r.galgame_website_id = @website_id
ORDER BY g.sort_order ASC NULLS LAST, g.id ASC NULLS LAST, t.level DESC, t.id ASC;

-- name: GetEngagement :one
SELECT w.like_count, w.favorite_count,
	EXISTS (SELECT 1 FROM galgame_website_like l WHERE l.website_id = w.id AND l.user_id = @user_id) AS has_liked,
	EXISTS (SELECT 1 FROM galgame_website_favorite f WHERE f.website_id = w.id AND f.user_id = @user_id) AS has_favorited
FROM galgame_website w WHERE w.id = @website_id;

-- name: ListConflicts :many
SELECT url, name FROM galgame_website WHERE (url = @host OR name = @title) AND id <> @exclude_id;

-- name: DeleteTagRelations :exec
DELETE FROM galgame_website_tag_relation WHERE galgame_website_id = @website_id;

-- name: AddTagRelations :exec
INSERT INTO galgame_website_tag_relation (galgame_website_id, galgame_website_tag_id, created, updated)
SELECT @website_id::int, x.id, now(), now() FROM unnest(@tag_ids::int[]) AS x(id);

-- name: CreateWebsite :one
INSERT INTO galgame_website (name, url, create_time, description, icon, icon_image_hash, language, age_limit, status, domain, category_id, user_id, created, updated)
VALUES (@name, @url, @create_time, @description, @icon, @icon_image_hash, @language, @age_limit, @status, @domain, @category_id, @user_id, now(), now())
RETURNING *;

-- name: LockHost :one
SELECT url FROM galgame_website WHERE id = @id FOR UPDATE;

-- name: MoveFeedLinks :exec
UPDATE feed_activity SET link = @new_path::text || substr(link, @rest_at::int)
WHERE type IN ('GALGAME_WEBSITE_CREATION', 'GALGAME_WEBSITE_COMMENT_CREATION')
	AND (link = @old_path::text OR link LIKE @old_path::text || '?%' OR link LIKE @old_path::text || '#%');

-- name: MoveMessageLinks :exec
UPDATE message SET link = @new_path::text || substr(link, @rest_at::int)
WHERE link = @old_path::text OR link LIKE @old_path::text || '?%' OR link LIKE @old_path::text || '#%';

-- name: DeleteWebsite :execrows
DELETE FROM galgame_website WHERE id = @id;

-- name: HasCategory :one
SELECT EXISTS (SELECT 1 FROM galgame_website_category WHERE id = @id);

-- name: ListTagsByIDs :many
SELECT * FROM galgame_website_tag WHERE id = ANY(@ids::int[]);

-- name: ListGroupsByIDs :many
SELECT * FROM galgame_website_tag_group WHERE id = ANY(@ids::int[]);

-- name: ListCategoriesByIDs :many
SELECT * FROM galgame_website_category WHERE id = ANY(@ids::int[]);

-- name: CreateCategory :one
INSERT INTO galgame_website_category (name, label, description, sort_order, created, updated)
VALUES (@name, @label, @description, @sort_order, now(), now()) RETURNING *;

-- name: CreateTagGroup :one
INSERT INTO galgame_website_tag_group (name, label, description, sort_order, multi_select, created, updated)
VALUES (@name, @label, @description, @sort_order, @multi_select, now(), now()) RETURNING *;

-- name: CreateTag :one
INSERT INTO galgame_website_tag (name, label, description, level, group_id, created, updated)
VALUES (@name, @label, @description, @level, @group_id, now(), now()) RETURNING *;

-- name: GetTagGroup :one
SELECT * FROM galgame_website_tag_group WHERE id = @id;

-- name: ListTags :many
SELECT * FROM galgame_website_tag WHERE id > @after_id ORDER BY id LIMIT @page_limit::int;

-- name: GetTagBySlug :one
SELECT * FROM galgame_website_tag WHERE name = @slug;

-- name: GetTag :one
SELECT * FROM galgame_website_tag WHERE id = @id;

-- name: CountCategoryWebsites :one
SELECT COUNT(*)::int FROM galgame_website WHERE category_id = @category_id;
