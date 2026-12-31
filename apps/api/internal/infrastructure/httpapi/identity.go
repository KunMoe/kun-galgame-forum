package httpapi

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"strings"

	"kun-galgame-api/internal/infrastructure/middleware"
	"kun-galgame-api/pkg/problem"

	"github.com/danielgtaylor/huma/v2"
	"github.com/danielgtaylor/huma/v2/adapters/humago"
)

type Tier string

const (
	TierPublic   Tier = "public"
	TierOptional Tier = "optional"
	TierRequired Tier = "required"
)

const metaTier = "apiv1.tier"

type IdentityResolver interface {
	ResolveIdentity(w http.ResponseWriter, r *http.Request) middleware.Identity
}

func Public(op huma.Operation) huma.Operation {
	declareTier(&op, TierPublic)
	op.Security = nil
	return op
}

func Optional(op huma.Operation) huma.Operation {
	declareTier(&op, TierOptional)
	op.Security = []map[string][]string{
		{"session": {}},
		{"bearer": {}},
		{},
	}
	return op
}

func Required(op huma.Operation) huma.Operation {
	declareTier(&op, TierRequired)
	op.Security = []map[string][]string{
		{"session": {}},
		{"bearer": {}},
	}
	return op
}

func User(ctx context.Context) *middleware.UserInfo { return middleware.GetUser(ctx) }

// OperationAt is the operation served at a route, or nil for a route the
// document does not know.
func OperationAt(api huma.API, method, routePath string) *huma.Operation {
	return lookupOp(api, method, routePath)
}

func TierFromOp(op *huma.Operation) Tier {
	if op == nil || op.Metadata == nil {
		return TierPublic
	}
	t, _ := op.Metadata[metaTier].(Tier)
	if t == "" {
		return TierPublic
	}
	return t
}

func declareTier(op *huma.Operation, tier Tier) {
	if op.Metadata == nil {
		op.Metadata = map[string]any{}
	}
	op.Metadata[metaTier] = tier
	// Not through op.Errors: once it is non-empty huma adds 422 to every operation
	// with parameters, and when it is empty huma adds a `default` response. GET
	// /topics declared a 422 it can never return.
	ensureProblemResponse(op, http.StatusInternalServerError)
}

func lookupOp(api huma.API, method, routePath string) *huma.Operation {
	if api == nil {
		return nil
	}
	item := api.OpenAPI().Paths[specPath(routePath)]
	if item == nil {
		return nil
	}
	switch method {
	case http.MethodGet:
		return item.Get
	case http.MethodPost:
		return item.Post
	case http.MethodPut:
		return item.Put
	case http.MethodPatch:
		return item.Patch
	case http.MethodDelete:
		return item.Delete
	case http.MethodHead:
		return item.Head
	case http.MethodOptions:
		return item.Options
	case http.MethodTrace:
		return item.Trace
	default:
		return nil
	}
}

func specPath(routePath string) string {
	if p := strings.TrimPrefix(routePath, Prefix); p != "" {
		return p
	}
	return "/"
}

func newIdentityMiddleware(resolver IdentityResolver) func(ctx huma.Context, next func(huma.Context)) {
	return func(ctx huma.Context, next func(huma.Context)) {

		op := ctx.Operation()
		tier := TierFromOp(op)
		if tier == TierPublic {
			next(ctx)
			return
		}
		if resolver == nil {
			WriteProblem(ctx, problem.Internal(errNoResolver))
			return
		}

		r, w := humago.Unwrap(ctx)
		id, p := resolveTier(w, r.WithContext(ctx.Context()), resolver, tier)
		if p != nil {
			WriteProblem(ctx, p)
			return
		}
		if id.OK() {
			ctx = huma.WithContext(ctx, middleware.WithIdentity(ctx.Context(), id))
		}
		next(ctx)
	}
}

// RequireIdentity applies the required tier to a Mount route, which huma's
// middleware never sees.
func RequireIdentity(w http.ResponseWriter, r *http.Request, resolver IdentityResolver) (middleware.Identity, *problem.Problem) {
	if resolver == nil {
		return middleware.Identity{}, problem.Internal(errNoResolver)
	}
	return resolveTier(w, r, resolver, TierRequired)
}

func resolveTier(w http.ResponseWriter, r *http.Request, resolver IdentityResolver, tier Tier) (middleware.Identity, *problem.Problem) {
	id := resolver.ResolveIdentity(w, r)
	if id.Err != nil {
		slog.Log(r.Context(), identityLogLevel(id.Outcome), "apiv1 identity",
			"request_id", problem.RequestID(r.Context()), "outcome", id.Outcome.String(), "err", id.Err)
	}
	if code := mapOutcome(tier, id.Outcome); code != "" {
		return id, identityProblem(code, id.Err)
	}
	return id, nil
}

var errNoResolver = errors.New("apiv1: identity resolver is not configured")

// Every visitor with an expired cookie produces one of the client outcomes on a
// public page; at ERROR they buried the store and key failures in production logs.
func identityLogLevel(outcome middleware.IdentityOutcome) slog.Level {
	switch outcome {
	case middleware.IdentityAnonymous, middleware.IdentitySessionMissing,
		middleware.IdentitySessionRefreshDead, middleware.IdentityBearerInvalid,
		middleware.IdentityBanned:
		return slog.LevelDebug
	default:
		return slog.LevelError
	}
}

func mapOutcome(tier Tier, outcome middleware.IdentityOutcome) string {
	switch outcome {
	case middleware.IdentityAnonymous:
		if tier == TierOptional {
			return ""
		}
		return problem.CodeMissingCredential
	case middleware.IdentitySessionMissing:
		if tier == TierOptional {
			return ""
		}
		return problem.CodeInvalidCredential
	case middleware.IdentitySessionStoreError:
		return problem.CodeServiceUnavailable
	case middleware.IdentitySessionRefreshDead:
		if tier == TierOptional {
			return ""
		}
		return problem.CodeInvalidCredential
	case middleware.IdentitySessionRefreshTransient:
		if tier == TierOptional {
			return ""
		}
		return problem.CodeServiceUnavailable
	case middleware.IdentityBanned:
		return problem.CodeAccountBanned
	case middleware.IdentitySessionInternalError:
		return problem.CodeInternalError
	case middleware.IdentitySessionOK, middleware.IdentityBearerOK:
		return ""
	case middleware.IdentityBearerInvalid:
		return problem.CodeInvalidCredential
	case middleware.IdentityBearerKeysUnavailable:
		return problem.CodeServiceUnavailable
	case middleware.IdentityBearerProvisioningFailed:
		return problem.CodeInternalError
	default:
		return problem.CodeInternalError
	}
}

func identityProblem(code string, cause error) *problem.Problem {
	switch code {
	case problem.CodeInternalError:
		return problem.Internal(cause)
	case problem.CodeMissingCredential:
		return problem.New(code, "The request has no credentials.")
	case problem.CodeInvalidCredential:
		return problem.New(code, "The credential is invalid, expired, or revoked.")
	case problem.CodeAccountBanned:
		return problem.New(code, "This account is banned.")
	case problem.CodeServiceUnavailable:
		return problem.New(code, "A dependency is unavailable. Retry the request.")
	default:
		return problem.Internal(cause)
	}
}
