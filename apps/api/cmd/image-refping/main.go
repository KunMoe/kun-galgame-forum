package main

import (
	"context"
	"fmt"
	"log/slog"
	"os"

	"kun-galgame-api/internal/infrastructure/database"
	"kun-galgame-api/internal/platform/image/refping"
	"kun-galgame-api/pkg/config"
	"kun-galgame-api/pkg/imageclient"
	"kun-galgame-api/pkg/logger"

	"github.com/joho/godotenv"
)

func main() {
	_ = godotenv.Load()

	cfg, err := config.Load()
	if err != nil {
		slog.Error("加载配置失败", "error", err)
		os.Exit(1)
	}
	logger.Init(cfg.Server.Mode)

	imgCli := imageclient.New(imageclient.Config{
		BaseURL:      cfg.ImageClient.BaseURL,
		CDNBase:      cfg.NextMoeAPI.ImageCDNBase,
		ClientID:     cfg.ImageClient.ClientID,
		ClientSecret: cfg.ImageClient.ClientSecret,
	})
	ctx := context.Background()

	distinct, updated, err := refping.Run(ctx, database.MustOpen(ctx, cfg.Database), imgCli)
	if err != nil {
		slog.Error("内容图 reference-ping 失败", "distinct", distinct, "updated", updated, "error", err)
		os.Exit(1)
	}
	slog.Info("内容图 reference-ping 完成", "distinct_hashes", distinct, "updated", updated)
	fmt.Printf("完成: ping %d 个去重 hash, image_service updated %d。\n", distinct, updated)
}
