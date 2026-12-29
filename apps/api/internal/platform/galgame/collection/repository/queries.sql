-- name: GetAlias :one
-- The catalog owns a collection's content from the cutover on; galgame_collection
-- survives as the alias that maps a forum collection id - the id in every
-- /galgame/collection/<id> link ever shared - to the catalog folder behind it.
-- Its content columns are frozen at cutover and read by nothing.
SELECT id, user_id, catalog_folder_id::bigint AS catalog_folder_id FROM galgame_collection
WHERE id = @id AND catalog_folder_id IS NOT NULL;

-- name: BumpView :one
INSERT INTO galgame_collection_view (catalog_folder_id, view_count, updated) VALUES (@folder_id, 1, now())
ON CONFLICT (catalog_folder_id) DO UPDATE SET view_count = galgame_collection_view.view_count + 1, updated = now()
RETURNING view_count;

-- name: ListViews :many
SELECT catalog_folder_id, view_count FROM galgame_collection_view WHERE catalog_folder_id = ANY(@folder_ids::bigint[]);

-- name: UpsertFeed :exec
SELECT feed_upsert(@type::text, @source_id::int, @user_id::int, @work_id::int, @content::text, @link::text, @is_nsfw::bool, @at::timestamptz);

-- name: DeleteFeed :exec
DELETE FROM feed_activity WHERE type = ANY(@types::text[]) AND link = @link;
