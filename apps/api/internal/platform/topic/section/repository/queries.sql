-- name: GetSection :one
SELECT * FROM topic_section WHERE name = @name;

-- name: MoveSection :exec
UPDATE topic_section SET position = @position, updated = now() WHERE name = @name;
