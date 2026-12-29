package app

import (
	"net/http"

	"kun-galgame-api/internal/infrastructure/database"
	"kun-galgame-api/internal/platform/agentmcp"
	"kun-galgame-api/internal/platform/auth/oauth"
	searchRepo "kun-galgame-api/internal/platform/search/repository"
	topicRepo "kun-galgame-api/internal/platform/topic/repository"
)

func (a *App) newAgentMCP() http.Handler {
	// The agent forwards the token the forum's web session holds, which the OP
	// issued to the web client rather than to any App client.
	clients := append([]string{a.Config.OAuth.ClientID}, a.Config.Bearer.ClientIDs...)
	return agentmcp.Handler(agentmcp.Deps{
		Verifier: oauth.NewAccessTokenVerifier(oauth.NewJWKS(a.Config.Bearer.JWKSURL), a.Config.Bearer.Issuer, clients),
		Profiles: a.OAuthClient,
		Search:   searchRepo.NewSearchRepository(database.PoolOf(a.DB)),
		Topics:   a.newTopicV1(),
		Rows:     topicRepo.NewTopicRepository(database.PoolOf(a.DB)),
		Taxonomy: topicRepo.NewTopicTaxonomyRepository(database.PoolOf(a.DB)),
		Replies:  topicRepo.NewReplyRepository(database.PoolOf(a.DB)),
		Users:    a.UserClient,
		API:      agentmcp.NewForumAPI("http://127.0.0.1:" + a.Config.Server.Port + "/api/v1"),
	})
}
