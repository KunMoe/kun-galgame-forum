package apiv1

import (
	"net/http"

	"kun-galgame-api/internal/infrastructure/httpapi"
	"kun-galgame-api/pkg/problem"

	"github.com/danielgtaylor/huma/v2"
)

func Register(svc *Service) func(huma.API) {
	return func(api huma.API) {
		huma.Register(api, httpapi.Public(huma.Operation{
			OperationID: "listWorkCollectedMonths",
			Method:      http.MethodGet,
			Path:        "/works/collected-months",
			Summary:     "List months that have collected works",
			Description: "Months in which the forum first listed a published work that has a resource, under the same population as GET /works with its default filters. " +
				"Years descend, months inside a year ascend. A query or scan failure is INTERNAL_ERROR, never an empty list.",
			Tags: []string{"works"},
			Responses: httpapi.ProblemResponses(map[int]string{
				400: "INVALID_PARAMETER when include_nsfw is not a boolean.",
			}),
		}), svc.listWorkCollectedMonths)

		huma.Register(api, httpapi.Public(huma.Operation{
			OperationID: "listWorks",
			Method:      http.MethodGet,
			Path:        "/works",
			Summary:     "List works on the forum",
			Description: "A page-number collection of published forum works. Default sort is resource_updated_desc, default limit 24. " +
				"NSFW works are excluded before paging unless include_nsfw=true; a work whose content_limit has not been synced yet counts as adult until it is. " +
				"Default pages require at least one forum resource; include_resourceless=true lists every published work. " +
				"Works whose original language is neither Japanese nor Chinese are left out unless include_all_original_languages=true. " +
				"An id catalog does not render is dropped with a warning, so a page may be shorter than limit; total still counts the SQL population.",
			Tags: []string{"works"},
			Responses: httpapi.ProblemResponses(map[int]string{
				400: "UNKNOWN_ENUM_VALUE, UNKNOWN_SORT, LIMIT_TOO_LARGE, or INVALID_PARAMETER when page × limit is too deep, a date or month is malformed, or a boolean or array is the wrong shape.",
				503: "SERVICE_UNAVAILABLE when the catalog cannot hydrate the page.",
			}),
		}), svc.listWorks)

		huma.Register(api, httpapi.Public(huma.Operation{
			OperationID: "listLibraryWorks",
			Method:      http.MethodGet,
			Path:        "/library-works",
			Summary:     "List works from the catalog library",
			Description: "A page-number collection from catalog's work search population. Default sort is popularity_desc, default limit 24. " +
				"q is optional. Forum resource-axis, host, collection-date and rating filters are not parameters of this collection. " +
				"Works whose original language is neither Japanese nor Chinese are left out unless include_all_original_languages=true. " +
				"An id catalog does not render is dropped with a warning, so a page may be shorter than limit; total still counts catalog's population.",
			Tags: []string{"works"},
			Responses: httpapi.ProblemResponses(map[int]string{
				400: "UNKNOWN_SORT, LIMIT_TOO_LARGE, or INVALID_PARAMETER when q is blank after trimming, a date is malformed, or page × limit is too deep.",
				503: "SERVICE_UNAVAILABLE when the catalog cannot be reached.",
			}),
		}), svc.listLibraryWorks)

		huma.Register(api, httpapi.Optional(huma.Operation{
			OperationID: "getWork",
			Method:      http.MethodGet,
			Path:        "/works/{work_id}",
			Summary:     "Get a work",
			Description: "Returns the work. Hidden or unknown works are NOT_FOUND; a merged work is ENTITY_MERGED with current_id; a deleted work is ENTITY_DELETED. " +
				"Local published is not required. include_nsfw=false strips adult tags. Each read adds one view without touching updated_at. " +
				"viewer is null for an anonymous caller.",
			Tags:        []string{"works"},
			Middlewares: huma.Middlewares{httpapi.WithAccessToken},
			Responses: httpapi.ProblemResponses(map[int]string{
				400: "INVALID_PARAMETER when include_nsfw is not a boolean.",
				404: "NOT_FOUND when the work does not exist or is hidden; ENTITY_MERGED when it was merged, with current_id.",
				410: "ENTITY_DELETED when the work was deleted, with deleted_reason and deleted_at. A restored work answers 200 again under the same id.",
				503: "SERVICE_UNAVAILABLE when the catalog or the account service cannot be reached.",
			}),
		}), svc.getWork)

		huma.Register(api, httpapi.Required(huma.Operation{
			OperationID: "putWorkLike",
			Method:      http.MethodPut,
			Path:        "/works/{work_id}/like",
			Summary:     "Like a work",
			Description: "Sets the caller's like. Liking again changes nothing. Liking one's own work is SELF_LIKE_FORBIDDEN.",
			Tags:        []string{"works"},
			Responses: httpapi.ProblemResponses(map[int]string{
				403: "SELF_LIKE_FORBIDDEN or ACCOUNT_BANNED.",
				404: "NOT_FOUND when the work does not exist or is hidden.",
				503: "SERVICE_UNAVAILABLE when the catalog, the account service or moemoepoint cannot be reached.",
			}),
		}), svc.putWorkLike)

		huma.Register(api, httpapi.Required(huma.Operation{
			OperationID: "deleteWorkLike",
			Method:      http.MethodDelete,
			Path:        "/works/{work_id}/like",
			Summary:     "Unlike a work",
			Description: "Clears the caller's like. Unliking when not liked changes nothing.",
			Tags:        []string{"works"},
			Responses: httpapi.ProblemResponses(map[int]string{
				403: "ACCOUNT_BANNED.",
				404: "NOT_FOUND when the work does not exist or is hidden.",
				503: "SERVICE_UNAVAILABLE when the catalog, the account service or moemoepoint cannot be reached.",
			}),
		}), svc.deleteWorkLike)

		huma.Register(api, httpapi.Required(huma.Operation{
			OperationID: "listMyWorks",
			Method:      http.MethodGet,
			Path:        "/me/works",
			Summary:     "Batch-read the caller's own state on works",
			Description: "Answers, for each work id named in work_ids, whether the caller liked it, and from catalog which of their collections hold it and their playtime and play state. " +
				"It is a batch read and is not paginated: work_ids is required, holds 1 to 100 ids. " +
				"An id catalog does not know or has hidden is missing, and is never sent to catalog's user plane. " +
				"library is null when catalog cannot be read for this caller (a quota, an outage, or a token without folder:read); has_liked is always answered.",
			Tags:        []string{"me"},
			Middlewares: huma.Middlewares{httpapi.WithAccessToken},
			Responses: httpapi.ProblemResponses(map[int]string{
				400: "INVALID_PARAMETER when work_ids is absent, empty, holds more than 100 ids, or holds something that is not a positive decimal integer.",
				403: "ACCOUNT_BANNED.",
				503: "SERVICE_UNAVAILABLE when the catalog cannot say which works exist.",
			}),
		}), svc.listMyWorks)

		huma.Register(api, httpapi.Required(huma.Operation{
			OperationID: "listMyCoverVotes",
			Method:      http.MethodGet,
			Path:        "/me/cover-votes",
			Summary:     "Batch-read the caller's cover votes",
			Description: "Answers, for each work id named in work_ids, which of its covers the caller voted for. " +
				"It is a batch read and is not paginated: work_ids is required, holds 1 to 100 ids. " +
				"An id catalog does not know or has hidden is missing. " +
				"A vote cast in another application can take up to 10 minutes to appear.",
			Tags:        []string{"me"},
			Middlewares: huma.Middlewares{httpapi.WithAccessToken},
			Responses: httpapi.ProblemResponses(map[int]string{
				400: "INVALID_PARAMETER when work_ids is absent, empty, holds more than 100 ids, or holds something that is not a positive decimal integer.",
				403: "SCOPE_REQUIRED when the token lacks catalog:edit; ACCOUNT_BANNED.",
				503: "SERVICE_UNAVAILABLE when the catalog cannot be reached.",
			}),
		}), svc.listMyCoverVotes)

		svc.registerUserPlane(api)
		svc.registerSubmissions(api)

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
		}), svc.listGalgameMoyuPatches)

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
		}), svc.listWorkLetmoeResources)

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
		}), svc.getLetmoeResource)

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
		}), svc.createLetmoeResourceDownload)
	}
}
