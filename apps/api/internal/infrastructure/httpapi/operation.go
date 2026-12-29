package httpapi

import (
	"context"
	"mime"
	"strconv"

	"kun-galgame-api/internal/infrastructure/middleware"
	"kun-galgame-api/pkg/problem"

	"github.com/danielgtaylor/huma/v2"
)

// ProblemResponses documents the refusals an operation answers, by status.
func ProblemResponses(byStatus map[int]string) map[string]*huma.Response {
	out := make(map[string]*huma.Response, len(byStatus))
	for status, desc := range byStatus {
		out[strconv.Itoa(status)] = &huma.Response{
			Description: desc,
			Content: map[string]*huma.MediaType{
				problem.ContentType: {Schema: &huma.Schema{Ref: ProblemRef}},
			},
		}
	}
	return out
}

func NotFound() *problem.Problem {
	return problem.New(problem.CodeNotFound, "Nothing visible exists at this URL.")
}

func PermissionRequired() *problem.Problem {
	return problem.New(problem.CodePermissionRequired, "The token lacks the permission this decision needs.")
}

func ContentRejected() *problem.Problem {
	return problem.New(problem.CodeContentRejected, "The trust-and-safety check refused the submitted text. Nothing was written.")
}

func ValidationFailed(fields ...problem.FieldError) *problem.Problem {
	return problem.New(problem.CodeValidationFailed, "The request is syntactically valid but semantically not.", fields...)
}

func TooLong(pointer string, max int) problem.FieldError {
	return problem.AtPointer(pointer, problem.ReasonTooLong, "longer than the field allows", &problem.FieldParams{MaxLength: &max})
}

func InvalidCursor() *problem.Problem {
	return problem.New(
		problem.CodeInvalidCursor,
		"The cursor cannot be parsed or is no longer valid.",
		problem.AtParameter("cursor", problem.ReasonInvalidFormat, "pass the next_cursor from a previous page of this collection", nil),
	)
}

func UnsupportedMedia() *problem.Problem {
	return problem.New(problem.CodeUnsupportedMediaType, "The request body media type is not supported.")
}

// RequireMultipart refuses any other body before huma tries to read it as one.
func RequireMultipart(ctx huma.Context, next func(huma.Context)) {
	if mt, _, err := mime.ParseMediaType(ctx.Header("Content-Type")); err != nil || mt != "multipart/form-data" {
		WriteProblem(ctx, UnsupportedMedia())
		return
	}
	next(ctx)
}

type idempotencyKeyKey struct{}

// AccessToken is the caller's own token, for a call made in their name.
func AccessToken(ctx context.Context) string { return middleware.GetAccessToken(ctx) }

// IdempotencyKey is the key the caller sent, for a call made in their name.
func IdempotencyKey(ctx context.Context) string {
	s, _ := ctx.Value(idempotencyKeyKey{}).(string)
	return s
}

func RequireToken(ctx context.Context) (string, *problem.Problem) {
	tok := AccessToken(ctx)
	if tok == "" {
		return "", problem.New(problem.CodeInvalidCredential, "The credential is invalid, expired, or revoked.")
	}
	return tok, nil
}
