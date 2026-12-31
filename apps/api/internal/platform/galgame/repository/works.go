package repository

import (
	"context"
	"time"

	"kun-galgame-api/internal/infrastructure/database"
	"kun-galgame-api/internal/platform/galgame/model"
	"kun-galgame-api/internal/platform/galgame/repository/sqlcgen"
	"kun-galgame-api/internal/platform/viewstats"

	"github.com/jackc/pgx/v5/pgxpool"
)

// Works is the forum's own row of each catalog work.
type Works struct {
	pool *pgxpool.Pool
	q    *sqlcgen.Queries
}

func NewWorks(pool *pgxpool.Pool) *Works {
	return &Works{pool: pool, q: sqlcgen.New(pool)}
}

func (r *Works) Ready() bool { return r != nil && r.pool != nil }

func (r *Works) Pool() *pgxpool.Pool { return r.pool }

func (r *Works) FindLocal(ctx context.Context, id int) (model.GalgameLocal, bool, error) {
	row, err := r.q.GetWork(ctx, id)
	if database.NoRows(err) {
		return model.GalgameLocal{}, false, nil
	}
	return row, err == nil, err
}

type LocalRow = sqlcgen.ListWorksRow

func (r *Works) FindLocalBatch(ctx context.Context, ids []int) (map[int]LocalRow, error) {
	out := make(map[int]LocalRow, len(ids))
	if len(ids) == 0 {
		return out, nil
	}
	rows, err := r.q.ListWorks(ctx, ids)
	for _, row := range rows {
		out[row.ID] = row
	}
	return out, err
}

func (r *Works) CountPublishedBy(ctx context.Context, userID int) (int64, error) {
	return r.q.CountCreatedBy(ctx, sqlcgen.CountCreatedByParams{UserID: userID})
}

func (r *Works) CountPublishedBySince(ctx context.Context, userID int, since time.Time) (int64, error) {
	return r.q.CountCreatedBy(ctx, sqlcgen.CountCreatedByParams{UserID: userID, Since: &since})
}

func (r *Works) CreatorsOf(ctx context.Context, workIDs []int) (map[int]int, error) {
	out := make(map[int]int, len(workIDs))
	if len(workIDs) == 0 {
		return out, nil
	}
	rows, err := r.q.ListCreators(ctx, workIDs)
	for _, row := range rows {
		out[row.ID] = row.CreatorUserID
	}
	return out, err
}

func setOf(ids []int, err error) (map[int]bool, error) {
	out := make(map[int]bool, len(ids))
	for _, id := range ids {
		out[id] = true
	}
	return out, err
}

func (r *Works) VisibleWorks(ctx context.Context, workIDs []int) (map[int]bool, error) {
	if len(workIDs) == 0 {
		return map[int]bool{}, nil
	}
	return setOf(r.q.ListVisibleWorks(ctx, workIDs))
}

func (r *Works) WorkVisible(ctx context.Context, workID int) (bool, error) {
	visible, err := r.VisibleWorks(ctx, []int{workID})
	return visible[workID], err
}

func (r *Works) WorkHidden(ctx context.Context, workID int) (bool, error) {
	return r.q.IsWorkHidden(ctx, workID)
}

func (r *Works) IsPublishBanned(ctx context.Context, workID int) (bool, error) {
	return r.q.IsPublishBanned(ctx, workID)
}

func (r *Works) PutPublishBan(ctx context.Context, workID int, reason *string) error {
	return r.q.PutPublishBan(ctx, sqlcgen.PutPublishBanParams{ID: workID, Reason: reason})
}

func (r *Works) ClearPublishBan(ctx context.Context, workID int) error {
	return r.q.ClearPublishBan(ctx, workID)
}

func (r *Works) IncrementView(ctx context.Context, workID int) error {
	n, err := r.q.BumpView(ctx, workID)
	if err != nil || n == 0 {
		return err
	}
	return viewstats.BumpDaily(ctx, r.pool, viewstats.GalgameDaily, workID)
}

func (r *Works) HasLiked(ctx context.Context, userID, workID int) (bool, error) {
	liked, err := r.LikedSet(ctx, userID, []int{workID})
	return liked[workID], err
}

func (r *Works) LikedSet(ctx context.Context, userID int, workIDs []int) (map[int]bool, error) {
	if userID == 0 || len(workIDs) == 0 {
		return map[int]bool{}, nil
	}
	return setOf(r.q.ListLiked(ctx, sqlcgen.ListLikedParams{UserID: userID, WorkIds: workIDs}))
}

// LikeCount is 0 for a work without a local row.
func (r *Works) LikeCount(ctx context.Context, workID int) (int, error) {
	n, err := r.q.GetLikeCount(ctx, workID)
	if database.NoRows(err) {
		return 0, nil
	}
	return n, err
}

func (r *Works) ContributorIDs(ctx context.Context, workID, limit int) ([]int, error) {
	return r.q.ListContributorIDs(ctx, sqlcgen.ListContributorIDsParams{WorkID: workID, PageLimit: limit})
}

func (r *Works) ResourceTypes(ctx context.Context, workID int) ([]string, error) {
	return r.q.ListResourceTypes(ctx, workID)
}

// FindMapByLegacyID is nil for a comment the community service never took over.
func (r *Works) FindMapByLegacyID(ctx context.Context, legacyID int) (*model.GalgameCommentCommunityMap, error) {
	row, err := r.q.GetCommentMap(ctx, legacyID)
	if database.NoRows(err) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &row, nil
}

// SubmitLocal stamps the submitter at mint time rather than when the claim feed
// reports it ten minutes later: the stamp is what lets the submitter open their
// own unpublished entry. The row stays published=false.
func (r *Works) SubmitLocal(ctx context.Context, workID, userID int) error {
	return r.InTx(ctx, func(tx *Tx) error {
		if err := tx.EnsureLocal(ctx, workID); err != nil {
			return err
		}
		return tx.SetCreatorIfUnset(ctx, workID, userID)
	})
}

// DeleteLocalDraft is the only cleanup a deleted draft will ever get - catalog's
// delete writes no claim event, so no cron comes along behind it. It refuses
// rather than cascades: galgame_resource is ON DELETE CASCADE, and a draft claim
// carrying a published resource is reachable, because publishing a resource sets
// `published` without moving the claim state.
func (r *Works) DeleteLocalDraft(ctx context.Context, workID int) error {
	return r.q.DeleteDraft(ctx, workID)
}

func (r *Works) UnpublishLocal(ctx context.Context, workID int) error {
	return r.q.Unpublish(ctx, workID)
}
