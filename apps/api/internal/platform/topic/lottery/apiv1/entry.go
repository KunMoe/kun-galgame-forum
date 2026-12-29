package apiv1

import (
	"context"
	"errors"
	"log/slog"
	"slices"
	"strconv"
	"time"

	"kun-galgame-api/internal/infrastructure/httpapi"
	"kun-galgame-api/internal/infrastructure/httpapi/repr"
	lotteryModel "kun-galgame-api/internal/platform/topic/lottery/model"
	lotteryRepo "kun-galgame-api/internal/platform/topic/lottery/repository"
	lotteryService "kun-galgame-api/internal/platform/topic/lottery/service"
	"kun-galgame-api/pkg/problem"
	"kun-galgame-api/pkg/userclient"
)

func (l *Lotteries) enterLottery(ctx context.Context, in *lotteryInput) (*lotteryOutput, error) {
	lottery, _, user, prob := l.visibleLottery(ctx, in.LotteryID)
	if prob != nil {
		return nil, prob
	}
	if _, err := l.lots.FindEntry(ctx, lottery.ID, user.ID); err == nil {
		return l.lotteryOut(ctx, lottery.ID, user, false)
	} else if !errors.Is(err, lotteryRepo.ErrNotFound) {
		return nil, problem.Internal(err)
	}
	reason, err := l.svc.EntryBlock(ctx, lottery, user.ID)
	if err != nil {
		return nil, problem.Internal(err)
	}
	switch reason {
	case "":
	case lotteryService.EntryBlockNotOpen, lotteryService.EntryBlockPastClosesAt:
		return nil, lotteryClosed()
	default:
		return nil, lotteryIneligible(reason)
	}
	err = l.lots.InTx(ctx, func(tx *lotteryRepo.Tx) error {
		inserted, err := tx.InsertEntryIfAbsent(ctx, lottery.ID, user.ID)
		if err != nil || !inserted {
			return err
		}
		return tx.SyncEntryCount(ctx, lottery.ID)
	})
	if err != nil {
		return nil, problem.Internal(err)
	}
	return l.lotteryOut(ctx, lottery.ID, user, false)
}

func (l *Lotteries) withdrawLottery(ctx context.Context, in *lotteryInput) (*lotteryOutput, error) {
	lottery, _, user, prob := l.visibleLottery(ctx, in.LotteryID)
	if prob != nil {
		return nil, prob
	}
	entry, err := l.lots.FindEntry(ctx, lottery.ID, user.ID)
	if errors.Is(err, lotteryRepo.ErrNotFound) {
		return l.lotteryOut(ctx, lottery.ID, user, false)
	}
	if err != nil {
		return nil, problem.Internal(err)
	}
	pastClose := lottery.Deadline != nil && time.Now().After(*lottery.Deadline)
	if entry.PrizeID > 0 || lottery.Status != lotteryModel.LotteryStatusOpen || pastClose {
		return nil, lotteryClosed()
	}
	err = l.lots.InTx(ctx, func(tx *lotteryRepo.Tx) error {
		deleted, err := tx.DeleteUnwonEntry(ctx, lottery.ID, user.ID)
		if err != nil || !deleted {
			return err
		}
		return tx.SyncEntryCount(ctx, lottery.ID)
	})
	if err != nil {
		return nil, problem.Internal(err)
	}
	return l.lotteryOut(ctx, lottery.ID, user, false)
}

type lotteryWinnerInput struct {
	LotteryID string `path:"lottery_id" pattern:"^[1-9][0-9]{0,18}$" maxLength:"19" doc:"Lottery id."`
	WinnerID  string `path:"winner_id" pattern:"^[1-9][0-9]{0,18}$" maxLength:"19" doc:"Winner id, as in LotteryWinner.id."`
}

func (l *Lotteries) getLotteryWinner(ctx context.Context, in *lotteryWinnerInput) (*lotteryWinnerOutput, error) {
	lottery, _, _, prob := l.visibleLottery(ctx, in.LotteryID)
	if prob != nil {
		return nil, prob
	}
	winnerID, ok := repr.ParsePathID(in.WinnerID)
	if !ok {
		return nil, httpapi.NotFound()
	}
	entry, err := l.lots.FindWinner(ctx, lottery.ID, winnerID)
	if errors.Is(err, lotteryRepo.ErrNotFound) {
		return nil, httpapi.NotFound()
	}
	if err != nil {
		return nil, problem.Internal(err)
	}
	return l.winnerOut(ctx, entry)
}

func (l *Lotteries) winnerOut(ctx context.Context, entry *lotteryModel.TopicLotteryEntry) (*lotteryWinnerOutput, error) {
	users, prob := l.reads.LookupUsers(ctx, []int{entry.UserID})
	if prob != nil {
		return nil, prob
	}
	u, ok := users[entry.UserID]
	if ok && !userclient.IsRenderable(u) {
		return nil, httpapi.NotFound()
	}
	if !ok {
		u = userclient.Placeholder(entry.UserID)
	}
	return &lotteryWinnerOutput{Body: mapWinner(l.reads.Cdn, *entry, u)}, nil
}

// offlineMoves is the fulfillment state machine for a prize the author hands
// over off the site. Code and point prizes are moved by the system alone.
var offlineMoves = map[string][]string{
	lotteryModel.LotteryFulfillPending: {lotteryModel.LotteryFulfillShipped, lotteryModel.LotteryFulfillReceived, lotteryModel.LotteryFulfillForfeited},
	lotteryModel.LotteryFulfillShipped: {lotteryModel.LotteryFulfillPending, lotteryModel.LotteryFulfillReceived, lotteryModel.LotteryFulfillForfeited},
}

var winnerMayMoveTo = []string{lotteryModel.LotteryFulfillReceived, lotteryModel.LotteryFulfillForfeited}

func (l *Lotteries) updateLotteryWinner(ctx context.Context, in *updateLotteryWinnerInput) (*lotteryWinnerOutput, error) {
	if prob := l.ready(); prob != nil {
		return nil, prob
	}
	user := httpapi.User(ctx)
	lottery, prob := l.findLottery(ctx, in.LotteryID)
	if prob != nil {
		return nil, prob
	}
	winnerID, ok := repr.ParsePathID(in.WinnerID)
	if !ok {
		return nil, httpapi.NotFound()
	}
	entry, err := l.lots.FindWinner(ctx, lottery.ID, winnerID)
	if errors.Is(err, lotteryRepo.ErrNotFound) {
		return nil, httpapi.NotFound()
	}
	if err != nil {
		return nil, problem.Internal(err)
	}

	// The winner acts on their own prize whether or not they can still read the
	// topic, as with revealLotteryCode; everyone else goes through the topic.
	isWinner := entry.UserID == user.ID
	if !isWinner {
		visible, _, _, prob := l.visibleLottery(ctx, in.LotteryID)
		if prob != nil {
			return nil, prob
		}
		lottery = visible
	}
	manage := capsForLottery(lottery, user).Manage
	target := in.Body.Fulfillment
	if !manage && !(isWinner && slices.Contains(winnerMayMoveTo, target)) {
		return nil, httpapi.PermissionRequired()
	}
	if target != entry.Fulfillment {
		prize, err := l.lots.FindPrizeByID(ctx, entry.PrizeID)
		if err != nil {
			return nil, problem.Internal(err)
		}
		if prize.Delivery != lotteryModel.LotteryDeliveryManual {
			return nil, invalidStateTransition("This prize is delivered by the site; its fulfillment is not moved by hand.")
		}
		if !slices.Contains(offlineMoves[entry.Fulfillment], target) {
			return nil, invalidStateTransition("The winner is " + entry.Fulfillment + ", which is final.")
		}
		moved, err := l.lots.MoveFulfillment(ctx, entry.ID, []string{entry.Fulfillment}, target)
		if err != nil {
			return nil, problem.Internal(err)
		}
		if !moved {
			return nil, invalidStateTransition("The winner's fulfillment changed while this request was made.")
		}
		entry.Fulfillment = target
		if isWinner && target == lotteryModel.LotteryFulfillForfeited {
			l.svc.NotifyPrizeGivenUp(ctx, lottery, prize, entry.UserID)
		}
	}
	return l.winnerOut(ctx, entry)
}

// revealLotteryCode is the only place a code leaves the database in plain
// text. It is a POST so that no page load can fetch it: Nuxt inlines every
// payload fetched during SSR into the page's __NUXT__ blob. It takes no
// Idempotency-Key either, because the idempotency store would keep the
// response, code and all, in Redis for a day (K22).
func (l *Lotteries) revealLotteryCode(ctx context.Context, in *lotteryInput) (*lotteryCodeRevealOutput, error) {
	if prob := l.ready(); prob != nil {
		return nil, prob
	}
	user := httpapi.User(ctx)
	lottery, prob := l.findLottery(ctx, in.LotteryID)
	if prob != nil {
		return nil, prob
	}
	entry, err := l.lots.FindEntry(ctx, lottery.ID, user.ID)
	if errors.Is(err, lotteryRepo.ErrNotFound) {
		return nil, httpapi.NotFound()
	}
	if err != nil {
		return nil, problem.Internal(err)
	}
	if entry.PrizeID == 0 || entry.CodeID == 0 {
		return nil, httpapi.NotFound()
	}
	if entry.Fulfillment == lotteryModel.LotteryFulfillForfeited {
		return nil, problem.New(problem.CodeRedemptionCodeForfeited, "The code was given up or not revealed in time.")
	}
	code, err := l.lots.FindCodeByID(ctx, entry.CodeID)
	if err != nil {
		return nil, problem.Internal(err)
	}
	if code.ClaimedBy != user.ID {
		return nil, httpapi.NotFound()
	}
	plain, err := l.svc.OpenCode(code.Secret)
	if err != nil {
		slog.Error("lottery redemption code failed to open", "lottery_id", lottery.ID, "code_id", code.ID, "error", err)
		return nil, problem.Internal(err)
	}
	if entry.Fulfillment != lotteryModel.LotteryFulfillReceived {
		moved, err := l.lots.MoveFulfillment(ctx, entry.ID,
			[]string{lotteryModel.LotteryFulfillPending, lotteryModel.LotteryFulfillShipped}, lotteryModel.LotteryFulfillReceived)
		if err != nil {
			return nil, problem.Internal(err)
		}
		if !moved {
			return nil, problem.New(problem.CodeRedemptionCodeForfeited, "The code was forfeited while this request was made.")
		}
	}
	return &lotteryCodeRevealOutput{Body: LotteryCodeReveal{
		Object:         "lottery_code_reveal",
		LotteryID:      repr.DecimalID(strconv.Itoa(lottery.ID)),
		RedemptionCode: plain,
	}}, nil
}

// The author alone, not staff: managing a lottery is no reason to read the
// author's codes.
func (l *Lotteries) revealLotteryReturnedCodes(ctx context.Context, in *lotteryInput) (*lotteryReturnedCodesOutput, error) {
	if prob := l.ready(); prob != nil {
		return nil, prob
	}
	user := httpapi.User(ctx)
	lottery, prob := l.findLottery(ctx, in.LotteryID)
	if prob != nil {
		return nil, prob
	}
	if lottery.UserID != user.ID {
		return nil, httpapi.NotFound()
	}
	items := []LotteryReturnedCode{}
	if !settled(lottery.Status) {
		return &lotteryReturnedCodesOutput{Body: repr.NewList(items, nil)}, nil
	}
	rows, err := l.lots.FindReturnedCodes(ctx, lottery.ID)
	if err != nil {
		return nil, problem.Internal(err)
	}
	for _, row := range rows {
		plain, err := l.svc.OpenCode(row.Secret)
		if err != nil {
			slog.Error("lottery redemption code failed to open", "lottery_id", lottery.ID, "code_id", row.ID, "error", err)
			return nil, problem.Internal(err)
		}
		reason := "unassigned"
		if row.Forfeited {
			reason = "forfeited"
		}
		items = append(items, LotteryReturnedCode{
			Object:         "lottery_returned_code",
			PrizeID:        repr.ID(row.PrizeID),
			ReturnReason:   reason,
			RedemptionCode: plain,
		})
	}
	return &lotteryReturnedCodesOutput{Body: repr.NewList(items, nil)}, nil
}
