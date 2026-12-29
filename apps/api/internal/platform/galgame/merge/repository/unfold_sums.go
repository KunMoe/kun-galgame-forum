package repository

import (
	"context"
	"encoding/json"
	"strconv"

	"kun-galgame-api/internal/infrastructure/database"
)

type contributorParts struct {
	Survivor json.RawMessage `json:"survivor"`
	Absorbed json.RawMessage `json:"absorbed"`
}

const unsumContributorSQL = `
	UPDATE galgame_contributor t SET
		revision_count = GREATEST(t.revision_count - a.revision_count, 0),
		first_at = CASE WHEN t.first_at = LEAST(b.first_at, a.first_at) THEN b.first_at ELSE t.first_at END,
		last_at  = CASE WHEN t.last_at = GREATEST(b.last_at, a.last_at) THEN b.last_at ELSE t.last_at END
	FROM jsonb_populate_record(NULL::galgame_contributor, $1::jsonb) b,
	     jsonb_populate_record(NULL::galgame_contributor, $2::jsonb) a
	WHERE t.id = $3`

// unsumContributor takes this fold's absorbed revisions back off the survivor's
// contributor row. When a later fold dropped that row into another one, the
// count comes off that one instead, and the later fold's snapshots stop
// carrying it.
func (u *unfolder) unsumContributor(ctx context.Context, row foldRow) error {
	key, err := ledgerKey(row.RowKey, "id")
	if err != nil {
		return err
	}
	var parts contributorParts
	if err := json.Unmarshal(row.Before, &parts); err != nil {
		return err
	}
	_, _, dropped, err := u.trace(ctx, "galgame_contributor", row.RowKey)
	if err != nil {
		return err
	}
	target := key
	if dropped != nil {
		intos, err := database.Rows[struct {
			ID     int64
			RowKey []byte
		}](ctx, u.tx, `SELECT id, row_key FROM galgame_merge_fold_row WHERE fold_id = $1 AND action = 'summed'
			AND table_name = 'galgame_contributor' AND before->'absorbed'->>'id' = $2`, dropped.FoldID, strconv.FormatInt(key, 10))
		if err != nil {
			return err
		}
		if len(intos) == 0 {
			u.problem("galgame_contributor", key, UnfoldGone, nil)
			return nil
		}
		into := intos[0]
		if target, err = ledgerKey(into.RowKey, "id"); err != nil {
			return err
		}
		var absorbed struct {
			RevisionCount int `json:"revision_count"`
		}
		if err := json.Unmarshal(parts.Absorbed, &absorbed); err != nil {
			return err
		}
		if err := execute(ctx, u.tx, `UPDATE galgame_merge_fold_row SET before = jsonb_set(before, '{revision_count}',
			to_jsonb(GREATEST((before->>'revision_count')::int - $1, 0))) WHERE id = $2`, absorbed.RevisionCount, dropped.ID); err != nil {
			return err
		}
		if err := execute(ctx, u.tx, `UPDATE galgame_merge_fold_row SET before = jsonb_set(before, '{absorbed,revision_count}',
			to_jsonb(GREATEST((before->'absorbed'->>'revision_count')::int - $1, 0))) WHERE id = $2`, absorbed.RevisionCount, into.ID); err != nil {
			return err
		}
	}
	n, err := database.Exec(ctx, u.tx, unsumContributorSQL, string(parts.Survivor), string(parts.Absorbed), target)
	if err != nil {
		return err
	}
	if n == 0 {
		u.problem("galgame_contributor", key, UnfoldGone, nil)
	}
	return nil
}

// unsumAbsorbedBy reverses what a later fold added into one of its survivor's
// contributor rows from a row of this fold's, and drops that entry: the row
// itself is back on the old work.
func (u *unfolder) unsumAbsorbedBy(ctx context.Context, foldID, key int64) error {
	entrys, err := database.Rows[struct {
		ID     int64
		RowKey []byte
		Before []byte
	}](ctx, u.tx, `SELECT id, row_key, before FROM galgame_merge_fold_row WHERE fold_id = $1 AND action = 'summed'
		AND table_name = 'galgame_contributor' AND before->'absorbed'->>'id' = $2`, foldID, strconv.FormatInt(key, 10))
	if err != nil || len(entrys) == 0 {
		return err
	}
	entry := entrys[0]
	target, err := ledgerKey(entry.RowKey, "id")
	if err != nil {
		return err
	}
	var parts contributorParts
	if err := json.Unmarshal(entry.Before, &parts); err != nil {
		return err
	}
	if err := execute(ctx, u.tx, unsumContributorSQL, string(parts.Survivor), string(parts.Absorbed), target); err != nil {
		return err
	}
	return execute(ctx, u.tx, `DELETE FROM galgame_merge_fold_row WHERE id = $1`, entry.ID)
}

// unsumViews takes the old work's daily views back off wherever later folds
// summed them, and lowers those folds' snapshots by the same amount so their
// own undo moves only what was theirs.
func (u *unfolder) unsumViews(ctx context.Context, row foldRow) error {
	var bucket struct {
		Day   string `json:"day"`
		Count int    `json:"count"`
	}
	if err := json.Unmarshal(row.Before, &bucket); err != nil {
		return err
	}
	at, after := u.survivor, u.foldID
	for range 16 {
		e, err := u.later(ctx, "galgame_view_daily", row.RowKey, at, after)
		if err != nil {
			return err
		}
		if e == nil || e.Action != "summed" {
			break
		}
		if err := execute(ctx, u.tx, `UPDATE galgame_merge_fold_row SET before = jsonb_set(before, '{count}',
			to_jsonb(GREATEST((before->>'count')::int - $1, 0))) WHERE id = $2`, bucket.Count, e.ID); err != nil {
			return err
		}
		at, after = e.NewWork, e.FoldID
		u.touched[at] = true
	}
	if err := execute(ctx, u.tx, `UPDATE galgame_view_daily SET count = GREATEST(count - $1, 0) WHERE entity_id = $2 AND day = $3`,
		bucket.Count, at, bucket.Day); err != nil {
		return err
	}
	if err := execute(ctx, u.tx, `DELETE FROM galgame_view_daily WHERE entity_id = $1 AND day = $2 AND count = 0`, at, bucket.Day); err != nil {
		return err
	}
	return execute(ctx, u.tx, `
		INSERT INTO galgame_view_daily (entity_id, day, count) VALUES ($1, $2, $3)
		ON CONFLICT (entity_id, day) DO UPDATE SET count = galgame_view_daily.count + EXCLUDED.count`,
		u.old, bucket.Day, bucket.Count)
}
