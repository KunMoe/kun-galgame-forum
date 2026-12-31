package app

import (
	"net/http"

	"kun-galgame-api/internal/platform/agentmcp"
	appreleaseapiv1 "kun-galgame-api/internal/platform/apprelease/apiv1"
	docapiv1 "kun-galgame-api/internal/platform/doc/apiv1"
	docRepo "kun-galgame-api/internal/platform/doc/repository"
	"kun-galgame-api/internal/platform/envconfig"
	envconfigapiv1 "kun-galgame-api/internal/platform/envconfig/apiv1"
	friendlinkapiv1 "kun-galgame-api/internal/platform/friendlink/apiv1"
	friendRepo "kun-galgame-api/internal/platform/friendlink/repository"
	searchRepo "kun-galgame-api/internal/platform/search/repository"
	settingapiv1 "kun-galgame-api/internal/platform/setting/apiv1"
	toolsetapiv1 "kun-galgame-api/internal/platform/toolset/apiv1"
	toolsetRepo "kun-galgame-api/internal/platform/toolset/repository"
	topicRepo "kun-galgame-api/internal/platform/topic/repository"
	updateapiv1 "kun-galgame-api/internal/platform/update/apiv1"
	updateRepo "kun-galgame-api/internal/platform/update/repository"
	websiteapiv1 "kun-galgame-api/internal/platform/website/apiv1"
	websiteRepo "kun-galgame-api/internal/platform/website/repository"
	"kun-galgame-api/pkg/config"
	"kun-galgame-api/pkg/oauthclient"
)

func (a *App) newDocs() *docapiv1.Service {
	if !a.serves() {
		return nil
	}
	return docapiv1.New(docRepo.NewDocRepository(a.Pool), a.UserClient, a.contentConverter(), a.ImageMeta, a.cdn())
}

func (a *App) newWebsites() *websiteapiv1.Service {
	return websiteapiv1.New(websiteRepo.NewStore(a.Pool), a.UserClient, a.ImageMeta, a.cdn())
}

func (a *App) newToolsets() *toolsetapiv1.Service {
	if !a.serves() {
		return nil
	}
	return toolsetapiv1.New(toolsetRepo.NewStore(a.Pool), a.UserClient, a.contentConverter(),
		a.TrustCheck, a.TrustScan, a.Artifact, a.Award, a.cdn())
}

func (a *App) newUpdates() *updateapiv1.Service {
	return updateapiv1.New(updateRepo.NewStore(a.Pool), a.UserClient, a.TrustCheck, a.TrustScan, a.cdn())
}

func (a *App) newFriendLinks() *friendlinkapiv1.Service {
	if a.Pool == nil {
		return nil
	}
	return friendlinkapiv1.New(friendRepo.NewFriendLinkRepository(a.Pool), a.ImageMeta, a.cdn())
}

func (a *App) newAppReleases() *appreleaseapiv1.Service { return appreleaseapiv1.New(a.Settings) }

func (a *App) newSettings() *settingapiv1.Service {
	if a.Pool == nil {
		return nil
	}
	return settingapiv1.New(a.Settings, a.Config.AI.BaseURL != "" && a.Config.AI.Token != "", a.Platform)
}

func (a *App) newEnvConfig() *envconfigapiv1.Service {
	if a.Pool == nil {
		return nil
	}
	return envconfigapiv1.New(envconfig.New(a.Pool, config.StoreKey()), a.UserClient, a.cdn())
}

func (a *App) newAgentMCP(topics agentmcp.Topics) http.Handler {
	return agentmcp.Handler(agentmcp.Deps{
		// The agent forwards the token the forum's web session holds, which the OP
		// issued to the web client rather than to any App client.
		Verifier: oauthclient.NewAccessTokenVerifier(oauthclient.NewJWKS(a.Config.Bearer.JWKSURL), a.Config.Bearer.Issuer, a.ownClients()),
		Profiles: a.OAuthClient,
		Search:   searchRepo.NewSearchRepository(a.Pool),
		Topics:   topics,
		Rows:     topicRepo.NewTopicRepository(a.Pool),
		Taxonomy: topicRepo.NewTopicTaxonomyRepository(a.Pool),
		Replies:  topicRepo.NewReplyRepository(a.Pool),
		Users:    a.UserClient,
		API:      agentmcp.NewForumAPI("http://127.0.0.1:" + a.Config.Server.Port + "/api/v1"),
	})
}
