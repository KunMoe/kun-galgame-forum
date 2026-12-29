package apiv1

import (
	"net/http"

	"kun-galgame-api/internal/infrastructure/httpapi"
	"kun-galgame-api/pkg/problem"

	"github.com/danielgtaylor/huma/v2"
)

func (s *Service) Register(api huma.API) {
	huma.Register(api, httpapi.Public(huma.Operation{
		OperationID: "listWorkMoyuPatches",
		Method:      http.MethodGet,
		Path:        "/works/{work_id}/moyu-patches",
		Summary:     "List a work's patches on moyu",
		Description: "Lists the pages www.moyu.moe, the KUN Galgame patch site, holds for the work, each with its live resources. " +
			"Usually one page: moyu dedupes on the VNDB string, so a game that arrived under two spellings has two, and the page a reader should land on comes first. " +
			"The whole set in one response; it is never paged. An empty list means moyu has nothing for the work. " +
			"No download link, share code or password is carried; send a reader to web_url. " +
			"An answer may be up to 30 minutes old. NOT_FOUND when the work does not exist.",
		Tags: []string{"works"},
		Responses: map[string]*huma.Response{
			"503": {
				Description: "SERVICE_UNAVAILABLE: www.moyu.moe, the catalog or the account service cannot be reached.",
				Content: map[string]*huma.MediaType{
					problem.ContentType: {Schema: &huma.Schema{Ref: httpapi.ProblemRef}},
				},
			},
		},
	}), s.listGalgameMoyuPatches)

	huma.Register(api, httpapi.Public(huma.Operation{
		OperationID: "listWorkLetmoeResources",
		Method:      http.MethodGet,
		Path:        "/works/{work_id}/letmoe-resources",
		Summary:     "List a work's resources on letmoe",
		Description: "Lists the published download resources www.letmoe.com holds for the work, most recently changed first. " +
			"The whole set in one response; it is never paged. An empty list means letmoe has nothing for the work. " +
			"No download link, share code or password is carried; POST /letmoe-resources/{resource_id}/downloads issues them. " +
			"A change on letmoe shows here within about 15 seconds; a change letmoe's changes feed misses can take up to 2 hours. NOT_FOUND when the work does not exist.",
		Tags: []string{"works"},
		Responses: httpapi.ProblemResponses(map[int]string{
			503: "SERVICE_UNAVAILABLE: www.letmoe.com, the catalog or the account service cannot be reached.",
		}),
	}), s.listWorkLetmoeResources)

	huma.Register(api, httpapi.Public(huma.Operation{
		OperationID: "getLetmoeResource",
		Method:      http.MethodGet,
		Path:        "/letmoe-resources/{resource_id}",
		Summary:     "Get one letmoe resource",
		Description: "One published www.letmoe.com resource, without its download links. Not cached here.",
		Tags:        []string{"works"},
		Responses: httpapi.ProblemResponses(map[int]string{
			404: "NOT_FOUND when letmoe has no visible resource with this id.",
			503: "SERVICE_UNAVAILABLE: www.letmoe.com or the account service cannot be reached.",
		}),
	}), s.getLetmoeResource)

	huma.Register(api, httpapi.Public(huma.Operation{
		OperationID: "createLetmoeResourceDownload",
		Method:      http.MethodPost,
		Path:        "/letmoe-resources/{resource_id}/downloads",
		Summary:     "Issue download links for a letmoe resource",
		Description: "Returns a www.letmoe.com resource's download options: hosted files as direct links, off-site links with their share code and archive password, and merged downloads. " +
			"Counts one download on letmoe, so call it when a reader asks to download. Never cached. Anonymous callers may use it.",
		Tags: []string{"works"},
		Responses: httpapi.ProblemResponses(map[int]string{
			404: "NOT_FOUND when letmoe has no visible resource with this id.",
			503: "SERVICE_UNAVAILABLE: www.letmoe.com cannot be reached, or this forum's key lacks the letmoe:files scope.",
		}),
	}), s.createLetmoeResourceDownload)
}
