package apiv1

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"math"

	"kun-galgame-api/internal/infrastructure/httpapi"
	"kun-galgame-api/internal/infrastructure/httpapi/repr"
	"kun-galgame-api/internal/platform/annualrecap"
	"kun-galgame-api/internal/platform/galgame/client"
	"kun-galgame-api/internal/platform/galgame/workrepr"
	pkgErrors "kun-galgame-api/pkg/errors"
	"kun-galgame-api/pkg/problem"
	"kun-galgame-api/pkg/userclient"
)

var errUnconfigured = errors.New("annual recap v1 is not configured")

// firstCheckinRecord is the day the moemoepoint ledger began; no earlier
// check-in was ever stored.
const firstCheckinRecord = "2026-06-05"

type Works interface {
	CatalogRowsByWorkIDs(ctx context.Context, ids []int, include, contentLimit string) (map[int]client.CatalogWorkListItem, *pkgErrors.AppError)
}

type Service struct {
	store *annualrecap.Store
	users *userclient.Client
	works func() Works
	award annualrecap.AwardFunc
	cdn   string
}

func New(store *annualrecap.Store, users *userclient.Client, works func() Works, award annualrecap.AwardFunc, cdn string) *Service {
	return &Service{store: store, users: users, works: works, award: award, cdn: cdn}
}

type listOutput struct {
	Body repr.List[AnnualRecapEntry]
}

type recapOutput struct {
	Body AnnualRecap
}

type yearInput struct {
	Year int `path:"year" minimum:"1970" maximum:"9999" doc:"The calendar year."`
}

type sharedInput struct {
	UserID repr.DecimalID `path:"user_id" doc:"Whose published recap to read."`
}

type AnnualRecapPatch struct {
	IsPublic bool `json:"is_public" doc:"true lets anyone read the recap at getAnnualRecap; false withdraws it."`
}

type patchInput struct {
	Year int `path:"year" minimum:"1970" maximum:"9999" doc:"The calendar year."`
	Body AnnualRecapPatch
}

func (s *Service) ready() *problem.Problem {
	if s == nil || s.store == nil || s.users == nil {
		return problem.Internal(errUnconfigured)
	}
	return nil
}

func notFound() *problem.Problem {
	return problem.New(problem.CodeNotFound, "There is no such annual recap.")
}

func (s *Service) list(ctx context.Context, _ *struct{}) (*listOutput, error) {
	if prob := s.ready(); prob != nil {
		return nil, prob
	}
	rows, err := s.store.List(ctx, httpapi.User(ctx).ID)
	if err != nil {
		return nil, problem.Internal(err)
	}
	items := make([]AnnualRecapEntry, 0, len(rows))
	for _, r := range rows {
		items = append(items, AnnualRecapEntry{Object: "annual_recap_entry", Year: r.Year, IsPublic: r.IsPublic, IsViewed: r.ViewedAt != nil})
	}
	return &listOutput{Body: repr.NewList(items, nil)}, nil
}

func (s *Service) get(ctx context.Context, in *yearInput) (*recapOutput, error) {
	if prob := s.ready(); prob != nil {
		return nil, prob
	}
	return s.mine(ctx, in.Year)
}

func (s *Service) patch(ctx context.Context, in *patchInput) (*recapOutput, error) {
	if prob := s.ready(); prob != nil {
		return nil, prob
	}
	if err := s.store.SetPublic(ctx, httpapi.User(ctx).ID, in.Year, in.Body.IsPublic); err != nil {
		return nil, problem.Internal(err)
	}
	return s.mine(ctx, in.Year)
}

func (s *Service) mine(ctx context.Context, year int) (*recapOutput, error) {
	id := httpapi.User(ctx).ID
	row, err := s.store.Get(ctx, id, year)
	if err != nil {
		return nil, problem.Internal(err)
	}
	if row == nil {
		return nil, notFound()
	}
	return s.render(ctx, row, s.users.Hydrate(ctx, []int{id})[id], false)
}

func (s *Service) shared(ctx context.Context, in *sharedInput) (*recapOutput, error) {
	if prob := s.ready(); prob != nil {
		return nil, prob
	}
	id, ok := repr.ParseID(in.UserID)
	if !ok || id > math.MaxInt32 {
		return nil, notFound()
	}
	row, err := s.store.Public(ctx, id)
	if err != nil {
		return nil, problem.Internal(err)
	}
	if row == nil {
		return nil, notFound()
	}
	owner, known, err := s.users.User(ctx, row.UserID)
	if err != nil {
		return nil, problem.Unavailable(err)
	}
	if !known || !userclient.IsRenderable(owner) {
		return nil, notFound()
	}
	return s.render(ctx, row, owner, true)
}

func (s *Service) render(ctx context.Context, row *annualrecap.Recap, owner userclient.User, forPublic bool) (*recapOutput, error) {
	snap, err := row.Snapshot()
	if err != nil {
		return nil, problem.Internal(err)
	}
	out := AnnualRecap{
		Object:              "annual_recap",
		Year:                row.Year,
		Owner:               repr.NewUserRef(s.cdn, owner),
		JoinedAt:            repr.Timestamp(snap.RegisteredAt),
		Persona:             Persona(snap.Persona),
		IsPublic:            row.IsPublic,
		Sites:               AnnualRecapSites{HasVisitedMoyu: snap.HasVisitedMoyu, HasVisitedLetmoe: snap.HasVisitedLetmoe},
		MonthlyActionCounts: snap.Months[:],
		Discussion: AnnualRecapDiscussion{
			TopicCount:    snap.TopicCount,
			ReplyCount:    snap.ReplyCount,
			CommentCount:  snap.CommentCount,
			LatestNightAt: repr.TimestampPtr(snap.LatestNightAt),
		},
	}
	if !snap.IsPlayPrivate || !forPublic {
		out.Games = gamesOf(snap)
	}
	if snap.RatingCount > 0 {
		out.Ratings = &AnnualRecapRatings{
			RatingCount:        snap.RatingCount,
			AverageOverall:     snap.AverageOverall,
			SiteAverageOverall: snap.SiteAverageOverall,
			BestWork:           s.bestWork(ctx, snap.BestWorkID, forPublic),
			BestWorkOverall:    snap.BestWorkOverall,
		}
	}
	if snap.HottestTopicID != nil {
		topic, err := s.store.Topic(ctx, *snap.HottestTopicID, row.UserID, forPublic)
		if err != nil {
			return nil, problem.Internal(err)
		}
		if topic != nil {
			out.Discussion.HottestTopic = &AnnualRecapTopic{
				TopicID: repr.ID(topic.ID), Title: topic.Title, LikeCount: topic.LikeCount, ReplyCount: topic.ReplyCount,
			}
		}
	}
	if snap.ResourceCount+snap.EditCount+snap.QuizCount > 0 {
		out.Contribution = &AnnualRecapContribution{
			ResourceCount: snap.ResourceCount, DownloadCount: snap.DownloadCount,
			EditCount: snap.EditCount, QuizCount: snap.QuizCount,
		}
	}
	if snap.ReceivedLikeCount+snap.ReceivedUpvoteCount+snap.GivenReactionCount+snap.FavoritedTopicCount > 0 {
		out.Response = &AnnualRecapResponse{
			ReceivedLikeCount: snap.ReceivedLikeCount, ReceivedUpvoteCount: snap.ReceivedUpvoteCount,
			GivenReactionCount: snap.GivenReactionCount, FavoritedTopicCount: snap.FavoritedTopicCount,
		}
	}
	if snap.AnswerCount > 0 {
		out.QuizAnswers = &AnnualRecapQuiz{AnswerCount: snap.AnswerCount, CorrectCount: snap.CorrectCount}
	}
	if snap.CheckinCount > 0 {
		from := max(firstCheckinRecord, fmt.Sprintf("%d-01-01", row.Year))
		out.Checkin = &AnnualRecapCheckin{
			CheckinCount: snap.CheckinCount, LongestRunCount: snap.LongestCheckinStreak, CountedFromDate: repr.CalendarDate(from),
		}
	}
	out.Moyu, out.Letmoe = sisterOf(snap.Moyu), sisterOf(snap.Letmoe)
	if err := s.addShared(ctx, &out, row, snap); err != nil {
		return nil, problem.Internal(err)
	}
	if !forPublic {
		out.OwnerState = ownerStateOf(row)
	}
	return &recapOutput{Body: out}, nil
}

func (s *Service) addShared(ctx context.Context, out *AnnualRecap, row *annualrecap.Recap, snap annualrecap.Snapshot) error {
	rank, total, err := s.store.RankOf(ctx, row.Year, row.GalgameIndex)
	if err != nil {
		return err
	}
	out.GalgameIndex = AnnualRecapIndex{
		IndexScore: row.GalgameIndex, Ranking: rank, RecapCount: total, IsGamesExcluded: snap.IsPlayPrivate,
		DimensionScores: make([]AnnualRecapDimensionScore, 0, len(snap.Dimensions)),
	}
	for _, d := range snap.Dimensions {
		out.GalgameIndex.DimensionScores = append(out.GalgameIndex.DimensionScores,
			AnnualRecapDimensionScore{Dimension: Dimension(d.Dimension), DimensionScore: d.Score})
	}
	site, err := s.store.Site(ctx, row.Year)
	if err != nil {
		return err
	}
	out.SiteReport = siteReportOf(site)
	return nil
}

func sisterOf(s annualrecap.SisterSite) *AnnualRecapSisterSite {
	if s == (annualrecap.SisterSite{}) {
		return nil
	}
	out := AnnualRecapSisterSite(s)
	return &out
}

func ownerStateOf(row *annualrecap.Recap) *AnnualRecapOwnerState {
	return &AnnualRecapOwnerState{IsViewed: row.ViewedAt != nil, Draw: drawOf(row), RecapFeedback: row.Feedback}
}

func siteReportOf(site *annualrecap.Site) *AnnualSiteReport {
	if site == nil {
		return nil
	}
	out := &AnnualSiteReport{
		CountedAt: repr.Timestamp(site.CountedAt),
		Growth:    make([]AnnualSiteGrowth, 0, len(site.Growth)),
		OpenSource: AnnualSiteOpenSource{
			RepositoryCount: site.RepositoryCount, StarCount: site.StarCount, CommitCount: site.CommitCount,
			Repositories: make([]AnnualSiteRepository, 0, len(site.Repositories)),
		},
	}
	for _, metric := range annualrecap.Metrics {
		for _, g := range site.Growth {
			if g.Metric != metric {
				continue
			}
			row := AnnualSiteGrowth{Metric: Metric(metric), AllTimeCount: g.Total, MonthlyCounts: g.ThisYear[:]}
			for _, n := range g.ThisYear {
				row.NewCount += n
			}
			if g.LastYear != nil {
				last := 0
				for _, n := range g.LastYear {
					last += n
				}
				row.LastYearCount = &last
			}
			out.Growth = append(out.Growth, row)
		}
	}
	for _, r := range site.Repositories {
		out.OpenSource.Repositories = append(out.OpenSource.Repositories, AnnualSiteRepository{
			RepositoryOwner: r.Owner, RepositoryName: r.Name, StarCount: r.StarCount, CommitCount: r.CommitCount,
		})
	}
	return out
}

func gamesOf(snap annualrecap.Snapshot) *AnnualRecapGames {
	if snap.PlayedCount+snap.WishedCount+snap.CollectedCount+snap.LikedWorkCount == 0 {
		return nil
	}
	out := &AnnualRecapGames{
		IsPrivate:   snap.IsPlayPrivate,
		PlayedCount: snap.PlayedCount, FinishedCount: snap.FinishedCount, WishedCount: snap.WishedCount,
		CollectedCount: snap.CollectedCount, LikedWorkCount: snap.LikedWorkCount,
		FavoriteTags: make([]AnnualRecapTag, 0, len(snap.TopTags)),
	}
	for _, t := range snap.TopTags {
		out.FavoriteTags = append(out.FavoriteTags, AnnualRecapTag{TagName: t.Name, WorkCount: t.WorkCount})
	}
	if c := snap.TopCompany; c != nil {
		out.FavoriteMaker = &AnnualRecapCompany{CompanyID: repr.ID(c.CompanyID), CompanyName: c.Name, WorkCount: c.WorkCount}
	}
	return out
}

// bestWork is a decoration of the ratings page, so a catalog failure leaves it
// out instead of failing the recap.
func (s *Service) bestWork(ctx context.Context, id *int, forPublic bool) *repr.WorkRef {
	works := s.works()
	if id == nil || works == nil {
		return nil
	}
	rows, appErr := works.CatalogRowsByWorkIDs(ctx, []int{*id}, "names,covers", "all")
	if appErr != nil {
		slog.Warn("annual recap: best work not read", "work_id", *id, "err", appErr)
		return nil
	}
	row, ok := rows[*id]
	if !ok || !client.CatalogItemRenderable(&row) {
		return nil
	}
	ref := workrepr.Ref(ctx, &row, s.cdn)
	if forPublic && ref.IsNSFW {
		return nil
	}
	return &ref
}
