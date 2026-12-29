package repository

import (
	"context"
	"errors"
	"time"

	"kun-galgame-api/internal/infrastructure/database"
	lotteryModel "kun-galgame-api/internal/platform/topic/lottery/model"
	"kun-galgame-api/internal/platform/topic/lottery/repository/sqlcgen"

	"github.com/jackc/pgx/v5/pgxpool"
)

var ErrNotFound = errors.New("lottery: row not found")

type LotteryRepository struct {
	pool *pgxpool.Pool
	q    *sqlcgen.Queries
}

func NewLotteryRepository(pool *pgxpool.Pool) *LotteryRepository {
	return &LotteryRepository{pool: pool, q: sqlcgen.New(pool)}
}

func (r *LotteryRepository) Ready() bool { return r != nil && r.pool != nil }

func one[T any](row T, err error) (*T, error) {
	if database.NoRows(err) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	return &row, nil
}

func (r *LotteryRepository) FindByID(ctx context.Context, id int) (*lotteryModel.TopicLottery, error) {
	return one(r.q.GetLottery(ctx, id))
}

func (r *LotteryRepository) CountByTopicID(ctx context.Context, topicID int) (int64, error) {
	return r.q.CountLotteries(ctx, topicID)
}

func (r *LotteryRepository) FindByTopicNewestFirst(ctx context.Context, topicID int) ([]lotteryModel.TopicLottery, error) {
	return r.q.ListLotteries(ctx, topicID)
}

func (r *LotteryRepository) FindPrizes(ctx context.Context, lotteryID int) ([]lotteryModel.TopicLotteryPrize, error) {
	return r.q.ListPrizes(ctx, []int{lotteryID})
}

func (r *LotteryRepository) FindPrizesForLotteries(ctx context.Context, ids []int) ([]lotteryModel.TopicLotteryPrize, error) {
	if len(ids) == 0 {
		return nil, nil
	}
	return r.q.ListPrizes(ctx, ids)
}

func (r *LotteryRepository) FindPrizeByID(ctx context.Context, id int) (*lotteryModel.TopicLotteryPrize, error) {
	return one(r.q.GetPrize(ctx, id))
}

// CountCodesForLotteries is keyed by prize id across every lottery asked for:
// the topic page renders up to ten lotteries at once and one query per lottery
// is one query too many on a path every topic view hits.
func (r *LotteryRepository) CountCodesForLotteries(ctx context.Context, lotteryIDs []int) (map[int]int, error) {
	out := map[int]int{}
	if len(lotteryIDs) == 0 {
		return out, nil
	}
	rows, err := r.q.CountCodes(ctx, lotteryIDs)
	for _, row := range rows {
		out[row.PrizeID] = row.Total
	}
	return out, err
}

func (r *LotteryRepository) FindCodeByID(ctx context.Context, id int) (*lotteryModel.TopicLotteryCode, error) {
	return one(r.q.GetCode(ctx, id))
}

func (r *LotteryRepository) FindEntry(ctx context.Context, lotteryID, userID int) (*lotteryModel.TopicLotteryEntry, error) {
	return one(r.q.GetEntry(ctx, sqlcgen.GetEntryParams{LotteryID: lotteryID, UserID: userID}))
}

func (r *LotteryRepository) FindEntriesForUser(ctx context.Context, lotteryIDs []int, userID int) (map[int]lotteryModel.TopicLotteryEntry, error) {
	out := map[int]lotteryModel.TopicLotteryEntry{}
	if len(lotteryIDs) == 0 || userID == 0 {
		return out, nil
	}
	rows, err := r.q.ListUserEntries(ctx, sqlcgen.ListUserEntriesParams{LotteryIds: lotteryIDs, UserID: userID})
	for _, row := range rows {
		out[row.LotteryID] = row
	}
	return out, err
}

func (r *LotteryRepository) FindEntries(ctx context.Context, lotteryID int) ([]lotteryModel.TopicLotteryEntry, error) {
	return r.q.ListEntries(ctx, lotteryID)
}

type LotteryEntryKey struct {
	Created time.Time
	ID      int
}

func (r *LotteryRepository) FindEntriesAfter(ctx context.Context, lotteryID, limit int, after *LotteryEntryKey) ([]lotteryModel.TopicLotteryEntry, error) {
	in := sqlcgen.ListEntriesAfterParams{LotteryID: lotteryID, PageLimit: limit}
	if after != nil {
		in.AfterCreated, in.AfterID = &after.Created, after.ID
	}
	return r.q.ListEntriesAfter(ctx, in)
}

func (r *LotteryRepository) FindWinnersForLotteries(ctx context.Context, ids []int) ([]lotteryModel.TopicLotteryEntry, error) {
	if len(ids) == 0 {
		return nil, nil
	}
	return r.q.ListWinners(ctx, ids)
}

func (r *LotteryRepository) FindWinner(ctx context.Context, lotteryID, entryID int) (*lotteryModel.TopicLotteryEntry, error) {
	return one(r.q.GetWinner(ctx, sqlcgen.GetWinnerParams{ID: entryID, LotteryID: lotteryID}))
}

func (r *LotteryRepository) HasRepliedTo(ctx context.Context, topicID, userID int) (bool, error) {
	return r.q.HasReplied(ctx, sqlcgen.HasRepliedParams{TopicID: topicID, UserID: userID})
}

type FloorReply = sqlcgen.ListRepliesByFloorsRow

func (r *LotteryRepository) FindRepliesByFloors(ctx context.Context, topicID int, floors []int) ([]FloorReply, error) {
	if len(floors) == 0 {
		return nil, nil
	}
	return r.q.ListRepliesByFloors(ctx, sqlcgen.ListRepliesByFloorsParams{TopicID: topicID, Floors: floors})
}

// drawStaleAfter is how long a lottery may stay in 'drawing' before the sweep
// takes it again.
const drawStaleAfter = 15 * time.Minute

// ClaimDue takes at most limit open lotteries whose draw condition has fired.
func (r *LotteryRepository) ClaimDue(ctx context.Context, limit int) ([]lotteryModel.TopicLottery, error) {
	return r.q.ClaimDue(ctx, sqlcgen.ClaimDueParams{StaleBefore: time.Now().Add(-drawStaleAfter), Batch: limit})
}

// StartDrawing takes the same status flip the sweep takes, so the author's
// manual draw and the sweep cannot both draw the same lottery.
func (r *LotteryRepository) StartDrawing(ctx context.Context, lotteryID int) (bool, error) {
	n, err := r.q.StartDrawing(ctx, lotteryID)
	return n > 0, err
}

// ReleaseDrawing puts a lottery whose draw transaction failed back in the queue.
func (r *LotteryRepository) ReleaseDrawing(ctx context.Context, lotteryID int) error {
	return r.q.ReleaseDrawing(ctx, lotteryID)
}

// ClaimExpiredCodeWins voids the code wins nobody revealed in time.
func (r *LotteryRepository) ClaimExpiredCodeWins(ctx context.Context, limit int) ([]lotteryModel.TopicLotteryEntry, error) {
	return r.q.ClaimExpiredWins(ctx, limit)
}

// MoveFulfillment only moves the entry if it is still in one of from, so two
// writers racing on the same winner cannot both succeed.
func (r *LotteryRepository) MoveFulfillment(ctx context.Context, entryID int, from []string, to string) (bool, error) {
	n, err := r.q.MoveFulfillment(ctx, sqlcgen.MoveFulfillmentParams{Target: to, ID: entryID, FromStates: from})
	return n > 0, err
}

// ReturnedCode is a code that went back to the lottery's author: no winner was
// drawn for its slot, or its winner let the claim deadline pass.
type ReturnedCode = sqlcgen.ListReturnedCodesRow

func (r *LotteryRepository) FindReturnedCodes(ctx context.Context, lotteryID int) ([]ReturnedCode, error) {
	return r.q.ListReturnedCodes(ctx, lotteryID)
}

func (r *LotteryRepository) CountReturnedCodes(ctx context.Context, lotteryIDs []int) (map[int]int, error) {
	out := make(map[int]int, len(lotteryIDs))
	if len(lotteryIDs) == 0 {
		return out, nil
	}
	rows, err := r.q.CountReturnedCodes(ctx, lotteryIDs)
	for _, row := range rows {
		out[row.LotteryID] = row.Total
	}
	return out, err
}
