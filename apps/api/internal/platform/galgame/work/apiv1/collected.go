package apiv1

import (
	"context"

	"kun-galgame-api/internal/platform/galgame/kernel"
	"kun-galgame-api/pkg/problem"
)

func (s *Service) listWorkCollectedMonths(ctx context.Context, in *listWorkCollectedMonthsInput) (*collectedMonthsOutput, error) {
	if s == nil || s.collectedMonths == nil {
		return nil, problem.Internal(kernel.ErrUnconfigured)
	}
	// The strip takes the reader's SFW gate: a month that can only answer with
	// rows this reader may not see is a filter option that looks broken.
	rows, err := s.collectedMonths(ctx, !in.IncludeNSFW)
	if err != nil {
		return nil, problem.Internal(err)
	}
	items := make([]WorkCollectedMonth, len(rows))
	for i, r := range rows {
		items[i] = WorkCollectedMonth{Year: r.Year, Month: r.Month}
	}
	return &collectedMonthsOutput{Body: WorkCollectedMonths{Object: "work_collected_months", Items: items}}, nil
}

type collectedMonthsOutput struct {
	Body WorkCollectedMonths
}
