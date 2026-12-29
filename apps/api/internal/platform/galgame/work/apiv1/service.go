package apiv1

import (
	"context"

	"kun-galgame-api/internal/platform/galgame/kernel"
	"kun-galgame-api/internal/platform/galgame/repository"
	"kun-galgame-api/internal/platform/storelink"
	"kun-galgame-api/pkg/catalogclient"
)

// Catalog is the cover vote half of the catalog's user plane.
type Catalog interface {
	WorkCoverVotes(ctx context.Context, workID int64) ([]catalogclient.CoverTally, error)
	MyCoverVotes(ctx context.Context, token string) ([]catalogclient.MyCoverVote, error)
	VoteCover(ctx context.Context, token string, workID, coverID int64) (*catalogclient.CoverVoteResult, error)
	UnvoteCover(ctx context.Context, token string, workID, coverID int64) (*catalogclient.CoverVoteResult, error)
}

type Service struct {
	kernel.Kernel
	catalog         Catalog
	lists           *repository.Lists
	collectedMonths func(context.Context, bool) ([]repository.CollectedMonth, error)
	storeLinks      *storelink.Resolver
}

func New(k kernel.Kernel, catalog Catalog, lists *repository.Lists, storeLinks *storelink.Resolver) *Service {
	s := &Service{Kernel: k, catalog: catalog, lists: lists, storeLinks: storeLinks}
	if lists != nil {
		s.collectedMonths = lists.ListCollectedCalendar
	}
	return s
}

func (s *Service) WithCollectedMonths(fn func(context.Context, bool) ([]repository.CollectedMonth, error)) *Service {
	s.collectedMonths = fn
	return s
}
