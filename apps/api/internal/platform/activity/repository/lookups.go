package repository

import (
	"context"
	"encoding/json"
	"fmt"

	"kun-galgame-api/internal/platform/activity/repository/sqlcgen"
	galgameModel "kun-galgame-api/internal/platform/galgame/model"
	"kun-galgame-api/internal/platform/galgame/playstate"
	"kun-galgame-api/internal/platform/topic/miniapp"

	"github.com/jackc/pgx/v5/pgxpool"
)

type ActivityRepository struct {
	pool *pgxpool.Pool
	q    *sqlcgen.Queries
}

func NewActivityRepository(pool *pgxpool.Pool) *ActivityRepository {
	return &ActivityRepository{pool: pool, q: sqlcgen.New(pool)}
}

// index reads rows for ids, if there are any, and keys each by key.
func index[Row, V any](ctx context.Context, ids []int, read func(context.Context, []int) ([]Row, error), key func(Row) (int, V)) (map[int]V, error) {
	out := map[int]V{}
	if len(ids) == 0 {
		return out, nil
	}
	rows, err := read(ctx, ids)
	for _, row := range rows {
		k, v := key(row)
		out[k] = v
	}
	return out, err
}

func (r *ActivityRepository) FetchUpvoteTopics(ctx context.Context, upvoteIDs []int) (map[int]int, error) {
	return index(ctx, upvoteIDs, r.q.ListUpvoteTopics, func(row sqlcgen.ListUpvoteTopicsRow) (int, int) { return row.ID, row.TopicID })
}

func (r *ActivityRepository) FetchTodoStatuses(ctx context.Context, ids []int) (map[int]int, error) {
	return index(ctx, ids, r.q.ListTodoStatuses, func(row sqlcgen.ListTodoStatusesRow) (int, int) { return row.ID, row.Status })
}

func (r *ActivityRepository) FetchUpdateLogVersions(ctx context.Context, ids []int) (map[int]string, error) {
	return index(ctx, ids, r.q.ListUpdateLogVersions, func(row sqlcgen.ListUpdateLogVersionsRow) (int, string) { return row.ID, row.Version })
}

type GalgameResourceRow = sqlcgen.ListResourcesRow

func (r *ActivityRepository) FetchGalgameResourceDetails(ctx context.Context, ids []int) (map[int]GalgameResourceRow, error) {
	return index(ctx, ids, r.q.ListResources, func(row GalgameResourceRow) (int, GalgameResourceRow) { return row.ID, row })
}

func (r *ActivityRepository) FetchTopicSections(ctx context.Context, ids []int) (map[int][]string, error) {
	out := map[int][]string{}
	if len(ids) == 0 {
		return out, nil
	}
	rows, err := r.q.ListTopicSections(ctx, ids)
	for _, row := range rows {
		out[row.TopicID] = append(out[row.TopicID], row.Name)
	}
	return out, err
}

func (r *ActivityRepository) FetchTopicMiniApps(ctx context.Context, ids []int) map[int][]string {
	return miniapp.ByTopic(ctx, r.pool, ids)
}

type EditRevision struct {
	RevisionID     int
	RevisionNumber int
	ChangedFields  []string
}

func (r *ActivityRepository) FetchEditRevisions(ctx context.Context, activityIDs []int) (map[int]EditRevision, error) {
	out := map[int]EditRevision{}
	if len(activityIDs) == 0 {
		return out, nil
	}
	rows, err := r.q.ListEditRevisions(ctx, activityIDs)
	if err != nil {
		return out, err
	}
	for _, row := range rows {
		rev := EditRevision{RevisionID: row.RevisionID, RevisionNumber: row.RevisionNumber}
		if row.EditChangedFields != nil {
			if err := json.Unmarshal(row.EditChangedFields, &rev.ChangedFields); err != nil {
				return out, fmt.Errorf("galgame activity %d: %w", row.ID, err)
			}
		}
		out[row.ID] = rev
	}
	return out, nil
}

type RatingActivity struct {
	Overall      int
	AuthorState  string
	Recommend    string
	ShortSummary string
	SpoilerLevel string
	LikeCount    int
	AuthorID     int
}

func (r *ActivityRepository) FetchRatingActivityData(ctx context.Context, ratingIDs []int) (map[int]RatingActivity, error) {
	return index(ctx, ratingIDs, r.q.ListRatings, func(row sqlcgen.ListRatingsRow) (int, RatingActivity) {
		out := RatingActivity{
			Overall:      row.Overall,
			Recommend:    row.Recommend,
			SpoilerLevel: row.SpoilerLevel,
			LikeCount:    row.LikeCount,
			AuthorID:     row.UserID,
		}
		if galgameModel.SummaryShown(row.SpoilerLevel, row.ShortSummaryHasSpoiler) {
			out.ShortSummary = galgameModel.SummaryExcerpt(row.ShortSummaryText)
		}
		if row.AuthorState != nil {
			out.AuthorState = playstate.FromCatalog(*row.AuthorState, row.AuthorCompletion)
		}
		return row.ID, out
	})
}

type QuizActivity = sqlcgen.ListQuizzesRow

func (r *ActivityRepository) FetchQuizActivityData(ctx context.Context, quizIDs []int) (map[int]QuizActivity, error) {
	read := func(ctx context.Context, ids []int) ([]QuizActivity, error) {
		wide := make([]int64, len(ids))
		for i, id := range ids {
			wide[i] = int64(id)
		}
		return r.q.ListQuizzes(ctx, wide)
	}
	return index(ctx, quizIDs, read, func(row QuizActivity) (int, QuizActivity) { return row.ID, row })
}
