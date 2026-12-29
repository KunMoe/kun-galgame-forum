package httpapi

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"regexp"
	"time"

	"kun-galgame-api/pkg/problem"

	"github.com/danielgtaylor/huma/v2"
	"github.com/danielgtaylor/huma/v2/adapters/humago"
	"github.com/redis/go-redis/v9"
)

type IdempotencyClass string

const (
	idemNone     IdempotencyClass = ""
	idemOptional IdempotencyClass = "optional"
	idemRequired IdempotencyClass = "required"
)

const (
	metaIdempotency         = "apiv1.idempotency"
	idempotencyHeader       = "Idempotency-Key"
	idempotencyReplayed     = "Idempotency-Replayed"
	idempotencyPrefix       = "kungal:idem:v1:"
	idempotencyPendingTTL   = 2 * time.Minute
	idempotencyReplayWindow = 24 * time.Hour
	idempotencyKeyPattern   = `^([0-9A-Fa-f]{8}-[0-9A-Fa-f]{4}-[0-9A-Fa-f]{4}-[0-9A-Fa-f]{4}-[0-9A-Fa-f]{12}|[0-9A-HJKMNP-TV-Za-hjkmnp-tv-z]{26})$`
	idempotencyKeyDoc       = "Caller-generated UUID (canonical 8-4-4-4-12 hex, any version) or 26-character Crockford ULID. Scoped to (user, operation, key) for 24 hours."
)

var (
	uuidIdempotencyKey = regexp.MustCompile(`^[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}$`)
	ulidIdempotencyKey = regexp.MustCompile(`^[0-9A-HJKMNP-TV-Za-hjkmnp-tv-z]{26}$`)
)

type idempotencyRecord struct {
	Fingerprint string `json:"fp"`
	Done        bool   `json:"done"`
	Status      int    `json:"status"`
	ContentType string `json:"content_type"`
	Location    string `json:"location"`
	Body        []byte `json:"body"`
}

func IdempotencyOptional(op huma.Operation) huma.Operation {
	return withIdempotency(op, idemOptional)
}

func IdempotencyRequired(op huma.Operation) huma.Operation {
	return withIdempotency(op, idemRequired)
}

func withIdempotency(op huma.Operation, class IdempotencyClass) huma.Operation {
	if TierFromOp(&op) != TierRequired {
		panic("apiv1: idempotency is only legal on required-tier operations")
	}
	if op.Metadata == nil {
		op.Metadata = map[string]any{}
	}
	op.Metadata[metaIdempotency] = class
	minLen, maxLen := 26, 36
	op.Parameters = append(op.Parameters, &huma.Param{
		Name:        idempotencyHeader,
		In:          "header",
		Required:    class == idemRequired,
		Description: idempotencyKeyDoc,
		Schema: &huma.Schema{
			Type:        "string",
			MinLength:   &minLen,
			MaxLength:   &maxLen,
			Pattern:     idempotencyKeyPattern,
			Description: idempotencyKeyDoc,
		},
	})
	return op
}

func validIdempotencyKey(s string) bool {
	return uuidIdempotencyKey.MatchString(s) || ulidIdempotencyKey.MatchString(s)
}

func newIdempotencyMiddleware(rdb *redis.Client) func(ctx huma.Context, next func(huma.Context)) {
	return func(ctx huma.Context, next func(huma.Context)) {
		op := ctx.Operation()
		class := idempotencyClassOf(op)
		raw := ctx.Header(idempotencyHeader)
		if raw != "" {
			ctx = huma.WithValue(ctx, idempotencyKeyKey{}, raw)
		}
		if class == idemNone {
			next(ctx)
			return
		}
		if raw == "" {
			if class == idemRequired {
				WriteProblem(ctx, problem.New(
					problem.CodeInvalidParameter,
					"Idempotency-Key is required.",
					problem.AtHeader(idempotencyHeader, problem.ReasonRequired, "Idempotency-Key is required.", nil),
				))
				return
			}
			next(ctx)
			return
		}
		if !validIdempotencyKey(raw) {
			WriteProblem(ctx, problem.New(
				problem.CodeInvalidParameter,
				"Idempotency-Key must be a UUID or ULID.",
				problem.AtHeader(idempotencyHeader, problem.ReasonInvalidFormat, "Idempotency-Key must be a canonical UUID or a 26-character Crockford ULID.", nil),
			))
			return
		}

		user := User(ctx.Context())
		if user == nil {
			WriteProblem(ctx, problem.Internal(errNoUser))
			return
		}
		if rdb == nil {
			WriteProblem(ctx, problem.New(problem.CodeServiceUnavailable, "A dependency is unavailable. Retry the request."))
			return
		}

		opID := ""
		if op != nil {
			opID = op.OperationID
		}
		key := fmt.Sprintf("%s%d:%s:%s", idempotencyPrefix, user.ID, opID, raw)
		r, w := humago.Unwrap(ctx)
		r = r.WithContext(ctx.Context())
		body, err := io.ReadAll(r.Body)
		if err != nil {
			WriteProblem(ctx, problem.New(problem.CodeMalformedBody, "The request body could not be read."))
			return
		}
		r.Body = io.NopCloser(bytes.NewReader(body))
		sum := sha256.Sum256(append([]byte(r.Method+" "+r.URL.Path+"\n"), body...))
		fingerprint := hex.EncodeToString(sum[:])
		rctx := r.Context()

		pending, err := json.Marshal(idempotencyRecord{Fingerprint: fingerprint})
		if err != nil {
			WriteProblem(ctx, problem.Internal(err))
			return
		}
		claimed, err := rdb.SetNX(rctx, key, pending, idempotencyPendingTTL).Result()
		if err != nil {
			slog.Error("apiv1 idempotency claim", "request_id", problem.RequestID(ctx.Context()), "err", err)
			WriteProblem(ctx, problem.New(problem.CodeServiceUnavailable, "A dependency is unavailable. Retry the request."))
			return
		}
		if !claimed {
			replayIdempotent(ctx, rdb, key, fingerprint)
			return
		}

		// The answer is kept, or the key released, before it is sent: a caller that
		// repeats the request the moment it has the answer must not find it still
		// in progress.
		held := &heldResponse{ResponseWriter: w}
		defer held.send()
		stored := false
		defer func() {
			if !stored {
				if err := rdb.Del(rctx, key).Err(); err != nil {
					slog.Error("apiv1 idempotency release", "request_id", problem.RequestID(ctx.Context()), "err", err)
				}
			}
		}()

		next(humago.NewContext(op, r, held))
		if !storeIdempotentStatus(held.status) {
			return
		}
		done, err := json.Marshal(idempotencyRecord{
			Fingerprint: fingerprint,
			Done:        true,
			Status:      held.status,
			ContentType: w.Header().Get("Content-Type"),
			Location:    w.Header().Get("Location"),
			Body:        held.body.Bytes(),
		})
		if err != nil {
			slog.Error("apiv1 idempotency encode", "request_id", problem.RequestID(rctx), "err", err)
			return
		}
		if err := rdb.Set(rctx, key, done, idempotencyReplayWindow).Err(); err != nil {
			slog.Error("apiv1 idempotency store", "request_id", problem.RequestID(rctx), "err", err)
			return
		}
		stored = true
	}
}

// heldResponse keeps the status and body back until send. A panic leaves it
// empty, and the answer to that is written by whoever recovers.
type heldResponse struct {
	http.ResponseWriter
	status int
	body   bytes.Buffer
}

func (h *heldResponse) WriteHeader(status int) {
	if h.status == 0 {
		h.status = status
	}
}

func (h *heldResponse) Write(b []byte) (int, error) {
	h.WriteHeader(http.StatusOK)
	return h.body.Write(b)
}

func (h *heldResponse) Unwrap() http.ResponseWriter { return h.ResponseWriter }

func (h *heldResponse) send() {
	if h.status == 0 {
		return
	}
	h.ResponseWriter.WriteHeader(h.status)
	_, _ = h.ResponseWriter.Write(h.body.Bytes())
}

func storeIdempotentStatus(status int) bool {
	if status < 200 || status > 499 {
		return false
	}
	if status == http.StatusConflict || status == http.StatusTooManyRequests {
		return false
	}
	return true
}

func replayIdempotent(ctx huma.Context, rdb *redis.Client, key, fingerprint string) {
	raw, err := rdb.Get(ctx.Context(), key).Bytes()
	if errors.Is(err, redis.Nil) {
		WriteProblem(ctx, problem.New(problem.CodeIdempotencyRequestInProgress, "A request with the same Idempotency-Key is still being processed."))
		return
	}
	if err != nil {
		slog.Error("apiv1 idempotency read", "request_id", problem.RequestID(ctx.Context()), "err", err)
		WriteProblem(ctx, problem.New(problem.CodeServiceUnavailable, "A dependency is unavailable. Retry the request."))
		return
	}
	var rec idempotencyRecord
	if err := json.Unmarshal(raw, &rec); err != nil {
		WriteProblem(ctx, problem.Internal(err))
		return
	}
	switch {
	case rec.Fingerprint != fingerprint:
		WriteProblem(ctx, problem.New(problem.CodeIdempotencyKeyReused, "The same Idempotency-Key was sent with a different request."))
	case !rec.Done:
		WriteProblem(ctx, problem.New(problem.CodeIdempotencyRequestInProgress, "A request with the same Idempotency-Key is still being processed."))
	default:
		_, w := humago.Unwrap(ctx)
		w.Header().Set(idempotencyReplayed, "true")
		if rec.ContentType != "" {
			w.Header().Set("Content-Type", rec.ContentType)
		}
		if rec.Location != "" {
			w.Header().Set("Location", rec.Location)
		}
		w.WriteHeader(rec.Status)
		_, _ = w.Write(rec.Body)
	}
}

func idempotencyClassOf(op *huma.Operation) IdempotencyClass {
	if op == nil || op.Metadata == nil {
		return idemNone
	}
	c, _ := op.Metadata[metaIdempotency].(IdempotencyClass)
	return c
}

var errNoUser = errors.New("apiv1: idempotency requires an authenticated user")
