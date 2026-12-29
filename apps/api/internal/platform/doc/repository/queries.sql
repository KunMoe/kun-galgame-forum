-- name: GetDocBySlug :one
SELECT a.id, a.slug, a.title, a.description, a.banner_image_hash, a.is_pin, a.view, a.sort_order,
	a.published_time, a.edited_time, a.author_id, c.slug AS category_slug, a.content_markdown
FROM doc_article a JOIN doc_category c ON c.id = a.category_id WHERE a.slug = @slug;

-- name: GetDoc :one
SELECT a.id, a.slug, a.title, a.description, a.banner_image_hash, a.is_pin, a.view, a.sort_order,
	a.published_time, a.edited_time, a.author_id, c.slug AS category_slug, a.content_markdown
FROM doc_article a JOIN doc_category c ON c.id = a.category_id WHERE a.id = @id;

-- name: LockDoc :one
SELECT a.id, a.slug, a.title, a.description, a.banner_image_hash, a.is_pin, a.view, a.sort_order,
	a.published_time, a.edited_time, a.author_id, c.slug AS category_slug, a.content_markdown
FROM doc_article a JOIN doc_category c ON c.id = a.category_id WHERE a.id = @id
FOR UPDATE OF a;

-- name: CountView :one
-- updated stays: stamped here it read as "last viewed" on every doc.
UPDATE doc_article SET view = view + 1 WHERE id = @id RETURNING view;

-- name: GetCategoryID :one
SELECT id FROM doc_category WHERE slug = @slug;

-- name: CreateDoc :one
INSERT INTO doc_article (
	title, slug, path, description, banner_image_hash, is_pin, content_markdown,
	category_id, author_id, published_time, created, updated, sort_order
) VALUES (@title, @slug, @path, @description, @banner_image_hash, @is_pin, @content_markdown,
	@category_id, @author_id, now(), now(), now(),
	(SELECT COALESCE(MAX(d.sort_order), -1) + 1 FROM doc_article d))
RETURNING id;

-- name: DeleteDoc :execrows
DELETE FROM doc_article WHERE id = @id;

-- name: LockDocIDs :many
SELECT id FROM doc_article ORDER BY id FOR UPDATE;

-- name: MoveDoc :exec
UPDATE doc_article SET sort_order = @sort_order WHERE id = @id;
