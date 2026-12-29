package apiv1

import (
	"context"

	"kun-galgame-api/internal/infrastructure/httpapi"
	"kun-galgame-api/pkg/problem"
)

func RequireToken(ctx context.Context) (string, *problem.Problem) {
	return httpapi.RequireToken(ctx)
}
