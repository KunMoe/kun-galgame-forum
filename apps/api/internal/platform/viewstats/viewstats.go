// Package viewstats counts page views by day and rolls them up into the 7- and
// 30-day columns the lists sort by.
package viewstats

import (
	"context"
	"fmt"

	"kun-galgame-api/internal/infrastructure/database"
)

const (
	GalgameDaily = "galgame_view_daily"
	TopicDaily   = "topic_view_daily"
	QuizDaily    = "galgame_quiz_view_daily"
)

const keepDays = 35

var pairs = []struct{ daily, entity string }{
	{GalgameDaily, "galgame"},
	{TopicDaily, "topic"},
	{QuizDaily, "galgame_quiz"},
}

func BumpDaily(ctx context.Context, db database.Conn, table string, entityID int) error {
	_, err := db.Exec(ctx, fmt.Sprintf(
		`INSERT INTO %s (entity_id, day, count) VALUES ($1, CURRENT_DATE, 1)
		 ON CONFLICT (entity_id, day) DO UPDATE SET count = %s.count + 1`,
		table, table), entityID)
	return err
}

func RunRollup(ctx context.Context, db database.Conn) error {
	for _, p := range pairs {
		if err := rollupOne(ctx, db, p.daily, p.entity); err != nil {
			return fmt.Errorf("rollup %s: %w", p.entity, err)
		}
	}
	return nil
}

func rollupOne(ctx context.Context, db database.Conn, daily, entity string) error {
	for _, sql := range []string{
		fmt.Sprintf(`
		WITH agg AS (
			SELECT entity_id,
				COALESCE(SUM(count) FILTER (WHERE day >= CURRENT_DATE - INTERVAL '6 days'), 0)  AS v7,
				COALESCE(SUM(count) FILTER (WHERE day >= CURRENT_DATE - INTERVAL '29 days'), 0) AS v30
			FROM %s
			WHERE day >= CURRENT_DATE - INTERVAL '29 days'
			GROUP BY entity_id
		)
		UPDATE %s e SET view_7d = agg.v7, view_30d = agg.v30
		FROM agg WHERE e.id = agg.entity_id`, daily, entity),
		fmt.Sprintf(`
		UPDATE %s e SET view_7d = 0, view_30d = 0
		WHERE (e.view_7d <> 0 OR e.view_30d <> 0)
		  AND NOT EXISTS (
			SELECT 1 FROM %s d
			WHERE d.entity_id = e.id AND d.day >= CURRENT_DATE - INTERVAL '29 days')`, entity, daily),
		fmt.Sprintf(`DELETE FROM %s WHERE day < CURRENT_DATE - INTERVAL '%d days'`, daily, keepDays),
	} {
		if _, err := db.Exec(ctx, sql); err != nil {
			return err
		}
	}
	return nil
}
