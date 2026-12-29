-- name: GetFirstSeen :one
SELECT created FROM kungal_user_state WHERE user_id = @user_id;
