package apiv1

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"

	"kun-galgame-api/internal/infrastructure/httpapi"
	"kun-galgame-api/internal/infrastructure/httpapi/repr"
	"kun-galgame-api/internal/platform/galgame/client"
	"kun-galgame-api/pkg/catalogclient"
	legacyErrors "kun-galgame-api/pkg/errors"
	"kun-galgame-api/pkg/problem"

	"github.com/danielgtaylor/huma/v2"
)

func WithAccessToken(ctx huma.Context, next func(huma.Context)) {
	httpapi.WithAccessToken(ctx, next)
}

func RequireToken(ctx context.Context) (string, *problem.Problem) {
	return httpapi.RequireToken(ctx)
}

func mergedWork(currentID int64) *problem.Problem {
	p := problem.New(problem.CodeEntityMerged, fmt.Sprintf("This work was merged into %d.", currentID))
	p.SetExtension("object", "work")
	p.SetExtension("current_id", strconv.FormatInt(currentID, 10))
	return p
}

func deletedWork(d *client.Deletion) *problem.Problem {
	p := problem.New(problem.CodeEntityDeleted, "This work was deleted.")
	p.SetExtension("object", "work")
	p.SetExtension("deleted_reason", cmp.Or(d.Reason, "other"))
	if !d.At.IsZero() {
		p.SetExtension("deleted_at", d.At.UTC().Format(time.RFC3339))
	}
	return p
}

func absentWork(a client.Absence) *problem.Problem {
	switch {
	case a.MovedTo != 0:
		return mergedWork(a.MovedTo)
	case a.Deleted != nil:
		return deletedWork(a.Deleted)
	}
	return httpapi.NotFound()
}

func selfLikeForbidden() *problem.Problem {
	return problem.New(problem.CodeSelfLikeForbidden, "Users cannot like what they wrote themselves.")
}

func invalidParameter(fields ...problem.FieldError) *problem.Problem {
	return problem.New(problem.CodeInvalidParameter, "A request parameter is invalid.", fields...)
}

func validationFailed(fields ...problem.FieldError) *problem.Problem {
	return problem.New(problem.CodeValidationFailed, "The request body is invalid.", fields...)
}

func parseWorkID(raw string) (int, bool) {
	return repr.ParseID(repr.DecimalID(raw))
}

func parseWorkIDs(parts []repr.DecimalID) ([]int, *problem.Problem) {
	out := make([]int, 0, len(parts))
	for i, part := range parts {
		id, ok := repr.ParseID(repr.DecimalID(strings.TrimSpace(string(part))))
		if !ok {
			return nil, invalidParameter(problem.AtParameter("work_ids", problem.ReasonInvalidFormat,
				"every id must be a positive decimal integer; item "+strconv.Itoa(i)+" is not", nil))
		}
		out = append(out, id)
	}
	return out, nil
}

func catalogUnavailable(appErr *legacyErrors.AppError) *problem.Problem {
	return problem.Unavailable(appErr)
}

func upstreamStatus(err error) string {
	var api *catalogclient.UserAPIError
	switch {
	case errors.As(err, &api):
		return strconv.Itoa(api.Status)
	case errors.Is(err, catalogclient.ErrUnauthorized):
		return "401"
	case errors.Is(err, catalogclient.ErrInsufficientScope):
		return "403"
	case errors.Is(err, catalogclient.ErrNotFound):
		return "404"
	case errors.Is(err, catalogclient.ErrUpstream):
		return "5xx"
	default:
		return "transport"
	}
}
