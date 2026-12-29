-- name: ReserveDaily :execrows
UPDATE kungal_user_state SET daily_image_count = daily_image_count + 1, updated = now()
WHERE user_id = @user_id AND daily_image_count < @daily_limit::int;

-- name: RefundDaily :exec
UPDATE kungal_user_state SET daily_image_count = daily_image_count - 1, updated = now()
WHERE user_id = @user_id AND daily_image_count > 0;
