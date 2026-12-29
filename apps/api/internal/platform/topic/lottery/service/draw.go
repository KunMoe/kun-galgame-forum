package service

import (
	"context"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"log/slog"
	"sort"
	"strconv"
	"time"

	"kun-galgame-api/internal/infrastructure/sitetime"
	msgModel "kun-galgame-api/internal/platform/message/model"
	msgService "kun-galgame-api/internal/platform/message/service"
	"kun-galgame-api/internal/platform/moemoepoint"
	lotteryModel "kun-galgame-api/internal/platform/topic/lottery/model"
	lotteryRepo "kun-galgame-api/internal/platform/topic/lottery/repository"
	"kun-galgame-api/pkg/userclient"
)

const drawSweepBatch = 50

// NewDrawSeed returns the secret and the commitment published with it. Anyone
// can recompute the winners from the seed once it is revealed, so the author
// cannot pick a favourable ordering after seeing who entered. This defends
// against the topic author, not against the site operator, which is the honest
// boundary of a commit-reveal scheme run on the operator's own server.
func NewDrawSeed() (seed, seedHash string) {
	raw := make([]byte, 32)
	if _, err := rand.Read(raw); err != nil {
		// crypto/rand failing is not a condition to paper over with time.Now().
		panic("抽奖随机数生成失败: " + err.Error())
	}
	seed = hex.EncodeToString(raw)
	sum := sha256.Sum256([]byte(seed))
	return seed, hex.EncodeToString(sum[:])
}

func rankKey(seed string, lotteryID, userID int) string {
	mac := hmac.New(sha256.New, []byte(seed))
	// errcheck ships a default exclusion for (hash.Hash).Write but not for
	// fmt.Fprintf to a hash, so writing this the Fprintf way fails CI.
	mac.Write(fmt.Appendf(nil, "%d:%d", lotteryID, userID))
	return hex.EncodeToString(mac.Sum(nil))
}

// DrawOpen is the author's manual draw. It takes the same status flip the sweep
// takes, so the two cannot both draw the same lottery.
func (s *LotteryService) DrawOpen(ctx context.Context, lotteryID int) error {
	taken, err := s.lotteryRepo.StartDrawing(ctx, lotteryID)
	if err != nil {
		return err
	}
	if !taken {
		return ErrLotteryNotOpen
	}
	lottery, err := s.lotteryRepo.FindByID(ctx, lotteryID)
	if err != nil {
		return err
	}
	if err := s.draw(ctx, lottery); err != nil {
		if releaseErr := s.lotteryRepo.ReleaseDrawing(ctx, lotteryID); releaseErr != nil {
			slog.Error("退回待开奖队列失败", "lottery_id", lotteryID, "error", releaseErr)
		}
		return err
	}
	return nil
}

// draw fixes the winner list once and writes it down. It never recomputes:
// re-deriving winners at read time would change the answer every time someone
// new entered or a participant got banned.
func (s *LotteryService) draw(ctx context.Context, lottery *lotteryModel.TopicLottery) error {
	prizes, err := s.lotteryRepo.FindPrizes(ctx, lottery.ID)
	if err != nil {
		return fmt.Errorf("获取奖项失败: %w", err)
	}
	slots := make([]lotteryModel.TopicLotteryPrize, 0, len(prizes))
	for _, p := range prizes {
		for i := 0; i < p.Slots; i++ {
			slots = append(slots, p)
		}
	}

	var winners, pool []lotteryModel.TopicLotteryEntry
	if lottery.EntryMode == lotteryModel.LotteryEntryFloor {
		winners, err = s.pickFloorWinners(ctx, lottery, len(slots))
	} else {
		pool, err = s.eligiblePool(ctx, lottery)
		if err == nil {
			winners = takeLowestRanked(pool, len(slots))
		}
	}
	if err != nil {
		return err
	}

	stampPointPayouts(lottery.Seed, slots, winners)
	refund := escrowRefund(lottery.PointEscrow, winners)

	now := time.Now()
	err = s.lotteryRepo.InTx(ctx, func(tx *lotteryRepo.Tx) error {
		for i := range winners {
			if err := s.settle(ctx, tx, &winners[i], slots[i], now); err != nil {
				return err
			}
		}
		if err := tx.SyncEntryCount(ctx, lottery.ID); err != nil {
			return err
		}
		if refund > 0 {
			if err := tx.AdjustCachedMoemoepoint(ctx, lottery.UserID, refund); err != nil {
				return err
			}
		}
		return tx.FinishDraw(ctx, lottery.ID, now)
	})
	if err != nil {
		return fmt.Errorf("写入开奖结果失败: %w", err)
	}

	s.afterDraw(ctx, lottery, slots, winners, pool, refund)
	return nil
}

func (s *LotteryService) settle(ctx context.Context, tx *lotteryRepo.Tx, winner *lotteryModel.TopicLotteryEntry, prize lotteryModel.TopicLotteryPrize, now time.Time) error {
	winner.PrizeID, winner.WonAt = prize.ID, &now
	winner.Fulfillment = lotteryModel.LotteryFulfillPending
	switch prize.Delivery {
	case lotteryModel.LotteryDeliveryPoint:
		winner.Fulfillment = lotteryModel.LotteryFulfillReceived
	case lotteryModel.LotteryDeliveryCode:
		codeID, err := tx.TakeCode(ctx, prize.ID, winner.UserID)
		if errors.Is(err, lotteryRepo.ErrNotFound) {
			// A prize with fewer codes than slots is the author's mistake, not a
			// reason to abort the whole draw: the other winners keep their prizes
			// and this one falls back to manual delivery.
			slog.Warn("兑换码不足, 该名额改为人工发放",
				"lottery_id", winner.LotteryID, "prize_id", prize.ID, "user_id", winner.UserID)
			break
		}
		if err != nil {
			return err
		}
		deadline := now.Add(lotteryClaimGrace)
		winner.CodeID, winner.ClaimDeadline = codeID, &deadline
	}
	return tx.SaveWinner(ctx, winner)
}

// eligiblePool ranks every eligible entry by HMAC(seed, lottery:user). Ban
// status is re-checked HERE rather than at entry time: an account banned between
// entering and the draw must not win, and the entry may be weeks old.
func (s *LotteryService) eligiblePool(
	ctx context.Context,
	lottery *lotteryModel.TopicLottery,
) ([]lotteryModel.TopicLotteryEntry, error) {
	entries, err := s.lotteryRepo.FindEntries(ctx, lottery.ID)
	if err != nil {
		return nil, fmt.Errorf("获取参与记录失败: %w", err)
	}
	uids := userclient.CollectIDs(entries, func(e lotteryModel.TopicLotteryEntry) int { return e.UserID })
	userMap := s.userClient.Hydrate(ctx, uids)

	pool := make([]lotteryModel.TopicLotteryEntry, 0, len(entries))
	for _, e := range entries {
		if !userclient.IsRenderable(userMap[e.UserID]) {
			continue
		}
		e.RankKey = rankKey(lottery.Seed, lottery.ID, e.UserID)
		pool = append(pool, e)
	}
	sort.Slice(pool, func(i, j int) bool { return pool[i].RankKey < pool[j].RankKey })
	return pool, nil
}

func takeLowestRanked(pool []lotteryModel.TopicLotteryEntry, slots int) []lotteryModel.TopicLotteryEntry {
	if len(pool) > slots {
		return pool[:slots]
	}
	return pool
}

// pickFloorWinners resolves the floor rule against the replies that exist right
// now. A floor nobody reached, or one whose reply was deleted, simply has no
// winner — inventing a substitute would break the one property a floor lottery
// has, that a reader can verify it by counting.
func (s *LotteryService) pickFloorWinners(
	ctx context.Context,
	lottery *lotteryModel.TopicLottery,
	slots int,
) ([]lotteryModel.TopicLotteryEntry, error) {
	floors, err := ParseFloorRule(lottery.FloorRule, slots)
	if err != nil {
		return nil, fmt.Errorf("楼层规则无法解析: %w", err)
	}
	replies, err := s.lotteryRepo.FindRepliesByFloors(ctx, lottery.TopicID, floors)
	if err != nil {
		return nil, fmt.Errorf("获取楼层失败: %w", err)
	}
	byFloor := make(map[int]int, len(replies))
	for _, r := range replies {
		byFloor[r.Floor] = r.UserID
	}

	uids := make([]int, 0, len(replies))
	for _, r := range replies {
		uids = append(uids, r.UserID)
	}
	userMap := s.userClient.Hydrate(ctx, uids)

	seen := map[int]bool{}
	out := make([]lotteryModel.TopicLotteryEntry, 0, len(floors))
	for _, floor := range floors {
		uid, ok := byFloor[floor]
		if !ok || uid == lottery.UserID || seen[uid] {
			continue
		}
		if !userclient.IsRenderable(userMap[uid]) {
			continue
		}
		seen[uid] = true
		out = append(out, lotteryModel.TopicLotteryEntry{
			LotteryID: lottery.ID, UserID: uid, ReplyFloor: floor,
		})
	}
	return out, nil
}

func (s *LotteryService) afterDraw(ctx context.Context,
	lottery *lotteryModel.TopicLottery,
	slots []lotteryModel.TopicLotteryPrize,
	winners, pool []lotteryModel.TopicLotteryEntry,
	refund int,
) {
	won := make(map[int]bool, len(winners))
	specs := make([]msgService.Spec, 0, len(pool))
	for i := range winners {
		prize := slots[i]
		won[winners[i].UserID] = true
		content := fmt.Sprintf("恭喜您在抽奖「%s」中获得 %s", lottery.Title, prize.Name)
		if prize.Delivery == lotteryModel.LotteryDeliveryPoint && winners[i].PointAwarded > 0 {
			content += fmt.Sprintf(", 已发放 %d 萌萌点", winners[i].PointAwarded)
		}
		if prize.Delivery == lotteryModel.LotteryDeliveryCode && winners[i].ClaimDeadline != nil {
			content += fmt.Sprintf(", 请在 %s 前领取兑换码",
				winners[i].ClaimDeadline.In(sitetime.Location()).Format("2006-01-02 15:04"))
		}
		specs = append(specs, msgService.Spec{
			SenderID:   lottery.UserID,
			ReceiverID: winners[i].UserID,
			Kind:       msgService.NotifyLotteryWon,
			Content:    content,
			TopicID:    lottery.TopicID,
			Ref:        msgModel.LotteryRef(lottery.ID, lottery.TopicID),
		})
		if prize.Delivery == lotteryModel.LotteryDeliveryPoint && winners[i].PointAwarded > 0 {
			// content_approved is the only credit reason infra exposes to a
			// downstream, so a lottery payout shows up in the user's moemoepoint
			// log labelled as approved content. Relabelling needs a new reason on
			// the OAuth side, not a local workaround.
			s.award(winners[i].UserID, winners[i].PointAwarded,
				moemoepoint.ReasonContentApproved,
				moemoepoint.Ref("topic_lottery", lottery.ID),
				fmt.Sprintf("kungal:lottery_won:%d_%d", lottery.ID, winners[i].UserID))
		}
	}
	// Someone who entered and lost is still waiting on an answer, and the topic
	// page will not tell them unless they go back and look.
	for _, entry := range pool {
		if won[entry.UserID] {
			continue
		}
		specs = append(specs, msgService.Spec{
			SenderID:   lottery.UserID,
			ReceiverID: entry.UserID,
			Kind:       msgService.NotifyLotteryClosed,
			Content:    fmt.Sprintf("您参与的抽奖「%s」已经开奖, 很遗憾这次没有中奖", lottery.Title),
			TopicID:    lottery.TopicID,
			Ref:        msgModel.LotteryRef(lottery.ID, lottery.TopicID),
		})
	}
	if refund > 0 {
		s.award(lottery.UserID, refund, moemoepoint.ReasonContentApproved,
			moemoepoint.Ref("topic_lottery_escrow", lottery.ID), EscrowRefundKey(lottery.ID))
	}
	if spec, ok := drawLeftovers(lottery, slots, len(winners), refund); ok {
		specs = append(specs, spec)
	}
	if err := s.notifier.EmitMany(ctx, nil, specs); err != nil {
		slog.Warn("开奖通知发送失败", "lottery_id", lottery.ID, "error", err)
	}
}

// A lottery is refunded at most once in its life: the draw, a cancel and a
// delete each zero point_escrow in the transaction that decides the refund.
func EscrowRefundKey(lotteryID int) string {
	return moemoepoint.Key("lottery_escrow_refund", "topic_lottery_"+strconv.Itoa(lotteryID))
}
