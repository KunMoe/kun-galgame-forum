package app

import (
	"context"
	"log/slog"
	"time"

	"kun-galgame-api/internal/infrastructure/schedule"
	activitypush "kun-galgame-api/internal/platform/activity/push"
	"kun-galgame-api/internal/platform/galgame/catalogsync"
	mergeService "kun-galgame-api/internal/platform/galgame/merge/service"
	ratingService "kun-galgame-api/internal/platform/galgame/rating/service"
	"kun-galgame-api/internal/platform/image/refping"
	msgRepo "kun-galgame-api/internal/platform/message/repository"
	purgeRepo "kun-galgame-api/internal/platform/purge/repository"
	"kun-galgame-api/internal/platform/setting"
	stickerapiv1 "kun-galgame-api/internal/platform/sticker/apiv1"
	"kun-galgame-api/internal/platform/storelink"
	"kun-galgame-api/internal/platform/topic/ai"
	lotteryService "kun-galgame-api/internal/platform/topic/lottery/service"
	pollService "kun-galgame-api/internal/platform/topic/poll/service"
	"kun-galgame-api/internal/platform/user/state"
	"kun-galgame-api/internal/platform/viewstats"
	"kun-galgame-api/pkg/imageclient"

	"github.com/jackc/pgx/v5/pgxpool"
)

const expiryBatch = 5000

type jobDeps struct {
	pool     *pgxpool.Pool
	settings *setting.Store
	images   *imageclient.Client

	users     *state.Store
	messages  *msgRepo.MessageRepository
	purges    *purgeRepo.PurgeRepository
	links     *storelink.Resolver
	stickers  *stickerapiv1.Service
	topicAI   *ai.TopicAI
	lotteries *lotteryService.LotteryDrawer
	polls     *pollService.Deadlines

	claims       *catalogsync.ClaimEventSync
	revisions    *catalogsync.EditRevisionSync
	contributors *catalogsync.ContributorSync
	mirror       *catalogsync.Mirror
	merges       *mergeService.Sync
	ratings      *ratingService.RatingMirror
	heldRatings  *ratingService.HeldRatingSweep

	activities *activitypush.Pusher
	anchors    *activitypush.Presenter
}

func recurringJobs(d jobDeps) []schedule.Job {
	return []schedule.Job{
		{Name: "每日计数重置", Spec: "0 0 * * *", Run: report("每日计数重置", d.users.ResetDaily)},
		{Name: "浏览量滚动统计", Spec: "0 0 * * *", Run: func(ctx context.Context) {
			if err := viewstats.RunRollup(ctx, d.pool); err != nil {
				slog.Error("浏览量滚动统计失败", "error", err)
				return
			}
			slog.Info("浏览量滚动统计完成")
		}},
		{Name: "内容图 reference-ping", Spec: "0 4 * * *", Run: d.pingImages},

		{Name: "galgame claim 同步", Spec: "*/10 * * * *", Run: d.claims.Run},
		{Name: "galgame revision 同步", Spec: "*/10 * * * *", Run: d.revisions.Run},
		{Name: "galgame contributor 同步", Spec: "*/15 * * * *", Run: d.contributors.Run},
		{Name: "galgame catalog 镜像信道同步", Spec: "*/10 * * * *", Run: d.mirror.RunMirror},
		// Two minutes, not ten: rows never checked head the verify window, so the
		// beat is how long a row created this minute is shown to every SFW reader
		// before its verdict lands.
		{Name: "galgame catalog 镜像核对", Spec: "*/2 * * * *", Run: d.mirror.RunVerify},
		{Name: "galgame 合并同步", Spec: "*/30 * * * *", Run: d.merges.Run},
		{Name: "评分镜像同步", Spec: "*/2 * * * *", Run: d.ratings.Run},
		{Name: "暂存评分清扫", Spec: "17 * * * *", Run: d.heldRatings.Run},

		// Every minute, not every ten: a lottery deadline is a promise to the people
		// waiting for it, and the sweep is one indexed query against two tables.
		{Name: "抽奖到点处理", Spec: "* * * * *", Run: d.lotteries.Run},
		{Name: "投票截止通知", Spec: "* * * * *", Run: func(ctx context.Context) { d.polls.Sweep(ctx) }},
		{Name: "话题自动分区复核与摘要补全", Spec: "*/10 * * * *", Run: d.topicAI.Sweep},

		{Name: "活动推送对账", Spec: "30 4 * * *", Run: d.activities.Reconcile},
		{Name: "评论对象展示对账", Spec: "0 5 * * *", Run: d.anchors.Reconcile},

		{Name: "清空存档过期清理", Spec: "30 3 * * *", Run: report("清空存档过期清理", func(ctx context.Context) (int64, error) {
			return d.purges.ExpireArchive(ctx, time.Now().Add(-purgeRepo.ArchiveRetention), expiryBatch)
		})},
		{Name: "已读通知过期清理", Spec: "45 3 * * *", Run: expireReadNotifications(d.messages, func() int { return d.settings.Int(setting.NotificationRetentionDays) })},
		{Name: "dlsite 优惠券活动刷新", Spec: "*/10 * * * *", Run: d.links.RefreshCampaign},
		{Name: "表情包列表刷新", Spec: "5 * * * *", Run: d.stickers.Refresh},
	}
}

// report logs how many rows a job changed, or why it failed.
func report(name string, run func(context.Context) (int64, error)) func(context.Context) {
	return func(ctx context.Context) {
		n, err := run(ctx)
		if err != nil {
			slog.Error(name+"失败", "affected", n, "error", err)
			return
		}
		slog.Info(name+"完成", "affected", n)
	}
}

func expireReadNotifications(repo *msgRepo.MessageRepository, retentionDays func() int) func(context.Context) {
	expire := report("已读通知过期清理", func(ctx context.Context) (int64, error) {
		return repo.DeleteReadBefore(ctx, time.Now().AddDate(0, 0, -retentionDays()), expiryBatch)
	})
	return func(ctx context.Context) {
		if retentionDays() > 0 {
			expire(ctx)
		}
	}
}

func (d jobDeps) pingImages(ctx context.Context) {
	if d.images == nil {
		slog.Warn("image client 未配置, 跳过内容图 reference-ping —— 内容图存在被 image-gc 回收的风险")
		return
	}
	distinct, updated, err := refping.Run(ctx, d.pool, d.images)
	if err != nil {
		slog.Error("内容图 reference-ping 失败", "distinct", distinct, "updated", updated, "error", err)
		return
	}
	slog.Info("内容图 reference-ping 完成", "distinct_hashes", distinct, "updated", updated)
}
