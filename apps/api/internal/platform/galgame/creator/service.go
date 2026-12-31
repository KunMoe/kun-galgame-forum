package creator

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"

	ratingRepo "kun-galgame-api/internal/platform/galgame/rating/repository"
	"kun-galgame-api/pkg/role"
	"kun-galgame-api/pkg/userclient"
)

var (
	ErrIneligible         = errors.New("creator ineligible")
	ErrAccountUnavailable = errors.New("account service unavailable")
)

func accountErr(err error) error { return fmt.Errorf("%w: %w", ErrAccountUnavailable, err) }

const (
	creatorMinMergedPRs   = 5
	creatorMinGalgames    = 10
	creatorMinReviews     = 5
	creatorReviewMinLen   = 100
	creatorMinMoemoepoint = 2000
	creatorSource         = "forum"
)

type Eligibility struct {
	Eligible          bool  `json:"eligible"`
	MergedPRs         int64 `json:"merged_prs"`
	GalgamesPublished int64 `json:"galgames_published"`
	Reviews100        int64 `json:"reviews_100"`
	Moemoepoint       int64 `json:"moemoepoint"`
	NeedMergedPRs     int   `json:"need_merged_prs"`
	NeedGalgames      int   `json:"need_galgames"`
	NeedReviews       int   `json:"need_reviews"`
	NeedMoemoepoint   int   `json:"need_moemoepoint"`
}

type Service struct {
	ratingRepo *ratingRepo.Store
	stats      *StatsReader
	userClient *userclient.Client
}

func New(ratingRepo *ratingRepo.Store, stats *StatsReader, userClient *userclient.Client) *Service {
	return &Service{ratingRepo: ratingRepo, stats: stats, userClient: userClient}
}

func (s *Service) eligibility(ctx context.Context, userID int) (*Eligibility, error) {
	stats := s.stats.Stats(ctx, int64(userID))
	reviews, rErr := s.ratingRepo.CountReviewsWithMinLength(ctx, userID, creatorReviewMinLen)
	if rErr != nil {
		return nil, rErr
	}
	moe, err := s.userClient.GetMoemoepoint(ctx, userID)
	if err != nil {
		return nil, accountErr(err)
	}
	e := &Eligibility{
		MergedPRs:         stats.MergedEdits,
		GalgamesPublished: stats.Published,
		Reviews100:        reviews,
		Moemoepoint:       int64(moe),
		NeedMergedPRs:     creatorMinMergedPRs,
		NeedGalgames:      creatorMinGalgames,
		NeedReviews:       creatorMinReviews,
		NeedMoemoepoint:   creatorMinMoemoepoint,
	}
	e.Eligible = e.MergedPRs >= creatorMinMergedPRs ||
		e.GalgamesPublished >= creatorMinGalgames ||
		e.Reviews100 >= creatorMinReviews ||
		e.Moemoepoint >= creatorMinMoemoepoint
	return e, nil
}

func (s *Service) Status(ctx context.Context, userID int, token string) (*Eligibility, *userclient.CreatorApplication, bool, error) {
	e, err := s.eligibility(ctx, userID)
	if err != nil {
		return nil, nil, false, err
	}
	app, err := s.userClient.GetMyCreatorApplication(ctx, token)
	if err != nil {
		return nil, nil, false, accountErr(err)
	}
	u, ok, uErr := s.userClient.User(ctx, userID)
	if uErr != nil {
		return nil, nil, false, accountErr(uErr)
	}
	isCreator := ok && role.IsCreator(u.Roles)
	return e, app, isCreator, nil
}

func (s *Service) Apply(ctx context.Context, userID int, token, message string) (*userclient.CreatorApplication, error) {
	e, err := s.eligibility(ctx, userID)
	if err != nil {
		return nil, err
	}
	if !e.Eligible {
		return nil, ErrIneligible
	}
	evidence, _ := json.Marshal(map[string]any{
		"merged_prs":         e.MergedPRs,
		"galgames_published": e.GalgamesPublished,
		"reviews_100":        e.Reviews100,
		"moemoepoint":        e.Moemoepoint,
	})
	app, err := s.userClient.CreateCreatorApplication(ctx, token, creatorSource, evidence, message)
	if err != nil {
		return nil, accountErr(err)
	}
	return app, nil
}
