-- name: ListRecaps :many
SELECT user_id, year, is_public, viewed_at FROM annual_recap WHERE user_id = @user_id ORDER BY year DESC;

-- name: GetRecap :one
SELECT * FROM annual_recap WHERE user_id = @user_id AND year = @year;

-- name: GetPublicRecap :one
SELECT * FROM annual_recap WHERE user_id = @user_id AND is_public ORDER BY year DESC LIMIT 1;

-- name: SetPublic :exec
UPDATE annual_recap SET is_public = @is_public, updated_at = now() WHERE user_id = @user_id AND year = @year;

-- name: GetTopic :one
-- A topic the author hid is gone; for_public also leaves out one that an
-- anonymous reader could not open, or that is NSFW.
SELECT id, title, like_count, reply_count FROM topic
WHERE id = @id AND user_id = @author_id AND status <> 1
	AND (NOT @for_public::bool OR (access_scope = 'public' AND NOT is_nsfw));

-- name: ListUnviewedYears :many
SELECT year FROM annual_recap WHERE user_id = @user_id AND viewed_at IS NULL ORDER BY year DESC LIMIT 1;

-- name: MarkViewed :exec
UPDATE annual_recap SET viewed_at = now(), updated_at = now() WHERE user_id = @user_id AND year = @year AND viewed_at IS NULL;

-- name: SetFeedback :exec
UPDATE annual_recap SET feedback = NULLIF(@feedback::text, ''), feedback_at = CASE WHEN @feedback::text <> '' THEN now() END, updated_at = now()
WHERE user_id = @user_id AND year = @year;

-- name: SetDrawPoints :exec
UPDATE annual_recap SET draw_points = @points::int WHERE user_id = @user_id AND year = @year AND draw_points IS NULL;

-- name: SetDrawn :exec
UPDATE annual_recap SET drawn_at = @drawn_at::timestamptz WHERE user_id = @user_id AND year = @year;

-- name: GetSite :one
SELECT data, updated_at FROM annual_recap_site WHERE year = @year;

-- name: SaveSite :exec
INSERT INTO annual_recap_site (year, data) VALUES (@year, @data)
ON CONFLICT (year) DO UPDATE SET data = excluded.data, updated_at = now();

-- name: CountRecaps :one
SELECT COUNT(*)::int FROM annual_recap WHERE year = @year;

-- name: ListRanking :many
SELECT user_id, galgame_index, (data->>'persona')::text AS persona, (rank() OVER (ORDER BY galgame_index DESC))::int AS rank
FROM annual_recap WHERE year = @year ORDER BY galgame_index DESC, user_id LIMIT @page_limit::int OFFSET @page_offset::int;

-- name: CountAbove :one
SELECT (count(*) FILTER (WHERE galgame_index > @index::int))::int AS above, count(*)::int AS total FROM annual_recap WHERE year = @year;

-- name: CountPublished :one
SELECT COUNT(*)::int FROM annual_recap WHERE is_public AND viewed_at IS NOT NULL;

-- name: ListPublished :many
-- Leaves out a recap its owner has never opened: recaps start published, and
-- the list is what search engines are told about.
SELECT user_id, year, (data->>'persona')::text AS persona, updated_at FROM annual_recap
WHERE is_public AND viewed_at IS NOT NULL ORDER BY year DESC, user_id LIMIT @page_limit::int OFFSET @page_offset::int;

-- name: GetUsage :one
SELECT count(*)::int AS recipient_count, count(viewed_at)::int AS viewed_count,
	(count(*) FILTER (WHERE is_public))::int AS public_count, count(drawn_at)::int AS drawn_count,
	coalesce(sum(draw_points) FILTER (WHERE drawn_at IS NOT NULL), 0)::int AS drawn_points, count(feedback)::int AS feedback_count
FROM annual_recap WHERE year = @year;

-- name: CountFeedback :one
SELECT COUNT(*)::int FROM annual_recap WHERE year = @year AND feedback IS NOT NULL;

-- name: ListFeedback :many
SELECT user_id, year, feedback, feedback_at FROM annual_recap WHERE year = @year AND feedback IS NOT NULL
ORDER BY feedback_at DESC, user_id LIMIT @page_limit::int OFFSET @page_offset::int;

-- name: SaveRecap :exec
-- A new recap starts published, except for a user who shows their profile to
-- signed-in users only; a recap that exists keeps what its owner chose.
INSERT INTO annual_recap (user_id, year, data, galgame_index, is_public)
VALUES (@user_id, @year, @data, @galgame_index,
	NOT EXISTS (SELECT 1 FROM kungal_user_state s WHERE s.user_id = @user_id AND s.is_profile_sign_in_required))
ON CONFLICT (user_id, year) DO UPDATE SET data = excluded.data, galgame_index = excluded.galgame_index, updated_at = now();

-- name: CountNotices :one
SELECT COUNT(*)::int FROM message WHERE subject_kind = 'annual_recap' AND subject_id = @year::bigint;

-- name: ListRecipients :many
SELECT user_id FROM annual_recap WHERE year = @year ORDER BY user_id;
