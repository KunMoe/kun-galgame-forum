package kernel

import (
	"context"
	"errors"
	"net/url"
	"slices"

	"kun-galgame-api/internal/infrastructure/httpapi"
	"kun-galgame-api/internal/infrastructure/httpapi/repr"
	"kun-galgame-api/internal/infrastructure/middleware"
	"kun-galgame-api/internal/platform/galgame/client"
	"kun-galgame-api/internal/platform/galgame/repository"
	"kun-galgame-api/internal/platform/galgame/workrepr"
	"kun-galgame-api/internal/platform/moemoepoint"
	legacyErrors "kun-galgame-api/pkg/errors"
	"kun-galgame-api/pkg/problem"
	"kun-galgame-api/pkg/userclient"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/redis/go-redis/v9"
)

// Kernel is what the galgame slices share: the catalog's works, the accounts
// behind user ids, the local rows and the awards. A slice embeds it and adds the
// part of the catalog's user plane it speaks to.
type Kernel struct {
	Works    WorkCatalog
	Users    UserLookup
	Rdb      *redis.Client
	Cdn      string
	Store    *repository.Works
	Hydrator *workrepr.Hydrator
	award    AwardFunc
}

func New(works WorkCatalog, users UserLookup, rdb *redis.Client, cdn string, pool *pgxpool.Pool, award AwardFunc) Kernel {
	k := Kernel{Works: works, Users: users, Rdb: rdb, Cdn: cdn, award: award}
	if k.award == nil {
		k.award = moemoepoint.Award
	}
	if pool != nil {
		k.Store = repository.NewWorks(pool)
		k.Hydrator = workrepr.NewHydrator(works, pool, cdn)
	}
	return k
}

var ErrUnconfigured = errors.New("apiv1 galgames: service is not configured")

type WorkCatalog interface {
	CatalogWorkExists(ctx context.Context, workID int) (bool, *legacyErrors.AppError)
	CatalogRowsByWorkIDs(ctx context.Context, ids []int, include, contentLimit string) (map[int]client.CatalogWorkListItem, *legacyErrors.AppError)
}

type WorkDetailCatalog interface {
	CatalogWorkDetail(ctx context.Context, workID int) (*client.CatalogWorkDetail, bool, client.Absence, *legacyErrors.AppError)
	CatalogLabel(ctx context.Context, id string) (*client.CatalogLabelDetail, bool, int64, *legacyErrors.AppError)
	CatalogEngine(ctx context.Context, id string) (*client.CatalogEngineDetail, bool, *legacyErrors.AppError)
	CatalogSeries(ctx context.Context, id string) (*client.CatalogSeriesDetail, bool, *legacyErrors.AppError)
	CatalogWorksSearch(ctx context.Context, q url.Values) (*client.CatalogWorksPage, *legacyErrors.AppError)
}

type UserLookup interface {
	Users(ctx context.Context, ids []int) (map[int]userclient.User, error)
}

type AwardFunc func(userID, delta int, reason, ref, idempotencyKey string)

type PendingAward struct {
	UserID int
	Delta  int
	Reason string
	Ref    string
	Key    string
}

func (s *Kernel) DetailCatalog() WorkDetailCatalog {
	d, _ := s.Works.(WorkDetailCatalog)
	return d
}

func (s *Kernel) LookupUsers(ctx context.Context, ids []int) (map[int]userclient.User, *problem.Problem) {
	if s.Users == nil {
		return nil, problem.Internal(ErrUnconfigured)
	}
	users, err := s.Users.Users(ctx, ids)
	if err != nil {
		return nil, problem.Unavailable(err)
	}
	if users == nil {
		users = map[int]userclient.User{}
	}
	return users, nil
}

func (s *Kernel) FlushAwards(jobs []PendingAward) {
	if s.award == nil {
		return
	}
	for _, j := range jobs {
		s.award(j.UserID, j.Delta, j.Reason, j.Ref, j.Key)
	}
}

func NonEmpty(s string) *string {
	if s == "" {
		return nil
	}
	return &s
}

func (s *Kernel) RequireActive(ctx context.Context) (*middleware.UserInfo, *problem.Problem) {
	user := httpapi.User(ctx)
	if user == nil {
		return nil, problem.New(problem.CodeMissingCredential, "The request has no credentials.")
	}
	if s.Users == nil {
		return nil, problem.Internal(ErrUnconfigured)
	}
	users, err := s.Users.Users(ctx, []int{user.ID})
	if err != nil {
		return nil, problem.Unavailable(err)
	}
	if u, ok := users[user.ID]; ok && !userclient.IsRenderable(u) {
		return nil, problem.New(problem.CodeAccountBanned, "The signed-in user's account is banned.")
	}
	return user, nil
}

func (s *Kernel) CatalogWork(ctx context.Context, workID int) (*client.CatalogWorkListItem, *problem.Problem) {
	if s.Works == nil {
		return nil, problem.Unavailable(ErrUnconfigured)
	}
	rows, appErr := s.Works.CatalogRowsByWorkIDs(ctx, []int{workID}, "names", "all")
	if appErr != nil {
		return nil, CatalogUnavailable(appErr)
	}
	row, ok := rows[workID]
	if !ok || !client.CatalogItemRenderable(&row) {
		return nil, httpapi.NotFound()
	}
	cp := row
	return &cp, nil
}

func (s *Kernel) LocalCreator(ctx context.Context, workID int) (int, *problem.Problem) {
	if s.Store == nil || !s.Store.Ready() {
		return 0, nil
	}
	local, ok, err := s.Store.FindLocal(ctx, workID)
	if err != nil {
		return 0, problem.Internal(err)
	}
	if !ok || local.CreatorUserID == nil {
		return 0, nil
	}
	return *local.CreatorUserID, nil
}

// readableRequest splits the requested ids into the readable ones, once each
// in request order, and the missing ones. Only readable ids go on to catalog's
// user plane, so a hidden work never answers even "you hold it".
func (s *Kernel) ReadableRequest(ctx context.Context, raw []repr.DecimalID) ([]int, []repr.DecimalID, *problem.Problem) {
	requested, p := parseWorkIDs(raw)
	if p != nil {
		return nil, nil, p
	}
	unique := make([]int, 0, len(requested))
	for _, id := range requested {
		if !slices.Contains(unique, id) {
			unique = append(unique, id)
		}
	}
	readable, p := s.readableWorks(ctx, unique)
	if p != nil {
		return nil, nil, p
	}
	ok := make([]int, 0, len(unique))
	missing := []repr.DecimalID{}
	for _, id := range unique {
		if readable[id] {
			ok = append(ok, id)
		} else {
			missing = append(missing, repr.ID(id))
		}
	}
	return ok, missing, nil
}

func (s *Kernel) readableWorks(ctx context.Context, ids []int) (map[int]bool, *problem.Problem) {
	out := map[int]bool{}
	if len(ids) == 0 {
		return out, nil
	}
	rows, appErr := s.Works.CatalogRowsByWorkIDs(ctx, ids, "names", "all")
	if appErr != nil {
		return nil, CatalogUnavailable(appErr)
	}
	for _, id := range ids {
		row, ok := rows[id]
		if ok && client.CatalogItemRenderable(&row) {
			out[id] = true
		}
	}
	return out, nil
}

type worksSearch interface {
	CatalogWorksSearch(ctx context.Context, q url.Values) (*client.CatalogWorksPage, *legacyErrors.AppError)
	CatalogWorksFilterSearch(ctx context.Context, q url.Values, filter client.WorksFilter) (*client.CatalogWorksPage, *legacyErrors.AppError)
}

func (s *Kernel) WorksSearch() worksSearch {
	w, _ := s.Works.(worksSearch)
	return w
}

func WorkNamePreview(ctx context.Context, it *client.CatalogWorkListItem) string {
	brief := client.CatalogItemToBrief(ctx, it)
	name := client.BriefName(&brief)
	runes := []rune(name)
	if len(runes) <= moemoepoint.TextPreviewLength {
		return name
	}
	return string(runes[:moemoepoint.TextPreviewLength])
}

func (s *Kernel) LookupOwner(ctx context.Context, ownerUID int64) (userclient.User, bool, *problem.Problem) {
	users, p := s.LookupUsers(ctx, []int{int(ownerUID)})
	if p != nil {
		return userclient.User{}, false, p
	}
	u, ok := users[int(ownerUID)]
	if !ok || !userclient.IsRenderable(u) {
		return userclient.User{}, false, nil
	}
	return u, true, nil
}

func CallerUser(ctx context.Context) *middleware.UserInfo {
	return httpapi.User(ctx)
}
