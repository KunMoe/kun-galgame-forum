package repository

import (
	"context"
	"time"

	"kun-galgame-api/internal/infrastructure/database"
	"kun-galgame-api/internal/platform/quiz/model"
)

type ListFilter struct {
	Type        string
	Category    string
	Spoiler     string
	Difficulty  int
	WorkID      int
	AuthorID    int
	IncludeNSFW bool
	AuthorIDs   []int
}

type SortSpec struct {
	Expr string
}

const worksRendered = `NOT EXISTS (
	SELECT 1 FROM galgame_quiz_galgame gg
	JOIN galgame g ON g.id = gg.work_id
	WHERE gg.quiz_id = q.id AND NOT g.catalog_rendered)`

func (f ListFilter) where() (w database.Where) {
	w.And(worksRendered)
	if f.Type != "" {
		w.And(`q.type = ?`, f.Type)
	}
	if f.Category != "" {
		w.And(`q.category = ?`, f.Category)
	}
	if f.Spoiler != "" {
		w.And(`q.spoiler_level = ?`, f.Spoiler)
	}
	if f.Difficulty > 0 {
		w.And(`q.difficulty = ?`, f.Difficulty)
	}
	if f.WorkID > 0 {
		w.And(`NOT q.hide_galgame AND EXISTS (SELECT 1 FROM galgame_quiz_galgame gg WHERE gg.quiz_id = q.id AND gg.work_id = ?)`, f.WorkID)
	}
	if f.AuthorID > 0 {
		w.And(`q.user_id = ?`, f.AuthorID)
	}
	if !f.IncludeNSFW {
		w.And(`NOT EXISTS (
			SELECT 1 FROM galgame_quiz_galgame gg
			JOIN galgame g ON g.id = gg.work_id
			WHERE gg.quiz_id = q.id AND g.content_limit IS DISTINCT FROM 'sfw')`)
	}
	byAuthors(&w, `q.user_id`, f.AuthorIDs)
	return w
}

// byAuthors keeps the rows of these users; nil means everyone.
func byAuthors(w *database.Where, column string, ids []int) {
	if ids != nil {
		w.And(column+` = ANY(?::int[])`, ids)
	}
}

func nobody(ids []int) bool { return ids != nil && len(ids) == 0 }

func (s *Store) quizzes(ctx context.Context, from string, w database.Where, tail string) ([]model.GalgameQuiz, error) {
	return database.Rows[model.GalgameQuiz](ctx, s.pool,
		`SELECT `+database.Columns[model.GalgameQuiz](`q`)+` FROM `+from+w.SQL()+tail, w.Args()...)
}

func (s *Store) authorsOf(ctx context.Context, from string, w database.Where) ([]int, error) {
	return database.Column[int](ctx, s.pool, `SELECT DISTINCT q.user_id FROM `+from+w.SQL(), w.Args()...)
}

func (s *Store) count(ctx context.Context, from string, w database.Where) (int, error) {
	return database.Value[int](ctx, s.pool, `SELECT COUNT(*) FROM `+from+w.SQL(), w.Args()...)
}

const (
	allQuizzes      = `galgame_quiz q`
	answeredQuizzes = `galgame_quiz q JOIN galgame_quiz_answer a ON a.quiz_id = q.id`
)

func (s *Store) DistinctAuthors(ctx context.Context, f ListFilter) ([]int, error) {
	f.AuthorIDs = nil
	return s.authorsOf(ctx, allQuizzes, f.where())
}

func (s *Store) Count(ctx context.Context, f ListFilter) (int, error) {
	if nobody(f.AuthorIDs) {
		return 0, nil
	}
	return s.count(ctx, allQuizzes, f.where())
}

func (s *Store) List(ctx context.Context, f ListFilter, sort SortSpec, offset, limit int) ([]model.GalgameQuiz, error) {
	if nobody(f.AuthorIDs) {
		return nil, nil
	}
	w := f.where()
	return s.quizzes(ctx, allQuizzes, w, w.Bind(` ORDER BY `+sort.Expr+` LIMIT ? OFFSET ?`, limit, offset))
}

func answeredBy(userID int, authorIDs []int) (w database.Where) {
	w.And(`a.user_id = ? AND a.role = 'answerer'`, userID)
	w.And(worksRendered)
	byAuthors(&w, `q.user_id`, authorIDs)
	return w
}

func (s *Store) DistinctAnsweredAuthors(ctx context.Context, answererID int) ([]int, error) {
	return s.authorsOf(ctx, answeredQuizzes, answeredBy(answererID, nil))
}

func (s *Store) CountAnswered(ctx context.Context, answererID int, authorIDs []int) (int, error) {
	if nobody(authorIDs) {
		return 0, nil
	}
	return s.count(ctx, answeredQuizzes, answeredBy(answererID, authorIDs))
}

func (s *Store) ListAnswered(ctx context.Context, answererID int, authorIDs []int, offset, limit int) ([]model.GalgameQuiz, error) {
	if nobody(authorIDs) {
		return nil, nil
	}
	w := answeredBy(answererID, authorIDs)
	return s.quizzes(ctx, answeredQuizzes, w, w.Bind(` ORDER BY a.created DESC, a.id DESC LIMIT ? OFFSET ?`, limit, offset))
}

func (s *Store) FindRendered(ctx context.Context, id int) (*model.GalgameQuiz, error) {
	rows, err := s.FindManyRendered(ctx, []int{id})
	if err != nil {
		return nil, err
	}
	if len(rows) == 0 {
		return nil, ErrNotFound
	}
	return &rows[0], nil
}

func (s *Store) FindManyRendered(ctx context.Context, ids []int) ([]model.GalgameQuiz, error) {
	if len(ids) == 0 {
		return nil, nil
	}
	var w database.Where
	w.And(`q.id = ANY(?::int[])`, ids)
	w.And(worksRendered)
	return s.quizzes(ctx, allQuizzes, w, ``)
}

type AnswerCursor struct {
	Created time.Time
	ID      int
}

func answersOf(quizID int, userIDs []int) (w database.Where) {
	w.And(`a.quiz_id = ? AND a.role = 'answerer'`, quizID)
	byAuthors(&w, `a.user_id`, userIDs)
	return w
}

func (s *Store) CountAnswers(ctx context.Context, quizID int, userIDs []int) (int, error) {
	if nobody(userIDs) {
		return 0, nil
	}
	return s.count(ctx, `galgame_quiz_answer a`, answersOf(quizID, userIDs))
}

func (s *Store) ListAnswers(ctx context.Context, quizID int, userIDs []int, after *AnswerCursor, limit int) ([]model.GalgameQuizAnswer, error) {
	if nobody(userIDs) {
		return nil, nil
	}
	w := answersOf(quizID, userIDs)
	if after != nil {
		w.And(`(a.created, a.id) < (?, ?)`, after.Created, after.ID)
	}
	tail := w.Bind(` ORDER BY a.created DESC, a.id DESC LIMIT ?`, limit)
	return database.Rows[model.GalgameQuizAnswer](ctx, s.pool,
		`SELECT `+database.Columns[model.GalgameQuizAnswer](`a`)+` FROM galgame_quiz_answer a`+w.SQL()+tail, w.Args()...)
}
