-- name: GetToolset :one
SELECT * FROM galgame_toolset WHERE id = @id;

-- name: BumpView :execrows
UPDATE galgame_toolset SET view = view + 1 WHERE id = @id;

-- name: BumpDownload :execrows
UPDATE galgame_toolset_resource SET download = download + 1 WHERE id = @id;

-- name: ListAliases :many
SELECT toolset_id, name FROM galgame_toolset_alias WHERE toolset_id = ANY(@toolset_ids::int[]) ORDER BY id;

-- name: CountRates :many
SELECT toolset_id, rate, COUNT(*)::int AS n
FROM galgame_toolset_practicality WHERE toolset_id = ANY(@toolset_ids::int[])
GROUP BY toolset_id, rate;

-- name: GetUserRate :one
SELECT rate FROM galgame_toolset_practicality WHERE toolset_id = @toolset_id AND user_id = @user_id
ORDER BY id LIMIT 1;

-- name: PutRate :exec
INSERT INTO galgame_toolset_practicality (rate, user_id, toolset_id, created, updated)
VALUES (@rate, @user_id, @toolset_id, now(), now())
ON CONFLICT (toolset_id, user_id) DO UPDATE SET rate = EXCLUDED.rate, updated = now();

-- name: SumDownloads :many
SELECT toolset_id, COALESCE(SUM(download), 0)::int AS total
FROM galgame_toolset_resource WHERE toolset_id = ANY(@toolset_ids::int[])
GROUP BY toolset_id;

-- name: ListContributorIDs :many
SELECT user_id FROM galgame_toolset_contributor WHERE toolset_id = @toolset_id ORDER BY id;

-- name: ListResources :many
SELECT * FROM galgame_toolset_resource WHERE toolset_id = @toolset_id ORDER BY created DESC, id DESC;

-- name: ListFileResources :many
SELECT * FROM galgame_toolset_resource WHERE toolset_id = @toolset_id AND type = 's3';

-- name: GetResource :one
SELECT * FROM galgame_toolset_resource WHERE id = @id;

-- name: ListUploads :many
SELECT * FROM toolset_upload WHERE artifact_uuid = ANY(@uuids::text[]);

-- name: GetUpload :one
SELECT * FROM toolset_upload WHERE artifact_uuid = @artifact_uuid AND toolset_id = @toolset_id;

-- name: CreateToolset :one
INSERT INTO galgame_toolset (name, description, type, language, platform, homepage, version, user_id, resource_update_time, created, updated)
VALUES (@name, @description, @type, @language, @platform, @homepage, @version, @user_id, now(), now(), now())
RETURNING *;

-- name: DeleteToolset :execrows
DELETE FROM galgame_toolset WHERE id = @id;

-- name: DeleteAliases :exec
DELETE FROM galgame_toolset_alias WHERE toolset_id = @toolset_id;

-- name: AddAlias :exec
INSERT INTO galgame_toolset_alias (name, toolset_id, created, updated) VALUES (@name, @toolset_id, now(), now());

-- name: DeleteContributors :exec
DELETE FROM galgame_toolset_contributor WHERE toolset_id = @toolset_id;

-- name: DeleteRates :exec
DELETE FROM galgame_toolset_practicality WHERE toolset_id = @toolset_id;

-- name: DeleteResources :exec
DELETE FROM galgame_toolset_resource WHERE toolset_id = @toolset_id;

-- name: DeleteUploads :exec
DELETE FROM toolset_upload WHERE toolset_id = @toolset_id;

-- name: AddContributor :exec
INSERT INTO galgame_toolset_contributor (toolset_id, user_id, created, updated)
VALUES (@toolset_id, @user_id, now(), now())
ON CONFLICT (toolset_id, user_id) DO NOTHING;

-- name: CreateResource :one
INSERT INTO galgame_toolset_resource (content, type, artifact_uuid, code, password, size, note, toolset_id, user_id, created, updated)
VALUES (@content, @type, @artifact_uuid, @code, @password, @size, @note, @toolset_id, @user_id, now(), now())
RETURNING *;

-- name: TouchResourceTime :exec
UPDATE galgame_toolset SET resource_update_time = now(), updated = now() WHERE id = @id;

-- name: DeleteResource :execrows
DELETE FROM galgame_toolset_resource WHERE id = @id;

-- name: CreateUpload :exec
INSERT INTO toolset_upload (artifact_uuid, toolset_id, user_id, filename, file_size, created)
VALUES (@artifact_uuid, @toolset_id, @user_id, @filename, @file_size, now());

-- name: DeleteUpload :execrows
DELETE FROM toolset_upload WHERE artifact_uuid = @artifact_uuid;

-- name: CompleteUpload :execrows
UPDATE toolset_upload SET completed_at = now() WHERE artifact_uuid = @artifact_uuid AND completed_at IS NULL;

-- name: ChargeDailyUpload :exec
UPDATE kungal_user_state
SET daily_toolset_upload_count = daily_toolset_upload_count + 1,
	daily_toolset_upload_bytes = daily_toolset_upload_bytes + @file_size, updated = now()
WHERE user_id = @user_id;

-- name: GetDailyUpload :one
SELECT daily_toolset_upload_bytes, moemoepoint FROM kungal_user_state WHERE user_id = @user_id;

-- name: AddFavorite :many
INSERT INTO galgame_toolset_favorite (toolset_id, user_id) VALUES (@toolset_id, @user_id)
ON CONFLICT (toolset_id, user_id) DO NOTHING
RETURNING id;

-- name: RemoveFavorite :many
DELETE FROM galgame_toolset_favorite WHERE toolset_id = @toolset_id AND user_id = @user_id RETURNING id;

-- name: AdjustFavorites :exec
UPDATE galgame_toolset SET favorite_count = GREATEST(favorite_count + @delta::int, 0) WHERE id = @id;

-- name: GetEngagement :one
SELECT t.favorite_count,
	EXISTS (SELECT 1 FROM galgame_toolset_favorite f WHERE f.toolset_id = t.id AND f.user_id = @user_id) AS favorited
FROM galgame_toolset t WHERE t.id = @toolset_id;

-- name: HasFavorited :one
SELECT EXISTS (SELECT 1 FROM galgame_toolset_favorite WHERE toolset_id = @toolset_id AND user_id = @user_id);
