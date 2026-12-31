package apiv1

import (
	"context"

	"kun-galgame-api/internal/platform/topic/model"
	"kun-galgame-api/internal/platform/topic/topicrepr"
	"kun-galgame-api/pkg/problem"
)

// Summaries renders rows another face ranked itself, in the order given, with
// the rows of banned authors left out, exactly as the topic list renders them.
func (s *Service) Summaries(ctx context.Context, rows []model.TopicKeysetRow) ([]topicrepr.TopicSummary, *problem.Problem) {
	if s == nil || s.Topics == nil {
		return nil, problem.Internal(ErrUnconfigured)
	}
	rendered, prob := s.summaries(ctx, rows)
	if prob != nil {
		return nil, prob
	}
	out := make([]topicrepr.TopicSummary, 0, len(rendered))
	for _, item := range rendered {
		if item != nil {
			out = append(out, *item)
		}
	}
	return out, nil
}
