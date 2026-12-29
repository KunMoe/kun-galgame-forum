-- name: GetWork :one
SELECT * FROM galgame WHERE id = @id;

-- name: ListWorks :many
SELECT id, like_count, favorite_count, view, resource_update_time, creator_user_id, published
FROM galgame WHERE id = ANY(@ids::int[]);

-- name: CountCreatedBy :one
-- Owner, not actor. Catalog's by-uid claim face answers "every work this user
-- TOUCHED" - approving someone else's submission puts it under the reviewer -
-- so the profile used to list 13 entries a moderator had merely reviewed, and
-- count them toward creator eligibility. The owner lives here.
SELECT COUNT(*) FROM galgame WHERE published AND catalog_rendered AND creator_user_id = @user_id::int
	AND (sqlc.narg(since)::timestamptz IS NULL OR created >= sqlc.narg(since)::timestamptz);

-- name: ListCreators :many
SELECT id, creator_user_id::int AS creator_user_id FROM galgame WHERE id = ANY(@ids::int[]) AND creator_user_id IS NOT NULL;

-- name: ListVisibleWorks :many
SELECT id FROM galgame WHERE id = ANY(@ids::int[]) AND published AND catalog_rendered;

-- name: IsWorkHidden :one
SELECT EXISTS (SELECT 1 FROM galgame WHERE id = @id AND NOT catalog_rendered);

-- name: ListVerifyQueue :many
-- Rows never checked first, then the ones checked longest ago. Every row
-- catalog is asked about gets a checked_at, so a row catalog cannot answer
-- moves to the back instead of heading every window.
SELECT id FROM galgame ORDER BY catalog_checked_at ASC NULLS FIRST, id LIMIT @batch::int;

-- name: ListKnownWorks :many
SELECT id FROM galgame WHERE id = ANY(@ids::int[]) ORDER BY id;

-- name: ListRenderedWorks :many
SELECT id FROM galgame WHERE id = ANY(@ids::int[]) AND catalog_rendered ORDER BY id;

-- name: ListReferencedWithoutRow :many
SELECT x.id::int AS id FROM unnest(@ids::int[]) x(id)
WHERE NOT EXISTS (SELECT 1 FROM galgame g WHERE g.id = x.id)
	AND (EXISTS (SELECT 1 FROM galgame_quiz_galgame q WHERE q.work_id = x.id)
		OR EXISTS (SELECT 1 FROM galgame_rating rt WHERE rt.work_id = x.id)
		OR EXISTS (SELECT 1 FROM feed_activity f WHERE f.work_id = x.id))
ORDER BY x.id;

-- name: AddHidden :exec
INSERT INTO galgame (id, updated, catalog_rendered, catalog_checked_at)
SELECT x, now(), false, now() FROM unnest(@ids::int[]) x
ON CONFLICT (id) DO UPDATE SET catalog_rendered = false, catalog_checked_at = now();

-- name: MarkChecked :exec
UPDATE galgame SET catalog_checked_at = now(), catalog_rendered = @rendered WHERE id = ANY(@ids::int[]);

-- name: SetReleaseDates :execrows
UPDATE galgame g SET release_date = NULLIF(v.d, '')::date, release_date_synced_at = now()
FROM (SELECT unnest(@ids::int[]) AS id, unnest(@dates::text[]) AS d) v
WHERE g.id = v.id
	AND (g.release_date IS DISTINCT FROM NULLIF(v.d, '')::date OR g.release_date_synced_at IS NULL);

-- name: SetContentLimits :execrows
UPDATE galgame SET content_limit = @content_limit::text
WHERE id = ANY(@ids::int[]) AND content_limit IS DISTINCT FROM @content_limit::text;

-- name: SetOriginalLanguages :execrows
UPDATE galgame g SET original_language = v.lang
FROM (SELECT unnest(@ids::int[]) AS id, unnest(@langs::text[]) AS lang) v
WHERE g.id = v.id AND g.original_language IS DISTINCT FROM v.lang;

-- name: Unpublish :exec
UPDATE galgame SET published = false WHERE id = @id;

-- name: AddWork :exec
INSERT INTO galgame (id, updated) VALUES (@id, now()) ON CONFLICT DO NOTHING;

-- name: SetCreatorIfUnset :exec
-- One caller besides SubmitLocal: the claim feed's approval branch. The column
-- is the 066 migration's frozen wiki-era submitter, and every other caller has
-- been wrong - the resource lane called it on a first download link, so 2,073
-- pages ended up naming an author the retired wiki does not.
UPDATE galgame SET creator_user_id = @user_id::int WHERE id = @id AND creator_user_id IS NULL;

-- name: DeleteDraft :exec
DELETE FROM galgame g WHERE g.id = @id AND NOT EXISTS (SELECT 1 FROM galgame_resource r WHERE r.work_id = g.id);

-- name: BumpView :execrows
UPDATE galgame SET view = view + 1 WHERE id = @id;

-- name: IsPublished :one
SELECT EXISTS (SELECT 1 FROM galgame WHERE id = @id AND published);

-- name: Publish :exec
INSERT INTO galgame (id, updated, published) VALUES (@id, now(), true) ON CONFLICT (id) DO UPDATE SET published = true;

-- name: IsPublishBanned :one
SELECT EXISTS (SELECT 1 FROM galgame WHERE id = @id AND resource_publish_banned);

-- name: PutPublishBan :exec
INSERT INTO galgame (id, updated, resource_publish_banned, resource_publish_ban_reason) VALUES (@id, now(), true, @reason)
ON CONFLICT (id) DO UPDATE SET resource_publish_banned = true, resource_publish_ban_reason = EXCLUDED.resource_publish_ban_reason;

-- name: ClearPublishBan :exec
UPDATE galgame SET resource_publish_banned = false, resource_publish_ban_reason = NULL WHERE id = @id;

-- name: AddLike :many
INSERT INTO galgame_like (user_id, work_id, created, updated) VALUES (@user_id, @work_id, now(), now())
ON CONFLICT (work_id, user_id) DO NOTHING RETURNING id;

-- name: RemoveLike :many
DELETE FROM galgame_like WHERE user_id = @user_id AND work_id = @work_id RETURNING id;

-- name: AdjustLikeCount :exec
UPDATE galgame SET like_count = GREATEST(like_count + @delta::int, 0) WHERE id = @id;

-- name: AdjustFavoriteCounts :exec
-- favorite_count backs the "most favourited" ranking and nothing else - the
-- number a reader sees on a game page comes from the catalog's
-- nextmoe/favorites popularity row, which counts distinct people across every
-- site. This counter moves only on writes made HERE, so a favourite added from
-- the patch site does not reach it. That is a known, bounded divergence in a
-- ranking's sort key; the cure is a catalog-side sort=popularity, not a second
-- copy of the memberships.
UPDATE galgame SET favorite_count = GREATEST(favorite_count + @delta::int, 0) WHERE id = ANY(@ids::int[]);

-- name: AdjustResourceCount :exec
UPDATE galgame SET resource_count = GREATEST(resource_count + @delta::int, 0) WHERE id = @id;

-- name: TouchResources :exec
UPDATE galgame SET resource_update_time = now() WHERE id = @id;

-- name: ListLiked :many
SELECT work_id FROM galgame_like WHERE user_id = @user_id AND work_id = ANY(@work_ids::int[]);

-- name: GetLikeCount :one
SELECT like_count FROM galgame WHERE id = @id;

-- name: ListContributorIDs :many
SELECT user_id::int AS user_id FROM galgame_contributor WHERE work_id = @work_id::int
ORDER BY revision_count DESC, first_at ASC LIMIT @page_limit::int;

-- name: ListResourceTypes :many
SELECT DISTINCT type FROM galgame_resource WHERE work_id = @work_id;

-- name: TouchContributor :exec
INSERT INTO galgame_contributor (work_id, user_id, first_at, last_at, revision_count, source)
VALUES (@work_id, @user_id, @first_at, @last_at, @revision_count, 1)
ON CONFLICT (work_id, user_id) DO UPDATE SET
	revision_count = galgame_contributor.revision_count + excluded.revision_count,
	first_at = LEAST(galgame_contributor.first_at, excluded.first_at),
	last_at = GREATEST(galgame_contributor.last_at, excluded.last_at);

-- name: RecountContributors :exec
UPDATE galgame g SET contributor_count = (SELECT COUNT(*) FROM galgame_contributor c WHERE c.work_id = g.id)
WHERE g.id = ANY(@ids::bigint[]);

-- name: GetCommentMap :one
SELECT * FROM galgame_comment_community_map WHERE old_comment_id = @legacy_id;

-- name: ListListed :many
SELECT g.id FROM galgame g
WHERE g.published AND g.catalog_rendered AND EXISTS (SELECT 1 FROM galgame_resource gr WHERE gr.work_id = g.id);

-- name: ListResourceAxes :many
SELECT gr.work_id, 'platform'::text AS axis, k.key::text AS key
FROM galgame_resource gr, jsonb_array_elements_text(gr.platforms) AS k(key) WHERE gr.work_id = ANY(@ids::int[])
UNION
SELECT gr.work_id, 'language'::text AS axis, k.key::text AS key
FROM galgame_resource gr, jsonb_array_elements_text(gr.languages) AS k(key) WHERE gr.work_id = ANY(@ids::int[]);

-- name: SumRatings :many
SELECT work_id, SUM(overall)::float8 AS total, COUNT(*)::int AS votes FROM galgame_rating
WHERE work_id = ANY(@ids::int[]) GROUP BY work_id;

-- name: GetRatingPriorMean :one
-- The mean of the ratings on works catalog still shows, so a deleted work's
-- ratings stop moving every score.
SELECT COALESCE(AVG(r.overall), 0)::float8 AS mean FROM galgame_rating r
LEFT JOIN galgame g ON g.id = r.work_id WHERE COALESCE(g.catalog_rendered, true);

-- name: RecordEdit :exec
INSERT INTO galgame_activity (edit_revision_id, wiki_revision_number, work_id, user_id, type, created, edit_changed_fields)
VALUES (@revision_id::bigint, @revision_number::int, @work_id, @user_id, 'GALGAME_EDIT', @created, @changed_fields)
ON CONFLICT (edit_revision_id) DO NOTHING;
