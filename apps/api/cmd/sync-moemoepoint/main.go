package main

import (
	"context"
	"flag"
	"fmt"
	"log/slog"
	"os"
	"sync"
	"sync/atomic"
	"time"

	"kun-galgame-api/internal/infrastructure/database"
	"kun-galgame-api/pkg/config"
	"kun-galgame-api/pkg/userclient"

	"github.com/joho/godotenv"
)

func main() {
	_ = godotenv.Load()

	dryRun := flag.Bool("dry-run", false, "只打印将写入的值，不更新本地缓存")
	concurrency := flag.Int("concurrency", 8, "并发拉取 OAuth 余额的数量")
	flag.Parse()

	ctx := context.Background()
	pool := database.MustOpen(ctx, config.DatabaseConfig{URL: os.Getenv("KUN_DATABASE_URL"), MaxOpenConns: *concurrency})
	uc := userclient.New(userclient.Config{
		BaseURL:      os.Getenv("OAUTH_SERVER_URL"),
		ClientID:     os.Getenv("OAUTH_CLIENT_ID"),
		ClientSecret: os.Getenv("OAUTH_CLIENT_SECRET"),
	})

	ids, err := database.Column[int](ctx, pool, `SELECT user_id FROM kungal_user_state ORDER BY user_id`)
	if err != nil {
		slog.Error("拉取本地用户 id 失败", "error", err)
		os.Exit(1)
	}
	fmt.Printf("本地用户数：%d（并发 %d，dry-run=%v）\n", len(ids), *concurrency, *dryRun)

	var synced, failed, unchanged int64
	sem := make(chan struct{}, *concurrency)
	var wg sync.WaitGroup

	for _, id := range ids {
		wg.Add(1)
		sem <- struct{}{}
		go func(uid int) {
			defer wg.Done()
			defer func() { <-sem }()

			ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
			defer cancel()

			bal, err := uc.GetMoemoepoint(ctx, uid)
			if err != nil {
				atomic.AddInt64(&failed, 1)
				slog.Warn("读取 OAuth 余额失败（跳过）", "user_id", uid, "error", err)
				return
			}
			if *dryRun {
				atomic.AddInt64(&synced, 1)
				return
			}
			changed, err := database.Exec(ctx, pool, `UPDATE kungal_user_state SET moemoepoint = $1 WHERE user_id = $2`, bal, uid)
			if err != nil {
				atomic.AddInt64(&failed, 1)
				slog.Warn("写入本地缓存失败", "user_id", uid, "balance", bal, "error", err)
				return
			}
			if changed == 0 {
				atomic.AddInt64(&unchanged, 1)
				return
			}
			atomic.AddInt64(&synced, 1)
		}(id)
	}
	wg.Wait()

	fmt.Printf("✅ 完成：同步 %d，未变 %d，失败/跳过 %d\n", synced, unchanged, failed)
}
