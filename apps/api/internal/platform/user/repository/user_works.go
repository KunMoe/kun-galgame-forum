package repository

import (
	"context"
)

type UserWorkQuery struct {
	OwnerID     int
	Relation    string
	IncludeNSFW bool
	Offset      int
	Limit       int
}

type workIDRow struct{ ID int }

func (r *UserContentRepository) ListUserWorkIDs(ctx context.Context, q UserWorkQuery) ([]int, int, error) {
	s := listSpec{from: `galgame`, columns: `galgame.id`, order: `galgame.created DESC, galgame.id DESC`}
	switch q.Relation {
	case "published":
		s.where.And(`galgame.creator_user_id = ? AND galgame.published`, q.OwnerID)
	case "liked":
		s.from += ` JOIN galgame_like ON galgame_like.work_id = galgame.id`
		s.where.And(`galgame_like.user_id = ? AND galgame.published`, q.OwnerID)
	default:
		return []int{}, 0, nil
	}
	s.where.And(`galgame.catalog_rendered`)
	if !q.IncludeNSFW {
		s.where.And(`galgame.content_limit = 'sfw'`)
	}
	rows, total, err := pageOf[workIDRow](ctx, r.db, s, q.Offset, q.Limit)
	ids := make([]int, len(rows))
	for i, row := range rows {
		ids[i] = row.ID
	}
	return ids, total, err
}
