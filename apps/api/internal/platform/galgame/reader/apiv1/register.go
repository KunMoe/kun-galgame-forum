package apiv1

import (
	"net/http"

	"kun-galgame-api/internal/infrastructure/httpapi"

	"github.com/danielgtaylor/huma/v2"
)

func (s *Service) Register(api huma.API) {
	tag := []string{"me"}

	huma.Register(api, httpapi.Required(huma.Operation{
		OperationID: "getMyCompanyFollow",
		Method:      http.MethodGet,
		Path:        "/me/followed-companies/{company_id}",
		Summary:     "Whether the caller follows a company",
		Description: "Reads the caller's follow of this company. A company the caller does not follow is 200 with is_following false, not 404.",
		Tags:        tag,
		Middlewares: huma.Middlewares{httpapi.WithAccessToken},
		Responses: httpapi.ProblemResponses(map[int]string{
			401: "MISSING_CREDENTIAL when the request has no credentials; INVALID_CREDENTIAL when the session has no OAuth access token or catalog rejects it.",
			403: "SCOPE_REQUIRED; ACCOUNT_BANNED.",
			503: "SERVICE_UNAVAILABLE when the catalog cannot be reached.",
		}),
	}), s.getMyCompanyFollow)

	huma.Register(api, httpapi.Required(huma.Operation{
		OperationID: "putMyCompanyFollow",
		Method:      http.MethodPut,
		Path:        "/me/followed-companies/{company_id}",
		Summary:     "Follow a company",
		Description: "Follows the company. Repeating the follow changes nothing. The response is is_following true.",
		Tags:        tag,
		Middlewares: huma.Middlewares{httpapi.WithAccessToken},
		Responses: httpapi.ProblemResponses(map[int]string{
			401: "MISSING_CREDENTIAL when the request has no credentials; INVALID_CREDENTIAL when the session has no OAuth access token or catalog rejects it.",
			403: "SCOPE_REQUIRED; ACCOUNT_BANNED.",
			404: "NOT_FOUND when catalog does not know the company, including an id that was merged away.",
			422: "VALIDATION_FAILED when the account already follows as many companies as catalog allows.",
			503: "SERVICE_UNAVAILABLE when the catalog cannot be reached.",
		}),
	}), s.putMyCompanyFollow)

	huma.Register(api, httpapi.Required(huma.Operation{
		OperationID: "deleteMyCompanyFollow",
		Method:      http.MethodDelete,
		Path:        "/me/followed-companies/{company_id}",
		Summary:     "Unfollow a company",
		Description: "Withdraws the caller's follow of this company. Repeating the unfollow is 200 with is_following false.",
		Tags:        tag,
		Middlewares: huma.Middlewares{httpapi.WithAccessToken},
		Responses: httpapi.ProblemResponses(map[int]string{
			401: "MISSING_CREDENTIAL when the request has no credentials; INVALID_CREDENTIAL when the session has no OAuth access token or catalog rejects it.",
			403: "SCOPE_REQUIRED; ACCOUNT_BANNED.",
			503: "SERVICE_UNAVAILABLE when the catalog cannot be reached.",
		}),
	}), s.deleteMyCompanyFollow)

	huma.Register(api, httpapi.Required(huma.Operation{
		OperationID: "listMyFollowedCompanies",
		Method:      http.MethodGet,
		Path:        "/me/followed-companies",
		Summary:     "List the caller's followed companies",
		Description: "A page-number collection of the companies the caller follows, newest follow first. A company catalog no longer renders is dropped from this page's items and from total.",
		Tags:        tag,
		Middlewares: huma.Middlewares{httpapi.WithAccessToken},
		Responses: httpapi.ProblemResponses(map[int]string{
			400: "LIMIT_TOO_LARGE or INVALID_PARAMETER when page × limit is too deep.",
			401: "MISSING_CREDENTIAL when the request has no credentials; INVALID_CREDENTIAL when the session has no OAuth access token or catalog rejects it.",
			403: "SCOPE_REQUIRED; ACCOUNT_BANNED.",
			503: "SERVICE_UNAVAILABLE when the catalog cannot be reached.",
		}),
	}), s.listMyFollowedCompanies)

	huma.Register(api, httpapi.ProfileGated(httpapi.Optional(huma.Operation{
		OperationID: "listUserFollowedCompanies",
		Method:      http.MethodGet,
		Path:        "/users/{user_id}/followed-companies",
		Summary:     "List a user's followed companies",
		Description: "A page-number collection of the companies a user follows, newest follow first, in the shape of listMyFollowedCompanies. " +
			"Followed companies are private on every NextMoe site until the user makes them public; the user always reads their own.",
		Tags:        []string{"users"},
		Middlewares: huma.Middlewares{httpapi.WithAccessToken},
		Responses: httpapi.ProblemResponses(map[int]string{
			400: "LIMIT_TOO_LARGE or INVALID_PARAMETER when page × limit is too deep.",
			401: "INVALID_CREDENTIAL for a bad Bearer.",
			403: "ACCOUNT_BANNED when the caller's account is banned. FOLLOWED_COMPANIES_PRIVATE when the user has not made them public and the caller is not that user.",
			404: "NOT_FOUND when the account does not exist or is not renderable.",
			503: "SERVICE_UNAVAILABLE when the catalog or the account service cannot be reached.",
		}),
	}), "user_id"), s.listUserFollowedCompanies)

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
	}), s.listMyWorks)

	huma.Register(api, httpapi.Required(huma.Operation{
		OperationID: "putWorkPlaytime",
		Method:      http.MethodPut,
		Path:        "/works/{work_id}/playtime",
		Summary:     "Set the caller's playtime on a work",
		Description: "Writes minutes and/or play_state. At least one field is required. play_state done writes a finish with the completion unstated. minutes 0 withdraws the duration without deleting the row.",
		Tags:        []string{"works"},
		Middlewares: huma.Middlewares{httpapi.WithAccessToken},
		Responses: httpapi.ProblemResponses(map[int]string{
			403: "SCOPE_REQUIRED; ACCOUNT_BANNED.",
			404: "NOT_FOUND when the work does not exist or is hidden.",
			422: "VALIDATION_FAILED when both fields are omitted, minutes is outside 0–60000, or play_state is unknown.",
			503: "SERVICE_UNAVAILABLE when the catalog cannot be reached.",
		}),
	}), s.putWorkPlaytime)

	huma.Register(api, httpapi.Required(huma.Operation{
		OperationID: "deleteWorkPlaytime",
		Method:      http.MethodDelete,
		Path:        "/works/{work_id}/playtime",
		Summary:     "Withdraw the caller's playtime on a work",
		Description: "Deletes the playtime this site reported for the caller on this work and clears the work-state. Repeating the delete is 200. The response is read back from catalog, so minutes another app reported can remain.",
		Tags:        []string{"works"},
		Middlewares: huma.Middlewares{httpapi.WithAccessToken},
		Responses: httpapi.ProblemResponses(map[int]string{
			403: "SCOPE_REQUIRED; ACCOUNT_BANNED.",
			404: "NOT_FOUND when the work does not exist or is hidden.",
			503: "SERVICE_UNAVAILABLE when the catalog cannot be reached.",
		}),
	}), s.deleteWorkPlaytime)

	sourceErrors := map[int]string{
		403: "SCOPE_REQUIRED; ACCOUNT_BANNED; PERMISSION_REQUIRED when catalog answers the caller's app is not a first-party site client.",
		404: "NOT_FOUND when the work does not exist or is hidden.",
		503: "SERVICE_UNAVAILABLE when the catalog cannot be reached.",
	}

	huma.Register(api, httpapi.Required(huma.Operation{
		OperationID: "listWorkPlaytimeSources",
		Method:      http.MethodGet,
		Path:        "/works/{work_id}/playtime/sources",
		Summary:     "List every app's playtime report on a work",
		Description: "One item per app that reported the caller's minutes on this work, most minutes first. The work's playtime is the most any of them reported, " +
			"and is_self marks the row this site reported. Empty when nothing is recorded.",
		Tags:        []string{"works"},
		Middlewares: huma.Middlewares{httpapi.WithAccessToken},
		Responses:   httpapi.ProblemResponses(sourceErrors),
	}), s.listWorkPlaytimeSources)

	huma.Register(api, httpapi.Required(huma.Operation{
		OperationID: "deleteWorkPlaytimeSource",
		Method:      http.MethodDelete,
		Path:        "/works/{work_id}/playtime/sources/{client}",
		Summary:     "Delete one app's playtime report on a work",
		Description: "Deletes the minutes the named app reported for the caller, whichever app that is. The response is read back from catalog: the most any remaining app reported.",
		Tags:        []string{"works"},
		Middlewares: huma.Middlewares{httpapi.WithAccessToken},
		Responses: httpapi.ProblemResponses(map[int]string{
			403: sourceErrors[403],
			404: "NOT_FOUND when the work does not exist or is hidden, or that app reported nothing on it.",
			503: sourceErrors[503],
		}),
	}), s.deleteWorkPlaytimeSource)

	huma.Register(api, httpapi.Required(huma.Operation{
		OperationID: "deleteWorkPlaytimeSources",
		Method:      http.MethodDelete,
		Path:        "/works/{work_id}/playtime/sources",
		Summary:     "Delete every app's playtime report on a work",
		Description: "Deletes the caller's minutes on this work from every app that reported them; the play state stays. Repeating it is 200 with minutes 0.",
		Tags:        []string{"works"},
		Middlewares: huma.Middlewares{httpapi.WithAccessToken},
		Responses:   httpapi.ProblemResponses(sourceErrors),
	}), s.deleteWorkPlaytimeSources)

	huma.Register(api, httpapi.Required(huma.Operation{
		OperationID: "listMyTagBlocks",
		Method:      http.MethodGet,
		Path:        "/me/blocked-tags",
		Summary:     "List the caller's blocked tags",
		Description: "Every tag the caller blocked, newest first, at most 100. Items carry ids only. Lists apply them when the client sends the tree ids in exclude_tag_trees and the exact ids in exclude_tag_ids; the server applies none of them by itself.",
		Tags:        []string{"me"},
		Middlewares: huma.Middlewares{httpapi.WithAccessToken},
		Responses: httpapi.ProblemResponses(map[int]string{
			503: "SERVICE_UNAVAILABLE when the catalog cannot be reached.",
		}),
	}), s.listMyTagBlocks)

	huma.Register(api, httpapi.Required(huma.Operation{
		OperationID: "getMyTagBlock",
		Method:      http.MethodGet,
		Path:        "/me/blocked-tags/{tag_id}",
		Summary:     "Get the caller's block on one tag",
		Description: "The caller's block on this tag.",
		Tags:        []string{"me"},
		Middlewares: huma.Middlewares{httpapi.WithAccessToken},
		Responses: httpapi.ProblemResponses(map[int]string{
			404: "NOT_FOUND when the caller has not blocked this tag.",
			503: "SERVICE_UNAVAILABLE when the catalog cannot be reached.",
		}),
	}), s.getMyTagBlock)

	huma.Register(api, httpapi.Required(huma.Operation{
		OperationID: "putMyTagBlock",
		Method:      http.MethodPut,
		Path:        "/me/blocked-tags/{tag_id}",
		Summary:     "Block a tag",
		Description: "Blocks the tag, or changes the mode of an existing block. mode defaults to tree. At most 100 blocked tags.",
		Tags:        []string{"me"},
		Middlewares: huma.Middlewares{httpapi.WithAccessToken},
		Responses: httpapi.ProblemResponses(map[int]string{
			404: "NOT_FOUND when the tag does not exist.",
			422: "VALIDATION_FAILED when the caller already blocks 100 tags.",
			503: "SERVICE_UNAVAILABLE when the catalog cannot be reached.",
		}),
	}), s.putMyTagBlock)

	huma.Register(api, httpapi.Required(huma.Operation{
		OperationID:   "deleteMyTagBlock",
		Method:        http.MethodDelete,
		Path:          "/me/blocked-tags/{tag_id}",
		Summary:       "Unblock a tag",
		DefaultStatus: http.StatusNoContent,
		Description:   "Removes the block. Unblocking a tag that is not blocked changes nothing.",
		Tags:          []string{"me"},
		Middlewares:   huma.Middlewares{httpapi.WithAccessToken},
		Responses: httpapi.ProblemResponses(map[int]string{
			503: "SERVICE_UNAVAILABLE when the catalog cannot be reached.",
		}),
	}), s.deleteMyTagBlock)

	huma.Register(api, httpapi.Required(huma.Operation{
		OperationID: "listMyPlaytimes",
		Method:      http.MethodGet,
		Path:        "/me/playtimes",
		Summary:     "List the caller's playtimes",
		Description: "A page-number collection of the caller's playtimes. Totals use the same predicate as items, including include_nsfw.",
		Tags:        []string{"me"},
		Middlewares: huma.Middlewares{httpapi.WithAccessToken},
		Responses: httpapi.ProblemResponses(map[int]string{
			400: "LIMIT_TOO_LARGE or INVALID_PARAMETER when page × limit is too deep.",
			403: "SCOPE_REQUIRED; ACCOUNT_BANNED.",
			503: "SERVICE_UNAVAILABLE when the catalog cannot be reached.",
		}),
	}), s.listMyPlaytimes)

	huma.Register(api, httpapi.ProfileGated(httpapi.Optional(huma.Operation{
		OperationID: "listUserWorkRecords",
		Method:      http.MethodGet,
		Path:        "/users/{user_id}/work-records",
		Summary:     "List a user's play records",
		Description: "A cursor collection of a user's works, each with the user's play state, playtime and rating, in sort order (default: newest change first). " +
			"record=state, the default, lists the works with a play state; record=playtime adds works with only a playtime, and record=any works with only a rating too. " +
			"Play records are public on every NextMoe site unless the user turns them off; " +
			"the user always reads their own. state_counts comes with the first page and ignores the state filter, so one request fills a row of tabs.",
		Tags:        []string{"users"},
		Middlewares: huma.Middlewares{httpapi.WithAccessToken},
		Responses: httpapi.ProblemResponses(map[int]string{
			400: "UNKNOWN_ENUM_VALUE for an unknown state, record or sort; INVALID_PARAMETER for state=none under record=state; INVALID_CURSOR, including a cursor from another user, state, record, sort or include_nsfw; LIMIT_TOO_LARGE.",
			401: "INVALID_CREDENTIAL for a bad Bearer.",
			403: "ACCOUNT_BANNED when the caller's account is banned. PLAY_RECORDS_PRIVATE when the user keeps their play records private and the caller is not that user.",
			404: "NOT_FOUND when the account does not exist or is not renderable.",
			503: "SERVICE_UNAVAILABLE when the catalog or the account service cannot be reached.",
		}),
	}), "user_id"), s.listUserWorkRecords)

	huma.Register(api, httpapi.Required(huma.Operation{
		OperationID: "getMyPrivacySettings",
		Method:      http.MethodGet,
		Path:        "/me/privacy-settings",
		Summary:     "Get the caller's privacy switches",
		Description: "The switches are stored by NextMoe and shared by every NextMoe site.",
		Tags:        []string{"me"},
		Middlewares: huma.Middlewares{httpapi.WithAccessToken},
		Responses: httpapi.ProblemResponses(map[int]string{
			403: "ACCOUNT_BANNED.",
			503: "SERVICE_UNAVAILABLE when the catalog cannot be reached.",
		}),
	}), s.getMyPrivacySettings)

	huma.Register(api, httpapi.Required(huma.Operation{
		OperationID: "updateMyPrivacySettings",
		Method:      http.MethodPatch,
		Path:        "/me/privacy-settings",
		Summary:     "Change the caller's privacy switches",
		Description: "Partial update: only the switches sent change. An empty body is VALIDATION_FAILED. " +
			"Turning is_play_records_public off makes listUserWorkRecords answer PLAY_RECORDS_PRIVATE to everyone but the caller, here and on every other NextMoe site. " +
			"listUserFollowedCompanies answers FOLLOWED_COMPANIES_PRIVATE to everyone but the caller until is_followed_companies_public is turned on.",
		Tags:        []string{"me"},
		Middlewares: huma.Middlewares{httpapi.WithAccessToken},
		Responses: httpapi.ProblemResponses(map[int]string{
			403: "ACCOUNT_BANNED.",
			422: "VALIDATION_FAILED when the body sends no switch.",
			503: "SERVICE_UNAVAILABLE when the catalog cannot be reached.",
		}),
	}), s.updateMyPrivacySettings)

	huma.Register(api, httpapi.ProfileGated(httpapi.Optional(huma.Operation{
		OperationID: "getUserPlaytimeTotal",
		Method:      http.MethodGet,
		Path:        "/users/{user_id}/playtime-total",
		Summary:     "Get a user's total playtime",
		Description: "The total playtime a user has recorded across NextMoe, under the same privacy switch as listUserWorkRecords: " +
			"public unless the user turns play records off, and always readable by the user.",
		Tags:        []string{"users"},
		Middlewares: huma.Middlewares{httpapi.WithAccessToken},
		Responses: httpapi.ProblemResponses(map[int]string{
			401: "INVALID_CREDENTIAL for a bad Bearer.",
			403: "ACCOUNT_BANNED when the caller's account is banned. PLAY_RECORDS_PRIVATE when the user keeps their play records private and the caller is not that user.",
			404: "NOT_FOUND when the account does not exist or is not renderable.",
			503: "SERVICE_UNAVAILABLE when the catalog or the account service cannot be reached.",
		}),
	}), "user_id"), s.getUserPlaytimeTotal)
}
