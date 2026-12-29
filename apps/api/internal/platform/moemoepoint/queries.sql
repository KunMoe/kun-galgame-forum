-- name: MirrorBalance :exec
UPDATE kungal_user_state SET moemoepoint = @balance WHERE user_id = @user_id;
