package repository

import (
	"context"
	"errors"
	"time"

	"kun-galgame-api/internal/infrastructure/database"
	"kun-galgame-api/internal/platform/topic/ai/repository/sqlcgen"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

var ErrRequestNotFound = errors.New("topic section request: not found")

type (
	SectionChoiceRow    = sqlcgen.ListSectionChoicesRow
	TopicClassification = sqlcgen.TopicClassification
	TopicSectionRequest = sqlcgen.TopicSectionRequest
	PendingTopic        = sqlcgen.ListUnverifiedRow
)

type AIRepository struct {
	pool *pgxpool.Pool
	q    *sqlcgen.Queries
}

func NewAIRepository(pool *pgxpool.Pool) *AIRepository {
	return &AIRepository{pool: pool, q: sqlcgen.New(pool)}
}

func (r *AIRepository) SectionChoices(ctx context.Context) ([]SectionChoiceRow, error) {
	return r.q.ListSectionChoices(ctx)
}

// FindClassification is nil for a topic nobody classified.
func (r *AIRepository) FindClassification(ctx context.Context, topicID int) (*TopicClassification, error) {
	c, err := r.q.GetClassification(ctx, topicID)
	if database.NoRows(err) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &c, nil
}

// UnverifiedTopics are topics published while the model was unreachable.
func (r *AIRepository) UnverifiedTopics(ctx context.Context, olderThan time.Time, limit int) ([]PendingTopic, error) {
	return r.q.ListUnverified(ctx, sqlcgen.ListUnverifiedParams{OlderThan: olderThan, Batch: limit})
}

// TopicsNeedingSummary are recent topics with a body of at least minBytes and
// no summary, or whose edits drifted past the threshold. The rune count is
// checked by the caller.
func (r *AIRepository) TopicsNeedingSummary(ctx context.Context, since time.Time, minBytes, drift, limit int) ([]PendingTopic, error) {
	rows, err := r.q.ListNeedingSummary(ctx, sqlcgen.ListNeedingSummaryParams{MinBytes: minBytes, Since: since, Drift: drift, Batch: limit})
	out := make([]PendingTopic, len(rows))
	for i, row := range rows {
		out[i] = PendingTopic(row)
	}
	return out, err
}

// SetSummary writes the summary, or records an attempt with a nil one so the
// sweep does not retry a body the model would not summarise.
func (r *AIRepository) SetSummary(ctx context.Context, topicID int, summary *string, model string) error {
	return r.q.SetSummary(ctx, sqlcgen.SetSummaryParams{Summary: summary, Model: model, ID: topicID})
}

func (r *AIRepository) TopicRequests(ctx context.Context, topicID, limit int) ([]TopicSectionRequest, error) {
	return r.q.ListTopicRequests(ctx, sqlcgen.ListTopicRequestsParams{TopicID: topicID, PageLimit: limit})
}

func (r *AIRepository) Requests(ctx context.Context, state string, beforeID, limit int) ([]TopicSectionRequest, error) {
	return r.q.ListRequests(ctx, sqlcgen.ListRequestsParams{State: state, BeforeID: beforeID, PageLimit: limit})
}

func requestOf(req TopicSectionRequest, err error) (*TopicSectionRequest, error) {
	if database.NoRows(err) {
		return nil, ErrRequestNotFound
	}
	if err != nil {
		return nil, err
	}
	return &req, nil
}

func (r *AIRepository) FindRequest(ctx context.Context, id int) (*TopicSectionRequest, error) {
	return requestOf(r.q.GetRequest(ctx, id))
}

// Tx is the classifier's part of a transaction.
type Tx struct {
	q *sqlcgen.Queries
}

// On joins the transaction a topic write opened.
func On(conn database.Conn) *Tx { return &Tx{q: sqlcgen.New(conn)} }

func (r *AIRepository) InTx(ctx context.Context, fn func(tx *Tx) error) error {
	return database.InTx(ctx, r.pool, func(tx pgx.Tx) error { return fn(On(tx)) })
}

func (tx *Tx) SaveClassification(ctx context.Context, c TopicClassification) error {
	return tx.q.SaveClassification(ctx, sqlcgen.SaveClassificationParams{
		TopicID: c.TopicID, Section: c.Section, Source: c.Source, Model: c.Model, Reason: c.Reason,
	})
}

func (tx *Tx) AddSummaryDrift(ctx context.Context, topicID, runes int) error {
	return tx.q.AddSummaryDrift(ctx, sqlcgen.AddSummaryDriftParams{Runes: runes, ID: topicID})
}

func (tx *Tx) HasPendingRequest(ctx context.Context, topicID int) (bool, error) {
	return tx.q.HasPendingRequest(ctx, topicID)
}

// CreateRequest fills req with what was stored.
func (tx *Tx) CreateRequest(ctx context.Context, req *TopicSectionRequest) (err error) {
	*req, err = tx.q.CreateRequest(ctx, sqlcgen.CreateRequestParams{
		TopicID: req.TopicID, RequestedBy: req.RequestedBy, FromSection: req.FromSection, ToSection: req.ToSection, Reason: req.Reason,
	})
	return err
}

func (tx *Tx) LockRequest(ctx context.Context, id int) (*TopicSectionRequest, error) {
	return requestOf(tx.q.LockRequest(ctx, id))
}

func (tx *Tx) DecideRequest(ctx context.Context, id int, state string, by int) error {
	return tx.q.DecideRequest(ctx, sqlcgen.DecideRequestParams{State: state, DecidedBy: &by, ID: id})
}
