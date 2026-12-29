package apiv1

import (
	"context"
	"errors"
	"strconv"

	"kun-galgame-api/internal/infrastructure/httpapi"
	"kun-galgame-api/internal/infrastructure/httpapi/repr"
	"kun-galgame-api/internal/infrastructure/middleware"
	"kun-galgame-api/internal/platform/topic/access"
	"kun-galgame-api/internal/platform/topic/model"
	"kun-galgame-api/internal/platform/topic/repository"
	"kun-galgame-api/pkg/problem"
	"kun-galgame-api/pkg/userclient"
)

func (s *Service) VisibleTopic(ctx context.Context, idStr string) (*model.Topic, *middleware.UserInfo, *problem.Problem) {
	if s == nil {
		return nil, nil, problem.Internal(ErrUnconfigured)
	}
	id, ok := repr.ParsePathID(idStr)
	if !ok {
		return nil, nil, httpapi.NotFound()
	}
	user := httpapi.User(ctx)
	topic, p := s.ReadableTopic(ctx, id, user)
	if p != nil {
		return nil, nil, p
	}
	return topic, user, nil
}

func (s *Service) ReadableTopic(ctx context.Context, id int, viewer *middleware.UserInfo) (*model.Topic, *problem.Problem) {
	topic, err := s.Topics.FindByID(ctx, id)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return nil, httpapi.NotFound()
		}
		return nil, problem.Internal(err)
	}
	var grants []model.TopicAccessGrant
	if access.NeedsGrants(topic) {
		grants, err = s.Topics.FindAccessGrants(ctx, topic.ID)
		if err != nil {
			return nil, problem.Internal(err)
		}
	}
	if !access.CanRead(topic, viewer, grants) {
		return nil, httpapi.NotFound()
	}
	if p := s.RejectUnrenderableAuthor(ctx, topic.UserID); p != nil {
		return nil, p
	}
	return topic, nil
}

func (s *Service) visibleReply(ctx context.Context, idStr string) (*model.Topic, *model.TopicReply, *middleware.UserInfo, *problem.Problem) {
	if s == nil {
		return nil, nil, nil, problem.Internal(ErrUnconfigured)
	}
	id, ok := repr.ParsePathID(idStr)
	if !ok {
		return nil, nil, nil, httpapi.NotFound()
	}
	row, err := s.replies.FindByID(ctx, id)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return nil, nil, nil, httpapi.NotFound()
		}
		return nil, nil, nil, problem.Internal(err)
	}
	if row.Status != 0 {
		return nil, nil, nil, httpapi.NotFound()
	}
	topic, user, p := s.VisibleTopic(ctx, strconv.Itoa(row.TopicID))
	if p != nil {
		return nil, nil, nil, p
	}
	if p := s.RejectUnrenderableAuthor(ctx, row.UserID); p != nil {
		return nil, nil, nil, p
	}
	return topic, row, user, nil
}

func (s *Service) visibleComment(ctx context.Context, idStr string) (*model.Topic, *model.TopicReply, *model.TopicComment, *middleware.UserInfo, *problem.Problem) {
	if s == nil || s.comments == nil {
		return nil, nil, nil, nil, problem.Internal(ErrUnconfigured)
	}
	id, ok := repr.ParsePathID(idStr)
	if !ok {
		return nil, nil, nil, nil, httpapi.NotFound()
	}
	comment, err := s.comments.FindCommentByID(ctx, id)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return nil, nil, nil, nil, httpapi.NotFound()
		}
		return nil, nil, nil, nil, problem.Internal(err)
	}
	if comment.Status != 0 {
		return nil, nil, nil, nil, httpapi.NotFound()
	}
	topic, reply, user, p := s.visibleReply(ctx, strconv.Itoa(comment.TopicReplyID))
	if p != nil {
		return nil, nil, nil, nil, p
	}
	if p := s.RejectUnrenderableAuthor(ctx, comment.UserID); p != nil {
		return nil, nil, nil, nil, p
	}
	return topic, reply, comment, user, nil
}

func (s *Service) RejectUnrenderableAuthor(ctx context.Context, userID int) *problem.Problem {
	users, p := s.LookupUsers(ctx, []int{userID})
	if p != nil {
		return p
	}
	if u, ok := users[userID]; ok && !userclient.IsRenderable(u) {
		return httpapi.NotFound()
	}
	return nil
}
