package relocation

import (
	"context"
	"encoding/json"
	"errors"

	"kun-galgame-api/internal/infrastructure/database"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

const awayPredicate = `g.original_language IS NOT NULL
	AND lower(g.original_language) <> 'ja' AND lower(g.original_language) NOT LIKE 'zh%'`

// Whether a work is a doujin game is catalog's to say and has no local
// column, so those works come in by id, as `classify` wrote them out.
type Selection struct {
	Include []int
	Exclude []int
}

const selectionWhere = `(` + awayPredicate + ` OR r.work_id = ANY($1::int[])) AND r.work_id <> ALL($2::int[])`

func (sel Selection) args() []any {
	return []any{append([]int{}, sel.Include...), append([]int{}, sel.Exclude...)}
}

// update_time is written once, by the column DEFAULT at insert; an edit only
// moves edited. LetMoe orders by update_time, so the later of the two is sent.
const payloadExpr = `jsonb_build_object(
	'forum_id', r.id, 'work_id', r.work_id, 'user_id', r.user_id,
	'type', r.type, 'title', r.title, 'version_label', r.version_label,
	'note', r.note, 'size', r.size,
	'languages', r.languages, 'platforms', r.platforms, 'runtimes', r.runtimes,
	'code', r.code, 'password', r.password, 'status', r.status,
	'download', r.download, 'view', r.view,
	'created', r.created, 'update_time', GREATEST(r.update_time, r.edited), 'edited', r.edited,
	'links', COALESCE((SELECT jsonb_agg(jsonb_build_object('url', l.url, 'created', l.created) ORDER BY l.id)
		FROM galgame_resource_link l WHERE l.galgame_resource_id = r.id), '[]'::jsonb),
	'likes', COALESCE((SELECT jsonb_agg(jsonb_build_object('user_id', k.user_id, 'created', k.created) ORDER BY k.id)
		FROM galgame_resource_like k WHERE k.galgame_resource_id = r.id), '[]'::jsonb))`

// Counters and likes move on their own between the snapshot and the retire, so
// they are left out of the "did the uploader change it" comparison.
const stableKeys = ` - 'download' - 'view' - 'likes'`

var ErrChanged = errors.New("relocation: the resource changed or went away after it was exported")

type Store struct {
	pool *pgxpool.Pool
}

func NewStore(pool *pgxpool.Pool) *Store {
	return &Store{pool: pool}
}

type Census struct {
	Works     int64
	Resources int64
	Uploaders int64
	Snapshots int64
	Pushed    int64
	Retired   int64
}

func (s *Store) Census(ctx context.Context, sel Selection) (Census, error) {
	var c Census
	err := s.pool.QueryRow(ctx, `SELECT COUNT(DISTINCT r.work_id), COUNT(*), COUNT(DISTINCT r.user_id)
		FROM galgame_resource r JOIN galgame g ON g.id = r.work_id
		WHERE `+selectionWhere, sel.args()...).Scan(&c.Works, &c.Resources, &c.Uploaders)
	if err != nil {
		return c, err
	}
	err = s.pool.QueryRow(ctx, `SELECT COUNT(*), COUNT(pushed_at), COUNT(retired_at)
		FROM galgame_resource_relocation`).Scan(&c.Snapshots, &c.Pushed, &c.Retired)
	return c, err
}

func (s *Store) UnsyncedWorks(ctx context.Context) ([]int, error) {
	return database.Column[int](ctx, s.pool, `SELECT DISTINCT r.work_id FROM galgame_resource r JOIN galgame g ON g.id = r.work_id
		WHERE g.original_language IS NULL ORDER BY 1`)
}

type WorkLanguage struct {
	WorkID   int    `db:"work_id"`
	Language string `db:"original_language"`
}

func (s *Store) CandidateWorks(ctx context.Context, sel Selection) ([]WorkLanguage, error) {
	return database.Rows[WorkLanguage](ctx, s.pool, `SELECT DISTINCT r.work_id, COALESCE(g.original_language, '') AS original_language
		FROM galgame_resource r JOIN galgame g ON g.id = r.work_id
		WHERE `+selectionWhere+`
		ORDER BY r.work_id`, sel.args()...)
}

type WorkTally struct {
	WorkID     int    `db:"work_id"`
	Resources  int    `db:"resources"`
	Uploaders  int    `db:"uploaders"`
	LastUpload string `db:"last_upload"`
}

func (s *Store) WorksWithResources(ctx context.Context) ([]WorkTally, error) {
	return database.Rows[WorkTally](ctx, s.pool, `SELECT work_id, COUNT(*) AS resources, COUNT(DISTINCT user_id) AS uploaders,
			to_char(MAX(created), 'YYYY-MM-DD') AS last_upload
		FROM galgame_resource GROUP BY work_id ORDER BY work_id`)
}

// Snapshot records every candidate resource. A resource already pushed keeps
// the payload LetMoe was sent; one that is not is refreshed to its current state.
func (s *Store) Snapshot(ctx context.Context, sel Selection) (int64, error) {
	return database.Exec(ctx, s.pool, `INSERT INTO galgame_resource_relocation (resource_id, work_id, uploader_id, payload)
		SELECT r.id, r.work_id, r.user_id, `+payloadExpr+`
		FROM galgame_resource r JOIN galgame g ON g.id = r.work_id
		WHERE `+selectionWhere+`
		ON CONFLICT (resource_id) DO UPDATE
			SET payload = EXCLUDED.payload, work_id = EXCLUDED.work_id,
			    uploader_id = EXCLUDED.uploader_id, exported_at = now()
			WHERE galgame_resource_relocation.pushed_at IS NULL`, sel.args()...)
}

func (s *Store) UnpushedLikers(ctx context.Context) ([]int, error) {
	return database.Column[int](ctx, s.pool, `SELECT DISTINCT (k->>'user_id')::int
		FROM galgame_resource_relocation m, jsonb_array_elements(m.payload->'likes') k
		WHERE m.pushed_at IS NULL ORDER BY 1`)
}

// DropLikes takes these users' likes out of every snapshot not pushed yet.
// LetMoe turns a like into a favourite, and its clean-up of deleted accounts
// has already passed: a favourite imported for one would never be removed.
func (s *Store) DropLikes(ctx context.Context, userIDs []int) (int64, error) {
	if len(userIDs) == 0 {
		return 0, nil
	}
	return database.Exec(ctx, s.pool, `UPDATE galgame_resource_relocation m
		SET payload = jsonb_set(m.payload, '{likes}', COALESCE((
			SELECT jsonb_agg(t.k ORDER BY t.ord)
			FROM jsonb_array_elements(m.payload->'likes') WITH ORDINALITY AS t(k, ord)
			WHERE (t.k->>'user_id')::int <> ALL($1::int[])), '[]'::jsonb))
		WHERE m.pushed_at IS NULL AND EXISTS (
			SELECT 1 FROM jsonb_array_elements(m.payload->'likes') k
			WHERE (k->>'user_id')::int = ANY($2::int[]))`, userIDs, userIDs)
}

type Snapshot struct {
	ResourceID int             `db:"resource_id"`
	Payload    json.RawMessage `db:"payload"`
}

func (s *Store) Unpushed(ctx context.Context, limit int) ([]Snapshot, error) {
	return database.Rows[Snapshot](ctx, s.pool, `SELECT resource_id, payload FROM galgame_resource_relocation
		WHERE pushed_at IS NULL ORDER BY resource_id LIMIT $1`, limit)
}

func (s *Store) All(ctx context.Context) ([]Snapshot, error) {
	return database.Rows[Snapshot](ctx, s.pool, `SELECT resource_id, payload FROM galgame_resource_relocation ORDER BY resource_id`)
}

func (s *Store) SaveReceipt(ctx context.Context, resourceID int, destinationID int64, public bool) error {
	_, err := s.pool.Exec(ctx, `UPDATE galgame_resource_relocation
		SET destination_id = $1, destination_public = $2, pushed_at = COALESCE(pushed_at, now())
		WHERE resource_id = $3`, destinationID, public, resourceID)
	return err
}

func (s *Store) Receipts(ctx context.Context) ([]Receipt, error) {
	return database.Rows[Receipt](ctx, s.pool, `SELECT resource_id AS forum_id, destination_id AS resource_id, destination_public AS public
		FROM galgame_resource_relocation WHERE destination_id IS NOT NULL ORDER BY resource_id`)
}

func (s *Store) Retirable(ctx context.Context) ([]int, error) {
	return database.Column[int](ctx, s.pool, `SELECT m.resource_id FROM galgame_resource_relocation m
		JOIN galgame_resource r ON r.id = m.resource_id
		WHERE m.destination_id IS NOT NULL AND m.retired_at IS NULL
		ORDER BY m.resource_id`)
}

// Retire deletes the forum's row for a resource LetMoe has confirmed. It goes
// around resourceapiv1's delete on purpose: that path debits the publish reward
// as content_removed, which the uploader would read as "资源被移除".
func (s *Store) Retire(ctx context.Context, resourceID int) error {
	return database.InTx(ctx, s.pool, func(tx pgx.Tx) error {
		workID, err := database.Value[int](ctx, tx, `SELECT r.work_id FROM galgame_resource r
			JOIN galgame_resource_relocation m ON m.resource_id = r.id
			WHERE r.id = $1 AND m.destination_id IS NOT NULL AND m.retired_at IS NULL
			  AND (`+payloadExpr+`)`+stableKeys+` = m.payload`+stableKeys+`
			FOR UPDATE OF r`, resourceID)
		if database.NoRows(err) {
			return ErrChanged
		}
		if err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `DELETE FROM galgame_resource WHERE id = $1`, resourceID); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `UPDATE galgame SET resource_count = GREATEST(resource_count - 1, 0) WHERE id = $1`, workID); err != nil {
			return err
		}
		_, err = tx.Exec(ctx, `UPDATE galgame_resource_relocation SET retired_at = now() WHERE resource_id = $1`, resourceID)
		return err
	})
}

// Forget empties the snapshot of every retired resource. The row stays: it is
// what the old resource page redirects by.
func (s *Store) Forget(ctx context.Context, dryRun bool) (int64, error) {
	const kept = `retired_at IS NOT NULL AND payload <> '{}'::jsonb`
	if dryRun {
		return database.Value[int64](ctx, s.pool, `SELECT COUNT(*) FROM galgame_resource_relocation WHERE `+kept)
	}
	return database.Exec(ctx, s.pool, `UPDATE galgame_resource_relocation SET payload = '{}'::jsonb WHERE `+kept)
}
