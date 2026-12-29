package apiv1

import (
	"net/http"
	"strconv"

	v1 "kun-galgame-api/internal/infrastructure/httpapi"
	"kun-galgame-api/pkg/problem"

	"github.com/danielgtaylor/huma/v2"
)

func problemResponses(byStatus map[int]string) map[string]*huma.Response {
	out := make(map[string]*huma.Response, len(byStatus))
	for status, desc := range byStatus {
		out[strconv.Itoa(status)] = &huma.Response{
			Description: desc,
			Content: map[string]*huma.MediaType{
				problem.ContentType: {Schema: &huma.Schema{Ref: v1.ProblemRef}},
			},
		}
	}
	return out
}

func Register(s *Service) func(huma.API) {
	return func(api huma.API) {
		huma.Register(api, v1.Required(huma.Operation{
			OperationID: "listMyAnnualRecaps",
			Method:      http.MethodGet,
			Path:        "/me/annual-recaps",
			Summary:     "List the caller's annual recaps",
			Description: "The years the caller has a recap for, newest first; one page holds them all. Recaps are made once after a year ends, for users who had been around for a while and did something that year. Empty for everyone else.",
			Tags:        []string{"users"},
		}), s.list)

		huma.Register(api, v1.Required(huma.Operation{
			OperationID: "getMyAnnualRecap",
			Method:      http.MethodGet,
			Path:        "/me/annual-recaps/{year}",
			Summary:     "Get the caller's recap of one year",
			Description: "The numbers were frozen when the recap was made. Names, titles and covers are read now.",
			Tags:        []string{"users"},
			Responses: problemResponses(map[int]string{
				404: "NOT_FOUND when the caller has no recap for that year.",
			}),
		}), s.get)

		huma.Register(api, v1.Required(huma.Operation{
			OperationID: "updateMyAnnualRecap",
			Method:      http.MethodPatch,
			Path:        "/me/annual-recaps/{year}",
			Summary:     "Publish or withdraw the caller's recap",
			Description: "A published recap is open to everyone at getAnnualRecap, under the caller's user id. A recap starts published, unless the caller shows their profile to signed-in users only.",
			Tags:        []string{"users"},
			Responses: problemResponses(map[int]string{
				404: "NOT_FOUND when the caller has no recap for that year.",
				422: "VALIDATION_FAILED when is_public is missing or not a boolean.",
			}),
		}), s.patch)

		registerOwner(api, s)
		registerRanking(api, s)

		huma.Register(api, v1.Public(huma.Operation{
			OperationID: "getAnnualRecap",
			Method:      http.MethodGet,
			Path:        "/annual-recaps/{user_id}",
			Summary:     "Get a user's published recap",
			Description: "The newest one the user has published, readable by anyone. It leaves out what the owner's own copy may hold: an NSFW best work, a topic that is NSFW or not open to everyone, and every game number of an owner who keeps their play records private.",
			Tags:        []string{"users"},
			Responses: problemResponses(map[int]string{
				404: "NOT_FOUND when the user has published no recap, and when their account is banned or gone.",
			}),
		}), s.shared)
	}
}

func registerOwner(api huma.API, s *Service) {
	missing := "NOT_FOUND when the caller has no recap for that year."

	huma.Register(api, v1.Required(huma.Operation{
		OperationID: "putMyAnnualRecapView",
		Method:      http.MethodPut,
		Path:        "/me/annual-recaps/{year}/view",
		Summary:     "Mark the caller's recap as opened",
		Description: "getMe stops naming the year in unviewed_annual_recap_year. Repeating it changes nothing.",
		Tags:        []string{"users"},
		Responses:   problemResponses(map[int]string{404: missing}),
	}), s.markViewed)

	huma.Register(api, v1.Required(huma.Operation{
		OperationID: "putMyAnnualRecapFeedback",
		Method:      http.MethodPut,
		Path:        "/me/annual-recaps/{year}/feedback",
		Summary:     "Tell the site what the caller thinks of it",
		Description: "One message per recap, replaced on every call. Only staff with admin.dashboard read it.",
		Tags:        []string{"users"},
		Responses: problemResponses(map[int]string{
			404: missing,
			422: "VALIDATION_FAILED when recap_feedback is missing or longer than 2000.",
		}),
	}), s.putFeedback)

	huma.Register(api, v1.IdempotencyOptional(v1.Required(huma.Operation{
		OperationID:   "createMyAnnualRecapDraw",
		Method:        http.MethodPost,
		Path:          "/me/annual-recaps/{year}/draw",
		Summary:       "Draw moemoepoint with the caller's recap",
		DefaultStatus: http.StatusCreated,
		Description: "One draw per recap, 50 to 1007: normally distributed around 50 and folded upward, so small draws are the common ones, and one in 200 is a jackpot of 500 or more. " +
			"The number is fixed by the first call. When adding it to the balance fails the answer is SERVICE_UNAVAILABLE, and calling again adds the same number.",
		Tags: []string{"users"},
		Responses: problemResponses(map[int]string{
			404: missing,
			409: "ALREADY_EXISTS when the caller has drawn already.",
			503: "SERVICE_UNAVAILABLE when the account service did not take the grant.",
		}),
	})), s.draw)
}

func registerRanking(api huma.API, s *Service) {
	huma.Register(api, v1.Public(huma.Operation{
		OperationID: "listAnnualRecaps",
		Method:      http.MethodGet,
		Path:        "/annual-recaps",
		Summary:     "List published recaps",
		Description: "Every published recap its owner has opened, newest year first and then by user id. A page-number collection: page × limit may not exceed 10000. Banned and deleted accounts are left out of items and still counted in total.",
		Tags:        []string{"users"},
		Responses: problemResponses(map[int]string{
			503: "SERVICE_UNAVAILABLE when the account service did not answer.",
		}),
	}), s.published)

	huma.Register(api, v1.Required(huma.Operation{
		OperationID: "listAnnualRecapRankings",
		Method:      http.MethodGet,
		Path:        "/annual-recap-rankings/{year}",
		Summary:     "List a year's recaps by Galgame index",
		Description: "Highest score first. Signed-in users only. A page-number collection: page × limit may not exceed 10000. Banned and deleted accounts are left out of items and still counted in total. Empty for a year without recaps.",
		Tags:        []string{"users"},
		Responses: problemResponses(map[int]string{
			503: "SERVICE_UNAVAILABLE when the account service did not answer.",
		}),
	}), s.ranking)

	denied := "PERMISSION_REQUIRED when the caller lacks admin.dashboard."
	huma.Register(api, v1.Required(huma.Operation{
		OperationID: "getAdminAnnualRecapUsage",
		Method:      http.MethodGet,
		Path:        "/admin/annual-recaps/{year}",
		Summary:     "Get how a year's recaps are doing",
		Description: "It needs the admin.dashboard permission, which a Bearer request never carries.",
		Tags:        []string{"admin"},
		Responses:   problemResponses(map[int]string{403: denied}),
	}), s.usage)

	huma.Register(api, v1.Required(huma.Operation{
		OperationID: "listAdminAnnualRecapFeedback",
		Method:      http.MethodGet,
		Path:        "/admin/annual-recaps/{year}/feedback",
		Summary:     "List what owners told the site",
		Description: "Newest first. A page-number collection: page × limit may not exceed 10000. It needs the admin.dashboard permission, which a Bearer request never carries.",
		Tags:        []string{"admin"},
		Responses:   problemResponses(map[int]string{403: denied}),
	}), s.feedback)
}
