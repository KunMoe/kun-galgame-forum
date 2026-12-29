package repository

import (
	"context"

	"kun-galgame-api/internal/platform/topic/repository/sqlcgen"

	"github.com/jackc/pgx/v5/pgxpool"
)

type TopicTaxonomyRepository struct {
	pool *pgxpool.Pool
	q    *sqlcgen.Queries
}

func NewTopicTaxonomyRepository(pool *pgxpool.Pool) *TopicTaxonomyRepository {
	return &TopicTaxonomyRepository{pool: pool, q: sqlcgen.New(pool)}
}

func (r *TopicTaxonomyRepository) FindSectionNamesByTopicIDs(ctx context.Context, topicIDs []int) (map[int][]string, error) {
	rows, err := r.q.ListSectionNames(ctx, append([]int{}, topicIDs...))
	if err != nil {
		return nil, err
	}
	out := make(map[int][]string)
	for _, row := range rows {
		out[row.TopicID] = append(out[row.TopicID], row.Name)
	}
	return out, nil
}

func (r *TopicTaxonomyRepository) FindSectionNamesByTopicID(ctx context.Context, topicID int) ([]string, error) {
	names, err := r.FindSectionNamesByTopicIDs(ctx, []int{topicID})
	return names[topicID], err
}

type SectionRule = sqlcgen.ListSectionRulesRow

func (r *TopicTaxonomyRepository) FindSectionRules(ctx context.Context, names []string) (map[string]SectionRule, error) {
	return On(r.pool).FindSectionRules(ctx, names)
}

func (r *TopicTaxonomyRepository) SectionLabels(ctx context.Context) (map[string]string, error) {
	return On(r.pool).SectionLabels(ctx)
}
