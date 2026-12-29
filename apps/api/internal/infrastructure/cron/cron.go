package cron

import (
	"context"
	"log/slog"
	"time"

	"kun-galgame-api/internal/infrastructure/database"
	"kun-galgame-api/internal/platform/viewstats"
	"kun-galgame-api/pkg/imageclient"

	"github.com/redis/go-redis/v9"
	"github.com/robfig/cron/v3"
	"gorm.io/gorm"
)

const ScheduleTZ = "Asia/Shanghai"

func ScheduleLocation() *time.Location {
	loc, err := time.LoadLocation(ScheduleTZ)
	if err != nil {
		return time.Local
	}
	return loc
}

// Every field is a bare func(), so positional arguments would put a job on
// another job's schedule with nothing to notice it.
type Jobs struct {
	GalgameClaimSync           func(context.Context)
	GalgameRevisionSync        func(context.Context)
	GalgameContributorSync     func(context.Context)
	GalgameCatalogMirror       func(context.Context)
	GalgameCatalogMirrorVerify func(context.Context)
	GalgameMergeSync           func(context.Context)
	RatingMirror               func(context.Context)
	HeldRatingSweep            func(context.Context)
	DlsiteCampaignRefresh      func(context.Context)
	LotteryDeadlines           func(context.Context)
	PollDeadlines              func(context.Context)
	UserPurgeArchiveExpiry     func(context.Context)
	StickerPackRefresh         func(context.Context)
	NotificationRetention      func(context.Context)
	TopicAISweep               func(context.Context)
}

func Start(
	db *gorm.DB,
	rdb *redis.Client,
	imgCli *imageclient.Client,
	jobs Jobs,
) func() {
	loc, err := time.LoadLocation(ScheduleTZ)
	if err != nil {
		slog.Warn("加载定时任务时区失败, 回退到进程本地时区", "tz", ScheduleTZ, "error", err)
		loc = time.Local
	}
	c := cron.New(cron.WithLocation(loc))

	schedule(c, "0 0 * * *", "每日计数重置", func(ctx context.Context) {
		resetDaily(db)
	})

	schedule(c, "0 0 * * *", "浏览量滚动统计", func(ctx context.Context) {
		if err := viewstats.RunRollup(ctx, database.PoolOf(db)); err != nil {
			slog.Error("浏览量滚动统计失败", "error", err)
			return
		}
		slog.Info("浏览量滚动统计完成")
	})

	schedule(c, "0 * * * *", "上传缓存清理", func(ctx context.Context) {
		cleanupUploadCache(ctx, rdb)
	})

	if imgCli != nil {
		schedule(c, "0 4 * * *", "内容图 reference-ping", func(ctx context.Context) {
			distinct, updated, err := RunReferencePing(ctx, db, imgCli)
			if err != nil {
				slog.Error("内容图 reference-ping 失败", "distinct", distinct, "updated", updated, "error", err)
				return
			}
			slog.Info("内容图 reference-ping 完成", "distinct_hashes", distinct, "updated", updated)
		})
	} else {
		slog.Warn("image client 未配置, 跳过内容图 reference-ping —— 内容图存在被 image-gc 回收的风险")
	}

	if jobs.GalgameClaimSync != nil {
		schedule(c, "*/10 * * * *", "galgame claim 同步", jobs.GalgameClaimSync)
	}

	if jobs.GalgameRevisionSync != nil {
		schedule(c, "*/10 * * * *", "galgame revision 同步", jobs.GalgameRevisionSync)
	}

	if jobs.GalgameContributorSync != nil {
		schedule(c, "*/15 * * * *", "galgame contributor 同步", jobs.GalgameContributorSync)
	}

	if jobs.GalgameCatalogMirror != nil {
		schedule(c, "*/10 * * * *", "galgame catalog 镜像信道同步", jobs.GalgameCatalogMirror)
	}

	// Two minutes, not ten: rows never checked head the verify window, so the
	// beat is how long a row created this minute is shown to every SFW reader
	// before its verdict lands.
	if jobs.GalgameCatalogMirrorVerify != nil {
		schedule(c, "*/2 * * * *", "galgame catalog 镜像核对", jobs.GalgameCatalogMirrorVerify)
	}

	if jobs.GalgameMergeSync != nil {
		schedule(c, "*/30 * * * *", "galgame 合并同步", jobs.GalgameMergeSync)
	}
	if jobs.HeldRatingSweep != nil {
		schedule(c, "17 * * * *", "暂存评分清扫", jobs.HeldRatingSweep)
	}
	if jobs.RatingMirror != nil {
		schedule(c, "*/2 * * * *", "评分镜像同步", jobs.RatingMirror)
	}

	// Every minute, not every ten: a lottery deadline is a promise to the people
	// waiting for it, and the sweep is one indexed query against two tables.
	if jobs.LotteryDeadlines != nil {
		schedule(c, "* * * * *", "抽奖到点处理", jobs.LotteryDeadlines)
	}
	if jobs.PollDeadlines != nil {
		schedule(c, "* * * * *", "投票截止通知", jobs.PollDeadlines)
	}

	if jobs.UserPurgeArchiveExpiry != nil {
		schedule(c, "30 3 * * *", "清空存档过期清理", jobs.UserPurgeArchiveExpiry)
	}

	if jobs.TopicAISweep != nil {
		schedule(c, "*/10 * * * *", "话题自动分区复核与摘要补全", jobs.TopicAISweep)
	}

	if jobs.NotificationRetention != nil {
		schedule(c, "45 3 * * *", "已读通知过期清理", jobs.NotificationRetention)
	}

	if jobs.DlsiteCampaignRefresh != nil {
		schedule(c, "*/10 * * * *", "dlsite 优惠券活动刷新", jobs.DlsiteCampaignRefresh)
	}

	if jobs.StickerPackRefresh != nil {
		schedule(c, "5 * * * *", "表情包列表刷新", jobs.StickerPackRefresh)
	}

	c.Start()
	slog.Info("定时任务已启动")

	return func() {
		ctx := c.Stop()
		<-ctx.Done()
		slog.Info("定时任务已停止")
	}
}

// AddFunc returns an error for a malformed spec, and a job that never registers
// is indistinguishable from one that registers and does nothing — the same
// shape as the resetDaily incident below.
func schedule(c *cron.Cron, spec, name string, fn func(context.Context)) {
	if _, err := c.AddFunc(spec, func() { fn(context.Background()) }); err != nil {
		slog.Error("定时任务注册失败, 该任务不会运行", "task", name, "spec", spec, "error", err)
	}
}

// Targets `kungal_user_state`, NOT the old `"user"` table — migration 007 moved
// the daily_* columns. The original `UPDATE "user" SET daily_* = 0` silently
// errored every midnight after that migration, so users who hit their daily
// caps stayed capped indefinitely.
func resetDaily(db *gorm.DB) {
	result := db.Exec(`
		UPDATE kungal_user_state SET
			daily_check_in = 0,
			daily_image_count = 0,
			daily_toolset_upload_count = 0,
			daily_toolset_upload_bytes = 0
		WHERE daily_check_in != 0
		   OR daily_image_count != 0
		   OR daily_toolset_upload_count != 0
		   OR daily_toolset_upload_bytes != 0
	`)
	if result.Error != nil {
		slog.Error("每日重置失败", "error", result.Error)
		return
	}
	slog.Info("每日重置完成", "affected", result.RowsAffected)
}

func cleanupUploadCache(ctx context.Context, rdb *redis.Client) {
	keys, err := rdb.Keys(ctx, "toolset:upload:*").Result()
	if err != nil {
		slog.Error("扫描上传缓存失败", "error", err)
		return
	}

	if len(keys) == 0 {
		return
	}

	deleted := 0
	for _, key := range keys {
		ttl, _ := rdb.TTL(ctx, key).Result()
		if ttl <= 0 {
			rdb.Del(ctx, key)
			deleted++
		}
	}

	if deleted > 0 {
		slog.Info("清理上传缓存完成", "deleted", deleted)
	}
}
