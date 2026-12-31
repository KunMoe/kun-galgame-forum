package main

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"strconv"
	"syscall"
	"time"

	"kun-galgame-api/internal/app"
	"kun-galgame-api/internal/platform/agentmcp"
	"kun-galgame-api/pkg/config"
	"kun-galgame-api/pkg/health"
	"kun-galgame-api/pkg/logger"

	"github.com/joho/godotenv"
)

// Docker follows SIGTERM with SIGKILL after ten seconds.
const shutdownTimeout = 8 * time.Second

func main() {
	_ = godotenv.Load()

	port, _ := strconv.Atoi(config.Env("SERVER_PORT", "2334"))
	health.MaybeProbe(port, "/healthz")

	cfg, err := config.Load()
	if err != nil {
		slog.Error("加载配置失败", "error", err)
		os.Exit(1)
	}
	logger.Init(cfg.Server.Mode)

	application := app.New(cfg)
	server := &http.Server{
		Addr:              ":" + cfg.Server.Port,
		Handler:           application.Handler,
		ReadHeaderTimeout: 10 * time.Second,
		IdleTimeout:       2 * time.Minute,
		MaxHeaderBytes:    32 << 10,
	}
	server.RegisterOnShutdown(application.CloseStreams)
	agentMCP := &http.Server{Addr: cfg.Agent.MCPAddr, Handler: application.AgentMCP, ReadHeaderTimeout: 10 * time.Second}

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()
	if agentMCP.Addr != "" {
		go func() {
			slog.Info("AI 助手站点工具 (MCP) 启动", "addr", agentMCP.Addr, "path", agentmcp.Path)
			if err := agentMCP.ListenAndServe(); !errors.Is(err, http.ErrServerClosed) {
				slog.Error("AI 助手站点工具 (MCP) 启动失败", "error", err)
			}
		}()
	}
	go func() {
		slog.Info("服务器启动", "addr", server.Addr)
		if err := server.ListenAndServe(); !errors.Is(err, http.ErrServerClosed) {
			slog.Error("服务器启动失败", "error", err)
			os.Exit(1)
		}
	}()
	<-ctx.Done()

	slog.Info("正在关闭服务器...")
	grace, cancel := context.WithTimeout(context.Background(), shutdownTimeout)
	defer cancel()
	if err := server.Shutdown(grace); err != nil {
		slog.Warn("仍有请求未完成, 强制关闭", "error", err)
	}
	_ = agentMCP.Shutdown(grace)
	application.Close(grace)
	slog.Info("服务器已关闭")
}
