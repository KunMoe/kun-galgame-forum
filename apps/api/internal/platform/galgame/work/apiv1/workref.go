package apiv1

import (
	"context"

	"kun-galgame-api/internal/infrastructure/httpapi/repr"
	"kun-galgame-api/internal/platform/galgame/client"
	"kun-galgame-api/internal/platform/galgame/workrepr"
)

func WorkRefOf(ctx context.Context, it *client.CatalogWorkListItem, cdnBase string) repr.WorkRef {
	return workrepr.Ref(ctx, it, cdnBase)
}
