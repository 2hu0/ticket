// Package redis 封装 Redis 客户端初始化与启动期连通性探测。
package redis

import (
	"context"
	"fmt"
	"time"

	goredis "github.com/redis/go-redis/v9"
)

// NewClient 初始化带连接池、超时与 Ping 探活的 go-redis 客户端。
func NewClient(ctx context.Context, addr, password string, db int) (*goredis.Client, error) {
	rdb := goredis.NewClient(&goredis.Options{
		Addr:     addr,
		Password: password,
		DB:       db,
		// 连接池配置：控制并发连接数与常驻空闲连接数。
		PoolSize:     64,
		MinIdleConns: 16,
		// 超时配置：避免网络异常时请求无限挂起。
		DialTimeout:  3 * time.Second,
		ReadTimeout:  2 * time.Second,
		WriteTimeout: 2 * time.Second,
	})

	// 启动阶段执行带超时的 Ping，确保 Redis 可用；失败时关闭客户端避免连接泄漏。
	pingCtx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()
	if err := rdb.Ping(pingCtx).Err(); err != nil {
		_ = rdb.Close()
		return nil, fmt.Errorf("ping redis %s: %w", addr, err)
	}
	return rdb, nil
}
