package kernel

import (
	"context"
	"log/slog"

	"kun-galgame-api/internal/infrastructure/httpapi/collect"
	"kun-galgame-api/internal/infrastructure/httpapi/repr"
	"kun-galgame-api/internal/platform/galgame/workrepr"
	"kun-galgame-api/pkg/problem"
	"kun-galgame-api/pkg/userclient"
)

// A bare catalog cursor passed through is not bound to the v1 filter it was
// minted under; wrapped, a cursor reused across filters is INVALID_CURSOR.
func WrapUpstreamCursor(scope, fingerprint, upstream string) *string {
	if upstream == "" {
		return nil
	}
	cur := collect.EncodeCursor(scope, fingerprint, upstream)
	return &cur
}

func UnwrapUpstreamCursor(cur, scope, fingerprint string) (string, *problem.Problem) {
	keys, p := collect.DecodeCursor(cur, scope, fingerprint)
	if p != nil {
		return "", p
	}
	if len(keys) == 0 {
		return "", nil
	}
	if len(keys) != 1 || keys[0] == "" {
		return "", problem.New(problem.CodeInvalidCursor, "The cursor cannot be parsed or is no longer valid.",
			problem.AtParameter("cursor", problem.ReasonInvalidFormat, "pass the next_cursor from a previous page of this collection", nil))
	}
	return keys[0], nil
}

func (s *Kernel) LookupUserRefs(ctx context.Context, ids []int) (map[int]repr.UserRef, *problem.Problem) {
	unique := make([]int, 0, len(ids))
	seen := map[int]bool{}
	for _, id := range ids {
		if id > 0 && !seen[id] {
			seen[id] = true
			unique = append(unique, id)
		}
	}
	out := make(map[int]repr.UserRef, len(unique))
	if len(unique) == 0 {
		return out, nil
	}
	users, p := s.LookupUsers(ctx, unique)
	if p != nil {
		return nil, p
	}
	for _, id := range unique {
		u, ok := users[id]
		if !ok || !userclient.IsRenderable(u) {
			out[id] = repr.DeletedUserRef(id)
			continue
		}
		out[id] = repr.NewUserRef(s.Cdn, u)
	}
	return out, nil
}

func UserRefOf(refs map[int]repr.UserRef, id int) repr.UserRef {
	if r, ok := refs[id]; ok {
		return r
	}
	return repr.DeletedUserRef(id)
}

func UserRefPtr(refs map[int]repr.UserRef, id int) *repr.UserRef {
	if id <= 0 {
		return nil
	}
	r := UserRefOf(refs, id)
	return &r
}

// Hydrated under all and gated by the client on is_nsfw: G6.1 hydrated under
// sfw and every NSFW work fell out of the page as "catalog did not render".
func (s *Kernel) WorkSummaries(ctx context.Context, ids []int) map[int]workrepr.WorkSummary {
	out := make(map[int]workrepr.WorkSummary, len(ids))
	if s.Hydrator == nil || len(ids) == 0 {
		return out
	}
	items, p := s.Hydrator.ByIDs(ctx, ids, true)
	if p != nil {
		slog.Warn("galgame contribution: work summary hydration failed", "work_ids", ids, "err", p)
		return out
	}
	for _, it := range items {
		if id, ok := repr.ParseID(it.ID); ok {
			out[id] = it
		}
	}
	return out
}

func BrowsePage(page, limit int) collect.PageNumber {
	if page < 1 {
		page = 1
	}
	if limit < 1 {
		limit = defaultBrowseLimit
	}
	return collect.PageNumber{Page: page, Limit: limit}
}

const defaultBrowseLimit = 24

type NoContentOutput struct{}

func TitleTooShort() problem.FieldError {
	min := 1
	return problem.AtPointer("/title", problem.ReasonTooShort, "at least 1 character once surrounding whitespace is removed",
		&problem.FieldParams{MinLength: &min})
}
