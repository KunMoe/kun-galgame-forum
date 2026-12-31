package httpapi

import (
	"net/http"
	"path"
	"slices"
	"strings"
	"sync"
	"time"

	"kun-galgame-api/pkg/problem"

	"github.com/danielgtaylor/huma/v2"
	"github.com/danielgtaylor/huma/v2/adapters/humago"
	"github.com/redis/go-redis/v9"
)

const (
	Prefix          = "/api/v1"
	wwwAuthenticate = `Bearer realm="kungal"`
	retryAfter503   = "5"
)

const (
	infoTitle       = "KUN Galgame Forum API"
	infoVersion     = "1.0.0-preview"
	infoDescription = "The first-party API of the KUN Galgame forum for its website and app. It is in preview.\n\n" +
		"Clients must ignore unknown fields in responses.\n" +
		"Clients must tolerate unseen values of open vocabularies; an unknown content node type renders its children or plain text.\n" +
		"Clients must handle an unknown error `code` with a fallback keyed on `status`."
	productionServer = "https://www.kungal.com/api/v1"
	SiteOrigin       = "https://www.kungal.com"
)

type Deps struct {
	Resolver    IdentityResolver
	Redis       *redis.Client
	ProfileGate ProfileGateLookup
	// Mount registers v1 routes that are not huma operations; they are in no spec.
	Mount func(Mux)
	// BodyLimit is what one request may upload.
	BodyLimit int64
}

// Mux is a http.ServeMux, or one that keeps a list of what was registered.
type Mux interface {
	http.Handler
	Handle(pattern string, handler http.Handler)
	HandleFunc(pattern string, handler func(http.ResponseWriter, *http.Request))
}

var installOnce sync.Once

func IsV1Path(path string) bool {
	return path == Prefix || strings.HasPrefix(path, Prefix+"/")
}

// Setup registers the v1 operations on mux, which Serve then serves.
func Setup(mux Mux, deps Deps, registrars ...func(huma.API)) huma.API {
	installHumaGlobals()

	cfg := huma.DefaultConfig(infoTitle, infoVersion)
	cfg.OpenAPIPath = ""
	cfg.DocsPath = ""
	cfg.SchemasPath = ""
	cfg.CreateHooks = nil
	cfg.AllowAdditionalPropertiesByDefault = true
	cfg.Info.Description = infoDescription
	if cfg.Info.Extensions == nil {
		cfg.Info.Extensions = map[string]any{}
	}
	cfg.Info.Extensions["x-stability"] = "preview"
	cfg.Servers = []*huma.Server{{URL: productionServer}}
	cfg.Transformers = append(cfg.Transformers, stampProblemTransformer)

	api := humago.NewWithPrefix(mux, Prefix, cfg)
	api.UseMiddleware(newIdentityMiddleware(deps.Resolver))
	api.UseMiddleware(newProfileGateMiddleware(deps.ProfileGate))
	api.UseMiddleware(newIdempotencyMiddleware(deps.Redis))
	api.UseMiddleware(strictBooleans)

	declareSecurity(api.OpenAPI())
	registerMeta(api)
	for _, register := range registrars {
		register(api)
	}
	sealDocument(api.OpenAPI())
	limitBodies(api.OpenAPI(), deps.BodyLimit)
	if deps.Mount != nil {
		deps.Mount(mux)
	}
	// Without the bare path ServeMux redirects it to the subtree.
	mux.Handle(Prefix, unmatched(api.OpenAPI()))
	mux.Handle(Prefix+"/", unmatched(api.OpenAPI()))
	return api
}

// huma reads at most 1 MiB of a body and waits five seconds for it unless an
// operation says otherwise. An upload is larger than the one, and slower than
// the other on a phone.
const (
	bodyReadTimeout   = 30 * time.Second
	uploadReadTimeout = 5 * time.Minute
)

func limitBodies(doc *huma.OpenAPI, uploadLimit int64) {
	for _, item := range doc.Paths {
		for _, op := range operations(item) {
			op.BodyReadTimeout = bodyReadTimeout
			if op.RequestBody != nil && op.RequestBody.Content["multipart/form-data"] != nil {
				op.BodyReadTimeout, op.MaxBodyBytes = uploadReadTimeout, uploadLimit
			}
		}
	}
}

// Serve gives every v1 answer its request id, and a refusal the header that says
// what to do next. Other paths go straight to mux.
func Serve(mux http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		r = withoutTrailingSlash(r)
		if !IsV1Path(r.URL.Path) {
			mux.ServeHTTP(w, r)
			return
		}
		r = r.WithContext(problem.WithRequestID(r.Context(), problem.RequestID(r.Context())))
		w.Header().Set(problem.HeaderRequestID, problem.RequestID(r.Context()))
		w.Header().Set("Cache-Control", "no-store")
		// ServeMux redirects a path holding ".." or "//" to the clean one, and no
		// v1 URL is written that way.
		if path.Clean(r.URL.Path) != r.URL.Path {
			problem.Write(w, r, NotFound())
			return
		}
		mux.ServeHTTP(&hintWriter{w}, r)
	})
}

// /topics/ and /topics have always been one route.
func withoutTrailingSlash(r *http.Request) *http.Request {
	if r.URL.Path == "/" || !strings.HasSuffix(r.URL.Path, "/") {
		return r
	}
	trimmed := *r.URL
	trimmed.Path = strings.TrimRight(r.URL.Path, "/")
	trimmed.RawPath = strings.TrimRight(r.URL.RawPath, "/")
	r2 := *r
	r2.URL = &trimmed
	return &r2
}

type hintWriter struct{ http.ResponseWriter }

func (w *hintWriter) WriteHeader(status int) {
	hint := func(name, value string) {
		if w.Header().Get(name) == "" {
			w.Header().Set(name, value)
		}
	}
	switch status {
	case http.StatusUnauthorized:
		hint("WWW-Authenticate", wwwAuthenticate)
	case http.StatusServiceUnavailable:
		hint("Retry-After", retryAfter503)
	}
	w.ResponseWriter.WriteHeader(status)
}

func (w *hintWriter) Unwrap() http.ResponseWriter { return w.ResponseWriter }

func installHumaGlobals() {
	installOnce.Do(func() {
		huma.DefaultArrayNullable = false
		prevNew := huma.NewError
		huma.NewErrorWithContext = func(ctx huma.Context, status int, msg string, errs ...error) huma.StatusError {
			if ctx != nil && IsV1Path(ctx.URL().Path) {
				p := problem.FromHuma(ctx, status, msg, errs...)
				stampProblem(ctx, p)
				return p
			}
			return prevNew(status, msg, errs...)
		}
		huma.NewError = func(status int, msg string, errs ...error) huma.StatusError {
			return problem.FromHuma(nil, status, msg, errs...)
		}
	})
}

// A handler's problem is written by huma, not problem.Write: until W0a-5 the
// cause of every v1 handler's 500 was logged nowhere.
func stampProblemTransformer(ctx huma.Context, status string, v any) (any, error) {
	switch p := v.(type) {
	case *problem.Problem:
		stampProblem(ctx, p)
		problem.LogCause(ctx.Context(), p)
		return p, nil
	case problem.Problem:
		stampProblem(ctx, &p)
		problem.LogCause(ctx.Context(), &p)
		return &p, nil
	default:
		return v, nil
	}
}

func stampProblem(ctx huma.Context, p *problem.Problem) {
	if ctx == nil || p == nil {
		return
	}
	p.RequestID = problem.RequestID(ctx.Context())
	p.Instance = problem.Instance(ctx.URL())
}

func declareSecurity(doc *huma.OpenAPI) {
	if doc.Components == nil {
		doc.Components = &huma.Components{}
	}
	if doc.Components.SecuritySchemes == nil {
		doc.Components.SecuritySchemes = map[string]*huma.SecurityScheme{}
	}
	doc.Components.SecuritySchemes["session"] = &huma.SecurityScheme{
		Type:        "apiKey",
		In:          "cookie",
		Name:        "kungal_session",
		Description: "Opaque BFF session cookie issued to the website. The cookie is ambient; a stale value on an optional operation is treated as anonymous.",
	}
	doc.Components.SecuritySchemes["bearer"] = &huma.SecurityScheme{
		Type:         "http",
		Scheme:       "bearer",
		BearerFormat: "JWT",
		Description:  "OAuth access token presented by the first-party app. A Bearer is presented on purpose; an invalid token is always 401 INVALID_CREDENTIAL.",
	}
}

// Refuse answers a v1 request that never reached an operation.
func Refuse(w http.ResponseWriter, r *http.Request, status int) {
	switch status {
	case http.StatusRequestEntityTooLarge:
		problem.Write(w, r, problem.New(problem.CodePayloadTooLarge, "The request body is larger than the server accepts."))
	case http.StatusBadRequest:
		problem.Write(w, r, problem.New(problem.CodeMalformedBody, "The request body could not be read."))
	case http.StatusInternalServerError:
		problem.Write(w, r, nil)
	default:
		problem.Write(w, r, NotFound())
	}
}

func unmatched(doc *huma.OpenAPI) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if allow := allowedMethods(doc, strings.TrimPrefix(r.URL.Path, Prefix)); len(allow) > 0 {
			w.Header().Set("Allow", strings.Join(allow, ", "))
			problem.Write(w, r, problem.New(problem.CodeMethodNotAllowed, "The path exists but this method does not."))
			return
		}
		problem.Write(w, r, NotFound())
	}
}

func allowedMethods(doc *huma.OpenAPI, path string) []string {
	var allow []string
	for tmpl, item := range doc.Paths {
		if !matchesTemplate(tmpl, path) {
			continue
		}
		for method, op := range map[string]*huma.Operation{
			http.MethodGet: item.Get, http.MethodPost: item.Post, http.MethodPut: item.Put,
			http.MethodPatch: item.Patch, http.MethodDelete: item.Delete,
		} {
			if op != nil {
				allow = append(allow, method)
			}
		}
		if item.Get != nil {
			allow = append(allow, http.MethodHead)
		}
	}
	slices.Sort(allow)
	return slices.Compact(allow)
}

func matchesTemplate(tmpl, path string) bool {
	want, got := strings.Split(tmpl, "/"), strings.Split(path, "/")
	if len(want) != len(got) {
		return false
	}
	for i, seg := range want {
		if strings.HasPrefix(seg, "{") && strings.HasSuffix(seg, "}") {
			if got[i] == "" {
				return false
			}
		} else if seg != got[i] {
			return false
		}
	}
	return true
}

// WriteProblem refuses a request from inside a huma middleware.
func WriteProblem(ctx huma.Context, p *problem.Problem) {
	r, w := humago.Unwrap(ctx)
	problem.Write(w, r.WithContext(ctx.Context()), p)
}
