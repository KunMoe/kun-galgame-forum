-- name: GetQuiz :one
SELECT * FROM galgame_quiz WHERE id = @id;

-- name: BumpView :execrows
UPDATE galgame_quiz SET view = view + 1 WHERE id = @id;

-- name: CreateQuiz :one
INSERT INTO galgame_quiz (user_id, category, spoiler_level, type, difficulty, question, description, content, explanation, hide_galgame, status_update_time, created, updated)
VALUES (@user_id, @category, @spoiler_level, @type, @difficulty, @question, @description, @content, @explanation, @hide_galgame, now(), now(), now())
RETURNING *;

-- name: DeleteQuiz :execrows
DELETE FROM galgame_quiz WHERE id = @id;

-- name: ListWorkIDs :many
SELECT work_id FROM galgame_quiz_galgame WHERE quiz_id = @quiz_id ORDER BY work_id;

-- name: DeleteWorks :exec
DELETE FROM galgame_quiz_galgame WHERE quiz_id = @quiz_id;

-- name: AddWorks :exec
INSERT INTO galgame_quiz_galgame (quiz_id, work_id)
SELECT DISTINCT @quiz_id::int, x.id FROM unnest(@work_ids::int[]) AS x(id) WHERE x.id > 0;

-- name: GetAnswer :one
SELECT * FROM galgame_quiz_answer WHERE quiz_id = @quiz_id AND user_id = @user_id;

-- name: ListViewerAnswers :many
SELECT * FROM galgame_quiz_answer WHERE user_id = @user_id AND quiz_id = ANY(@quiz_ids::int[]);

-- name: CreateAnswer :one
INSERT INTO galgame_quiz_answer (quiz_id, user_id, role, submitted, is_correct, created, updated)
VALUES (@quiz_id, @user_id, @role, @submitted, @is_correct, now(), now())
RETURNING *;

-- name: BumpAnswerStats :exec
UPDATE galgame_quiz SET
	answer_count = answer_count + 1,
	correct_count = correct_count + CASE WHEN @is_correct::bool THEN 1 ELSE 0 END,
	status_update_time = CASE WHEN created > @cutoff THEN now() ELSE status_update_time END
WHERE id = @id;

-- name: ListForRegrade :many
SELECT id, submitted FROM galgame_quiz_answer WHERE quiz_id = @quiz_id AND role = 'answerer';

-- name: SetAnswerCorrect :exec
UPDATE galgame_quiz_answer SET is_correct = @is_correct WHERE id = @id;

-- name: RecountCorrect :exec
UPDATE galgame_quiz q SET correct_count = (
	SELECT COUNT(*) FROM galgame_quiz_answer a WHERE a.quiz_id = q.id AND a.role = 'answerer' AND a.is_correct
) WHERE q.id = @id;

-- name: LockAnswerQuality :one
SELECT quality_rating FROM galgame_quiz_answer WHERE id = @id FOR UPDATE;

-- name: SetAnswerQuality :exec
UPDATE galgame_quiz_answer SET quality_rating = @rating WHERE id = @id;

-- name: AdjustQuality :one
UPDATE galgame_quiz SET quality_sum = quality_sum + @sum_delta, quality_count = quality_count + @count_delta
WHERE id = @id RETURNING quality_sum, quality_count;

-- name: AddFavorite :many
INSERT INTO galgame_quiz_favorite (quiz_id, user_id) VALUES (@quiz_id, @user_id)
ON CONFLICT (quiz_id, user_id) DO NOTHING RETURNING id;

-- name: RemoveFavorite :many
DELETE FROM galgame_quiz_favorite WHERE quiz_id = @quiz_id AND user_id = @user_id RETURNING id;

-- name: AdjustFavorites :exec
UPDATE galgame_quiz SET favorite_count = GREATEST(favorite_count + @delta::int, 0) WHERE id = @id;

-- name: HasFavorited :one
SELECT EXISTS (SELECT 1 FROM galgame_quiz_favorite WHERE quiz_id = @quiz_id AND user_id = @user_id);

-- name: ListFavorited :many
SELECT quiz_id FROM galgame_quiz_favorite WHERE user_id = @user_id AND quiz_id = ANY(@quiz_ids::int[]);

-- name: GetFavoriteCount :one
SELECT favorite_count FROM galgame_quiz WHERE id = @id;

-- name: ListAnswererIDs :many
SELECT DISTINCT user_id FROM galgame_quiz_answer WHERE quiz_id = @quiz_id AND role = 'answerer';
