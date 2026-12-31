-- name: ListSettings :many
SELECT key, value FROM site_setting;

-- name: PutSetting :exec
INSERT INTO site_setting (key, value, updated_by, updated)
VALUES (@key, @value, @updated_by, now())
ON CONFLICT (key) DO UPDATE
SET value = EXCLUDED.value, updated_by = EXCLUDED.updated_by, updated = EXCLUDED.updated;
