package app

import (
	"context"
	"log/slog"
	"net/http"
	"sync"
	"time"

	"kun-galgame-api/internal/infrastructure/cache"
	cronPkg "kun-galgame-api/internal/infrastructure/cron"
	"kun-galgame-api/internal/infrastructure/database"
	"kun-galgame-api/internal/infrastructure/httpapi"
	"kun-galgame-api/internal/infrastructure/markdown"
	"kun-galgame-api/internal/middleware"
	activityapiv1 "kun-galgame-api/internal/platform/activity/apiv1"
	"kun-galgame-api/internal/platform/annualrecap"
	authHandler "kun-galgame-api/internal/platform/auth/handler"
	"kun-galgame-api/internal/platform/auth/oauth"
	authService "kun-galgame-api/internal/platform/auth/service"
	"kun-galgame-api/internal/platform/community/anchor"
	communitynotify "kun-galgame-api/internal/platform/community/notify"
	communitytrust "kun-galgame-api/internal/platform/community/trust"
	"kun-galgame-api/internal/platform/content"
	"kun-galgame-api/internal/platform/galgame"
	calendarapiv1 "kun-galgame-api/internal/platform/galgame/calendar/apiv1"
	"kun-galgame-api/internal/platform/galgame/client"
	entityapiv1 "kun-galgame-api/internal/platform/galgame/entity/apiv1"
	ratingapiv1 "kun-galgame-api/internal/platform/galgame/rating/apiv1"
	galgameRepo "kun-galgame-api/internal/platform/galgame/repository"
	resourceapiv1 "kun-galgame-api/internal/platform/galgame/resource/apiv1"
	galgameService "kun-galgame-api/internal/platform/galgame/service"
	walkthroughapiv1 "kun-galgame-api/internal/platform/galgame/walkthrough/apiv1"
	"kun-galgame-api/internal/platform/galgame/workrepr"
	imageapiv1 "kun-galgame-api/internal/platform/image/apiv1"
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
	rankingRepo "kun-galgame-api/internal/platform/ranking/repository"
	searchapiv1 "kun-galgame-api/internal/platform/search/apiv1"
	searchRepo "kun-galgame-api/internal/platform/search/repository"
	"kun-galgame-api/internal/platform/setting"
	stickerapiv1 "kun-galgame-api/internal/platform/sticker/apiv1"
	"kun-galgame-api/internal/platform/storelink"
	"kun-galgame-api/internal/platform/topic/ai"
	aiRepo "kun-galgame-api/internal/platform/topic/ai/repository"
	topicapiv1 "kun-galgame-api/internal/platform/topic/apiv1"
	lotteryRepo "kun-galgame-api/internal/platform/topic/lottery/repository"
	lotteryService "kun-galgame-api/internal/platform/topic/lottery/service"
	pollRepo "kun-galgame-api/internal/platform/topic/poll/repository"
	pollService "kun-galgame-api/internal/platform/topic/poll/service"
	topicRepo "kun-galgame-api/internal/platform/topic/repository"
	topicService "kun-galgame-api/internal/platform/topic/service"
	trustapiv1 "kun-galgame-api/internal/platform/trust/apiv1"
	"kun-galgame-api/internal/platform/trust/enforce"
	"kun-galgame-api/internal/platform/trust/gate"
	trustHandler "kun-galgame-api/internal/platform/trust/handler"
	"kun-galgame-api/internal/platform/user/repository"
	"kun-galgame-api/internal/platform/user/service"
	wallapiv1 "kun-galgame-api/internal/platform/wall/apiv1"
	"kun-galgame-api/pkg/aiclient"
	"kun-galgame-api/pkg/artifactclient"
	"kun-galgame-api/pkg/catalogclient"
	"kun-galgame-api/pkg/communityclient"
	"kun-galgame-api/pkg/config"
	"kun-galgame-api/pkg/dlsite"
	"kun-galgame-api/pkg/errors"
	"kun-galgame-api/pkg/imageclient"
	"kun-galgame-api/pkg/letmoeclient"
	"kun-galgame-api/pkg/linkcheck"
	"kun-galgame-api/pkg/moyuclient"
	"kun-galgame-api/pkg/newsclient"
	"kun-galgame-api/pkg/platformsettings"
	"kun-galgame-api/pkg/response"
	"kun-galgame-api/pkg/secretbox"
	"kun-galgame-api/pkg/stickerclient"
	"kun-galgame-api/pkg/storeclient"
	"kun-galgame-api/pkg/trustclient"
	"kun-galgame-api/pkg/userclient"

	"github.com/danielgtaylor/huma/v2"
	"github.com/gofiber/fiber/v3"
	"github.com/gofiber/fiber/v3/middleware/recover"
	"github.com/redis/go-redis/v9"
	"gorm.io/gorm"
)

type App struct {
	Fiber                *fiber.App
	DB                   *gorm.DB
	Redis                *redis.Client
	Config               *config.Config
	OAuthClient          *oauth.Client
	UserState            *repository.StateRepository
	TopicAward           topicapiv1.AwardFunc
	TrustCheck           *gate.CheckService
	TrustScan            *gate.ScanService
	Notifier             msgService.Notifier
	Messages             *msgService.MessageService
	UserClient           *userclient.Client
	UserService          *service.UserService
	CreatorService       *galgameService.CreatorService
	Authn                *middleware.Authenticator
	ImageMeta            func(hashes []string) map[string]imageclient.ImageMeta
	Galgame              *galgame.Module
	GalgameEntityV1      *entityapiv1.Service
	GalgameCalendarV1    *calendarapiv1.Service
	GalgameWalkthroughV1 *walkthroughapiv1.Service
	GalgameRatingV1      *ratingapiv1.Service
	QuizCatalog          quizapiv1.Catalog
	AnnualRecapAward     annualrecap.AwardFunc
	ResourceCatalog      resourceapiv1.Catalog
	ResourceClaim        resourceapiv1.ClaimFunc
	ResourceChecker      resourceapiv1.ShareChecker
	StoreLinks           *storelink.Resolver
	WallV1               *wallapiv1.Service
	Community            *communityclient.Client
	ContributedWorkIDs   func(context.Context, int64) ([]int, error)
	OverviewV1           *overviewapiv1.Service
	RankingV1            *rankingapiv1.Service
	SearchV1             *searchapiv1.Service
	ActivityV1           *activityapiv1.Service
	TrustV1              *trustapiv1.Service

	OAuthHandler           *authHandler.OAuthHandler
	LotteryService         *lotteryService.LotteryService
	AdminPurge             *purge.PurgeService
	TrustHandler           *trustHandler.TrustHandler
	NewsV1                 *newsapiv1.Service
	ImagesV1               *imageapiv1.Service
	StickersV1             *stickerapiv1.Service
	Artifact               *artifactclient.Client
	CronStop               func()
	RolePermStop           func()
	StoreLinkStop          func()
	CommunityNotifyStop    func()
	LetmoeChangesStop      func()
	ActivityPushStop       func()
	AnchorPresentationStop func()
	APIv1                  huma.API
	Settings               *setting.Store
	Platform               *platformsettings.Client
	PlatformStop           func()
	TopicAI                *ai.TopicAI
	AgentMCP               http.Handler

	entityOnce    sync.Once
	entityResolve content.EntityResolver
}

func New(cfg *config.Config) *App {
	db := database.MustGorm(cfg.Database)
	rdb := cache.NewRedis(cfg.Redis)
	settings := setting.NewStore(database.PoolOf(db))
	platform := platformsettings.New(cfg.OAuth.ServerURL, cfg.OAuth.ClientID, cfg.OAuth.ClientSecret)

	markdown.SetContentImageCDNBase(cfg.NextMoeAPI.ImageCDNBase)

	userStateRepo := repository.NewStateRepository(database.PoolOf(db))
	userStatsRepo := repository.NewUserStatsRepository(database.PoolOf(db))
	messageRepository := msgRepo.NewMessageRepository(database.PoolOf(db))

	gc := client.New(
		cfg.NextMoeAPI.BaseURL,
		cfg.NextMoeAPI.APIKey,
		cfg.NextMoeAPI.ImageCDNBase,
	).WithRedis(rdb)

	newsCli := newsclient.New(newsclient.Config{
		BaseURL: cfg.NewsAPI.BaseURL,
		APIKey:  cfg.NewsAPI.APIKey,
	})
	if newsCli.Configured() {
		slog.Info("news face client configured", "base_url", cfg.NewsAPI.BaseURL)
	} else {
		slog.Warn("news face client NOT configured; /news returns 503 — set KUN_NEWS_API_KEY (scope news:read)")
	}

	moyuCli := moyuclient.New(moyuclient.Config{
		BaseURL: cfg.MoyuAPI.BaseURL,
		APIKey:  cfg.MoyuAPI.APIKey,
	})
	if moyuCli.Configured() {
		slog.Info("moyu patch face client configured", "base_url", cfg.MoyuAPI.BaseURL)
	} else {
		slog.Warn("moyu patch face client NOT configured; the galgame patch tab stays hidden — set KUN_NEXTMOE_API_KEY or KUN_MOYU_API_KEY")
	}

	letmoeCli := letmoeclient.New(letmoeclient.Config{
		BaseURL: cfg.LetmoeAPI.BaseURL,
		APIKey:  cfg.LetmoeAPI.APIKey,
	})
	if letmoeCli.Configured() {
		slog.Info("letmoe face client configured", "base_url", cfg.LetmoeAPI.BaseURL)
	} else {
		slog.Warn("letmoe face client NOT configured; the galgame resource tab shows no letmoe downloads — set KUN_NEXTMOE_API_KEY or KUN_LETMOE_API_KEY")
	}

	stickerCli := stickerclient.New(stickerclient.Config{
		BaseURL: cfg.StickerAPI.BaseURL,
		APIKey:  cfg.StickerAPI.APIKey,
	})
	if stickerCli.Configured() {
		slog.Info("sticker face client configured", "base_url", cfg.StickerAPI.BaseURL)
	} else {
		slog.Warn("sticker face client NOT configured; /api/v1/sticker-packs returns 503 — set KUN_NEXTMOE_API_KEY or KUN_STICKER_API_KEY")
	}

	oauthClient := oauth.NewClient(cfg.OAuth)

	uc := userclient.New(userclient.Config{
		BaseURL:      cfg.OAuth.ServerURL,
		ClientID:     cfg.OAuth.ClientID,
		ClientSecret: cfg.OAuth.ClientSecret,
		ImageCDNBase: cfg.NextMoeAPI.ImageCDNBase,
	})

	moemoepoint.SetDefault(moemoepoint.NewAwarder(uc, database.PoolOf(db)))

	var imgCli *imageclient.Client
	var imageMeta *imageclient.MetaResolver
	if cfg.ImageClient.ClientID != "" && cfg.ImageClient.ClientSecret != "" {
		imgCli = imageclient.New(imageclient.Config{
			BaseURL:      cfg.ImageClient.BaseURL,
			CDNBase:      cfg.NextMoeAPI.ImageCDNBase,
			ClientID:     cfg.ImageClient.ClientID,
			ClientSecret: cfg.ImageClient.ClientSecret,
		})
		slog.Info("image_service client configured", "base_url", cfg.ImageClient.BaseURL)

		imageMeta = imgCli.NewMetaResolver(0)
		markdown.SetContentImageMetaResolver(imageMeta.Resolve)

		gc.SetImageMetaResolver(imageMeta.Resolve)
	} else {
		slog.Warn("image_service client NOT configured; /image/galgame upload will return 未配置 — set OAUTH_CLIENT_ID / OAUTH_CLIENT_SECRET")
	}

	artCli := artifactclient.New(artifactclient.Config{
		BaseURL:      cfg.ArtifactClient.BaseURL,
		ClientID:     cfg.ArtifactClient.ClientID,
		ClientSecret: cfg.ArtifactClient.ClientSecret,
	})
	if artCli.Configured() {
		slog.Info("artifact service client configured", "base_url", cfg.ArtifactClient.BaseURL)
	} else {
		slog.Warn("artifact service client NOT configured; toolset upload will return 未配置 — set KUN_ARTIFACT_CLIENT_BASE_URL + OAuth creds")
	}

	trustCli := trustclient.New(trustclient.Config{
		BaseURL:      cfg.Trust.BaseURL,
		ClientID:     cfg.OAuth.ClientID,
		ClientSecret: cfg.OAuth.ClientSecret,
	})
	if trustCli.Configured() {
		slog.Info("trust service client configured", "base_url", cfg.Trust.BaseURL)
	} else {
		slog.Warn("trust service client NOT configured; reporting returns 未启用 — set KUN_TRUST_BASE_URL + OAuth creds")
	}

	if trustCli.Configured() {
		go func() {
			ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
			defer cancel()
			results, err := trustCli.EnsureSubjectKinds(ctx, gate.CanonicalSubjectKindItems())
			if err != nil {
				slog.Warn("trust subject-kind ensure failed (non-fatal)", "err", err)
				return
			}
			changed := make([]string, 0, len(results))
			for _, r := range results {
				if r.Result != "unchanged" {
					changed = append(changed, r.Key+"="+r.Result)
				}
			}
			if len(changed) > 0 {
				slog.Info("trust subject-kind ensure applied", "changed", changed, "total", len(results))
			} else {
				slog.Info("trust subject-kind ensure: all kinds already registered", "total", len(results))
			}
		}()
	}

	var trustChecker gate.Checker
	var trustScanner gate.Scanner
	if trustCli.Configured() {
		trustChecker, trustScanner = trustCli, trustCli
	}
	trustCheck := gate.NewCheckService(trustChecker).Switched(func() bool { return settings.Bool(setting.TrustCheckEnabled) })
	trustScan := gate.NewScanService(trustScanner).Switched(func() bool { return settings.Bool(setting.TrustScanEnabled) })
	slog.Info("trust check gate and shadow scan follow the site settings trust.check_enabled / trust.scan_enabled",
		"trust_configured", trustCli.Configured(),
		"check_enabled", trustCheck.Enabled(),
		"scan_enabled", trustScan.Enabled())

	catalogCli := catalogclient.New(catalogclient.Config{
		BaseURL: cfg.Catalog.BaseURL,
		AppKey:  cfg.NextMoeAPI.APIKey,
	})
	if catalogCli.AppConfigured() {
		slog.Info("catalog service client configured", "base_url", cfg.Catalog.BaseURL)
	} else {
		slog.Warn("catalog service client NOT configured; galgame edit review returns 未启用 — set KUN_CATALOG_API_BASE + KUN_NEXTMOE_API_KEY")
	}

	communityCli := communityclient.New(communityclient.Config{
		BaseURL:      cfg.Community.BaseURL,
		ClientID:     cfg.Community.ClientID,
		ClientSecret: cfg.Community.ClientSecret,
	})
	if communityCli.Configured() {
		slog.Info("community comment backend configured", "base_url", cfg.Community.BaseURL)
	} else {
		slog.Warn("community comment backend NOT configured; comments degrade (reads empty / writes 503) — set KUN_COMMUNITY_API_BASE + OAuth creds")
	}
	anchorResolver := anchor.New(database.PoolOf(db), gc)

	var storeCli *storeclient.Client
	if cfg.Dlsite.StoreConfigured() {
		storeCli = storeclient.New(storeclient.Config{
			BaseURL: cfg.Dlsite.StoreAPIBase,
			APIKey:  cfg.Dlsite.StoreAPIKey,
		})
	}
	storeLinks := storelink.New(storelink.Options{
		DB:           db,
		Client:       storeCli,
		LinkTemplate: func() string { return settings.String(setting.DlsiteLinkTemplate) },
		StaticCoupon: func() string { return settings.String(setting.DlsiteCouponURL) },
	})
	slog.Info("dlsite purchase link",
		"verified_whitelist", dlsite.VerifiedCount(),
		"short_links", storeLinks.Configured(),
		"template_fallback", settings.String(setting.DlsiteLinkTemplate) != "",
		"static_coupon", settings.String(setting.DlsiteCouponURL) != "")
	communityBooster := communitytrust.New(communityCli, rdb, database.PoolOf(db))

	var bearerVerifier middleware.AccessTokenVerifier
	if cfg.Bearer.Enabled() {
		verifier := oauth.NewAccessTokenVerifier(
			oauth.NewJWKS(cfg.Bearer.JWKSURL), cfg.Bearer.Issuer, cfg.Bearer.ClientIDs,
		)
		bearerVerifier = verifier
		slog.Info("Bearer 直连已开启", "issuer", cfg.Bearer.Issuer, "clients", cfg.Bearer.ClientIDs)
	}
	authn := middleware.NewAuthenticator(rdb, oauthClient, middleware.NewBearer(
		bearerVerifier, rdb,
		func(ctx context.Context, userID int, roles []string) error {
			if err := userStateRepo.Ensure(ctx, userID); err != nil {
				return err
			}
			communityBooster.Boost(userID, roles)
			return nil
		},
	))

	var linkChecker resourceapiv1.ShareChecker
	if cfg.LinkChecker.BaseURL != "" && cfg.LinkChecker.APIKey != "" {
		linkChecker = linkcheck.New(linkcheck.Config{
			BaseURL:              cfg.LinkChecker.BaseURL,
			APIKey:               cfg.LinkChecker.APIKey,
			CFAccessClientID:     cfg.LinkChecker.CFAccessClientID,
			CFAccessClientSecret: cfg.LinkChecker.CFAccessClientSecret,
		})
		slog.Info("link-live-checker gate configured",
			"base_url", cfg.LinkChecker.BaseURL,
			"cf_access", cfg.LinkChecker.CFAccessClientID != "")
	} else {
		slog.Warn("link-live-checker NOT configured; resource 报告失效 falls back to legacy single-report-expires — set LINK_CHECKER_BASE_URL / LINK_CHECKER_API_KEY")
	}

	galgameLocalRepo := galgameRepo.NewGalgameRepository(db)
	galgameMergeRepo := galgameRepo.NewGalgameMergeRepository(db)
	galgameUserStatsSvc := galgameService.NewGalgameUserStatsService(catalogCli, gc, galgameLocalRepo)

	authService := authService.NewAuthService(userStateRepo, rdb, oauthClient, uc)
	userService := service.NewUserService(userStateRepo, userStatsRepo, rdb, gc, galgameUserStatsSvc, uc, communityCli)
	messageSvc := msgService.NewMessageService(communityCli)
	notifier := msgService.NewNotifier(messageRepository)

	topicRepository := topicRepo.NewTopicRepository(database.PoolOf(db))
	replyRepository := topicRepo.NewReplyRepository(database.PoolOf(db))
	topicCommentRepo := topicRepo.NewCommentRepository(database.PoolOf(db))
	lotteryRepository := lotteryRepo.NewLotteryRepository(database.PoolOf(db))
	topicRemovals := topicService.NewRemovals(topicRepository, replyRepository, topicCommentRepo)
	lotteryBox, err := secretbox.New(cfg.Lottery.CodeKey)
	if err != nil {
		slog.Error("KUN_LOTTERY_CODE_KEY 无效, 兑换码托管已禁用 (抽奖其余功能不受影响)", "error", err)
	}
	if lotteryBox == nil {
		slog.Warn("KUN_LOTTERY_CODE_KEY 未设置; 抽奖将拒绝「系统托管兑换码」奖项, 而不是明文存码")
	}
	lotterySvc := lotteryService.NewLotteryService(
		lotteryRepository, userStateRepo, uc, notifier, lotteryBox)
	lotteryDrawer := lotteryService.NewLotteryDrawer(lotterySvc)
	pollDeadlines := pollService.NewDeadlines(pollRepo.NewPollRepository(database.PoolOf(db)), notifier)

	galgameCommunityPostRepo := galgameRepo.NewCommunityPostRepository(db)
	creatorSvc := galgameService.NewCreatorService(galgameRepo.NewRatingStore(db), galgameUserStatsSvc, uc)
	galgameContributorRepo := galgameRepo.NewGalgameContributorRepository(db)
	galgamePlaytimeSvc := galgameService.NewPlaytimeService(gc, catalogCli)
	galgameClaimSync := galgameService.NewGalgameClaimEventSync(catalogCli, galgameLocalRepo, rdb)
	galgameRevisionSync := galgameService.NewGalgameEditRevisionSync(catalogCli, gc, db, rdb)
	galgameContributorSync := galgameService.NewGalgameContributorSync(catalogCli, galgameContributorRepo, rdb)
	galgameMergeSync := galgameService.NewGalgameMergeSync(gc, galgameMergeRepo, rdb)
	galgameCatalogMirror := galgameService.NewGalgameCatalogMirror(gc, galgameLocalRepo, rdb, galgameMergeSync)
	workFate := func(ctx context.Context, workID int64) (string, error) {
		absence, appErr := gc.WorkAbsence(ctx, workID)
		switch {
		case appErr != nil:
			return "", appErr
		case absence.Deleted != nil:
			return galgameRepo.HeldDeleted, nil
		case absence.MovedTo != 0:
			return galgameRepo.HeldMerged, nil
		}
		return "", nil
	}
	ratingMirror := galgameService.NewRatingMirror(catalogCli, galgameRepo.NewRatingStore(db), rdb,
		append([]string{cfg.OAuth.ClientID}, cfg.Bearer.ClientIDs...)).
		WithWorkFate(workFate).
		WithCurrentRating(catalogCli.CurrentRating)
	heldRatingSweep := galgameService.NewHeldRatingSweep(uc, galgameRepo.NewRatingStore(db)).
		WithRestoredWorks(workFate, catalogCli.CurrentRating)
	galgames := galgame.New(galgame.Deps{
		Works: gc, Votes: catalogCli, Folders: catalogCli, Reader: catalogCli, Claims: catalogCli,
		Users: uc, Check: trustCheck, Scan: trustScan, StoreLinks: storeLinks, Moyu: moyuCli, Letmoe: letmoeCli,
		DB: db, Redis: rdb, CDN: cfg.NextMoeAPI.ImageCDNBase,
	})

	adminOverviewRepo := overviewRepo.NewOverviewRepository(database.PoolOf(db))
	adminPurgeRepo := purgeRepo.NewPurgeRepository(db)
	adminPurgeSvc := purge.NewPurgeService(adminPurgeRepo, uc, communityCli, catalogCli)
	adminRolePermRepo := permissionRepo.NewRolePermissionRepository(database.PoolOf(db))
	adminUserPermRepo := permissionRepo.NewUserPermissionRepository(database.PoolOf(db))
	adminPermSync := permissionService.NewPermissionOverrideSync(adminRolePermRepo, adminUserPermRepo)

	galgameCommentEnforcer := galgameService.NewGalgameCommentEnforcer(communityCli, galgameCommunityPostRepo)
	trustRegistry := enforce.Registry{
		"forum_topic": {
			Hide: func(ctx context.Context, id int) error {
				return topicRepository.UpdateFields(ctx, id, map[string]any{"status": 1, "hidden_by": "trust"})
			},
			Remove: func(ctx context.Context, id int) error {
				return topicRepository.UpdateFields(ctx, id, map[string]any{"status": 1, "hidden_by": "trust"})
			},
			AuthorID: func(ctx context.Context, id int) (int, error) {
				t, err := topicRepository.FindByID(ctx, id)
				if err != nil {
					return 0, nil
				}
				return t.UserID, nil
			},
		},
		"forum_reply": {
			Hide:   func(ctx context.Context, id int) error { return replyRepository.SetStatus(ctx, id, 1) },
			Remove: topicRemovals.Reply,
			AuthorID: func(ctx context.Context, id int) (int, error) {
				r, err := replyRepository.FindByID(ctx, id)
				if err != nil {
					return 0, nil
				}
				return r.UserID, nil
			},
		},
		"forum_comment": {
			Hide:   func(ctx context.Context, id int) error { return topicCommentRepo.SetStatus(ctx, id, 1) },
			Remove: topicRemovals.Comment,
			AuthorID: func(ctx context.Context, id int) (int, error) {
				c, err := topicCommentRepo.FindCommentByID(ctx, id)
				if err != nil {
					return 0, nil
				}
				return c.UserID, nil
			},
		},
		"galgame_comment": {
			Hide:     galgameCommentEnforcer.Tombstone,
			Remove:   galgameCommentEnforcer.Tombstone,
			AuthorID: galgameCommentEnforcer.AuthorID,
		},
	}
	trustEnforce := enforce.NewService(database.PoolOf(db), trustRegistry, nil)

	stickersV1 := stickerapiv1.New(stickerCli, imageMetaResolve(imageMeta), cfg.NextMoeAPI.ImageCDNBase)
	var stickerPackRefresh func()
	if stickerCli.Configured() {
		stickerPackRefresh = stickersV1.Refresh
	}

	topicAI := ai.NewTopicAI(aiclient.New(cfg.AI.BaseURL, cfg.AI.Token), settings, aiRepo.NewAIRepository(database.PoolOf(db)))

	app := &App{
		DB: db, Redis: rdb, Config: cfg, OAuthClient: oauthClient,
		Settings:             settings,
		TopicAI:              topicAI,
		UserState:            userStateRepo,
		TrustCheck:           trustCheck,
		TrustScan:            trustScan,
		Notifier:             notifier,
		Messages:             messageSvc,
		UserClient:           uc,
		UserService:          userService,
		CreatorService:       creatorSvc,
		Authn:                authn,
		ImageMeta:            imageMetaResolve(imageMeta),
		Galgame:              galgames,
		GalgameEntityV1:      entityapiv1.New(gc, db, cfg.NextMoeAPI.ImageCDNBase),
		GalgameCalendarV1:    calendarapiv1.New(gc, db, cfg.NextMoeAPI.ImageCDNBase),
		GalgameWalkthroughV1: walkthroughapiv1.New(gc),
		GalgameRatingV1:      newRatingV1(db, gc, uc, trustCheck, trustScan, galgamePlaytimeSvc, catalogCli, ratingMirror, galgames.Reader.ForgetMyPlaytimes, cfg.NextMoeAPI.ImageCDNBase),
		QuizCatalog:          gc,
		ResourceCatalog:      gc,
		ResourceClaim: func(ctx context.Context, token string, workID int64) *errors.AppError {
			if catalogCli == nil || !catalogCli.Configured() {
				return nil
			}
			_, err := galgameService.AdoptAndPublish(ctx, catalogCli, token, workID)
			return err
		},
		ResourceChecker:    linkChecker,
		StoreLinks:         storeLinks,
		TrustV1:            trustapiv1.New(trustCli, uc, cfg.Trust.Site, cfg.NextMoeAPI.ImageCDNBase),
		WallV1:             newWallV1(db, communityCli, uc, gc, catalogCli, imageMetaResolve(imageMeta), cfg.NextMoeAPI.ImageCDNBase),
		Community:          communityCli,
		ContributedWorkIDs: galgameUserStatsSvc.ContributedWorkIDs,
		ActivityV1:         newActivityV1(db, gc, uc, communityCli, imageMetaResolve(imageMeta), cfg.NextMoeAPI.ImageCDNBase).WithCollections(galgames.Collections.CollectionSummariesByID),
		OAuthHandler:       authHandler.NewOAuthHandler(authService, cfg.Server.Mode == "prod", communityBooster),
		LotteryService:     lotterySvc,
		OverviewV1:         overviewapiv1.New(adminOverviewRepo, nil),
		AdminPurge:         adminPurgeSvc,
		TrustHandler:       trustHandler.NewTrustHandler(trustEnforce, cfg.Trust.CallbackSecret),
		NewsV1:             newsapiv1.New(newsCli, uc, imageMetaResolve(imageMeta), cfg.NextMoeAPI.ImageCDNBase).WithContent(&content.Converter{CDNBase: cfg.NextMoeAPI.ImageCDNBase, SiteBase: httpapi.SiteOrigin, Images: imageMetaResolve(imageMeta)}).WithSubmissions(catalogCli, trustCheck),
		ImagesV1:           imageapiv1.New(imgCli, catalogCli, db, cfg.NextMoeAPI.ImageCDNBase),
		StickersV1:         stickersV1,
		Artifact:           artCli,
		CronStop: cronPkg.Start(db, rdb, imgCli, cronPkg.Jobs{
			GalgameClaimSync:           galgameClaimSync.Run,
			GalgameRevisionSync:        galgameRevisionSync.Run,
			GalgameContributorSync:     galgameContributorSync.Run,
			GalgameCatalogMirror:       galgameCatalogMirror.RunMirror,
			GalgameCatalogMirrorVerify: galgameCatalogMirror.RunVerify,
			GalgameMergeSync:           galgameMergeSync.Run,
			RatingMirror:               ratingMirror.Run,
			HeldRatingSweep:            heldRatingSweep.Run,
			DlsiteCampaignRefresh:      storeLinks.RefreshCampaign,
			LotteryDeadlines:           lotteryDrawer.Run,
			PollDeadlines:              func() { pollDeadlines.Sweep(context.Background()) },
			UserPurgeArchiveExpiry:     expirePurgeArchive(adminPurgeRepo),
			StickerPackRefresh:         stickerPackRefresh,
			NotificationRetention:      expireReadNotifications(messageRepository, func() int { return settings.Int(setting.NotificationRetentionDays) }),
			TopicAISweep:               topicAI.Sweep,
		}),
		StoreLinkStop:       storeLinks.Start(),
		Platform:            platform,
		PlatformStop:        platform.Start(),
		CommunityNotifyStop: communitynotify.New(communityCli, messageRepository, anchorResolver, rdb).Start(),
	}
	app.LetmoeChangesStop = galgames.Partners.StartLetmoeChanges()
	app.ActivityV1.WithEntities(app.entityResolver(cfg.NextMoeAPI.ImageCDNBase))
	app.ActivityPushStop = startActivityPush(db, communityCli, app.ActivityV1, cfg.OAuth.RedirectURI)
	app.AnchorPresentationStop = startAnchorPresentations(db, communityCli, uc, gc, cfg.NextMoeAPI.ImageCDNBase, cfg.OAuth.RedirectURI)

	if err := adminPermSync.Load(context.Background()); err != nil {
		slog.Warn("加载权限覆盖失败, 暂时沿用编译期基线", "error", err)
	}
	app.RolePermStop = adminPermSync.StartRefresher(60 * time.Second)

	app.Fiber = newFiber()

	workHydrator := workrepr.NewHydrator(gc, db, cfg.NextMoeAPI.ImageCDNBase)
	app.RankingV1 = rankingapiv1.New(rankingRepo.NewRankingRepository(database.PoolOf(db)), uc, gc, app.newTopicV1(), cfg.NextMoeAPI.ImageCDNBase).
		WithRatedWorks(gc, workHydrator)
	app.SearchV1 = searchapiv1.New(searchapiv1.Deps{
		Repo: searchRepo.NewSearchRepository(database.PoolOf(db)), Topics: app.newTopicV1(), Users: uc, Galgame: gc,
		Works:     workHydrator,
		Community: communityCli, Anchors: anchorResolver, CDN: cfg.NextMoeAPI.ImageCDNBase,
	})
	app.AgentMCP = app.newAgentMCP()
	app.setupRoutes()
	return app
}

// The image service caps one file at 10 MiB for this client. Without room for
// the multipart framing, a 10 MiB image was refused as a 10 MiB body.
const bodyLimit = 10*1024*1024 + 64*1024

func newFiber() *fiber.App {
	f := fiber.New(fiber.Config{
		ErrorHandler:   globalErrorHandler,
		BodyLimit:      bodyLimit,
		ReadBufferSize: 16 * 1024,
		// Without Immutable, c.Params/c.Query/c.Get/c.Cookies/c.Body alias
		// fasthttp's request buffer, which the next request reuses. moyu kept a
		// c.Cookies session ID in a background refresh and wrote one reader's
		// session over another's (2026-10-22); here a huma path param went into
		// the async trust scan. c.Bind() Query/Form/Header/Cookie binders ignore
		// this flag: clone those fields before they outlive the handler.
		Immutable: true,
	})
	f.Use(recover.New())
	return f
}

func globalErrorHandler(c fiber.Ctx, err error) error {
	if httpapi.IsV1Path(c.Path()) {
		return httpapi.WriteFiberError(c, err)
	}
	if appErr, ok := err.(*errors.AppError); ok {
		return response.Error(c, appErr)
	}
	// Every retired legacy route reached here as Fiber's 404 and went out as a
	// 500 with an ERROR line: a browser tab still running an old bundle filled
	// the log after each retirement, and its reader was told the server broke.
	if fe, ok := err.(*fiber.Error); ok && fe.Code < fiber.StatusInternalServerError {
		return response.Error(c, errors.New(errors.CodeBiz, "页面版本已过期，请刷新页面后重试", fe.Code))
	}
	slog.Error("未处理的错误", "error", err.Error(), "path", c.Path(), "method", c.Method())
	return response.Error(c, errors.ErrInternal("服务器内部错误"))
}

func imageMetaResolve(r *imageclient.MetaResolver) func([]string) map[string]imageclient.ImageMeta {
	if r == nil {
		return nil
	}
	return r.Resolve
}
