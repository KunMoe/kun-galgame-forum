package repository

import (
	"context"

	"kun-galgame-api/internal/infrastructure/database"
	"kun-galgame-api/internal/platform/galgame/model"
)

// CollectedMonth is one (year, month) pair that actually has collected rows in
// the same population the /galgame list serves - published, carrying a resource,
// and past the reader's own SFW gate.
type CollectedMonth struct {
	Year  int
	Month int
}

func (r *Lists) ListCollectedCalendar(ctx context.Context, isSFW bool) ([]CollectedMonth, error) {
	w := listWhere(model.GalgameListFilter{SFWOnly: isSFW}, "")
	return database.Rows[CollectedMonth](ctx, r.pool, `SELECT EXTRACT(YEAR FROM g.created)::int AS year, EXTRACT(MONTH FROM g.created)::int AS month
		FROM galgame g`+w.SQL()+` GROUP BY 1, 2 ORDER BY 1 DESC, 2 ASC`, w.Args()...)
}
