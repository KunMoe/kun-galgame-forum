package repository

import (
	"context"
	"errors"
	"strings"

	"kun-galgame-api/internal/infrastructure/database"
	"kun-galgame-api/internal/platform/topic/miniapp"
	"kun-galgame-api/internal/platform/topic/model"
	"kun-galgame-api/internal/platform/topic/repository/sqlcgen"
	"kun-galgame-api/internal/platform/viewstats"

	"github.com/jackc/pgx/v5/pgxpool"
)

var ErrNotFound = errors.New("topic: row not found")

func one[T any](row T, err error) (*T, error) {
	if database.NoRows(err) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	return &row, nil
}

func setOf(ids []int, err error) (map[int]bool, error) {
	out := make(map[int]bool, len(ids))
	for _, id := range ids {
		out[id] = true
	}
	return out, err
}

type TopicRepository struct {
	pool *pgxpool.Pool
	q    *sqlcgen.Queries
}

func NewTopicRepository(pool *pgxpool.Pool) *TopicRepository {
	return &TopicRepository{pool: pool, q: sqlcgen.New(pool)}
}

func (r *TopicRepository) Ready() bool { return r != nil && r.pool != nil }

func (r *TopicRepository) Pool() *pgxpool.Pool { return r.pool }

func (r *TopicRepository) FindByID(ctx context.Context, id int) (*model.Topic, error) {
	return one(r.q.GetTopic(ctx, id))
}

func (r *TopicRepository) FindByIDs(ctx context.Context, ids []int) ([]model.Topic, error) {
	if len(ids) == 0 {
		return nil, nil
	}
	return r.q.ListTopicsByIDs(ctx, ids)
}

func (r *TopicRepository) Titles(ctx context.Context, ids []int) (map[int]string, error) {
	out := map[int]string{}
	if len(ids) == 0 {
		return out, nil
	}
	rows, err := r.q.ListTopicTitles(ctx, ids)
	for _, row := range rows {
		out[row.ID] = row.Title
	}
	return out, err
}

func (r *TopicRepository) UpdateFields(ctx context.Context, id int, fields map[string]any) error {
	return On(r.pool).UpdateTopicFields(ctx, id, fields)
}

func (r *TopicRepository) IncrementView(ctx context.Context, id int) error {
	if err := r.q.BumpTopicView(ctx, id); err != nil {
		return err
	}
	return viewstats.BumpDaily(ctx, r.pool, viewstats.TopicDaily, id)
}

func (r *TopicRepository) HasUserFavorited(ctx context.Context, userID, topicID int) (bool, error) {
	return r.q.HasFavorited(ctx, sqlcgen.HasFavoritedParams{UserID: userID, TopicID: topicID})
}

func (r *TopicRepository) HasUserUpvoted(ctx context.Context, userID, topicID int) (bool, error) {
	return r.q.HasUpvoted(ctx, sqlcgen.HasUpvotedParams{UserID: userID, TopicID: topicID})
}

func (r *TopicRepository) LookupMiniApps(ctx context.Context, topicIDs []int) (map[int][]string, error) {
	return miniapp.Lookup(ctx, r.pool, topicIDs)
}

func (r *TopicRepository) FindAccessGrants(ctx context.Context, topicID int) ([]model.TopicAccessGrant, error) {
	return r.q.ListGrants(ctx, topicID)
}

// ListAccessGrants is FindAccessGrants in the order the editor shows them.
func (r *TopicRepository) ListAccessGrants(ctx context.Context, topicID int) ([]model.TopicAccessGrant, error) {
	return r.q.ListGrantsInOrder(ctx, topicID)
}

func (r *TopicRepository) FindAccessGrantsForTopics(ctx context.Context, ids []int) (map[int][]model.TopicAccessGrant, error) {
	out := map[int][]model.TopicAccessGrant{}
	if len(ids) == 0 {
		return out, nil
	}
	rows, err := r.q.ListGrantsForTopics(ctx, ids)
	if err != nil {
		return nil, err
	}
	for _, row := range rows {
		out[row.TopicID] = append(out[row.TopicID], row)
	}
	return out, nil
}

func (r *TopicRepository) UserFavoritedTopicIDs(ctx context.Context, userID int, ids []int) (map[int]bool, error) {
	if userID <= 0 || len(ids) == 0 {
		return map[int]bool{}, nil
	}
	return setOf(r.q.ListFavoritedTopics(ctx, sqlcgen.ListFavoritedTopicsParams{UserID: userID, TopicIds: ids}))
}

func (r *TopicRepository) UserTopicReactions(ctx context.Context, userID int, ids []int) (map[int][]string, error) {
	out := map[int][]string{}
	if userID <= 0 || len(ids) == 0 {
		return out, nil
	}
	rows, err := r.q.ListUserTopicReactions(ctx, sqlcgen.ListUserTopicReactionsParams{UserID: userID, TopicIds: ids})
	for _, row := range rows {
		out[row.TopicID] = append(out[row.TopicID], row.Reaction)
	}
	return out, err
}

func (r *TopicRepository) GetUserTopicReactions(ctx context.Context, topicID, userID int) ([]string, error) {
	mine, err := r.UserTopicReactions(ctx, userID, []int{topicID})
	return mine[topicID], err
}

func (r *TopicRepository) LookupMoemoepoints(ctx context.Context, userIDs []int) (map[int]int, error) {
	out := map[int]int{}
	if len(userIDs) == 0 {
		return out, nil
	}
	rows, err := r.q.ListBalances(ctx, userIDs)
	for _, row := range rows {
		out[row.UserID] = row.Moemoepoint
	}
	return out, err
}

type HiddenTopicRow = sqlcgen.GetHiddenTopicRow

func (r *TopicRepository) ListHiddenTopics(ctx context.Context, hiddenBy, keywords string, offset, limit int) ([]HiddenTopicRow, int, error) {
	var w database.Where
	w.And(`status = 1`)
	if hiddenBy != "" {
		w.And(`hidden_by = ?`, hiddenBy)
	}
	if keywords != "" {
		esc := strings.NewReplacer(`\`, `\\`, "%", `\%`, "_", `\_`).Replace(keywords)
		w.And(`title ILIKE ?`, "%"+esc+"%")
	}
	total, err := database.Value[int](ctx, r.pool, `SELECT COUNT(*) FROM topic`+w.SQL(), w.Args()...)
	if err != nil {
		return nil, 0, err
	}
	tail := w.Bind(` ORDER BY status_update_time DESC, id DESC LIMIT ? OFFSET ?`, limit, offset)
	rows, err := database.Rows[HiddenTopicRow](ctx, r.pool,
		`SELECT id, title, status, hidden_by, reply_count, status_update_time, created, user_id FROM topic`+w.SQL()+tail, w.Args()...)
	return rows, total, err
}
