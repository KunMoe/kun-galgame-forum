package apiv1

import (
	"kun-galgame-api/internal/infrastructure/middleware"
	updateModel "kun-galgame-api/internal/platform/update/model"
	"kun-galgame-api/pkg/perm"
)

var stateTokens = [...]string{
	updateModel.TodoStatusPending:   "pending",
	updateModel.TodoStatusClaimed:   "in_progress",
	updateModel.TodoStatusDone:      "done",
	updateModel.TodoStatusDiscarded: "discarded",
}

func stateToken(status int) (string, bool) {
	if status < 0 || status >= len(stateTokens) {
		return "", false
	}
	return stateTokens[status], true
}

func stateFromToken(token string) (int, bool) {
	for status, t := range stateTokens {
		if t == token {
			return status, true
		}
	}
	return 0, false
}

type transition struct{ from, to int }

// transitions is the whole state machine. A pair that is not here is refused
// as INVALID_STATE_TRANSITION before any permission is looked at, including
// "move to the state it is already in".
var transitions = map[transition]func(*updateModel.Todo, *middleware.UserInfo) bool{
	{updateModel.TodoStatusPending, updateModel.TodoStatusClaimed}:   canClaim,
	{updateModel.TodoStatusPending, updateModel.TodoStatusDiscarded}: isAuthor,
	{updateModel.TodoStatusClaimed, updateModel.TodoStatusDone}:      claimerOrEditor,
	{updateModel.TodoStatusClaimed, updateModel.TodoStatusDiscarded}: claimerOrEditor,
	{updateModel.TodoStatusClaimed, updateModel.TodoStatusPending}:   isClaimer,
	{updateModel.TodoStatusDiscarded, updateModel.TodoStatusPending}: canReopen,
}

func canClaim(_ *updateModel.Todo, u *middleware.UserInfo) bool {
	return u.Can(perm.UpdateLogEdit)
}

func canReopen(_ *updateModel.Todo, u *middleware.UserInfo) bool {
	return u.Can(perm.UpdateLogReopen)
}

func isAuthor(t *updateModel.Todo, u *middleware.UserInfo) bool {
	return t.UserID == u.ID
}

func isClaimer(t *updateModel.Todo, u *middleware.UserInfo) bool {
	return t.ClaimedUserID != nil && *t.ClaimedUserID == u.ID
}

func claimerOrEditor(t *updateModel.Todo, u *middleware.UserInfo) bool {
	return isClaimer(t, u) || u.Can(perm.UpdateLogEdit)
}

func isEditable(status int) bool {
	return status == updateModel.TodoStatusPending || status == updateModel.TodoStatusClaimed
}

// allowedTargets lists the states the machine offers from `from`, whoever asks,
// in token order; it goes into the 409 detail.
func allowedTargets(from int) []string {
	var out []string
	for status := range stateTokens {
		if _, ok := transitions[transition{from, status}]; ok {
			out = append(out, stateTokens[status])
		}
	}
	return out
}

func mayTransition(t *updateModel.Todo, u *middleware.UserInfo, to int) bool {
	gate, ok := transitions[transition{t.Status, to}]
	return ok && gate(t, u)
}

func todoViewer(t *updateModel.Todo, u *middleware.UserInfo) *TodoViewer {
	if u == nil {
		return nil
	}
	return &TodoViewer{
		CanEdit:     isEditable(t.Status) && isAuthor(t, u),
		CanDelete:   u.Can(perm.UpdateLogDelete),
		CanClaim:    mayTransition(t, u, updateModel.TodoStatusClaimed),
		CanComplete: mayTransition(t, u, updateModel.TodoStatusDone),
		CanDiscard:  mayTransition(t, u, updateModel.TodoStatusDiscarded),
		CanRelease:  t.Status == updateModel.TodoStatusClaimed && mayTransition(t, u, updateModel.TodoStatusPending),
		CanReopen:   t.Status == updateModel.TodoStatusDiscarded && mayTransition(t, u, updateModel.TodoStatusPending),
	}
}
