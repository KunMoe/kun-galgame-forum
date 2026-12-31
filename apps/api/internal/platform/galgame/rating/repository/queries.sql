-- name: GetRating :one
SELECT * FROM galgame_rating WHERE id = @id;

-- name: ListRatings :many
SELECT * FROM galgame_rating WHERE id = ANY(@ids::int[]);

-- name: BumpView :exec
UPDATE galgame_rating SET view = view + 1 WHERE id = @id;

-- name: ListRecentLikers :many
SELECT user_id FROM galgame_rating_like WHERE galgame_rating_id = @rating_id ORDER BY created DESC, id DESC LIMIT @page_limit::int;

-- name: ListLiked :many
SELECT galgame_rating_id FROM galgame_rating_like WHERE user_id = @user_id AND galgame_rating_id = ANY(@ids::int[]);

-- name: ListReplacedRatings :many
SELECT id FROM galgame_rating WHERE user_id = @user_id AND work_id = @work_id AND id <> @id;

-- name: UpsertRating :exec
INSERT INTO galgame_rating
	(id, work_id, user_id, overall, art, story, music, character, route, system, voice, replay_value,
	 recommend, spoiler_level, short_summary, short_summary_html, short_summary_text, short_summary_has_spoiler,
	 author_state, author_completion, client_id, site, written_here, created, updated)
VALUES (@id, @work_id, @user_id, @overall, @art, @story, @music, @character, @route, @system, @voice, @replay_value,
	@recommend, @spoiler_level, @short_summary, @short_summary_html, @short_summary_text, @short_summary_has_spoiler,
	@author_state, @author_completion, @client_id, @site, @written_here, @created, @updated)
ON CONFLICT (id) DO UPDATE SET
	work_id = EXCLUDED.work_id, user_id = EXCLUDED.user_id, overall = EXCLUDED.overall,
	art = EXCLUDED.art, story = EXCLUDED.story, music = EXCLUDED.music, character = EXCLUDED.character,
	route = EXCLUDED.route, system = EXCLUDED.system, voice = EXCLUDED.voice,
	replay_value = EXCLUDED.replay_value, recommend = EXCLUDED.recommend,
	spoiler_level = EXCLUDED.spoiler_level, short_summary = EXCLUDED.short_summary,
	short_summary_html = EXCLUDED.short_summary_html, short_summary_text = EXCLUDED.short_summary_text,
	short_summary_has_spoiler = EXCLUDED.short_summary_has_spoiler,
	author_state = EXCLUDED.author_state, author_completion = EXCLUDED.author_completion,
	client_id = EXCLUDED.client_id, site = EXCLUDED.site, written_here = EXCLUDED.written_here,
	created = EXCLUDED.created, updated = EXCLUDED.updated
WHERE (galgame_rating.work_id, galgame_rating.user_id, galgame_rating.overall, galgame_rating.art,
	galgame_rating.story, galgame_rating.music, galgame_rating.character, galgame_rating.route,
	galgame_rating.system, galgame_rating.voice, galgame_rating.replay_value, galgame_rating.recommend,
	galgame_rating.spoiler_level, galgame_rating.short_summary, galgame_rating.short_summary_html,
	galgame_rating.short_summary_text, galgame_rating.short_summary_has_spoiler, galgame_rating.author_state,
	galgame_rating.author_completion, galgame_rating.client_id, galgame_rating.site,
	galgame_rating.written_here, galgame_rating.created, galgame_rating.updated)
	IS DISTINCT FROM
	(EXCLUDED.work_id, EXCLUDED.user_id, EXCLUDED.overall, EXCLUDED.art, EXCLUDED.story, EXCLUDED.music,
	EXCLUDED.character, EXCLUDED.route, EXCLUDED.system, EXCLUDED.voice, EXCLUDED.replay_value,
	EXCLUDED.recommend, EXCLUDED.spoiler_level, EXCLUDED.short_summary, EXCLUDED.short_summary_html,
	EXCLUDED.short_summary_text, EXCLUDED.short_summary_has_spoiler, EXCLUDED.author_state,
	EXCLUDED.author_completion, EXCLUDED.client_id, EXCLUDED.site, EXCLUDED.written_here,
	EXCLUDED.created, EXCLUDED.updated);

-- name: HoldRating :exec
INSERT INTO galgame_rating_held (id, user_id, work_id, reason, row, likes)
SELECT r.id, r.user_id, r.work_id, @reason::text, to_jsonb(r),
	COALESCE((SELECT jsonb_agg(to_jsonb(l)) FROM galgame_rating_like l WHERE l.galgame_rating_id = r.id), '[]'::jsonb)
FROM galgame_rating r
WHERE r.id = @id AND NOT EXISTS (
	SELECT 1 FROM user_purge_archive p WHERE p.target_user_id = r.user_id AND p.restored_at IS NULL)
ON CONFLICT (id) DO NOTHING;

-- name: DeleteRating :exec
DELETE FROM galgame_rating WHERE id = @id;

-- name: RestoreHeldColumns :execrows
UPDATE galgame_rating r SET
	galgame_type = COALESCE(h.row->'galgame_type', r.galgame_type),
	view = COALESCE((h.row->>'view')::int, r.view),
	comment_count = COALESCE((h.row->>'comment_count')::int, r.comment_count)
FROM galgame_rating_held h WHERE h.id = r.id AND r.id = @id;

-- name: RestoreHeldLikes :exec
INSERT INTO galgame_rating_like (id, galgame_rating_id, user_id, created, updated)
SELECT (l->>'id')::int, (l->>'galgame_rating_id')::int, (l->>'user_id')::int, (l->>'created')::timestamptz, (l->>'updated')::timestamptz
FROM galgame_rating_held h, jsonb_array_elements(h.likes) l
WHERE h.id = @id AND NOT EXISTS (
	SELECT 1 FROM user_purge_archive p WHERE p.target_user_id = (l->>'user_id')::int AND p.restored_at IS NULL)
ON CONFLICT DO NOTHING;

-- name: RecountLikes :exec
UPDATE galgame_rating r SET like_count = (SELECT count(*) FROM galgame_rating_like l WHERE l.galgame_rating_id = r.id)
WHERE r.id = @id;

-- name: DeleteHeld :exec
DELETE FROM galgame_rating_held WHERE id = @id;

-- name: PurgeHeld :execrows
DELETE FROM galgame_rating_held WHERE reason = @reason AND held_at < @before;

-- name: ListHeldUsers :many
SELECT DISTINCT user_id FROM galgame_rating_held ORDER BY user_id;

-- name: DeleteHeldOf :execrows
DELETE FROM galgame_rating_held WHERE user_id = ANY(@user_ids::int[]);

-- name: DeleteHeldFor :exec
DELETE FROM galgame_rating_held WHERE id = @id AND reason = @reason;

-- name: ListHeldOnListedWorks :many
SELECT h.id, h.user_id, h.work_id FROM galgame_rating_held h
LEFT JOIN galgame g ON g.id = h.work_id
WHERE h.reason = @reason AND COALESCE(g.catalog_rendered, true)
ORDER BY h.work_id, h.id;

-- name: ParkGone :exec
INSERT INTO galgame_rating_gone_retry (rating_id, work_id) VALUES (@rating_id, @work_id)
ON CONFLICT (rating_id) DO UPDATE SET work_id = EXCLUDED.work_id;

-- name: UnparkGone :exec
DELETE FROM galgame_rating_gone_retry WHERE rating_id = @rating_id;

-- name: ListParkedGone :many
SELECT rating_id, work_id FROM galgame_rating_gone_retry ORDER BY parked_at, rating_id;

-- name: SetGameTypes :exec
UPDATE galgame_rating SET galgame_type = @types WHERE id = @id;

-- name: DeleteUserRating :exec
DELETE FROM galgame_rating WHERE user_id = @user_id AND work_id = @work_id;

-- name: ListUserRatingIDs :many
SELECT id FROM galgame_rating WHERE user_id = @user_id ORDER BY id;

-- name: AddLike :many
INSERT INTO galgame_rating_like (galgame_rating_id, user_id, created, updated) VALUES (@rating_id, @user_id, now(), now())
ON CONFLICT (galgame_rating_id, user_id) DO NOTHING RETURNING id;

-- name: RemoveLike :many
DELETE FROM galgame_rating_like WHERE galgame_rating_id = @rating_id AND user_id = @user_id RETURNING id;

-- name: AdjustLikeCount :exec
UPDATE galgame_rating SET like_count = GREATEST(like_count + @delta::int, 0) WHERE id = @id;

-- name: CountLongReviews :one
SELECT COUNT(*) FROM galgame_rating WHERE user_id = @user_id AND char_length(short_summary) >= @min_length::int;
