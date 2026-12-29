package repository

import (
	"context"
	"strconv"
	"time"

	"kun-galgame-api/internal/infrastructure/database"
	msgModel "kun-galgame-api/internal/platform/message/model"
	msgRepo "kun-galgame-api/internal/platform/message/repository"
	"kun-galgame-api/internal/platform/quiz/model"
	"kun-galgame-api/internal/platform/quiz/repository/sqlcgen"

	"github.com/jackc/pgx/v5"
)

// Tx is what a quiz write may do inside one transaction.
type Tx struct {
	conn pgx.Tx
	q    *sqlcgen.Queries
}

func (s *Store) InTx(ctx context.Context, fn func(tx *Tx) error) error {
	return database.InTx(ctx, s.pool, func(tx pgx.Tx) error { return fn(&Tx{conn: tx, q: s.q.WithTx(tx)}) })
}

// Create fills quiz with what was stored.
func (tx *Tx) Create(ctx context.Context, quiz *model.GalgameQuiz) (err error) {
	*quiz, err = tx.q.CreateQuiz(ctx, sqlcgen.CreateQuizParams{
		UserID: quiz.UserID, Category: quiz.Category, SpoilerLevel: quiz.SpoilerLevel, Type: quiz.Type,
		Difficulty: quiz.Difficulty, Question: quiz.Question, Description: quiz.Description,
		Content: quiz.Content, Explanation: quiz.Explanation, HideGalgame: quiz.HideGalgame,
	})
	return err
}

func (tx *Tx) CreateAuthorRow(ctx context.Context, quizID, userID int) error {
	_, err := tx.q.CreateAnswer(ctx, sqlcgen.CreateAnswerParams{QuizID: quizID, UserID: userID, Role: "author"})
	return err
}

func (tx *Tx) Patch(ctx context.Context, id int, fields map[string]any) error {
	if len(fields) == 0 {
		return nil
	}
	return touched(database.UpdateColumns(ctx, tx.conn, `galgame_quiz`, id, fields))
}

func (tx *Tx) Delete(ctx context.Context, id int) error {
	return touched(tx.q.DeleteQuiz(ctx, id))
}

func (tx *Tx) SetWorks(ctx context.Context, quizID int, workIDs []int) error {
	if err := tx.q.DeleteWorks(ctx, quizID); err != nil || len(workIDs) == 0 {
		return err
	}
	return tx.q.AddWorks(ctx, sqlcgen.AddWorksParams{QuizID: quizID, WorkIds: workIDs})
}

// InsertAnswer fills a with what was stored; a second answer is ErrAlreadyExists.
func (tx *Tx) InsertAnswer(ctx context.Context, a *model.GalgameQuizAnswer) error {
	stored, err := tx.q.CreateAnswer(ctx, sqlcgen.CreateAnswerParams{
		QuizID: a.QuizID, UserID: a.UserID, Role: a.Role, Submitted: a.Submitted, IsCorrect: a.IsCorrect,
	})
	if database.IsUniqueViolation(err) {
		return ErrAlreadyExists
	}
	if err != nil {
		return err
	}
	*a = stored
	return nil
}

func (tx *Tx) BumpAnswerStats(ctx context.Context, quizID int, correct bool, cutoff time.Time) error {
	return tx.q.BumpAnswerStats(ctx, sqlcgen.BumpAnswerStatsParams{IsCorrect: correct, Cutoff: cutoff, ID: quizID})
}

func (tx *Tx) NotifyAnswered(ctx context.Context, senderID, receiverID int, answer *model.GalgameQuizAnswer, content string) error {
	return msgRepo.InsertOnce(ctx, tx.conn, &msgModel.Message{
		SenderID: senderID, ReceiverID: receiverID,
		Type: "quiz-answered", Content: content, Link: "/galgame-quiz/" + strconv.Itoa(answer.QuizID),
		Ref: msgModel.QuizAnswerRef(answer.ID, answer.QuizID),
	})
}

type RegradeRow = sqlcgen.ListForRegradeRow

func (tx *Tx) AnswerersForRegrade(ctx context.Context, quizID int) ([]RegradeRow, error) {
	return tx.q.ListForRegrade(ctx, quizID)
}

func (tx *Tx) SetAnswerCorrect(ctx context.Context, answerID int, correct bool) error {
	return tx.q.SetAnswerCorrect(ctx, sqlcgen.SetAnswerCorrectParams{IsCorrect: &correct, ID: answerID})
}

func (tx *Tx) RecountCorrect(ctx context.Context, quizID int) error {
	return tx.q.RecountCorrect(ctx, quizID)
}

func (tx *Tx) LockAnswerQuality(ctx context.Context, answerID int) (*int, error) {
	return tx.q.LockAnswerQuality(ctx, answerID)
}

func (tx *Tx) SetAnswerQuality(ctx context.Context, answerID, rating int) error {
	return tx.q.SetAnswerQuality(ctx, sqlcgen.SetAnswerQualityParams{Rating: &rating, ID: answerID})
}

// AdjustQuality answers the quiz's new sum and count.
func (tx *Tx) AdjustQuality(ctx context.Context, quizID, sumDelta, countDelta int) (sum, count int, err error) {
	row, err := tx.q.AdjustQuality(ctx, sqlcgen.AdjustQualityParams{SumDelta: sumDelta, CountDelta: countDelta, ID: quizID})
	return row.QualitySum, row.QualityCount, err
}

func first(ids []int64, err error) (int64, bool, error) {
	if err != nil || len(ids) == 0 {
		return 0, false, err
	}
	return ids[0], true, nil
}

func (tx *Tx) InsertFavorite(ctx context.Context, quizID, userID int) (int64, bool, error) {
	return first(tx.q.AddFavorite(ctx, sqlcgen.AddFavoriteParams{QuizID: quizID, UserID: userID}))
}

func (tx *Tx) DeleteFavorite(ctx context.Context, quizID, userID int) (int64, bool, error) {
	return first(tx.q.RemoveFavorite(ctx, sqlcgen.RemoveFavoriteParams{QuizID: quizID, UserID: userID}))
}

func (tx *Tx) AdjustFavoriteCount(ctx context.Context, quizID, delta int) error {
	return tx.q.AdjustFavorites(ctx, sqlcgen.AdjustFavoritesParams{Delta: delta, ID: quizID})
}
