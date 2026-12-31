package repository

import (
	"context"
	"encoding/json"
	"time"

	"kun-galgame-api/internal/platform/galgame/repository/sqlcgen"
)

// What the catalog mirror writes onto the local rows.

func (r *Works) MirrorVerifyIDs(ctx context.Context, limit int) ([]int, error) {
	return r.q.ListVerifyQueue(ctx, limit)
}

func (r *Works) LocalAmong(ctx context.Context, ids []int) ([]int, error) {
	if len(ids) == 0 {
		return nil, nil
	}
	return r.q.ListKnownWorks(ctx, ids)
}

func (r *Works) RenderedAmong(ctx context.Context, ids []int) ([]int, error) {
	if len(ids) == 0 {
		return nil, nil
	}
	return r.q.ListRenderedWorks(ctx, ids)
}

// ReferencedWithoutRow are the ids among ids that have no local row while a
// quiz link, a rating or a feed row still names them. Every read that hides a
// deleted work's data does it through the work's local row.
func (r *Works) ReferencedWithoutRow(ctx context.Context, ids []int) ([]int, error) {
	if len(ids) == 0 {
		return nil, nil
	}
	return r.q.ListReferencedWithoutRow(ctx, ids)
}

func (r *Works) AddHidden(ctx context.Context, ids []int) error {
	if len(ids) == 0 {
		return nil
	}
	return r.q.AddHidden(ctx, ids)
}

func (r *Works) MarkCatalogChecked(ctx context.Context, ids []int, rendered bool) error {
	if len(ids) == 0 {
		return nil
	}
	return r.q.MarkChecked(ctx, sqlcgen.MarkCheckedParams{Rendered: rendered, Ids: ids})
}

func columnsOf(m map[int]string) (ids []int, values []string) {
	ids, values = make([]int, 0, len(m)), make([]string, 0, len(m))
	for id, v := range m {
		ids, values = append(ids, id), append(values, v)
	}
	return ids, values
}

// SetReleaseDates writes catalog's dates onto the local rows, as date strings so
// no timezone ever touches a day. An empty string is catalog answering "this
// work has no date": the row is still marked confirmed, or the fill lane comes
// back for every TBA work on every tick.
func (r *Works) SetReleaseDates(ctx context.Context, dates map[int]string) (int64, error) {
	if len(dates) == 0 {
		return 0, nil
	}
	ids, days := columnsOf(dates)
	return r.q.SetReleaseDates(ctx, sqlcgen.SetReleaseDatesParams{Ids: ids, Dates: days})
}

func (r *Works) SetContentLimits(ctx context.Context, idsByLimit map[string][]int) (int64, error) {
	var affected int64
	for limit, ids := range idsByLimit {
		if len(ids) == 0 {
			continue
		}
		n, err := r.q.SetContentLimits(ctx, sqlcgen.SetContentLimitsParams{ContentLimit: limit, Ids: ids})
		affected += n
		if err != nil {
			return affected, err
		}
	}
	return affected, nil
}

func (r *Works) SetOriginalLanguages(ctx context.Context, langs map[int]string) (int64, error) {
	if len(langs) == 0 {
		return 0, nil
	}
	ids, values := columnsOf(langs)
	return r.q.SetOriginalLanguages(ctx, sqlcgen.SetOriginalLanguagesParams{Ids: ids, Langs: values})
}

type ContributorTouch = sqlcgen.TouchContributorParams

func (r *Works) UpsertRevisionTouches(ctx context.Context, touches []ContributorTouch) error {
	if len(touches) == 0 {
		return nil
	}
	return r.InTx(ctx, func(tx *Tx) error {
		for _, t := range touches {
			if err := tx.q.TouchContributor(ctx, t); err != nil {
				return err
			}
		}
		return nil
	})
}

func (r *Works) RefreshContributorCounts(ctx context.Context, workIDs []int64) error {
	if len(workIDs) == 0 {
		return nil
	}
	return r.q.RecountContributors(ctx, workIDs)
}

type Edit struct {
	RevisionID     int64
	RevisionNumber int
	WorkID         int
	UserID         int
	CreatedAt      time.Time
	ChangedFields  []string
}

// RecordEdit puts one catalog edit on the work's timeline, once.
func (r *Works) RecordEdit(ctx context.Context, e Edit) error {
	changed, err := json.Marshal(append([]string{}, e.ChangedFields...))
	if err != nil {
		return err
	}
	return r.q.RecordEdit(ctx, sqlcgen.RecordEditParams{
		RevisionID: e.RevisionID, RevisionNumber: e.RevisionNumber, WorkID: e.WorkID, UserID: e.UserID, CreatedAt: e.CreatedAt, ChangedFields: changed,
	})
}
