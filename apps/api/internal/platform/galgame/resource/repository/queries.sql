-- name: GetResource :one
SELECT * FROM galgame_resource WHERE id = @id;

-- name: ListResources :many
SELECT * FROM galgame_resource WHERE id = ANY(@ids::int[]);

-- name: BumpView :execrows
UPDATE galgame_resource SET view = view + 1 WHERE id = @id;

-- name: BumpDownload :execrows
UPDATE galgame_resource SET download = download + 1 WHERE id = @id;

-- name: ListProviderNames :many
SELECT id, provider_name FROM galgame_resource WHERE id = ANY(@ids::int[]);

-- name: ListLinks :many
SELECT * FROM galgame_resource_link WHERE galgame_resource_id = @resource_id ORDER BY id ASC;

-- name: ListLiked :many
SELECT galgame_resource_id FROM galgame_resource_like WHERE user_id = @user_id AND galgame_resource_id = ANY(@ids::int[]);

-- name: GetLikeCount :one
SELECT like_count FROM galgame_resource WHERE id = @id;

-- name: CreateResource :one
INSERT INTO galgame_resource (type, language, platform, title, version_label, languages, platforms, runtimes,
	size, code, password, note, work_id, user_id, provider, provider_name, created, updated)
VALUES (@type, @language, @platform, @title, @version_label, @languages, @platforms, @runtimes,
	@size, @code, @password, @note, @work_id, @user_id, @provider, @provider_name, now(), now())
RETURNING *;

-- name: SetProviders :exec
UPDATE galgame_resource SET provider = @provider, provider_name = @provider_name WHERE id = @id;

-- name: AddLinks :exec
INSERT INTO galgame_resource_link (galgame_resource_id, url, created, updated)
SELECT @resource_id::int, u.url, now(), now() FROM unnest(@urls::text[]) WITH ORDINALITY AS u(url, ord) ORDER BY u.ord;

-- name: ReplaceLinks :exec
-- A URL that stays keeps the time a check found it dead.
WITH gone AS (
	DELETE FROM galgame_resource_link WHERE galgame_resource_id = @resource_id::int RETURNING url, expired_at
)
INSERT INTO galgame_resource_link (galgame_resource_id, url, expired_at, created, updated)
SELECT @resource_id::int, u.url, (SELECT max(g.expired_at) FROM gone g WHERE g.url = u.url), now(), now()
FROM unnest(@urls::text[]) WITH ORDINALITY AS u(url, ord) ORDER BY u.ord;

-- name: ExpireLinks :exec
UPDATE galgame_resource_link SET expired_at = @at::timestamptz, updated = @at::timestamptz
WHERE id = ANY(@ids::int[]) AND expired_at IS NULL;

-- name: ClearLinkExpiry :exec
UPDATE galgame_resource_link SET expired_at = NULL, updated = now()
WHERE galgame_resource_id = @resource_id AND expired_at IS NOT NULL;

-- name: DeleteResource :execrows
DELETE FROM galgame_resource WHERE id = @id;

-- name: AddLike :many
INSERT INTO galgame_resource_like (galgame_resource_id, user_id, created, updated) VALUES (@resource_id, @user_id, now(), now())
ON CONFLICT (galgame_resource_id, user_id) DO NOTHING RETURNING id;

-- name: RemoveLike :many
DELETE FROM galgame_resource_like WHERE galgame_resource_id = @resource_id AND user_id = @user_id RETURNING id;

-- name: AdjustLikeCount :exec
UPDATE galgame_resource SET like_count = GREATEST(like_count + @delta::int, 0) WHERE id = @id;

-- name: SetStatus :exec
UPDATE galgame_resource SET status = @status WHERE id = @id;

-- name: GetRelocation :one
SELECT work_id, destination_id::bigint AS destination_id, COALESCE(destination_public, false)::bool AS destination_public
FROM galgame_resource_relocation
WHERE resource_id = @resource_id AND retired_at IS NOT NULL AND destination_id IS NOT NULL;

-- name: RecordDeletion :exec
INSERT INTO galgame_resource_deletion (resource_id, work_id, uploader_id, actor_id, reason, snapshot)
SELECT r.id, r.work_id, r.user_id, @actor_id::int, sqlc.narg(reason)::text, to_jsonb(r) || jsonb_build_object('links', COALESCE(
	(SELECT jsonb_agg(l.url ORDER BY l.id) FROM galgame_resource_link l WHERE l.galgame_resource_id = r.id),
	'[]'::jsonb))
FROM galgame_resource r WHERE r.id = @resource_id;

-- name: CountDeletions :one
SELECT COUNT(*) FROM galgame_resource_deletion
WHERE (@uploader_id::int = 0 OR uploader_id = @uploader_id::int) AND (@work_id::int = 0 OR work_id = @work_id::int);

-- name: ListDeletions :many
SELECT * FROM galgame_resource_deletion
WHERE (@uploader_id::int = 0 OR uploader_id = @uploader_id::int) AND (@work_id::int = 0 OR work_id = @work_id::int)
ORDER BY created_at DESC, id DESC LIMIT @page_limit::int OFFSET @page_offset::int;
