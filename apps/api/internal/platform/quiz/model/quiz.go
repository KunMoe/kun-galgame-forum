package model

import (
	"time"

	"kun-galgame-api/internal/platform/quiz/repository/sqlcgen"
)

type (
	GalgameQuiz       = sqlcgen.GalgameQuiz
	GalgameQuizAnswer = sqlcgen.GalgameQuizAnswer
)

func QuizBumpCutoff(now time.Time, windowDays int) time.Time {
	return now.AddDate(0, 0, -windowDays)
}
