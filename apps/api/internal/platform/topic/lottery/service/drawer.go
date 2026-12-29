package service

import (
	"context"
	"fmt"
	"log/slog"
	"sync"
	"time"

	msgModel "kun-galgame-api/internal/platform/message/model"
	msgService "kun-galgame-api/internal/platform/message/service"
)

type LotteryDrawer struct {
	svc     *LotteryService
	running sync.Mutex
}

// How long a winner has to reveal a code prize before the sweep voids it.
const lotteryClaimGrace = 7 * 24 * time.Hour

func NewLotteryDrawer(svc *LotteryService) *LotteryDrawer {
	return &LotteryDrawer{svc: svc}
}

func (d *LotteryDrawer) Run() {
	if !d.running.TryLock() {
		return
	}
	defer d.running.Unlock()

	ctx := context.Background()
	drawn := d.svc.sweepDueLotteries(ctx)
	expired := d.svc.sweepExpiredClaims(ctx)
	if drawn > 0 || expired > 0 {
		slog.Info("抽奖到点处理完成", "lotteries_drawn", drawn, "claims_expired", expired)
	}
}

func (s *LotteryService) sweepDueLotteries(ctx context.Context) int {
	due, err := s.lotteryRepo.ClaimDue(ctx, drawSweepBatch)
	if err != nil {
		slog.Warn("抽奖到点扫描失败", "error", err)
		return 0
	}
	drawn := 0
	for i := range due {
		if err := s.draw(ctx, &due[i]); err != nil {
			slog.Warn("自动开奖失败, 已退回待开奖队列", "lottery_id", due[i].ID, "error", err)
			if err := s.lotteryRepo.ReleaseDrawing(ctx, due[i].ID); err != nil {
				slog.Error("退回待开奖队列失败, 该抽奖会卡在 drawing",
					"lottery_id", due[i].ID, "error", err)
			}
			continue
		}
		drawn++
	}
	return drawn
}

// sweepExpiredClaims voids a code prize the winner never revealed. The code goes
// back to the lottery's author, who reads it with revealLotteryReturnedCodes;
// it is never drawn again for someone else.
func (s *LotteryService) sweepExpiredClaims(ctx context.Context) int {
	expired, err := s.lotteryRepo.ClaimExpiredCodeWins(ctx, drawSweepBatch)
	if err != nil {
		slog.Warn("兑换码领取期限扫描失败", "error", err)
		return 0
	}
	if len(expired) == 0 {
		return 0
	}
	specs := make([]msgService.Spec, 0, len(expired))
	for _, entry := range expired {
		lottery, err := s.lotteryRepo.FindByID(ctx, entry.LotteryID)
		if err != nil {
			continue
		}
		specs = append(specs, msgService.Spec{
			SenderID:   lottery.UserID,
			ReceiverID: entry.UserID,
			Kind:       msgService.NotifyLotteryExpired,
			Content: fmt.Sprintf("您在抽奖「%s」中的兑换码超过领取期限未领取, 已作废",
				lottery.Title),
			TopicID: lottery.TopicID,
			Ref:     msgModel.LotteryRef(lottery.ID, lottery.TopicID),
		}, expiredCodeReturned(lottery, entry.UserID))
	}
	if err := s.notifier.EmitMany(ctx, nil, specs); err != nil {
		slog.Warn("兑换码过期通知发送失败", "error", err)
	}
	return len(expired)
}
