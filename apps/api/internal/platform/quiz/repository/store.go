package repository

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"time"

	"kun-galgame-api/internal/infrastructure/database"
	"kun-galgame-api/internal/platform/quiz/model"
	"kun-galgame-api/internal/platform/quiz/repository/sqlcgen"
	"kun-galgame-api/internal/platform/viewstats"

	"github.com/jackc/pgx/v5/pgxpool"
)

var (
	ErrNotFound      = errors.New("quiz: row not found")
	ErrAlreadyExists = errors.New("quiz: already exists")
)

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

func touched(n int64, err error) error {
	if err == nil && n == 0 {
		return ErrNotFound
	}
	return err
}

func (s *Store) Find(ctx context.Context, id int) (*model.GalgameQuiz, error) {
	row, err := s.q.GetQuiz(ctx, id)
	if database.NoRows(err) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	return &row, nil
}

func (s *Store) IncrementView(ctx context.Context, id int) error {
	return touched(s.q.BumpView(ctx, id))
}

func (s *Store) CountViewToday(ctx context.Context, id int) error {
	return viewstats.BumpDaily(ctx, s.pool, viewstats.QuizDaily, id)
}

func (s *Store) WorkIDs(ctx context.Context, quizID int) ([]int, error) {
	return s.q.ListWorkIDs(ctx, quizID)
}

type ViewerAnswer struct {
	QuizID    int
	Role      string
	IsCorrect *bool
	Submitted json.RawMessage
	Quality   *int
	CreatedAt time.Time
	ID        int
}

// FindAnswer is nil when the user never answered.
func (s *Store) FindAnswer(ctx context.Context, quizID, userID int) (*model.GalgameQuizAnswer, error) {
	a, err := s.q.GetAnswer(ctx, sqlcgen.GetAnswerParams{QuizID: quizID, UserID: userID})
	if database.NoRows(err) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &a, nil
}

func (s *Store) FindViewerAnswers(ctx context.Context, quizIDs []int, userID int) (map[int]ViewerAnswer, error) {
	out := map[int]ViewerAnswer{}
	if len(quizIDs) == 0 || userID == 0 {
		return out, nil
	}
	rows, err := s.q.ListViewerAnswers(ctx, sqlcgen.ListViewerAnswersParams{UserID: userID, QuizIds: quizIDs})
	if err != nil {
		return nil, err
	}
	for _, r := range rows {
		out[r.QuizID] = ViewerAnswer{
			QuizID: r.QuizID, Role: r.Role, IsCorrect: r.IsCorrect,
			Submitted: r.Submitted, Quality: r.QualityRating, CreatedAt: r.CreatedAt, ID: r.ID,
		}
	}
	return out, nil
}

func AnswerNotice(qtype string, choices []string, indexes []int, statementTrue *bool, correct bool) string {
	var picked string
	if qtype == "judge" {
		picked = "错误"
		if statementTrue != nil && *statementTrue {
			picked = "正确"
		}
	} else {
		labels := make([]string, 0, len(indexes))
		for _, i := range indexes {
			labels = append(labels, string(rune('A'+i))+". "+choices[i])
		}
		picked = strings.Join(labels, "、")
	}
	if correct {
		return "选择「" + picked + "」，回答正确"
	}
	return "选择「" + picked + "」，回答错误"
}

func (s *Store) HasFavorited(ctx context.Context, quizID, userID int) (bool, error) {
	if userID == 0 {
		return false, nil
	}
	return s.q.HasFavorited(ctx, sqlcgen.HasFavoritedParams{QuizID: quizID, UserID: userID})
}

func (s *Store) FavoritedSet(ctx context.Context, userID int, quizIDs []int) (map[int]bool, error) {
	out := map[int]bool{}
	if userID == 0 || len(quizIDs) == 0 {
		return out, nil
	}
	ids, err := s.q.ListFavorited(ctx, sqlcgen.ListFavoritedParams{UserID: userID, QuizIds: quizIDs})
	for _, id := range ids {
		out[id] = true
	}
	return out, err
}

func (s *Store) FavoriteCount(ctx context.Context, quizID int) (int, error) {
	return s.q.GetFavoriteCount(ctx, quizID)
}

func (s *Store) DistinctAnswererIDs(ctx context.Context, quizID int) ([]int, error) {
	return s.q.ListAnswererIDs(ctx, quizID)
}
