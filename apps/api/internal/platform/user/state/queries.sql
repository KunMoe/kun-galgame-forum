-- name: EnsureState :exec
INSERT INTO kungal_user_state (user_id, moemoepoint, created, updated)
VALUES (@user_id, 7, now(), now())
ON CONFLICT DO NOTHING;

-- name: GetState :one
SELECT user_id, moemoepoint, daily_check_in, daily_image_count, daily_toolset_upload_count, daily_toolset_upload_bytes, muted_notification_types, created
FROM kungal_user_state WHERE user_id = @user_id;

-- name: LockBalance :one
SELECT moemoepoint FROM kungal_user_state WHERE user_id = @user_id FOR UPDATE;

-- name: CheckIn :execrows
UPDATE kungal_user_state SET daily_check_in = 1, updated = now()
WHERE user_id = @user_id AND daily_check_in = 0;

-- name: ResetDailyCheckIn :exec
UPDATE kungal_user_state SET daily_check_in = 0, updated = now() WHERE user_id = @user_id;

-- name: SetMoemoepoint :exec
UPDATE kungal_user_state SET moemoepoint = @balance WHERE user_id = @user_id;

-- name: MuteType :one
UPDATE kungal_user_state
SET muted_notification_types = CASE
	WHEN jsonb_exists(muted_notification_types, @type::text) THEN muted_notification_types
	ELSE muted_notification_types || to_jsonb(@type::text) END
WHERE user_id = @user_id
RETURNING muted_notification_types;

-- name: UnmuteType :one
UPDATE kungal_user_state SET muted_notification_types = muted_notification_types - @type::text
WHERE user_id = @user_id
RETURNING muted_notification_types;

-- name: SetMutedTypes :exec
UPDATE kungal_user_state SET muted_notification_types = @types WHERE user_id = @user_id;

-- name: IsProfileSignInRequired :one
SELECT is_profile_sign_in_required FROM kungal_user_state WHERE user_id = @user_id;

-- name: SetProfileSignInRequired :exec
UPDATE kungal_user_state SET is_profile_sign_in_required = @required WHERE user_id = @user_id;

-- name: ResetDaily :execrows
UPDATE kungal_user_state SET
	daily_check_in = 0, daily_image_count = 0, daily_toolset_upload_count = 0, daily_toolset_upload_bytes = 0
WHERE daily_check_in <> 0 OR daily_image_count <> 0 OR daily_toolset_upload_count <> 0 OR daily_toolset_upload_bytes <> 0;
