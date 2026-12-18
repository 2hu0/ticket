// Package main 是影院订票 API 服务的启动入口。
package main

import (
	"context"
	"log"

	"cinema/internal/config"
	"cinema/internal/infra/mysql"
	"cinema/internal/infra/redis"
	"cinema/internal/pkg/logger"
	"cinema/internal/pkg/response"

	"github.com/cloudwego/hertz/pkg/app"
	"github.com/cloudwego/hertz/pkg/app/server"
	"go.uber.org/zap"
)

// main 是服务入口：加载配置、装配依赖、注册路由并启动 HTTP 服务（随章节逐步补齐各模块）。
func main() {
	// 1. 加载配置；关键配置非法时在启动阶段直接退出（Fail-Fast）。
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("load config: %v", err)
	}

	// 2. 初始化 zap 日志：dev 输出可读控制台格式，prod 输出 JSON。
	logg, err := logger.New(cfg.Env, cfg.LogLevel)
	if err != nil {
		log.Fatalf("init logger: %v", err)
	}
	defer func() { _ = logg.Sync() }()

	ctx := context.Background()

	// 3. 连接 MySQL、配置连接池，并在启动时执行内嵌 SQL 迁移。
	db, err := mysql.Open(ctx, cfg.MySQLDSN, cfg.Env)
	if err != nil {
		logg.Fatal("connect mysql failed", zap.Error(err))
	}
	defer func() { _ = mysql.Close(db) }()

	if err := mysql.Migrate(ctx, db); err != nil {
		logg.Fatal("mysql migrate failed", zap.Error(err))
	}

	// 4. 连接 Redis 并完成 Ping 探活。
	rdb, err := redis.NewClient(ctx, cfg.RedisAddr, cfg.RedisPassword, cfg.RedisDB)
	if err != nil {
		logg.Fatal("connect redis failed", zap.Error(err))
	}
	defer func() { _ = rdb.Close() }()

	// 5. 创建 Hertz 服务并注册探活路由。
	h := server.Default(server.WithHostPorts(cfg.Addr))

	// /healthz 仅表示进程存活，不检查下游依赖。
	h.GET("/healthz", func(ctx context.Context, c *app.RequestContext) {
		response.OK(ctx, c, map[string]string{
			"status":  "ok",
			"service": cfg.ServiceName,
		})
	})

	// /readyz 检查 MySQL 与 Redis 是否可用，任一不可用返回 503。
	h.GET("/readyz", func(ctx context.Context, c *app.RequestContext) {
		sqlDB, err := db.DB()
		if err != nil || sqlDB.PingContext(ctx) != nil || rdb.Ping(ctx).Err() != nil {
			c.JSON(503, map[string]string{"status": "not_ready"})
			return
		}
		response.OK(ctx, c, map[string]string{"status": "ready"})
	})

	// 6. 启动 HTTP 服务；Spin 会阻塞直到进程退出。
	logg.Info("starting cinema api", zap.String("addr", cfg.Addr), zap.String("env", cfg.Env))
	h.Spin()
}
