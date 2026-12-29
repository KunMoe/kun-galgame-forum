-- name: GetUpdateLog :one
SELECT * FROM update_log WHERE id = @id;

-- name: CreateUpdateLog :one
INSERT INTO update_log (type, version, content, user_id, created, updated)
VALUES (@type, @version, @content, @user_id, now(), now())
RETURNING *;

-- name: DeleteUpdateLog :execrows
DELETE FROM update_log WHERE id = @id;

-- name: GetTodo :one
SELECT * FROM todo WHERE id = @id;

-- name: CreateTodo :one
INSERT INTO todo (type, status, content, completed_time, claimed_user_id, user_id, created, updated)
VALUES (@type, @status, @content, @completed_time, @claimed_user_id, @user_id, now(), now())
RETURNING *;

-- name: DeleteTodo :execrows
DELETE FROM todo WHERE id = @id;
