package repository

import (
	"context"
	"errors"
	"time"

	"kun-galgame-api/internal/infrastructure/database"
	"kun-galgame-api/internal/platform/topic/poll/model"
	"kun-galgame-api/internal/platform/topic/poll/repository/sqlcgen"
	topicRepo "kun-galgame-api/internal/platform/topic/repository"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

var ErrNotFound = errors.New("poll: not found")

type PollRepository struct {
	pool *pgxpool.Pool
	q    *sqlcgen.Queries
}

func NewPollRepository(pool *pgxpool.Pool) *PollRepository {
	return &PollRepository{pool: pool, q: sqlcgen.New(pool)}
}

func (r *PollRepository) Ready() bool { return r != nil && r.pool != nil }

func (r *PollRepository) FindByID(ctx context.Context, id int) (*model.TopicPoll, error) {
	poll, err := r.q.GetPoll(ctx, id)
	if database.NoRows(err) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	return &poll, nil
}

func (r *PollRepository) CountByTopicID(ctx context.Context, topicID int) (int64, error) {
	return r.q.CountPolls(ctx, topicID)
}

func (r *PollRepository) FindOptionsByPollID(ctx context.Context, pollID int) ([]model.TopicPollOption, error) {
	return r.q.ListOptions(ctx, []int{pollID})
}

func (r *PollRepository) ListPollsOfTopic(ctx context.Context, topicID int) ([]model.TopicPoll, error) {
	return r.q.ListPolls(ctx, topicID)
}

func (r *PollRepository) ListPollOptions(ctx context.Context, pollIDs []int) ([]model.TopicPollOption, error) {
	if len(pollIDs) == 0 {
		return nil, nil
	}
	return r.q.ListOptions(ctx, pollIDs)
}

type (
	PollTotals      = sqlcgen.CountVotesRow
	PollVoterSample = sqlcgen.SampleVotersRow
	PollChoice      = sqlcgen.ListChoicesRow
	PollVoteRow     = sqlcgen.ListVotesRow
	DroppedVote     = sqlcgen.DropVotesRow
	ClosedPoll      = sqlcgen.ClaimClosedRow
)

func (r *PollRepository) PollTotals(ctx context.Context, pollIDs []int) ([]PollTotals, error) {
	if len(pollIDs) == 0 {
		return nil, nil
	}
	return r.q.CountVotes(ctx, pollIDs)
}

func (r *PollRepository) SamplePollVoters(ctx context.Context, pollIDs []int, perPoll int) ([]PollVoterSample, error) {
	if len(pollIDs) == 0 || perPoll <= 0 {
		return nil, nil
	}
	return r.q.SampleVoters(ctx, sqlcgen.SampleVotersParams{PollIds: pollIDs, PerPoll: perPoll})
}

func (r *PollRepository) ViewerChoices(ctx context.Context, pollIDs []int, userID int) ([]PollChoice, error) {
	if len(pollIDs) == 0 || userID <= 0 {
		return nil, nil
	}
	return r.q.ListChoices(ctx, sqlcgen.ListChoicesParams{PollIds: pollIDs, UserID: userID})
}

func (r *PollRepository) ListPollVotesKeyset(ctx context.Context, pollID, limit int, pos *topicRepo.EngageHistoryPos) ([]PollVoteRow, error) {
	at, id := pos.Before()
	return r.q.ListVotes(ctx, sqlcgen.ListVotesParams{PollID: pollID, BeforeCreated: at, BeforeID: id, PageLimit: limit + 1})
}

// ClaimClosed takes the polls whose deadline has passed and whose voters have
// not been told.
func (r *PollRepository) ClaimClosed(ctx context.Context, batch int) ([]ClosedPoll, error) {
	return r.q.ClaimClosed(ctx, batch)
}

func (r *PollRepository) VoterIDs(ctx context.Context, pollID int) ([]int, error) {
	return r.q.ListVoterIDs(ctx, pollID)
}

// Tx is what a poll write may do inside one transaction, the topic's own writes
// included.
type Tx struct {
	*topicRepo.Tx
	q *sqlcgen.Queries
}

func (r *PollRepository) InTx(ctx context.Context, fn func(tx *Tx) error) error {
	return database.InTx(ctx, r.pool, func(tx pgx.Tx) error {
		return fn(&Tx{Tx: topicRepo.On(tx), q: r.q.WithTx(tx)})
	})
}

func (tx *Tx) InsertPoll(ctx context.Context, p *model.TopicPoll) (int, time.Time, error) {
	row, err := tx.q.CreatePoll(ctx, sqlcgen.CreatePollParams{
		Title: p.Title, Description: p.Description, Type: p.Type, MinChoice: p.MinChoice, MaxChoice: p.MaxChoice,
		Deadline: p.Deadline, ResultVisibility: p.ResultVisibility, IsAnonymous: p.IsAnonymous,
		CanChangeVote: p.CanChangeVote, TopicID: p.TopicID, UserID: p.UserID,
	})
	return row.ID, row.CreatedAt, err
}

func (tx *Tx) InsertPollOptions(ctx context.Context, pollID int, texts []string) error {
	for i, text := range texts {
		if err := tx.InsertPollOption(ctx, pollID, i, text); err != nil {
			return err
		}
	}
	return nil
}

func (tx *Tx) InsertPollOption(ctx context.Context, pollID, position int, text string) error {
	return tx.q.AddOption(ctx, sqlcgen.AddOptionParams{Text: text, PollID: pollID, Position: position})
}

func (tx *Tx) UpdatePollRow(ctx context.Context, pollID int, fields map[string]any) error {
	if len(fields) == 0 {
		return nil
	}
	fields["updated"] = database.Now
	_, err := database.UpdateColumns(ctx, tx.Conn(), `topic_poll`, pollID, fields)
	return err
}

func (tx *Tx) UpdatePollOption(ctx context.Context, optionID, position int, text string) error {
	return tx.q.EditOption(ctx, sqlcgen.EditOptionParams{Text: text, Position: position, ID: optionID})
}

// DeletePollOptions answers the votes that went with the options.
func (tx *Tx) DeletePollOptions(ctx context.Context, pollID int, optionIDs []int) ([]DroppedVote, error) {
	if len(optionIDs) == 0 {
		return nil, nil
	}
	dropped, err := tx.q.DropVotes(ctx, sqlcgen.DropVotesParams{OptionIds: optionIDs, PollID: pollID})
	if err != nil {
		return nil, err
	}
	return dropped, tx.q.DeleteOptions(ctx, optionIDs)
}

func (tx *Tx) LockUserVotes(ctx context.Context, pollID, userID int) ([]int, error) {
	return tx.q.LockUserVotes(ctx, sqlcgen.LockUserVotesParams{PollID: pollID, UserID: userID})
}

func (tx *Tx) DeleteUserVotesExcept(ctx context.Context, pollID, userID int, keep []int) ([]int, error) {
	if keep == nil {
		keep = []int{}
	}
	return tx.q.DeleteUserVotes(ctx, sqlcgen.DeleteUserVotesParams{PollID: pollID, UserID: userID, Keep: keep})
}

func (tx *Tx) InsertUserVote(ctx context.Context, pollID, optionID, userID int) (inserted bool, err error) {
	ids, err := tx.q.AddVote(ctx, sqlcgen.AddVoteParams{PollID: pollID, OptionID: optionID, UserID: userID})
	return len(ids) > 0, err
}

func (tx *Tx) AddOptionVoteCounts(ctx context.Context, optionIDs []int, delta int) error {
	if len(optionIDs) == 0 {
		return nil
	}
	return tx.q.AddVoteCounts(ctx, sqlcgen.AddVoteCountsParams{Delta: delta, Ids: optionIDs})
}

func (tx *Tx) DeletePollCascade(ctx context.Context, pollID int) error {
	for _, step := range []func(context.Context, int) error{tx.q.DeletePollVotes, tx.q.DeletePollOptions, tx.q.DeletePoll} {
		if err := step(ctx, pollID); err != nil {
			return err
		}
	}
	return nil
}
