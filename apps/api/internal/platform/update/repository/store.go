package repository

import (
	"context"
	"errors"
	"time"

	"kun-galgame-api/internal/infrastructure/database"
	updateModel "kun-galgame-api/internal/platform/update/model"
	"kun-galgame-api/internal/platform/update/repository/sqlcgen"

	"github.com/jackc/pgx/v5/pgxpool"
)

var ErrNotFound = errors.New("update: row not found")

type Store struct {
	pool *pgxpool.Pool
	q    *sqlcgen.Queries
}

func NewStore(pool *pgxpool.Pool) *Store {
	return &Store{pool: pool, q: sqlcgen.New(pool)}
}

func (s *Store) Ready() bool {
	return s != nil && s.pool != nil
}

func one[T any](row T, err error) (*T, error) {
	if database.NoRows(err) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	return &row, nil
}

func touched(n int64, err error) error {
	if err == nil && n == 0 {
		return ErrNotFound
	}
	return err
}

type Pos struct {
	Created time.Time
	ID      int
}

func newestFirst[T any](ctx context.Context, db database.Conn, table string, w database.Where, pos *Pos, limit int) ([]T, error) {
	if pos != nil {
		w.And(`(t.created, t.id) < (?, ?)`, pos.Created, pos.ID)
	}
	page := w.Bind(` ORDER BY t.created DESC, t.id DESC LIMIT ?`, limit)
	return database.Rows[T](ctx, db, `SELECT `+database.Columns[T](`t`)+` FROM `+table+` t`+w.SQL()+page, w.Args()...)
}

func (s *Store) ListUpdateLogs(ctx context.Context, pos *Pos, limit int) ([]updateModel.UpdateLog, error) {
	return newestFirst[updateModel.UpdateLog](ctx, s.pool, `update_log`, database.Where{}, pos, limit)
}

func (s *Store) FindUpdateLog(ctx context.Context, id int) (*updateModel.UpdateLog, error) {
	return one(s.q.GetUpdateLog(ctx, id))
}

// CreateUpdateLog fills row with what was stored.
func (s *Store) CreateUpdateLog(ctx context.Context, row *updateModel.UpdateLog) (err error) {
	*row, err = s.q.CreateUpdateLog(ctx, sqlcgen.CreateUpdateLogParams{
		Type: row.Type, Version: row.Version, Content: row.Content, UserID: row.UserID,
	})
	return err
}

func (s *Store) PatchUpdateLog(ctx context.Context, id int, fields map[string]any) error {
	fields["updated"] = database.Now
	return touched(database.UpdateColumns(ctx, s.pool, `update_log`, id, fields))
}

func (s *Store) DeleteUpdateLog(ctx context.Context, id int) error {
	return touched(s.q.DeleteUpdateLog(ctx, id))
}

func todosIn(status *int) (w database.Where) {
	if status != nil {
		w.And(`t.status = ?`, *status)
	}
	return w
}

func (s *Store) ListTodos(ctx context.Context, status *int, pos *Pos, limit int) ([]updateModel.Todo, error) {
	return newestFirst[updateModel.Todo](ctx, s.pool, `todo`, todosIn(status), pos, limit)
}

func (s *Store) CountTodos(ctx context.Context, status *int) (int, error) {
	w := todosIn(status)
	return database.Value[int](ctx, s.pool, `SELECT COUNT(*) FROM todo t`+w.SQL(), w.Args()...)
}

func (s *Store) FindTodo(ctx context.Context, id int) (*updateModel.Todo, error) {
	return one(s.q.GetTodo(ctx, id))
}

// CreateTodo fills row with what was stored.
func (s *Store) CreateTodo(ctx context.Context, row *updateModel.Todo) (err error) {
	*row, err = s.q.CreateTodo(ctx, sqlcgen.CreateTodoParams{
		Type: row.Type, Status: row.Status, Content: row.Content, CompletedTime: row.CompletedTime,
		ClaimedUserID: row.ClaimedUserID, UserID: row.UserID,
	})
	return err
}

// PatchTodo edits content only while the row is still in one of the states the
// caller checked, so an edit cannot land on a todo that was completed or
// discarded after it was read.
func (s *Store) PatchTodo(ctx context.Context, id int, editable []int, fields map[string]any) (moved bool, err error) {
	return s.moveTodo(ctx, id, editable, fields)
}

// TransitionTodo is a guarded UPDATE, not a read-then-write: two users hitting
// 认领 at the same moment both read status 0, both were told they had claimed
// it, and the second write silently replaced the first claimer. moved=false
// means the row left `from` in between.
func (s *Store) TransitionTodo(ctx context.Context, id, from, to int, fields map[string]any) (moved bool, err error) {
	fields["status"] = to
	return s.moveTodo(ctx, id, []int{from}, fields)
}

func (s *Store) moveTodo(ctx context.Context, id int, from []int, fields map[string]any) (bool, error) {
	fields["updated"] = database.Now
	var w database.Where
	w.And(`id = ? AND status = ANY(?::int[])`, id, from)
	n, err := database.Update(ctx, s.pool, `todo`, fields, w)
	return n > 0, err
}

func (s *Store) DeleteTodo(ctx context.Context, id int) error {
	return touched(s.q.DeleteTodo(ctx, id))
}
