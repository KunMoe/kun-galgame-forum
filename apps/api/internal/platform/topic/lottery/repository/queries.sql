-- name: GetLottery :one
SELECT * FROM topic_lottery WHERE id = @id;

-- name: LockLottery :one
SELECT * FROM topic_lottery WHERE id = @id FOR UPDATE;

-- name: CountLotteries :one
SELECT COUNT(*) FROM topic_lottery WHERE topic_id = @topic_id;

-- name: ListLotteries :many
SELECT * FROM topic_lottery WHERE topic_id = @topic_id ORDER BY created DESC, id DESC;

-- name: CreateLottery :one
INSERT INTO topic_lottery (topic_id, user_id, title, description, entry_mode, floor_rule, draw_mode, draw_threshold,
	deadline, min_account_age_days, min_moemoepoint, show_entrants, status, seed_hash, seed, point_escrow, created, updated)
VALUES (@topic_id, @user_id, @title, @description, @entry_mode, @floor_rule, @draw_mode, @draw_threshold,
	@deadline, @min_account_age_days, @min_moemoepoint, @show_entrants, 'open', @seed_hash, @seed, @point_escrow, now(), now())
RETURNING *;

-- name: ListPrizes :many
SELECT * FROM topic_lottery_prize WHERE lottery_id = ANY(@lottery_ids::int[]) ORDER BY lottery_id ASC, sort_order ASC, id ASC;

-- name: GetPrize :one
SELECT * FROM topic_lottery_prize WHERE id = @id;

-- name: CreatePrize :one
INSERT INTO topic_lottery_prize (lottery_id, name, description, image_hashes, nsfw_hashes, delivery, point_mode, point_amount, slots, sort_order, created, updated)
VALUES (@lottery_id, @name, @description, @image_hashes, @nsfw_hashes, @delivery, @point_mode, @point_amount, @slots, @sort_order, now(), now())
RETURNING *;

-- name: DeleteCodes :exec
DELETE FROM topic_lottery_code WHERE lottery_id = @lottery_id;

-- name: DeletePrizes :exec
DELETE FROM topic_lottery_prize WHERE lottery_id = @lottery_id;

-- name: AddCode :exec
INSERT INTO topic_lottery_code (lottery_id, prize_id, secret, created) VALUES (@lottery_id, @prize_id, @secret, now());

-- name: CountCodes :many
SELECT prize_id, COUNT(*)::int AS total FROM topic_lottery_code WHERE lottery_id = ANY(@lottery_ids::int[]) GROUP BY prize_id;

-- name: TakeCode :one
-- Hands one unclaimed code to a winner. Two draws cannot be given the same row:
-- the second skips it and takes the next.
UPDATE topic_lottery_code SET claimed_by = @user_id, claimed_at = now()
WHERE id = (
	SELECT c.id FROM topic_lottery_code c WHERE c.prize_id = @prize_id AND c.claimed_by = 0
	ORDER BY c.id ASC LIMIT 1 FOR UPDATE SKIP LOCKED
)
RETURNING id;

-- name: GetCode :one
SELECT * FROM topic_lottery_code WHERE id = @id;

-- name: GetEntry :one
SELECT * FROM topic_lottery_entry WHERE lottery_id = @lottery_id AND user_id = @user_id;

-- name: ListUserEntries :many
SELECT * FROM topic_lottery_entry WHERE lottery_id = ANY(@lottery_ids::int[]) AND user_id = @user_id;

-- name: ListEntries :many
SELECT * FROM topic_lottery_entry WHERE lottery_id = @lottery_id ORDER BY id ASC;

-- name: ListEntriesAfter :many
SELECT * FROM topic_lottery_entry
WHERE lottery_id = @lottery_id
	AND (sqlc.narg(after_created)::timestamptz IS NULL OR (created, id) > (sqlc.narg(after_created)::timestamptz, @after_id::int))
ORDER BY created ASC, id ASC LIMIT @page_limit::int;

-- name: ListWinners :many
SELECT * FROM topic_lottery_entry WHERE lottery_id = ANY(@lottery_ids::int[]) AND prize_id > 0
ORDER BY lottery_id ASC, prize_id ASC, id ASC;

-- name: GetWinner :one
SELECT * FROM topic_lottery_entry WHERE id = @id AND lottery_id = @lottery_id AND prize_id > 0;

-- name: Enter :many
INSERT INTO topic_lottery_entry (lottery_id, user_id, created, updated) VALUES (@lottery_id, @user_id, now(), now())
ON CONFLICT (lottery_id, user_id) DO NOTHING RETURNING id;

-- name: Withdraw :execrows
DELETE FROM topic_lottery_entry WHERE lottery_id = @lottery_id AND user_id = @user_id AND prize_id = 0;

-- name: CreateWinner :one
INSERT INTO topic_lottery_entry (lottery_id, user_id, reply_floor, prize_id, code_id, point_awarded, rank_key, fulfillment, won_at, claim_deadline, created, updated)
VALUES (@lottery_id, @user_id, @reply_floor, @prize_id, @code_id, @point_awarded, @rank_key, @fulfillment, @won_at, @claim_deadline, now(), now())
RETURNING id;

-- name: SetWinner :exec
UPDATE topic_lottery_entry SET
	prize_id = @prize_id, code_id = @code_id, point_awarded = @point_awarded, rank_key = @rank_key,
	fulfillment = @fulfillment, won_at = @won_at, claim_deadline = @claim_deadline, updated = now()
WHERE id = @id;

-- name: SyncEntryCount :exec
UPDATE topic_lottery l SET entry_count = (SELECT COUNT(*) FROM topic_lottery_entry e WHERE e.lottery_id = l.id) WHERE l.id = @id;

-- name: HasReplied :one
SELECT EXISTS (SELECT 1 FROM topic_reply WHERE topic_id = @topic_id AND user_id = @user_id AND status = 0);

-- name: ListRepliesByFloors :many
SELECT floor, user_id FROM topic_reply WHERE topic_id = @topic_id AND status = 0 AND floor = ANY(@floors::int[]) ORDER BY floor ASC;

-- name: ClaimDue :many
-- The status flip IS the lock: the sweep runs every minute and a slow draw must
-- not be started twice, which would hand out a second set of winners for the
-- same prizes. A lottery left in 'drawing' is picked up again later: the draw
-- writes its winners in one transaction, so a process that died mid-draw
-- committed nothing, and one that finished left 'drawn', which this does not
-- match.
UPDATE topic_lottery SET status = 'drawing', updated = now()
WHERE id IN (
	SELECT l.id FROM topic_lottery l
	WHERE (l.status = 'open' AND (
			(l.draw_mode = 'deadline' AND l.deadline IS NOT NULL AND l.deadline <= now())
			OR (l.draw_mode = 'threshold' AND l.draw_threshold > 0 AND l.entry_count >= l.draw_threshold)))
		OR (l.status = 'drawing' AND l.updated <= @stale_before)
	ORDER BY l.id ASC LIMIT @batch::int FOR UPDATE SKIP LOCKED
)
RETURNING *;

-- name: StartDrawing :execrows
UPDATE topic_lottery SET status = 'drawing', updated = now() WHERE id = @id AND status = 'open';

-- name: ReleaseDrawing :exec
UPDATE topic_lottery SET status = 'open' WHERE id = @id AND status = 'drawing';

-- name: FinishDraw :exec
UPDATE topic_lottery SET status = 'drawn', drawn_at = @drawn_at, point_escrow = 0, updated = now() WHERE id = @id;

-- name: ClaimExpiredWins :many
-- Flipped in the statement that selects them, so the every-minute sweep cannot
-- notify the same winner twice.
UPDATE topic_lottery_entry SET fulfillment = 'forfeited', updated = now()
WHERE id IN (
	SELECT e.id FROM topic_lottery_entry e
	WHERE e.fulfillment = 'pending' AND e.code_id <> 0 AND e.claim_deadline IS NOT NULL AND e.claim_deadline <= now()
	ORDER BY e.id ASC LIMIT @batch::int FOR UPDATE SKIP LOCKED
)
RETURNING *;

-- name: CancelIfOpen :many
UPDATE topic_lottery l SET status = 'cancelled', point_escrow = 0, updated = now()
FROM (SELECT x.id, x.point_escrow AS held FROM topic_lottery x WHERE x.id = @id AND x.status = 'open' FOR UPDATE) o
WHERE l.id = o.id
RETURNING o.held;

-- name: DeleteDeletable :many
DELETE FROM topic_lottery WHERE id = @id AND status <> 'drawing' AND (@allow_drawn::bool OR status <> 'drawn')
RETURNING point_escrow;

-- name: AdjustBalance :exec
UPDATE kungal_user_state SET moemoepoint = moemoepoint + @delta::int WHERE user_id = @user_id;

-- name: MoveFulfillment :execrows
UPDATE topic_lottery_entry SET fulfillment = @target, updated = now() WHERE id = @id AND fulfillment = ANY(@from_states::text[]);

-- name: ListReturnedCodes :many
SELECT c.id, c.prize_id, c.secret, (c.claimed_by <> 0)::bool AS forfeited
FROM topic_lottery_code c
JOIN topic_lottery_prize p ON p.id = c.prize_id
WHERE c.lottery_id = @lottery_id AND (c.claimed_by = 0 OR EXISTS (
	SELECT 1 FROM topic_lottery_entry e WHERE e.code_id = c.id AND e.fulfillment = 'forfeited'))
ORDER BY p.sort_order ASC, p.id ASC, c.id ASC;

-- name: CountReturnedCodes :many
SELECT c.lottery_id, COUNT(*)::int AS total
FROM topic_lottery_code c
WHERE c.lottery_id = ANY(@lottery_ids::int[]) AND (c.claimed_by = 0 OR EXISTS (
	SELECT 1 FROM topic_lottery_entry e WHERE e.code_id = c.id AND e.fulfillment = 'forfeited'))
GROUP BY c.lottery_id;
