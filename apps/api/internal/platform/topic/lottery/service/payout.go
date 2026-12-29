package service

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/binary"
	"fmt"

	lotteryModel "kun-galgame-api/internal/platform/topic/lottery/model"
)

// pointWeight is the random share a winner draws from a 拼手气 pool. It comes
// out of the revealed seed rather than crypto/rand so the commit-reveal proof
// covers the amounts too, not only who won. Four bytes keep the later
// pool*weight multiplication far away from overflowing int64; the +1 keeps the
// weight sum non-zero so it can be divided by.
func pointWeight(seed string, prizeID, userID int) uint64 {
	mac := hmac.New(sha256.New, []byte(seed))
	mac.Write(fmt.Appendf(nil, "point:%d:%d", prizeID, userID))
	return uint64(binary.BigEndian.Uint32(mac.Sum(nil)[:4])) + 1
}

// pointPayouts turns one point prize into one amount per winner, in the same
// order the winners were ranked.
//
// fixed hands every winner the configured amount. split and random read it as a
// pool and hand out all of it, so a prize with fewer winners than slots pays
// each of them more rather than leaving the remainder unspent — that is the
// point of offering a pool at all.
func pointPayouts(seed string, prize lotteryModel.TopicLotteryPrize, winners []lotteryModel.TopicLotteryEntry) []int {
	n := len(winners)
	if n == 0 || prize.PointAmount <= 0 {
		return make([]int, n)
	}

	out := make([]int, n)
	switch prize.PointMode {
	case lotteryModel.LotteryPointSplit:
		each, remainder := prize.PointAmount/n, prize.PointAmount%n
		for i := range out {
			out[i] = each
			if i < remainder {
				out[i]++
			}
		}

	case lotteryModel.LotteryPointRandom:
		floor := 1
		if prize.PointAmount < n {
			floor = 0
		}
		rest := prize.PointAmount - floor*n

		weights := make([]uint64, n)
		var totalWeight uint64
		for i, w := range winners {
			weights[i] = pointWeight(seed, prize.ID, w.UserID)
			totalWeight += weights[i]
		}
		handed := 0
		for i := range out {
			share := int(uint64(rest) * weights[i] / totalWeight)
			out[i] = floor + share
			handed += share
		}
		// Integer division always leaves a few points behind; they go to the
		// best-ranked winners so the pool is spent exactly.
		for i := 0; handed < rest; i, handed = i+1, handed+1 {
			out[i%n]++
		}

	default:
		for i := range out {
			out[i] = prize.PointAmount
		}
	}
	return out
}

// stampPointPayouts fills in PointAwarded on every winner of a point prize. It
// groups by prize first because a pooled prize is split across exactly the
// people who won that prize, which the flattened slot list does not say.
func stampPointPayouts(
	seed string,
	slots []lotteryModel.TopicLotteryPrize,
	winners []lotteryModel.TopicLotteryEntry,
) {
	byPrize := map[int][]int{}
	for i := range winners {
		if slots[i].Delivery == lotteryModel.LotteryDeliveryPoint {
			byPrize[slots[i].ID] = append(byPrize[slots[i].ID], i)
		}
	}
	for _, indices := range byPrize {
		group := make([]lotteryModel.TopicLotteryEntry, len(indices))
		for k, i := range indices {
			group[k] = winners[i]
		}
		for k, amount := range pointPayouts(seed, slots[indices[0]], group) {
			winners[indices[k]].PointAwarded = amount
		}
	}
}

// escrowRefund is what the author gets back at the draw: the pool they paid
// for less what the winners were actually paid. A lottery created before the
// author paid for it has no escrow and refunds nothing.
func escrowRefund(escrow int, winners []lotteryModel.TopicLotteryEntry) int {
	paid := 0
	for _, w := range winners {
		paid += w.PointAwarded
	}
	if escrow <= paid {
		return 0
	}
	return escrow - paid
}
