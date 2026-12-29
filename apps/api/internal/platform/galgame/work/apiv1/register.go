package apiv1

import (
	"net/http"

	"kun-galgame-api/internal/infrastructure/httpapi"

	"github.com/danielgtaylor/huma/v2"
)

func (s *Service) Register(api huma.API) {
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
	}), s.listWorkCollectedMonths)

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
	}), s.listWorks)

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
	}), s.listLibraryWorks)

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
	}), s.getWork)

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
	}), s.putWorkLike)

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
	}), s.deleteWorkLike)

	huma.Register(api, httpapi.Optional(huma.Operation{
		OperationID: "getWorkCover",
		Method:      http.MethodGet,
		Path:        "/works/{work_id}/covers/{cover_id}",
		Summary:     "Get a work cover",
		Description: "Returns one cover of the work. The cover must belong to the work. " +
			"A failure to read vote tallies answers vote_count=0 and has_voted=false with a warning, still 200.",
		Tags:        []string{"works"},
		Middlewares: huma.Middlewares{httpapi.WithAccessToken},
		Responses: httpapi.ProblemResponses(map[int]string{
			401: "INVALID_CREDENTIAL for a bad Bearer.",
			404: "NOT_FOUND when the work or cover does not exist or is hidden, or the cover does not belong to the work; ENTITY_MERGED when the work was merged.",
			410: "ENTITY_DELETED when the work was deleted.",
			503: "SERVICE_UNAVAILABLE when the catalog cannot be reached.",
		}),
	}), s.getWorkCover)

	huma.Register(api, httpapi.Required(huma.Operation{
		OperationID: "putWorkCoverVote",
		Method:      http.MethodPut,
		Path:        "/works/{work_id}/covers/{cover_id}/vote",
		Summary:     "Vote for a work cover",
		Description: "Sets the caller's vote on this cover. Voting again changes nothing. One ballot per work: a vote on another cover of the same work moves the ballot.",
		Tags:        []string{"works"},
		Middlewares: huma.Middlewares{httpapi.WithAccessToken},
		Responses: httpapi.ProblemResponses(map[int]string{
			403: "SCOPE_REQUIRED without catalog:edit; ACCOUNT_BANNED.",
			404: "NOT_FOUND when the work or cover does not exist or is hidden, or the cover does not belong to the work.",
			410: "ENTITY_DELETED when the work was deleted.",
			503: "SERVICE_UNAVAILABLE when the catalog or the vote store cannot be reached.",
		}),
	}), s.putWorkCoverVote)

	huma.Register(api, httpapi.Required(huma.Operation{
		OperationID: "deleteWorkCoverVote",
		Method:      http.MethodDelete,
		Path:        "/works/{work_id}/covers/{cover_id}/vote",
		Summary:     "Withdraw a work cover vote",
		Description: "Clears the caller's vote on this cover. Withdrawing when not voted changes nothing.",
		Tags:        []string{"works"},
		Middlewares: huma.Middlewares{httpapi.WithAccessToken},
		Responses: httpapi.ProblemResponses(map[int]string{
			403: "SCOPE_REQUIRED without catalog:edit; ACCOUNT_BANNED.",
			404: "NOT_FOUND when the work or cover does not exist or is hidden, or the cover does not belong to the work.",
			410: "ENTITY_DELETED when the work was deleted.",
			503: "SERVICE_UNAVAILABLE when the catalog or the vote store cannot be reached.",
		}),
	}), s.deleteWorkCoverVote)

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
	}), s.listMyCoverVotes)
}
