package repository

import (
	"context"
	"time"

	"kun-galgame-api/internal/infrastructure/database"
	lotteryModel "kun-galgame-api/internal/platform/topic/lottery/model"
	"kun-galgame-api/internal/platform/topic/lottery/repository/sqlcgen"
	topicRepo "kun-galgame-api/internal/platform/topic/repository"

	"github.com/jackc/pgx/v5"
)

// Tx is what a lottery write may do inside one transaction, the topic's own
// writes included.
type Tx struct {
	*topicRepo.Tx
	q *sqlcgen.Queries
}

func (r *LotteryRepository) InTx(ctx context.Context, fn func(tx *Tx) error) error {
	return database.InTx(ctx, r.pool, func(tx pgx.Tx) error {
		return fn(&Tx{Tx: topicRepo.On(tx), q: r.q.WithTx(tx)})
	})
}

func (tx *Tx) LockByID(ctx context.Context, id int) (*lotteryModel.TopicLottery, error) {
	return one(tx.q.LockLottery(ctx, id))
}

// Create fills lottery with what was stored.
func (tx *Tx) Create(ctx context.Context, l *lotteryModel.TopicLottery) (err error) {
	*l, err = tx.q.CreateLottery(ctx, sqlcgen.CreateLotteryParams{
		TopicID: l.TopicID, UserID: l.UserID, Title: l.Title, Description: l.Description, EntryMode: l.EntryMode,
		FloorRule: l.FloorRule, DrawMode: l.DrawMode, DrawThreshold: l.DrawThreshold, Deadline: l.Deadline,
		MinAccountAgeDays: l.MinAccountAgeDays, MinMoemoepoint: l.MinMoemoepoint, ShowEntrants: l.ShowEntrants,
		SeedHash: l.SeedHash, Seed: l.Seed, PointEscrow: l.PointEscrow,
	})
	return err
}

func (tx *Tx) UpdateFields(ctx context.Context, lotteryID int, fields map[string]any) error {
	if len(fields) == 0 {
		return nil
	}
	fields["updated"] = database.Now
	_, err := database.UpdateColumns(ctx, tx.Conn(), `topic_lottery`, lotteryID, fields)
	return err
}

// CreatePrize fills prize with what was stored.
func (tx *Tx) CreatePrize(ctx context.Context, p *lotteryModel.TopicLotteryPrize) (err error) {
	*p, err = tx.q.CreatePrize(ctx, sqlcgen.CreatePrizeParams{
		LotteryID: p.LotteryID, Name: p.Name, Description: p.Description,
		ImageHashes: append([]string{}, p.ImageHashes...), NSFWHashes: append([]string{}, p.NSFWHashes...),
		Delivery: p.Delivery, PointMode: p.PointMode, PointAmount: p.PointAmount, Slots: p.Slots, SortOrder: p.SortOrder,
	})
	return err
}

func (tx *Tx) DeletePrizes(ctx context.Context, lotteryID int) error {
	if err := tx.q.DeleteCodes(ctx, lotteryID); err != nil {
		return err
	}
	return tx.q.DeletePrizes(ctx, lotteryID)
}

func (tx *Tx) CreateCode(ctx context.Context, lotteryID, prizeID int, secret string) error {
	return tx.q.AddCode(ctx, sqlcgen.AddCodeParams{LotteryID: lotteryID, PrizeID: prizeID, Secret: secret})
}

// TakeCode answers ErrNotFound when the prize has no code left.
func (tx *Tx) TakeCode(ctx context.Context, prizeID, userID int) (codeID int, err error) {
	codeID, err = tx.q.TakeCode(ctx, sqlcgen.TakeCodeParams{UserID: userID, PrizeID: prizeID})
	if database.NoRows(err) {
		return 0, ErrNotFound
	}
	return codeID, err
}

func (tx *Tx) InsertEntryIfAbsent(ctx context.Context, lotteryID, userID int) (bool, error) {
	ids, err := tx.q.Enter(ctx, sqlcgen.EnterParams{LotteryID: lotteryID, UserID: userID})
	return len(ids) > 0, err
}

func (tx *Tx) DeleteUnwonEntry(ctx context.Context, lotteryID, userID int) (bool, error) {
	n, err := tx.q.Withdraw(ctx, sqlcgen.WithdrawParams{LotteryID: lotteryID, UserID: userID})
	return n > 0, err
}

// SaveWinner writes what the draw decided for one entry, and creates the entry
// for a floor nobody signed up from.
func (tx *Tx) SaveWinner(ctx context.Context, w *lotteryModel.TopicLotteryEntry) error {
	if w.ID != 0 {
		return tx.q.SetWinner(ctx, sqlcgen.SetWinnerParams{
			PrizeID: w.PrizeID, CodeID: w.CodeID, PointAwarded: w.PointAwarded, RankKey: w.RankKey,
			Fulfillment: w.Fulfillment, WonAt: w.WonAt, ClaimDeadline: w.ClaimDeadline, ID: w.ID,
		})
	}
	id, err := tx.q.CreateWinner(ctx, sqlcgen.CreateWinnerParams{
		LotteryID: w.LotteryID, UserID: w.UserID, ReplyFloor: w.ReplyFloor, PrizeID: w.PrizeID, CodeID: w.CodeID,
		PointAwarded: w.PointAwarded, RankKey: w.RankKey, Fulfillment: w.Fulfillment, WonAt: w.WonAt, ClaimDeadline: w.ClaimDeadline,
	})
	w.ID = id
	return err
}

func (tx *Tx) SyncEntryCount(ctx context.Context, lotteryID int) error {
	return tx.q.SyncEntryCount(ctx, lotteryID)
}

func (tx *Tx) FinishDraw(ctx context.Context, lotteryID int, at time.Time) error {
	return tx.q.FinishDraw(ctx, sqlcgen.FinishDrawParams{DrawnAt: &at, ID: lotteryID})
}

func held(rows []int, err error) (escrow int, ok bool, _ error) {
	if err != nil || len(rows) == 0 {
		return 0, false, err
	}
	return rows[0], true, nil
}

// CancelIfOpen flips an open lottery to cancelled and hands back the escrow it
// held, zeroing it in the same statement: the guard on status is what keeps a
// cancel from racing the sweep's open -> drawing flip, and the zeroing is what
// keeps a later delete from refunding the author a second time.
func (tx *Tx) CancelIfOpen(ctx context.Context, lotteryID int) (escrow int, ok bool, err error) {
	return held(tx.q.CancelIfOpen(ctx, lotteryID))
}

// DeleteDeletable removes the lottery unless it is being drawn, and unless it
// is drawn when allowDrawn is false. It returns the escrow the row held.
func (tx *Tx) DeleteDeletable(ctx context.Context, lotteryID int, allowDrawn bool) (escrow int, ok bool, err error) {
	return held(tx.q.DeleteDeletable(ctx, sqlcgen.DeleteDeletableParams{ID: lotteryID, AllowDrawn: allowDrawn}))
}

func (tx *Tx) AdjustCachedMoemoepoint(ctx context.Context, userID, delta int) error {
	return tx.q.AdjustBalance(ctx, sqlcgen.AdjustBalanceParams{Delta: delta, UserID: userID})
}
