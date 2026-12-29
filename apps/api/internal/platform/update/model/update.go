package model

import "kun-galgame-api/internal/platform/update/repository/sqlcgen"

type (
	UpdateLog = sqlcgen.UpdateLog
	Todo      = sqlcgen.Todo
)

// The board's lifecycle. Anyone may open a todo at TodoStatusPending; a user
// with update_log.edit claims it, and the claimer or any other holder of that
// permission ends it — a claimer who goes quiet used to strand the task.
const (
	TodoStatusPending = iota
	TodoStatusClaimed
	TodoStatusDone
	TodoStatusDiscarded
)
