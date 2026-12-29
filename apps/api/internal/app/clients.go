package app

import (
	"log/slog"

	"kun-galgame-api/internal/platform/galgame/client"
	"kun-galgame-api/pkg/artifactclient"
	"kun-galgame-api/pkg/catalogclient"
	"kun-galgame-api/pkg/communityclient"
	"kun-galgame-api/pkg/config"
	"kun-galgame-api/pkg/imageclient"
	"kun-galgame-api/pkg/letmoeclient"
	"kun-galgame-api/pkg/linkcheck"
	"kun-galgame-api/pkg/moyuclient"
	"kun-galgame-api/pkg/newsclient"
	"kun-galgame-api/pkg/oauthclient"
	"kun-galgame-api/pkg/platformsettings"
	"kun-galgame-api/pkg/stickerclient"
	"kun-galgame-api/pkg/storeclient"
	"kun-galgame-api/pkg/trustclient"
	"kun-galgame-api/pkg/userclient"

	"github.com/redis/go-redis/v9"
)

// clients are the services the forum calls.
type clients struct {
	oauth     *oauthclient.Client
	users     *userclient.Client
	platform  *platformsettings.Client
	catalog   *catalogclient.Client
	works     *client.GalgameClient
	community *communityclient.Client
	trust     *trustclient.Client
	artifacts *artifactclient.Client
	news      *newsclient.Client
	stickers  *stickerclient.Client
	moyu      *moyuclient.Client
	letmoe    *letmoeclient.Client

	// These three are nil when they are not configured.
	images    *imageclient.Client
	imageMeta *imageclient.MetaResolver
	store     *storeclient.Client
	links     *linkcheck.Client
}

// configured says once, at start, which parts of the forum work in this
// deployment.
func configured(service string, ok bool, url, without string) {
	if ok {
		slog.Info(service+" client configured", "base_url", url)
		return
	}
	slog.Warn(service + " client NOT configured; " + without)
}

func newClients(cfg *config.Config, rdb *redis.Client) *clients {
	cdn := cfg.NextMoeAPI.ImageCDNBase
	c := &clients{
		oauth:    oauthclient.NewClient(cfg.OAuth),
		platform: platformsettings.New(cfg.OAuth.ServerURL, cfg.OAuth.ClientID, cfg.OAuth.ClientSecret),
		users: userclient.New(userclient.Config{
			BaseURL: cfg.OAuth.ServerURL, ClientID: cfg.OAuth.ClientID, ClientSecret: cfg.OAuth.ClientSecret, ImageCDNBase: cdn,
		}),
		works:   client.New(cfg.NextMoeAPI.BaseURL, cfg.NextMoeAPI.APIKey, cdn).WithRedis(rdb),
		catalog: catalogclient.New(catalogclient.Config{BaseURL: cfg.Catalog.BaseURL, AppKey: cfg.NextMoeAPI.APIKey}),
		community: communityclient.New(communityclient.Config{
			BaseURL: cfg.Community.BaseURL, ClientID: cfg.Community.ClientID, ClientSecret: cfg.Community.ClientSecret,
		}),
		trust: trustclient.New(trustclient.Config{
			BaseURL: cfg.Trust.BaseURL, ClientID: cfg.OAuth.ClientID, ClientSecret: cfg.OAuth.ClientSecret,
		}),
		artifacts: artifactclient.New(artifactclient.Config{
			BaseURL: cfg.ArtifactClient.BaseURL, ClientID: cfg.ArtifactClient.ClientID, ClientSecret: cfg.ArtifactClient.ClientSecret,
		}),
		news:     newsclient.New(newsclient.Config{BaseURL: cfg.NewsAPI.BaseURL, APIKey: cfg.NewsAPI.APIKey}),
		stickers: stickerclient.New(stickerclient.Config{BaseURL: cfg.StickerAPI.BaseURL, APIKey: cfg.StickerAPI.APIKey}),
		moyu:     moyuclient.New(moyuclient.Config{BaseURL: cfg.MoyuAPI.BaseURL, APIKey: cfg.MoyuAPI.APIKey}),
		letmoe:   letmoeclient.New(letmoeclient.Config{BaseURL: cfg.LetmoeAPI.BaseURL, APIKey: cfg.LetmoeAPI.APIKey}),
	}
	if cfg.ImageClient.ClientID != "" && cfg.ImageClient.ClientSecret != "" {
		c.images = imageclient.New(imageclient.Config{
			BaseURL: cfg.ImageClient.BaseURL, CDNBase: cdn,
			ClientID: cfg.ImageClient.ClientID, ClientSecret: cfg.ImageClient.ClientSecret,
		})
		c.imageMeta = c.images.NewMetaResolver(0)
		c.works.SetImageMetaResolver(c.imageMeta.Resolve)
	}
	if cfg.Dlsite.StoreConfigured() {
		c.store = storeclient.New(storeclient.Config{BaseURL: cfg.Dlsite.StoreAPIBase, APIKey: cfg.Dlsite.StoreAPIKey})
	}
	if cfg.LinkChecker.BaseURL != "" && cfg.LinkChecker.APIKey != "" {
		c.links = linkcheck.New(linkcheck.Config{
			BaseURL: cfg.LinkChecker.BaseURL, APIKey: cfg.LinkChecker.APIKey,
			CFAccessClientID: cfg.LinkChecker.CFAccessClientID, CFAccessClientSecret: cfg.LinkChecker.CFAccessClientSecret,
		})
	}

	configured("catalog service", c.catalog.AppConfigured(), cfg.Catalog.BaseURL,
		"galgame edit review returns 未启用 — set KUN_CATALOG_API_BASE + KUN_NEXTMOE_API_KEY")
	configured("community service", c.community.Configured(), cfg.Community.BaseURL,
		"comments degrade (reads empty / writes 503) — set KUN_COMMUNITY_API_BASE + OAuth creds")
	configured("trust service", c.trust.Configured(), cfg.Trust.BaseURL,
		"reporting returns 未启用 — set KUN_TRUST_BASE_URL + OAuth creds")
	configured("image service", c.images != nil, cfg.ImageClient.BaseURL,
		"image upload returns 未配置 — set OAUTH_CLIENT_ID / OAUTH_CLIENT_SECRET")
	configured("artifact service", c.artifacts.Configured(), cfg.ArtifactClient.BaseURL,
		"toolset upload returns 未配置 — set KUN_ARTIFACT_CLIENT_BASE_URL + OAuth creds")
	configured("news face", c.news.Configured(), cfg.NewsAPI.BaseURL,
		"/news returns 503 — set KUN_NEWS_API_KEY (scope news:read)")
	configured("sticker face", c.stickers.Configured(), cfg.StickerAPI.BaseURL,
		"/api/v1/sticker-packs returns 503 — set KUN_NEXTMOE_API_KEY or KUN_STICKER_API_KEY")
	configured("moyu patch face", c.moyu.Configured(), cfg.MoyuAPI.BaseURL,
		"the galgame patch tab stays hidden — set KUN_NEXTMOE_API_KEY or KUN_MOYU_API_KEY")
	configured("letmoe face", c.letmoe.Configured(), cfg.LetmoeAPI.BaseURL,
		"the galgame resource tab shows no letmoe downloads — set KUN_NEXTMOE_API_KEY or KUN_LETMOE_API_KEY")
	configured("link checker", c.links != nil, cfg.LinkChecker.BaseURL,
		"one report marks a resource expired — set LINK_CHECKER_BASE_URL / LINK_CHECKER_API_KEY")
	return c
}

// images looks up what the image service knows of a picture, nil without it.
func (c *clients) lookupImages() func([]string) map[string]imageclient.ImageMeta {
	if c.imageMeta == nil {
		return nil
	}
	return c.imageMeta.Resolve
}
