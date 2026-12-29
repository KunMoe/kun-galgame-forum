package app

import (
	"net/http"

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
	"kun-galgame-api/pkg/errors"
	"kun-galgame-api/pkg/response"
)

// The image service caps one file at 10 MiB for this client. Without room for
// the multipart framing, a 10 MiB image was refused as a 10 MiB body.
const bodyLimit = 10*1024*1024 + 64*1024

func (a *App) setupRoutes() {
	middleware.SecureCookies = a.Config.Server.Mode == "prod"

	deps := httpapi.Deps{Redis: a.Redis, BodyLimit: bodyLimit}
	if a.Authn != nil {
		deps.Resolver = a.Authn
	}
	if a.Pool != nil {
		deps.ProfileGate = userRepo.NewStateRepository(a.Pool).ProfileSignInRequired
	}
	chatRelay := chat.NewRelay(a.Config.Chat.BaseURL, deps.Resolver)
	a.assistant = agent.NewRelay(a.Config.Agent.APIBase, deps.Resolver)
	deps.Mount = func(mux httpapi.Mux) {
		chatRelay.Mount(mux)
		a.assistant.Mount(mux)
	}
	mux := &listingMux{ServeMux: http.NewServeMux()}
	topicReads := a.newTopicV1()
	a.APIv1 = httpapi.Setup(mux, deps,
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
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"status":"ok"}`))
	})
	mux.HandleFunc("POST /api/trust/callback", a.TrustHandler.Callback)
	mux.HandleFunc("POST /api/auth/oauth/callback", a.OAuthHandler.Callback)
	mux.HandleFunc("POST /api/auth/logout", a.OAuthHandler.Logout)
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) { refuse(w, r, http.StatusNotFound) })

	a.routes = mux.patterns

	handler := http.Handler(httpapi.Serve(mux))
	handler = middleware.LimitBody(bodyLimit, refuse)(handler)
	handler = middleware.CORS(a.Config.CORS.AllowOrigins)(handler)
	handler = middleware.Recover(refuse)(handler)
	a.Handler = middleware.Request(a.traffic.Wrap(handler))
}

// listingMux keeps the patterns, which http.ServeMux does not tell: the tests
// read them to know every route is guarded.
type listingMux struct {
	*http.ServeMux
	patterns []string
}

func (m *listingMux) Handle(pattern string, handler http.Handler) {
	m.patterns = append(m.patterns, pattern)
	m.ServeMux.Handle(pattern, handler)
}

func (m *listingMux) HandleFunc(pattern string, handler func(http.ResponseWriter, *http.Request)) {
	m.Handle(pattern, http.HandlerFunc(handler))
}

// refuse answers in the error language of the path.
func refuse(w http.ResponseWriter, r *http.Request, status int) {
	switch {
	case httpapi.IsV1Path(r.URL.Path):
		httpapi.Refuse(w, r, status)
	case status >= http.StatusInternalServerError:
		response.Error(w, errors.ErrInternal("服务器内部错误"))
	default:
		// A browser tab still running an old bundle asks for the retired routes.
		response.Error(w, errors.New(errors.CodeBiz, "页面版本已过期，请刷新页面后重试", status))
	}
}

func (a *App) newTopicV1() *topicapiv1.Service {
	if a.Pool == nil || a.UserClient == nil {
		return nil
	}
	cdn := ""
	if a.Config != nil {
		cdn = a.Config.NextMoeAPI.ImageCDNBase
	}
	return topicapiv1.New(
		topicRepo.NewTopicListRepository(a.Pool),
		topicRepo.NewTopicRepository(a.Pool),
		topicRepo.NewTopicTaxonomyRepository(a.Pool),
		topicRepo.NewReplyRepository(a.Pool),
		topicRepo.NewCommentRepository(a.Pool),
		a.UserClient,
		a.contentConverter(cdn),
		a.settingsStore(),
		cdn,
	)
}

func (a *App) previewConverter() *content.Converter {
	if a.Pool == nil || a.UserClient == nil {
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
