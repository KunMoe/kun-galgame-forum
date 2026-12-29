package apiv1

import (
	"encoding/json"
	"math"
	"regexp"
	"strings"
	"unicode"

	"kun-galgame-api/internal/infrastructure/httpapi/collect"
	"kun-galgame-api/internal/infrastructure/httpapi/repr"
	"kun-galgame-api/internal/infrastructure/middleware"
	"kun-galgame-api/internal/platform/content"
	quizModel "kun-galgame-api/internal/platform/quiz/model"
	"kun-galgame-api/internal/platform/quiz/repository"
	"kun-galgame-api/pkg/perm"
	"kun-galgame-api/pkg/problem"
)

const (
	maxPrompt      = 200
	maxDescription = 20000
	maxExplanation = 2000
	maxChoices     = 20
	minChoices     = 2
	maxChoiceLen   = 200
	maxWorks       = 20
)

const (
	quizTypeSingle   = "single"
	quizTypeMultiple = "multiple"
	quizTypeJudge    = "judge"
)

var sortSpecs = map[string]repository.SortSpec{
	"bumped_at_desc":    {Expr: "q.status_update_time DESC, q.id DESC"},
	"bumped_at_asc":     {Expr: "q.status_update_time ASC, q.id ASC"},
	"created_desc":      {Expr: "q.created DESC, q.id DESC"},
	"created_asc":       {Expr: "q.created ASC, q.id ASC"},
	"view_desc":         {Expr: "q.view DESC, q.id DESC"},
	"view_asc":          {Expr: "q.view ASC, q.id ASC"},
	"view_1d_desc":      {Expr: "COALESCE((SELECT SUM(d.count) FROM galgame_quiz_view_daily d WHERE d.entity_id = q.id AND d.day = CURRENT_DATE), 0) DESC, q.id DESC"},
	"view_1d_asc":       {Expr: "COALESCE((SELECT SUM(d.count) FROM galgame_quiz_view_daily d WHERE d.entity_id = q.id AND d.day = CURRENT_DATE), 0) ASC, q.id ASC"},
	"view_7d_desc":      {Expr: "q.view_7d DESC, q.id DESC"},
	"view_7d_asc":       {Expr: "q.view_7d ASC, q.id ASC"},
	"view_30d_desc":     {Expr: "q.view_30d DESC, q.id DESC"},
	"view_30d_asc":      {Expr: "q.view_30d ASC, q.id ASC"},
	"difficulty_desc":   {Expr: "q.difficulty DESC, q.id DESC"},
	"difficulty_asc":    {Expr: "q.difficulty ASC, q.id ASC"},
	"answer_count_desc": {Expr: "q.answer_count DESC, q.id DESC"},
	"answer_count_asc":  {Expr: "q.answer_count ASC, q.id ASC"},
}

var promptSpoilerRe = regexp.MustCompile(`(?s)\|\|(.*?)\|\|`)

func selfAnswerForbidden() *problem.Problem {
	return problem.New(problem.CodeSelfAnswerForbidden, "Users cannot answer a quiz they authored.")
}

func alreadyExists() *problem.Problem {
	return problem.New(problem.CodeAlreadyExists, "The same subject already has a live record for this target.")
}

func quizAnswerRequired() *problem.Problem {
	return problem.New(problem.CodeQuizAnswerRequired, "The caller must already have answered this quiz; the author cannot answer their own quiz.")
}

func pageOf(page, limit int) collect.PageNumber {
	if page < 1 {
		page = 1
	}
	if limit < 1 {
		limit = defaultLimit
	}
	return collect.PageNumber{Page: page, Limit: limit}
}

func trimSpace(s string) string {
	return strings.TrimFunc(s, unicode.IsSpace)
}

func canEditQuiz(authorID int, user *middleware.UserInfo) bool {
	if user == nil {
		return false
	}
	return user.ID == authorID || user.Can(perm.QuizEditAny)
}

func canDeleteQuiz(authorID int, user *middleware.UserInfo) bool {
	if user == nil {
		return false
	}
	return user.ID == authorID || user.Can(perm.QuizDeleteAny)
}

func qualityAverage(sum, count int) *float64 {
	if count <= 0 {
		return nil
	}
	v := math.Round(float64(sum)/float64(count)*10) / 10
	return &v
}

func promptDocument(src string) content.ContentDocument {
	src = strings.ReplaceAll(src, "\r\n", "\n")
	var inlines content.Inlines
	pos := 0
	for _, span := range promptSpoilerRe.FindAllStringSubmatchIndex(src, -1) {
		inlines = append(inlines, promptText(src[pos:span[0]])...)
		inlines = append(inlines, content.NewInlineSpoiler(promptText(src[span[2]:span[3]])))
		pos = span[1]
	}
	inlines = append(inlines, promptText(src[pos:])...)
	if len(inlines) == 0 {
		return content.NewDocument(nil)
	}
	return content.NewDocument(content.Blocks{content.NewParagraph(inlines)})
}

func promptText(s string) content.Inlines {
	if s == "" {
		return nil
	}
	parts := strings.Split(s, "\n")
	var out content.Inlines
	for i, p := range parts {
		if i > 0 {
			out = append(out, content.NewBreak())
		}
		if p != "" {
			out = append(out, content.NewText(p))
		}
	}
	return out
}

func typedChoices(in []string) []QuizChoice {
	if in == nil {
		in = []string{}
	}
	out := make([]QuizChoice, len(in))
	for i, v := range in {
		out[i] = QuizChoice(v)
	}
	return out
}

func workIDStrings(ids []int) []repr.DecimalID {
	out := make([]repr.DecimalID, len(ids))
	for i, id := range ids {
		out[i] = repr.ID(id)
	}
	return out
}

func fromRow(r quizModel.GalgameQuiz) QuizSummary {
	return QuizSummary{
		Object: "quiz", ID: repr.ID(r.ID),
		Prompt: promptDocument(r.Question), QuizType: r.Type, QuizCategory: r.Category,
		Difficulty: r.Difficulty, SpoilerLevel: r.SpoilerLevel,
		ViewCount: r.View, AnswerCount: r.AnswerCount, CorrectCount: r.CorrectCount,
		FavoriteCount: r.FavoriteCount, QualityAverage: qualityAverage(r.QualitySum, r.QualityCount),
		QualityCount: r.QualityCount, CommentCount: r.CommentCount,
		CreatedAt: repr.Timestamp(r.CreatedAt), UpdatedAt: repr.Timestamp(r.UpdatedAt),
		BumpedAt: repr.Timestamp(r.StatusUpdateTime),
	}
}

func bytesEqual(a, b json.RawMessage) bool {
	if len(a) == 0 && len(b) == 0 {
		return true
	}
	var xa, xb any
	if json.Unmarshal(a, &xa) != nil || json.Unmarshal(b, &xb) != nil {
		return string(a) == string(b)
	}
	ga, _ := json.Marshal(xa)
	gb, _ := json.Marshal(xb)
	return string(ga) == string(gb)
}

func intPtr(n int) *int { return &n }

func toInts(xs []ChoiceIndex) []int {
	out := make([]int, len(xs))
	for i, x := range xs {
		out[i] = int(x)
	}
	return out
}

func toIndexes(xs []int) []ChoiceIndex {
	out := make([]ChoiceIndex, len(xs))
	for i, x := range xs {
		out[i] = ChoiceIndex(x)
	}
	return out
}
