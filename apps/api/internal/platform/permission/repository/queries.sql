-- name: LockRoleOverrides :exec
SELECT pg_advisory_xact_lock(hashtext('role_permission_override'));

-- name: LockUserOverrides :exec
SELECT pg_advisory_xact_lock(hashtext('user_permission_override'), @user_id::int);

-- name: ListRoleOverrides :many
SELECT * FROM role_permission_override ORDER BY role, permission;

-- name: DeleteRoleOverrides :exec
DELETE FROM role_permission_override WHERE role = @role;

-- name: AddRoleOverride :exec
INSERT INTO role_permission_override (role, permission, effect, updated_by, updated_at)
VALUES (@role, @permission, @effect, @updated_by, now());

-- name: ListAllUserOverrides :many
SELECT * FROM user_permission_override ORDER BY user_id, permission;

-- name: ListUserOverrides :many
SELECT * FROM user_permission_override WHERE user_id = @user_id ORDER BY permission;

-- name: DeleteUserOverrides :exec
DELETE FROM user_permission_override WHERE user_id = @user_id;

-- name: AddUserOverride :exec
INSERT INTO user_permission_override (user_id, permission, effect, updated_by, updated_at)
VALUES (@user_id, @permission, @effect, @updated_by, now());

-- name: WriteAudit :exec
INSERT INTO permission_audit_log (operator_id, subject_kind, subject, action, before_rows, after_rows, created_at)
VALUES (@operator_id, @subject_kind, @subject, @action, @before_rows, @after_rows, now());

-- name: CountAudits :one
SELECT COUNT(*) FROM permission_audit_log;

-- name: ListAudits :many
SELECT * FROM permission_audit_log ORDER BY created_at DESC, id DESC LIMIT @page_limit::int OFFSET @page_offset::int;
