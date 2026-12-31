// Package app assembles the server: it is the only package that knows how the
// modules are made and what each of them gets from the others.
package app

import (
	"context"
	"log/slog"
	"net/http"
	"sync"
	"time"

	"kun-galgame-api/internal/infrastructure/cache"
	"kun-galgame-api/internal/infrastructure/database"
	"kun-galgame-api/internal/infrastructure/httpapi"
	"kun-galgame-api/internal/infrastructure/markdown"
	"kun-galgame-api/internal/infrastructure/middleware"
	"kun-galgame-api/internal/infrastructure/schedule"
	activityapiv1 "kun-galgame-api/internal/platform/activity/apiv1"
	"kun-galgame-api/internal/platform/agent"
	"kun-galgame-api/internal/platform/annualrecap"
	authHandler "kun-galgame-api/internal/platform/auth/handler"
	authService "kun-galgame-api/internal/platform/auth/service"
	"kun-galgame-api/internal/platform/community/anchor"
	communitynotify "kun-galgame-api/internal/platform/community/notify"
	communitytrust "kun-galgame-api/internal/platform/community/trust"
	"kun-galgame-api/internal/platform/content"
	"kun-galgame-api/internal/platform/galgame"
	calendarapiv1 "kun-galgame-api/internal/platform/galgame/calendar/apiv1"
	"kun-galgame-api/internal/platform/galgame/creator"
	entityapiv1 "kun-galgame-api/internal/platform/galgame/entity/apiv1"
	ratingapiv1 "kun-galgame-api/internal/platform/galgame/rating/apiv1"
	ratingRepo "kun-galgame-api/internal/platform/galgame/rating/repository"
	galgameRepo "kun-galgame-api/internal/platform/galgame/repository"
	resourceapiv1 "kun-galgame-api/internal/platform/galgame/resource/apiv1"
	walkthroughapiv1 "kun-galgame-api/internal/platform/galgame/walkthrough/apiv1"
	imageapiv1 "kun-galgame-api/internal/platform/image/apiv1"
	"kun-galgame-api/internal/platform/message/notify"
	msgRepo "kun-galgame-api/internal/platform/message/repository"
	msgService "kun-galgame-api/internal/platform/message/service"
	"kun-galgame-api/internal/platform/moemoepoint"
	newsapiv1 "kun-galgame-api/internal/platform/news/apiv1"
	overviewapiv1 "kun-galgame-api/internal/platform/overview/apiv1"
	overviewRepo "kun-galgame-api/internal/platform/overview/repository"
	permissionRepo "kun-galgame-api/internal/platform/permission/repository"
	permissionService "kun-galgame-api/internal/platform/permission/service"
	"kun-galgame-api/internal/platform/purge"
	purgeRepo "kun-galgame-api/internal/platform/purge/repository"
	quizapiv1 "kun-galgame-api/internal/platform/quiz/apiv1"
	rankingapiv1 "kun-galgame-api/internal/platform/ranking/apiv1"
	searchapiv1 "kun-galgame-api/internal/platform/search/apiv1"
	"kun-galgame-api/internal/platform/setting"
	stickerapiv1 "kun-galgame-api/internal/platform/sticker/apiv1"
	"kun-galgame-api/internal/platform/storelink"
	"kun-galgame-api/internal/platform/topic/ai"
	aiRepo "kun-galgame-api/internal/platform/topic/ai/repository"
	lotteryRepo "kun-galgame-api/internal/platform/topic/lottery/repository"
	lotteryService "kun-galgame-api/internal/platform/topic/lottery/service"
	pollRepo "kun-galgame-api/internal/platform/topic/poll/repository"
	pollService "kun-galgame-api/internal/platform/topic/poll/service"
	trustapiv1 "kun-galgame-api/internal/platform/trust/apiv1"
	"kun-galgame-api/internal/platform/trust/gate"
	trustHandler "kun-galgame-api/internal/platform/trust/handler"
	"kun-galgame-api/internal/platform/user/repository"
	"kun-galgame-api/internal/platform/user/service"
	"kun-galgame-api/internal/platform/user/state"
	wallapiv1 "kun-galgame-api/internal/platform/wall/apiv1"
	"kun-galgame-api/pkg/aiclient"
	"kun-galgame-api/pkg/artifactclient"
	"kun-galgame-api/pkg/communityclient"
	"kun-galgame-api/pkg/config"
	"kun-galgame-api/pkg/dlsite"
	"kun-galgame-api/pkg/imageclient"
	"kun-galgame-api/pkg/oauthclient"
	"kun-galgame-api/pkg/platformsettings"
	"kun-galgame-api/pkg/secretbox"
	"kun-galgame-api/pkg/userclient"

	"github.com/danielgtaylor/huma/v2"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/redis/go-redis/v9"
)

type App struct {
	Handler http.Handler
	APIv1   huma.API
	routes  []string

	Config    *config.Config
	Pool      *pgxpool.Pool
	Redis     *redis.Client
	Settings  *setting.Store
	Authn     *middleware.Authenticator
	Award     func(userID, delta int, reason, ref, key string)
	ImageMeta func(hashes []string) map[string]imageclient.ImageMeta

	UserClient  *userclient.Client
	OAuthClient *oauthclient.Client
	Community   *communityclient.Client
	Artifact    *artifactclient.Client
	Platform    *platformsettings.Client

	TrustCheck *gate.CheckService
	TrustScan  *gate.ScanService
	Notifier   notify.Notifier
	Messages   *msgService.MessageService

	UserState          *state.Store
	UserService        *service.UserService
	CreatorService     *creator.Service
	AdminPurge         *purge.PurgeService
	OAuthHandler       *authHandler.OAuthHandler
	AnnualRecapAward   annualrecap.AwardFunc
	ContributedWorkIDs func(context.Context, int64) ([]int, error)

	Galgame              *galgame.Module
	GalgameEntityV1      *entityapiv1.Service
	GalgameCalendarV1    *calendarapiv1.Service
	GalgameWalkthroughV1 *walkthroughapiv1.Service
	GalgameRatingV1      *ratingapiv1.Service
	QuizCatalog          quizapiv1.Catalog
	ResourceCatalog      resourceapiv1.Catalog
	ResourceClaim        resourceapiv1.ClaimFunc
	ResourceChecker      resourceapiv1.ShareChecker
	StoreLinks           *storelink.Resolver

	TopicAI        *ai.TopicAI
	LotteryService *lotteryService.LotteryService

	WallV1       *wallapiv1.Service
	ActivityV1   *activityapiv1.Service
	RankingV1    *rankingapiv1.Service
	SearchV1     *searchapiv1.Service
	OverviewV1   *overviewapiv1.Service
	NewsV1       *newsapiv1.Service
	ImagesV1     *imageapiv1.Service
	StickersV1   *stickerapiv1.Service
	TrustV1      *trustapiv1.Service
	TrustHandler *trustHandler.TrustHandler
	AgentMCP     http.Handler

	entityOnce    sync.Once
	entityResolve content.EntityResolver

	assistant *agent.Relay
	traffic   middleware.Traffic
	stopJobs  func(context.Context)
	stops     []func()
}

func New(cfg *config.Config) *App {
	pool := database.MustOpen(context.Background(), cfg.Database)
	rdb := cache.NewRedis(cfg.Redis)
	c := newClients(cfg, rdb)

	markdown.SetContentImageCDNBase(cfg.NextMoeAPI.ImageCDNBase)
	markdown.SetContentImageMetaResolver(c.lookupImages())
	moemoepoint.SetDefault(moemoepoint.NewAwarder(c.users, pool))

	a := &App{
		Config: cfg, Pool: pool, Redis: rdb, Settings: setting.NewStore(pool),
		Award: moemoepoint.Award, ImageMeta: c.lookupImages(),
		UserClient: c.users, OAuthClient: c.oauth, Community: c.community, Artifact: c.artifacts, Platform: c.platform,
		Notifier: notify.NewNotifier(pool), Messages: msgService.NewMessageService(c.community),
		UserState: state.New(pool), QuizCatalog: c.works, ResourceCatalog: c.works, ResourceClaim: claimOnPublish(c.catalog),
	}
	if c.links != nil {
		a.ResourceChecker = c.links
	}
	a.TrustCheck, a.TrustScan = newTrustGates(c.trust, a.Settings)
	a.StoreLinks = a.newStoreLinks(c)

	jobs := jobDeps{
		pool: pool, settings: a.Settings, images: c.images, users: a.UserState, links: a.StoreLinks,
		messages: msgRepo.NewMessageRepository(pool), purges: purgeRepo.NewPurgeRepository(pool),
	}
	anchors := anchor.New(pool, c.works)

	a.addAccounts(c, jobs.purges)
	a.addGalgame(c, &jobs)
	a.addTopics(c, &jobs)
	a.addSite(c, &jobs)
	jobs.activities, jobs.anchors = a.newActivityPushes(c)

	permissions := permissionService.NewPermissionOverrideSync(
		permissionRepo.NewRolePermissionRepository(pool), permissionRepo.NewUserPermissionRepository(pool))
	if err := permissions.Load(context.Background()); err != nil {
		slog.Warn("加载权限覆盖失败, 暂时沿用编译期基线", "error", err)
	}

	a.fillDefaults()
	topics := a.newTopics()
	a.RankingV1 = a.newRankings(c, topics)
	a.SearchV1 = a.newSearch(c, topics, anchors)
	a.AgentMCP = a.newAgentMCP(topics)
	a.setupRoutes()

	go registerSubjectKinds(c.trust)
	a.stops = []func(){
		a.StoreLinks.Start(), c.platform.Start(), a.traffic.Start(), a.Galgame.Partners.StartLetmoeChanges(),
		communitynotify.New(c.community, jobs.messages, anchors, rdb).Start(),
		jobs.activities.Start(), jobs.anchors.Start(), permissions.StartRefresher(60 * time.Second),
	}
	a.stopJobs = schedule.Start(recurringJobs(jobs))
	return a
}

func (a *App) newStoreLinks(c *clients) *storelink.Resolver {
	links := storelink.New(storelink.Options{
		Pool:         a.Pool,
		Client:       c.store,
		LinkTemplate: func() string { return a.Settings.String(setting.DlsiteLinkTemplate) },
		StaticCoupon: func() string { return a.Settings.String(setting.DlsiteCouponURL) },
	})
	slog.Info("dlsite purchase link",
		"verified_whitelist", dlsite.VerifiedCount(),
		"short_links", links.Configured(),
		"template_fallback", a.Settings.String(setting.DlsiteLinkTemplate) != "",
		"static_coupon", a.Settings.String(setting.DlsiteCouponURL) != "")
	return links
}

// addAccounts is who the readers are: sessions, profiles, creators, purges.
func (a *App) addAccounts(c *clients, purges *purgeRepo.PurgeRepository) {
	cfg := a.Config
	booster := communitytrust.New(c.community, a.Redis, a.Pool)

	var tokens middleware.AccessTokenVerifier
	if cfg.Bearer.Enabled() {
		tokens = oauthclient.NewAccessTokenVerifier(oauthclient.NewJWKS(cfg.Bearer.JWKSURL), cfg.Bearer.Issuer, cfg.Bearer.ClientIDs)
		slog.Info("Bearer 直连已开启", "issuer", cfg.Bearer.Issuer, "clients", cfg.Bearer.ClientIDs)
	}
	firstSeen := func(ctx context.Context, userID int, roles []string) error {
		if err := a.UserState.Ensure(ctx, userID); err != nil {
			return err
		}
		booster.Boost(userID, roles)
		return nil
	}
	a.Authn = middleware.NewAuthenticator(a.Redis, c.oauth, middleware.NewBearer(tokens, a.Redis, firstSeen))
	a.OAuthHandler = authHandler.NewOAuthHandler(
		authService.NewAuthService(a.UserState, a.Redis, c.oauth, c.users), cfg.Server.Mode == "prod", booster)

	stats := creator.NewStatsReader(c.catalog, c.works, galgameRepo.NewWorks(a.Pool))
	a.ContributedWorkIDs = stats.ContributedWorkIDs
	a.CreatorService = creator.New(ratingRepo.NewStore(a.Pool), stats, c.users)
	a.UserService = service.NewUserService(
		a.UserState, repository.NewUserStatsRepository(a.Pool), a.Redis, c.works, stats, c.users, c.community)
	a.AdminPurge = purge.NewPurgeService(purges, c.users, c.community, c.catalog)
}

func (a *App) addGalgame(c *clients, jobs *jobDeps) {
	a.Galgame = a.newGalgames(c)
	a.GalgameEntityV1 = entityapiv1.New(c.works, a.Pool, a.cdn()).WithSnapshots(a.Redis)
	a.GalgameCalendarV1 = calendarapiv1.New(c.works, a.Pool, a.cdn())
	a.GalgameWalkthroughV1 = walkthroughapiv1.New(c.works)
	a.GalgameRatingV1 = a.newRatings(c, a.Galgame.Reader.ForgetMyPlaytimes, jobs)
	a.newCatalogSyncs(c, jobs)
}

func (a *App) addTopics(c *clients, jobs *jobDeps) {
	box, err := secretbox.New(a.Config.Lottery.CodeKey)
	if err != nil {
		slog.Error("KUN_LOTTERY_CODE_KEY 无效, 兑换码托管已禁用 (抽奖其余功能不受影响)", "error", err)
	}
	if box == nil {
		slog.Warn("KUN_LOTTERY_CODE_KEY 未设置; 抽奖将拒绝「系统托管兑换码」奖项, 而不是明文存码")
	}
	a.LotteryService = lotteryService.NewLotteryService(lotteryRepo.NewLotteryRepository(a.Pool), a.UserState, c.users, a.Notifier, box)
	a.TopicAI = ai.NewTopicAI(aiclient.New(a.Config.AI.BaseURL, a.Config.AI.Token), a.Settings, aiRepo.NewAIRepository(a.Pool))

	jobs.lotteries = lotteryService.NewLotteryDrawer(a.LotteryService)
	jobs.polls = pollService.NewDeadlines(pollRepo.NewPollRepository(a.Pool), a.Notifier)
	jobs.topicAI = a.TopicAI
}

func (a *App) addSite(c *clients, jobs *jobDeps) {
	a.WallV1 = newWall(a.Pool, c.community, c.users, c.works, c.catalog, a.ImageMeta, a.cdn())
	a.ActivityV1 = a.newActivities(c).WithEntities(a.entityResolver())
	a.OverviewV1 = overviewapiv1.New(overviewRepo.NewOverviewRepository(a.Pool), nil)
	a.NewsV1 = newsapiv1.New(c.news, c.users, a.ImageMeta, a.cdn()).
		WithContent(&content.Converter{CDNBase: a.cdn(), SiteBase: httpapi.SiteOrigin, Images: a.ImageMeta}).
		WithSubmissions(c.catalog, a.TrustCheck)
	a.ImagesV1 = imageapiv1.New(c.images, c.catalog, a.Pool, a.cdn())
	a.StickersV1 = stickerapiv1.New(c.stickers, a.ImageMeta, a.cdn())
	jobs.stickers = a.StickersV1
	a.TrustV1 = trustapiv1.New(c.trust, c.users, a.Config.Trust.Site, a.cdn())
	a.TrustHandler = trustHandler.NewTrustHandler(newEnforcement(a.Pool, c.community), a.Config.Trust.CallbackSecret)
}

// CloseStreams ends the responses that would otherwise hold a shutdown until
// their run is over.
func (a *App) CloseStreams() { a.assistant.Close() }

// Close ends the background work. A job still running when ctx ends is
// cancelled.
func (a *App) Close(ctx context.Context) {
	a.stopJobs(ctx)
	for _, stop := range a.stops {
		stop()
	}
	a.Pool.Close()
	_ = a.Redis.Close()
}
