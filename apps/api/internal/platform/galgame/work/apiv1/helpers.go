package apiv1

import (
	"context"

	"kun-galgame-api/internal/infrastructure/httpapi"
	"kun-galgame-api/pkg/problem"

	"github.com/danielgtaylor/huma/v2"
)

func WithAccessToken(ctx huma.Context, next func(huma.Context)) {
	httpapi.WithAccessToken(ctx, next)
}

func RequireToken(ctx context.Context) (string, *problem.Problem) {
	return httpapi.RequireToken(ctx)
}
