package apiv1

import (
	"context"
	"encoding/json"
	"errors"
	"slices"

	"kun-galgame-api/internal/infrastructure/database"
	"kun-galgame-api/internal/infrastructure/httpapi"
	"kun-galgame-api/internal/infrastructure/httpapi/repr"
	"kun-galgame-api/internal/infrastructure/middleware"
	"kun-galgame-api/internal/platform/galgame/client"
	"kun-galgame-api/internal/platform/galgame/model"
	"kun-galgame-api/internal/platform/galgame/playstate"
	ratingRepo "kun-galgame-api/internal/platform/galgame/rating/repository"
	"kun-galgame-api/internal/platform/galgame/workrepr"
	"kun-galgame-api/internal/platform/trust/gate"
	"kun-galgame-api/pkg/catalogclient"
	"kun-galgame-api/pkg/perm"
	"kun-galgame-api/pkg/problem"
	"kun-galgame-api/pkg/userclient"
)

var errUnconfigured = errors.New("galgame rating faces are not configured")

type Users interface {
	Users(ctx context.Context, ids []int) (map[int]userclient.User, error)
}

type AwardFunc func(userID, delta int, reason, ref, idempotencyKey string)

// NotifyFunc writes the "liked" message to the rating's author.
type NotifyFunc func(ctx context.Context, conn database.Conn, senderID, receiverID int, preview string, workID, ratingID int) error

type SyncFunc func(ctx context.Context, workID int, accessToken, playStatus string)

type Catalog interface {
	MyRating(ctx context.Context, token string, workID int64) (*catalogclient.Rating, error)
	PutMyRating(ctx context.Context, token string, workID int64, in catalogclient.RatingInput) (*catalogclient.Rating, error)
	DeleteMyRating(ctx context.Context, token string, workID int64) error
	ModerationDeleteRating(ctx context.Context, token string, ratingID int64) error
	WorkRecord(ctx context.Context, token string, workID int64) (*catalogclient.WorkRecord, error)
	PutWorkRecord(ctx context.Context, token string, workID int64, in catalogclient.WorkRecordInput) (*catalogclient.WorkRecord, error)
}

type Deps struct {
	Store         *ratingRepo.Store
	Rows          workrepr.Rows
	Works         *workrepr.Hydrator
	Users         Users
	Check         *gate.CheckService
	Scan          *gate.ScanService
	Award         AwardFunc
	Notify        NotifyFunc
	Sync          SyncFunc
	Catalog       Catalog
	Mirror        func(*catalogclient.Rating) model.GalgameRating
	RecordWritten func(ctx context.Context, userID int)
	CDN           string
}

type Service struct {
	Deps
}

func New(d Deps) *Service {
	return &Service{Deps: d}
}

func (s *Service) ready() bool {
	return s != nil && s.Store != nil && s.Rows != nil && s.Works != nil && s.Users != nil
}

func (s *Service) writable() bool {
	return s.ready() && s.Catalog != nil && s.Mirror != nil
}

func notFound() *problem.Problem {
	return problem.New(problem.CodeNotFound, "Nothing visible exists at this URL.")
}

func (s *Service) requireActive(ctx context.Context, viewer *middleware.UserInfo) *problem.Problem {
	users, err := s.Users.Users(ctx, []int{viewer.ID})
	if err != nil {
		return problem.Unavailable(err)
	}
	if u, ok := users[viewer.ID]; ok && !userclient.IsRenderable(u) {
		return problem.New(problem.CodeAccountBanned, "The signed-in user's account is banned.")
	}
	return nil
}

// visibleWorks returns the catalog rows of the works catalog still shows; a work
// whose claim was hidden is absent, and its ratings with it.
func (s *Service) visibleWorks(ctx context.Context, ids []int) (map[int]client.CatalogWorkListItem, *problem.Problem) {
	rows, appErr := s.Rows.CatalogRowsByWorkIDs(ctx, ids, workrepr.RowInclude+",tags", "all")
	if appErr != nil {
		return nil, problem.Unavailable(appErr)
	}
	return rows, nil
}

func scorePtr(v int) *int {
	if v < 1 || v > 10 {
		return nil
	}
	return &v
}

func scoresOf(r ratingRepo.Record) AspectScores {
	return AspectScores{
		Art: scorePtr(r.Art), Story: scorePtr(r.Story), Music: scorePtr(r.Music),
		Character: scorePtr(r.Character), Route: scorePtr(r.Route), System: scorePtr(r.System),
		Voice: scorePtr(r.Voice), ReplayValue: scorePtr(r.ReplayValue),
	}
}

func gameTypesOf(raw json.RawMessage) []GameType {
	var keys []string
	_ = json.Unmarshal(raw, &keys)
	out := make([]GameType, 0, len(keys))
	for _, k := range keys {
		if slices.Contains(workrepr.GameTypes, k) {
			out = append(out, GameType(k))
		}
	}
	return out
}

// catalogModerators are the roles NextMoe lets delete any rating
// (catalog.rating.moderate, infra #398). The forum's rating.delete_any reaches
// no further than they do: NextMoe answers anyone else 403.
var catalogModerators = []string{"moderator", "admin", "ren"}

func moderatesRatings(viewer *middleware.UserInfo) bool {
	return viewer.Can(perm.RatingDeleteAny) && slices.ContainsFunc(viewer.Roles, func(role string) bool {
		return slices.Contains(catalogModerators, role)
	})
}

func canDelete(viewer *middleware.UserInfo, r ratingRepo.Record) bool {
	return viewer.ID == r.UserID || moderatesRatings(viewer)
}

func authorStateOf(r ratingRepo.Record) *AuthorPlayStatus {
	if r.AuthorState == nil {
		return nil
	}
	flat := playstate.FromCatalog(*r.AuthorState, r.AuthorCompletion)
	if flat == "" {
		return nil
	}
	v := AuthorPlayStatus(flat)
	return &v
}

// authorRef hides a banned author's rating and keeps a missing account's as a
// deleted-user reference.
func (s *Service) authorRef(users map[int]userclient.User, id int) (repr.UserRef, bool) {
	u, ok := users[id]
	if !ok {
		return repr.DeletedUserRef(id), true
	}
	if !userclient.IsRenderable(u) {
		return repr.UserRef{}, false
	}
	return repr.NewUserRef(s.CDN, u), true
}

func (s *Service) summary(ctx context.Context, r ratingRepo.Record, work *client.CatalogWorkListItem, author repr.UserRef, includeNSFW bool) RatingSummary {
	out := RatingSummary{
		Object:                 "rating",
		ID:                     repr.ID(r.ID),
		Author:                 author,
		Recommend:              Recommend(r.Recommend),
		Overall:                r.Overall,
		GameTypes:              gameTypesOf(r.GalgameType),
		PlayStatus:             authorStateOf(r),
		SpoilerLevel:           SpoilerLevel(r.SpoilerLevel),
		ShortSummary:           r.ShortSummary,
		ShortSummaryHTML:       r.ShortSummaryHTML,
		ShortSummaryText:       r.ShortSummaryText,
		HasShortSummarySpoiler: r.ShortSummaryHasSpoiler,
		AspectScores:           scoresOf(r),
		ViewCount:              max(r.View, 0),
		LikeCount:              max(r.LikeCount, 0),
		CommentCount:           max(r.CommentCount, 0),
		CreatedAt:              repr.Timestamp(r.CreatedAt),
		UpdatedAt:              repr.Timestamp(r.UpdatedAt),
		TopTags:                []workrepr.TagRef{},
	}
	if work != nil {
		ref := workrepr.Ref(ctx, work, s.CDN)
		out.Work = &ref
		out.ReleaseDate, out.ReleaseDatePrecision = workrepr.Release(work.ReleaseDate)
		out.Maker = workrepr.Maker(work)
		out.TopTags = workrepr.TopTags(work, includeNSFW, 5)
	}
	return out
}

func (s *Service) viewerOf(ctx context.Context, r ratingRepo.Record, liked bool) *RatingViewer {
	viewer := httpapi.User(ctx)
	if viewer == nil {
		return nil
	}
	return &RatingViewer{
		HasLiked:  liked,
		CanEdit:   viewer.ID == r.UserID,
		CanDelete: canDelete(viewer, r),
	}
}
