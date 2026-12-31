package model

import "kun-galgame-api/internal/platform/topic/lottery/repository/sqlcgen"

const (
	LotteryEntrySignup = "signup"
	LotteryEntryReply  = "reply"
	LotteryEntryFloor  = "floor"

	LotteryDrawDeadline  = "deadline"
	LotteryDrawManual    = "manual"
	LotteryDrawThreshold = "threshold"

	LotteryStatusOpen = "open"
	// The sweep flips open -> drawing in the same statement that selects the
	// lottery, so a draw that outlives its minute is not started a second time
	// and the prizes are not handed out twice.
	LotteryStatusDrawing   = "drawing"
	LotteryStatusDrawn     = "drawn"
	LotteryStatusCancelled = "cancelled"

	LotteryDeliveryCode   = "code"
	LotteryDeliveryManual = "manual"
	LotteryDeliveryPoint  = "point"

	// How a point prize reads its amount: per winner, or as a pool that this
	// prize's winners share out.
	LotteryPointFixed  = "fixed"
	LotteryPointSplit  = "split"
	LotteryPointRandom = "random"

	LotteryFulfillPending   = "pending"
	LotteryFulfillShipped   = "shipped"
	LotteryFulfillReceived  = "received"
	LotteryFulfillForfeited = "forfeited"
)

type (
	TopicLottery      = sqlcgen.TopicLottery
	TopicLotteryPrize = sqlcgen.TopicLotteryPrize
	TopicLotteryCode  = sqlcgen.TopicLotteryCode
	TopicLotteryEntry = sqlcgen.TopicLotteryEntry
)
