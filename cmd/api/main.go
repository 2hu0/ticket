package main

import (
	"context"
	"log"

	"cinema/internal/config"
	"cinema/internal/pkg/logger"
	"cinema/internal/pkg/response"

	"github.com/cloudwego/hertz/pkg/app"
	"github.com/cloudwego/hertz/pkg/app/server"
	"go.uber.org/zap"
)

// main 是服务入口：加载配置、装配依赖、注册路由并启动 HTTP 服务（随章节逐步补齐各模块）。
func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("load config: %v", err)
	}

	logg, err := logger.New(cfg.Env, cfg.LogLevel)
	if err != nil {
		log.Fatalf("init logger: %v", err)
	}
	defer func() { _ = logg.Sync() }()

	h := server.Default(server.WithHostPorts(cfg.Addr))

	h.GET("/healthz", func(ctx context.Context, c *app.RequestContext) {
		response.OK(ctx, c, map[string]string{
			"status":  "ok",
			"service": cfg.ServiceName,
			"env":     cfg.Env,
		})
	})

	logg.Info("starting cinema api", zap.String("addr", cfg.Addr), zap.String("env", cfg.Env))
	h.Spin()
}
