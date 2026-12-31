-- name: IsApplied :one
SELECT EXISTS (SELECT 1 FROM trust_disposition_applied WHERE disposition_id = @disposition_id);

-- name: MarkApplied :exec
INSERT INTO trust_disposition_applied (disposition_id, action) VALUES (@disposition_id, @action) ON CONFLICT DO NOTHING;
