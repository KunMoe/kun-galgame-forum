-- name: GetPoll :one
SELECT * FROM topic_poll WHERE id = @id;

-- name: CountPolls :one
SELECT COUNT(*) FROM topic_poll WHERE topic_id = @topic_id;

-- name: ListPolls :many
SELECT * FROM topic_poll WHERE topic_id = @topic_id ORDER BY created DESC, id DESC;

-- name: ListOptions :many
SELECT * FROM topic_poll_option WHERE poll_id = ANY(@poll_ids::int[]) ORDER BY poll_id ASC, position ASC, id ASC;

-- name: CountVotes :many
SELECT poll_id, COUNT(*)::int AS total_vote_count, COUNT(DISTINCT user_id)::int AS voter_count
FROM topic_poll_vote WHERE poll_id = ANY(@poll_ids::int[]) GROUP BY poll_id;

-- name: SampleVoters :many
-- The sample is the earliest distinct voters, and a voter's position is their
-- first vote: ORDER BY created, id with no id tie-breaker used to let Postgres
-- pick which five of a same-second batch to show.
SELECT ranked.poll_id, ranked.user_id FROM (
	SELECT first_votes.poll_id, first_votes.user_id,
		ROW_NUMBER() OVER (PARTITION BY first_votes.poll_id ORDER BY first_votes.created, first_votes.id) AS rn
	FROM (
		SELECT DISTINCT ON (v.poll_id, v.user_id) v.poll_id, v.user_id, v.created, v.id
		FROM topic_poll_vote v
		WHERE v.poll_id = ANY(@poll_ids::int[])
		ORDER BY v.poll_id, v.user_id, v.created, v.id
	) first_votes
) ranked
WHERE ranked.rn <= @per_poll::int
ORDER BY ranked.poll_id, ranked.rn;

-- name: ListChoices :many
SELECT poll_id, option_id FROM topic_poll_vote WHERE poll_id = ANY(@poll_ids::int[]) AND user_id = @user_id;

-- name: ListVotes :many
SELECT id, user_id, option_id, created FROM topic_poll_vote
WHERE poll_id = @poll_id
	AND (sqlc.narg(before_created)::timestamptz IS NULL OR (created, id) < (sqlc.narg(before_created)::timestamptz, @before_id::int))
ORDER BY created DESC, id DESC LIMIT @page_limit::int;

-- name: CreatePoll :one
INSERT INTO topic_poll (title, description, type, min_choice, max_choice, deadline,
	result_visibility, is_anonymous, can_change_vote, topic_id, user_id, created, updated)
VALUES (@title, @description, @type, @min_choice, @max_choice, @deadline,
	@result_visibility, @is_anonymous, @can_change_vote, @topic_id, @user_id, now(), now())
RETURNING id, created;

-- name: AddOption :exec
INSERT INTO topic_poll_option (text, poll_id, position, vote_count, created, updated)
VALUES (@text, @poll_id, @position, 0, now(), now());

-- name: EditOption :exec
UPDATE topic_poll_option SET text = @text, position = @position, updated = now() WHERE id = @id;

-- name: DropVotes :many
WITH gone AS (
	DELETE FROM topic_poll_vote d WHERE d.option_id = ANY(@option_ids::int[]) RETURNING d.user_id, d.option_id
)
SELECT g.user_id, g.option_id,
	EXISTS (SELECT 1 FROM topic_poll_vote v
		WHERE v.poll_id = @poll_id AND v.user_id = g.user_id AND NOT (v.option_id = ANY(@option_ids::int[]))) AS kept
FROM gone g
ORDER BY g.user_id, g.option_id;

-- name: DeleteOptions :exec
DELETE FROM topic_poll_option WHERE id = ANY(@ids::int[]);

-- name: LockUserVotes :many
SELECT option_id FROM topic_poll_vote WHERE poll_id = @poll_id AND user_id = @user_id ORDER BY option_id FOR UPDATE;

-- name: DeleteUserVotes :many
DELETE FROM topic_poll_vote
WHERE poll_id = @poll_id AND user_id = @user_id AND NOT (option_id = ANY(@keep::int[]))
RETURNING option_id;

-- name: AddVote :many
INSERT INTO topic_poll_vote (poll_id, option_id, user_id, created, updated) VALUES (@poll_id, @option_id, @user_id, now(), now())
ON CONFLICT (poll_id, option_id, user_id) DO NOTHING RETURNING id;

-- name: AddVoteCounts :exec
-- The counter moves only for the rows that really moved: an unconditional
-- vote_count + 1 is how the reaction counters drifted before W4, and here a
-- repeated PUT of the same choice would double every option it names.
UPDATE topic_poll_option SET vote_count = vote_count + @delta::int, updated = now() WHERE id = ANY(@ids::int[]);

-- name: DeletePollVotes :exec
DELETE FROM topic_poll_vote WHERE poll_id = @poll_id;

-- name: DeletePollOptions :exec
DELETE FROM topic_poll_option WHERE poll_id = @poll_id;

-- name: DeletePoll :exec
DELETE FROM topic_poll WHERE id = @id;

-- name: ClaimClosed :many
-- notification_sent was declared with the table and had no reader and no writer,
-- so a poll simply went quiet. Setting it in the statement that selects is what
-- keeps the every-minute sweep from telling the voters twice.
UPDATE topic_poll SET notification_sent = true, updated = now()
WHERE id IN (
	SELECT p.id FROM topic_poll p
	WHERE p.notification_sent = false AND p.deadline IS NOT NULL AND p.deadline <= now()
	ORDER BY p.id ASC LIMIT @batch::int FOR UPDATE SKIP LOCKED
)
RETURNING id, user_id, topic_id, title;

-- name: ListVoterIDs :many
SELECT DISTINCT user_id FROM topic_poll_vote WHERE poll_id = @poll_id;
