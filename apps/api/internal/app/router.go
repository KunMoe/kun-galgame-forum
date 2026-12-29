package app

import (
	"kun-galgame-api/internal/infrastructure/database"
	"kun-galgame-api/internal/infrastructure/httpapi"
	"kun-galgame-api/internal/middleware"
	activityapiv1 "kun-galgame-api/internal/platform/activity/apiv1"
	"kun-galgame-api/internal/platform/agent"
	annualrecapapiv1 "kun-galgame-api/internal/platform/annualrecap/apiv1"
	appreleaseapiv1 "kun-galgame-api/internal/platform/apprelease/apiv1"
	authapiv1 "kun-galgame-api/internal/platform/auth/apiv1"
	"kun-galgame-api/internal/platform/chat"
	"kun-galgame-api/internal/platform/content"
	"kun-galgame-api/internal/platform/content/entitypreview"
	docapiv1 "kun-galgame-api/internal/platform/doc/apiv1"
	envconfigapiv1 "kun-galgame-api/internal/platform/envconfig/apiv1"
	friendlinkapiv1 "kun-galgame-api/internal/platform/friendlink/apiv1"
	calendarapiv1 "kun-galgame-api/internal/platform/galgame/calendar/apiv1"
	entityapiv1 "kun-galgame-api/internal/platform/galgame/entity/apiv1"
	mergeapiv1 "kun-galgame-api/internal/platform/galgame/merge/apiv1"
	ratingapiv1 "kun-galgame-api/internal/platform/galgame/rating/apiv1"
	resourceapiv1 "kun-galgame-api/internal/platform/galgame/resource/apiv1"
	walkthroughapiv1 "kun-galgame-api/internal/platform/galgame/walkthrough/apiv1"
	imageapiv1 "kun-galgame-api/internal/platform/image/apiv1"
	messageapiv1 "kun-galgame-api/internal/platform/message/apiv1"
	newsapiv1 "kun-galgame-api/internal/platform/news/apiv1"
	overviewapiv1 "kun-galgame-api/internal/platform/overview/apiv1"
	permissionapiv1 "kun-galgame-api/internal/platform/permission/apiv1"
	quizapiv1 "kun-galgame-api/internal/platform/quiz/apiv1"
	rankingapiv1 "kun-galgame-api/internal/platform/ranking/apiv1"
	searchapiv1 "kun-galgame-api/internal/platform/search/apiv1"
	settingapiv1 "kun-galgame-api/internal/platform/setting/apiv1"
	shopapiv1 "kun-galgame-api/internal/platform/shop/apiv1"
	stickerapiv1 "kun-galgame-api/internal/platform/sticker/apiv1"
	toolsetapiv1 "kun-galgame-api/internal/platform/toolset/apiv1"
	topicapiv1 "kun-galgame-api/internal/platform/topic/apiv1"
	draftapiv1 "kun-galgame-api/internal/platform/topic/draft/apiv1"
	lotteryapiv1 "kun-galgame-api/internal/platform/topic/lottery/apiv1"
	moderationapiv1 "kun-galgame-api/internal/platform/topic/moderation/apiv1"
	pollapiv1 "kun-galgame-api/internal/platform/topic/poll/apiv1"
	topicRepo "kun-galgame-api/internal/platform/topic/repository"
	sectionapiv1 "kun-galgame-api/internal/platform/topic/section/apiv1"
	trustapiv1 "kun-galgame-api/internal/platform/trust/apiv1"
	updateapiv1 "kun-galgame-api/internal/platform/update/apiv1"
	userapiv1 "kun-galgame-api/internal/platform/user/apiv1"
	userRepo "kun-galgame-api/internal/platform/user/repository"
	wallapiv1 "kun-galgame-api/internal/platform/wall/apiv1"
	websiteapiv1 "kun-galgame-api/internal/platform/website/apiv1"

	"github.com/gofiber/fiber/v3"
	fiberCors "github.com/gofiber/fiber/v3/middleware/cors"
)

// Fiber matches routes in REGISTRATION ORDER, and an empty-prefix Group
// registers its middleware as Use() on the parent path, applying it to every
// route below. Both facts are load-bearing throughout this file; see
// router_gate_test.go for the outage that proved it.
func (a *App) setupRoutes() {
	middleware.SecureCookies = a.Config.Server.Mode == "prod"

	a.Fiber.Use(fiberCors.New(middleware.CORS(a.Config.CORS.AllowOrigins)))

	deps := httpapi.Deps{Redis: a.Redis}
	if a.Authn != nil {
		deps.Resolver = a.Authn
	}
	if a.DB != nil {
		deps.ProfileGate = userRepo.NewStateRepository(database.PoolOf(a.DB)).ProfileSignInRequired
	}
	chatRelay := chat.NewRelay(a.Config.Chat.BaseURL, deps.Resolver)
	agentRelay := agent.NewRelay(a.Config.Agent.APIBase, deps.Resolver)
	deps.Mount = func(v1 fiber.Router) {
		chatRelay.Mount(v1)
		agentRelay.Mount(v1)
	}
	topicReads := a.newTopicV1()
	a.APIv1 = httpapi.Setup(a.Fiber, deps,
		topicapiv1.Register(topicReads),
		entitypreview.Register(a.previewConverter()),
		topicapiv1.RegisterWrites(a.newTopicV1Writes(topicReads)),
		topicapiv1.RegisterInteractions(a.newTopicV1Interactions(topicReads)),
		pollapiv1.RegisterPolls(a.newTopicV1Polls(topicReads)),
		draftapiv1.RegisterDrafts(a.newTopicV1Drafts()),
		lotteryapiv1.RegisterLotteries(a.newTopicV1Lotteries(topicReads)),
		moderationapiv1.RegisterAdminTopics(a.newTopicV1Admin(topicReads)),
		a.Galgame.Register,
		resourceapiv1.Register(a.newGalgameResourceV1()),
		entityapiv1.Register(a.GalgameEntityV1),
		calendarapiv1.Register(a.GalgameCalendarV1),
		walkthroughapiv1.Register(a.GalgameWalkthroughV1),
		ratingapiv1.Register(a.GalgameRatingV1),
		wallapiv1.Register(a.WallV1),
		userapiv1.Register(a.newUserV1()),
		messageapiv1.Register(a.newMessageV1()),
		websiteapiv1.Register(a.newWebsiteV1()),
		toolsetapiv1.Register(a.newToolsetV1()),
		quizapiv1.Register(a.newQuizV1()),
		updateapiv1.Register(a.newUpdateV1()),
		trustapiv1.Register(a.newTrustV1(a.newUserV1())),
		permissionapiv1.Register(a.newPermissionV1()),
		mergeapiv1.Register(a.newWorkMergeFoldV1()),
		docapiv1.Register(a.newDocV1()),
		friendlinkapiv1.Register(a.newFriendLinkV1()),
		appreleaseapiv1.Register(a.newAppReleaseV1()),
		rankingapiv1.Register(a.RankingV1),
		searchapiv1.Register(a.SearchV1),
		activityapiv1.Register(a.ActivityV1),
		overviewapiv1.Register(a.OverviewV1),
		sectionapiv1.Register(a.newSectionV1()),
		settingapiv1.Register(a.newSettingV1()),
		envconfigapiv1.Register(a.newEnvConfigV1()),
		authapiv1.Register(a.newAuthV1()),
		newsapiv1.Register(a.NewsV1),
		imageapiv1.Register(a.ImagesV1),
		stickerapiv1.Register(a.StickersV1),
		shopapiv1.Register(a.newShopV1()),
		annualrecapapiv1.Register(a.newAnnualRecapV1()),
	)

	// Deliberately touches neither DB nor Redis: the container HEALTHCHECK reads
	// this, and a transient backing-store blip must not flap the container.
	a.Fiber.Get("/healthz", func(c fiber.Ctx) error {
		return c.JSON(fiber.Map{"status": "ok"})
	})

	api := a.Fiber.Group("/api")

	api.Use(middleware.NamePreference)

	api.Post("/trust/callback", a.TrustHandler.Callback)

	auth := api.Group("/auth")
	auth.Post("/oauth/callback", a.OAuthHandler.Callback)
	auth.Post("/logout", a.OAuthHandler.Logout)

	// THE AUTH BOUNDARY. This empty-prefix group registers Auth as Use() on
	// "/api", so it applies to EVERY route below this line. Nothing public or
	// optAuth may be registered after this point.
	api.Group("", a.Authn.Auth())
}

func (a *App) newTopicV1() *topicapiv1.Service {
	if a.DB == nil || a.UserClient == nil {
		return nil
	}
	cdn := ""
	if a.Config != nil {
		cdn = a.Config.NextMoeAPI.ImageCDNBase
	}
	return topicapiv1.New(
		topicRepo.NewTopicListRepository(database.PoolOf(a.DB)),
		topicRepo.NewTopicRepository(database.PoolOf(a.DB)),
		topicRepo.NewTopicTaxonomyRepository(database.PoolOf(a.DB)),
		topicRepo.NewReplyRepository(database.PoolOf(a.DB)),
		topicRepo.NewCommentRepository(database.PoolOf(a.DB)),
		a.UserClient,
		a.contentConverter(cdn),
		a.settingsStore(),
		cdn,
	)
}

func (a *App) previewConverter() *content.Converter {
	if a.DB == nil || a.UserClient == nil {
		return &content.Converter{}
	}
	cdn := ""
	if a.Config != nil {
		cdn = a.Config.NextMoeAPI.ImageCDNBase
	}
	return a.contentConverter(cdn)
}

func (a *App) contentConverter(cdn string) *content.Converter {
	return &content.Converter{
		CDNBase:  cdn,
		SiteBase: httpapi.SiteOrigin,
		Images:   a.ImageMeta,
		Users:    a.UserClient.Users,
		Entities: a.entityResolver(cdn),
	}
}
