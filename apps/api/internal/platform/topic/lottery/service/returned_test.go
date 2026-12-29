package service

import (
	"strings"
	"testing"

	msgService "kun-galgame-api/internal/platform/message/service"

	lotteryModel "kun-galgame-api/internal/platform/topic/lottery/model"
)

func TestDrawLeftoversCountsTheEmptyTail(t *testing.T) {
	lottery := &lotteryModel.TopicLottery{ID: 3, TopicID: 9, UserID: 5, Title: "t"}
	code := lotteryModel.TopicLotteryPrize{ID: 1, Delivery: lotteryModel.LotteryDeliveryCode}
	offline := lotteryModel.TopicLotteryPrize{ID: 2, Delivery: lotteryModel.LotteryDeliveryManual}
	point := lotteryModel.TopicLotteryPrize{ID: 3, Delivery: lotteryModel.LotteryDeliveryPoint}
	slots := []lotteryModel.TopicLotteryPrize{code, code, offline, point, point}

	spec, ok := drawLeftovers(lottery, slots, 1, 20)
	if !ok {
		t.Fatal("four empty slots must notify the author")
	}
	if spec.ReceiverID != 5 || spec.SenderID != 0 || spec.Kind != msgService.NotifyLotteryReturned || spec.TopicID != 9 {
		t.Fatalf("spec %+v", spec)
	}
	for _, want := range []string{"有 4 个名额", "1 个兑换码", "1 份线下奖品", "20 萌萌点"} {
		if !strings.Contains(spec.Content, want) {
			t.Errorf("content %q lacks %q", spec.Content, want)
		}
	}

	if _, ok := drawLeftovers(lottery, slots, 5, 0); ok {
		t.Error("a full draw has nothing to return")
	}
	if _, ok := drawLeftovers(lottery, []lotteryModel.TopicLotteryPrize{point}, 0, 0); ok {
		t.Error("an empty point slot with no escrow returns nothing")
	}
}
