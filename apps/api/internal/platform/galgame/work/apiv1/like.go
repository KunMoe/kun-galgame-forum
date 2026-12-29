package apiv1

import (
	"context"
	"strconv"

	"kun-galgame-api/internal/infrastructure/httpapi"
	"kun-galgame-api/internal/infrastructure/httpapi/repr"
	"kun-galgame-api/internal/platform/galgame/kernel"
	"kun-galgame-api/internal/platform/moemoepoint"
	"kun-galgame-api/pkg/problem"

	"gorm.io/gorm"
)

type workLikeInput struct {
	WorkID string `path:"work_id" pattern:"^[1-9][0-9]{0,18}$" maxLength:"19" doc:"Work id."`
}

type workEngagementOutput struct {
	Body WorkEngagement
}

func (s *Service) putWorkLike(ctx context.Context, in *workLikeInput) (*workEngagementOutput, error) {
	if s == nil || s.Store == nil || !s.Store.Ready() {
		return nil, problem.Internal(kernel.ErrUnconfigured)
	}
	user, p := s.RequireActive(ctx)
	if p != nil {
		return nil, p
	}
	workID, ok := kernel.ParseWorkID(in.WorkID)
	if !ok {
		return nil, httpapi.NotFound()
	}
	row, p := s.CatalogWork(ctx, workID)
	if p != nil {
		return nil, p
	}
	ownerID, p := s.LocalCreator(workID)
	if p != nil {
		return nil, p
	}
	if ownerID != 0 && ownerID == user.ID {
		return nil, kernel.SelfLikeForbidden()
	}
	preview := kernel.WorkNamePreview(ctx, row)
	var jobs []kernel.PendingAward
	err := s.Store.InTx(func(tx *gorm.DB) error {
		jobs = jobs[:0]
		if err := s.Store.EnsureLocal(tx, workID); err != nil {
			return err
		}
		id, inserted, err := s.Store.InsertLike(tx, user.ID, workID)
		if err != nil || !inserted {
			return err
		}
		if err := s.Store.AdjustLikeCount(tx, workID, 1); err != nil {
			return err
		}
		if ownerID <= 0 {
			return nil
		}
		if err := s.Store.CreateLikedMessage(ctx, tx, user.ID, ownerID, preview, workID); err != nil {
			return err
		}
		jobs = append(jobs, kernel.PendingAward{
			UserID: ownerID, Delta: 1, Reason: moemoepoint.ReasonLiked,
			Ref: moemoepoint.Ref("galgame", workID),
			Key: moemoepoint.Key("liked", "galgame_like_"+strconv.FormatInt(id, 10)),
		})
		return nil
	})
	if err != nil {
		return nil, problem.Internal(err)
	}
	s.FlushAwards(jobs)
	return s.workEngagement(workID, user.ID)
}

func (s *Service) deleteWorkLike(ctx context.Context, in *workLikeInput) (*workEngagementOutput, error) {
	if s == nil || s.Store == nil || !s.Store.Ready() {
		return nil, problem.Internal(kernel.ErrUnconfigured)
	}
	user, p := s.RequireActive(ctx)
	if p != nil {
		return nil, p
	}
	workID, ok := kernel.ParseWorkID(in.WorkID)
	if !ok {
		return nil, httpapi.NotFound()
	}
	if _, p := s.CatalogWork(ctx, workID); p != nil {
		return nil, p
	}
	ownerID, p := s.LocalCreator(workID)
	if p != nil {
		return nil, p
	}
	var jobs []kernel.PendingAward
	err := s.Store.InTx(func(tx *gorm.DB) error {
		jobs = jobs[:0]
		id, deleted, err := s.Store.DeleteLike(tx, user.ID, workID)
		if err != nil || !deleted {
			return err
		}
		if err := s.Store.AdjustLikeCount(tx, workID, -1); err != nil {
			return err
		}
		if ownerID <= 0 {
			return nil
		}
		jobs = append(jobs, kernel.PendingAward{
			UserID: ownerID, Delta: -1, Reason: moemoepoint.ReasonLiked,
			Ref: moemoepoint.Ref("galgame", workID),
			Key: moemoepoint.Key("unliked", "galgame_like_"+strconv.FormatInt(id, 10)),
		})
		return nil
	})
	if err != nil {
		return nil, problem.Internal(err)
	}
	s.FlushAwards(jobs)
	return s.workEngagement(workID, user.ID)
}

func (s *Service) workEngagement(workID, userID int) (*workEngagementOutput, error) {
	n, err := s.Store.LikeCount(workID)
	if err != nil {
		return nil, problem.Internal(err)
	}
	liked, err := s.Store.HasLiked(userID, workID)
	if err != nil {
		return nil, problem.Internal(err)
	}
	return &workEngagementOutput{Body: WorkEngagement{
		Object: "work_engagement", WorkID: repr.ID(workID), LikeCount: max(n, 0),
		Viewer: &WorkEngagementViewer{HasLiked: liked},
	}}, nil
}
