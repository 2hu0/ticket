// Package mysql 封装 MySQL（GORM）连接初始化、连接池配置与内嵌 SQL 迁移。
package mysql

import (
	"context"
	"embed"
	"fmt"
	"sort"
	"strings"
	"time"

	gormmysql "gorm.io/driver/mysql"
	"gorm.io/gorm"
	gormlogger "gorm.io/gorm/logger"
)

// migrationFS 把 migrations 目录下的 SQL 文件编译进二进制，部署时无需额外拷贝脚本。
//
//go:embed migrations/*.sql
var migrationFS embed.FS

// Open 建立 MySQL 连接池（限制最大连接/空闲连接与生命周期）并执行 Ping 验证连通性。
func Open(ctx context.Context, dsn string, env string) (*gorm.DB, error) {
	// 日志级别：dev 打印 SQL 便于调试，其他环境只记录 warn 及以上。
	logLvl := gormlogger.Warn
	if env == "dev" {
		logLvl = gormlogger.Info
	}

	// SkipDefaultTransaction 关闭 GORM 默认隐式事务，由业务显式控制事务边界；
	// PrepareStmt 缓存预编译语句，减少重复 SQL 的编译开销。
	db, err := gorm.Open(gormmysql.Open(dsn), &gorm.Config{
		Logger:                 gormlogger.Default.LogMode(logLvl),
		SkipDefaultTransaction: true,
		PrepareStmt:            true,
	})
	if err != nil {
		return nil, fmt.Errorf("gorm open mysql: %w", err)
	}

	sqlDB, err := db.DB()
	if err != nil {
		return nil, fmt.Errorf("extract sql.DB: %w", err)
	}

	// 连接池参数：控制并发连接数，并通过生命周期回收避免 MySQL 主动断开的空闲连接。
	sqlDB.SetMaxOpenConns(64)
	sqlDB.SetMaxIdleConns(16)
	sqlDB.SetConnMaxLifetime(30 * time.Minute)
	sqlDB.SetConnMaxIdleTime(5 * time.Minute)

	// 建连后做一次带超时的 Ping，确保数据库在启动阶段真实可用。
	pingCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	if err := sqlDB.PingContext(pingCtx); err != nil {
		_ = sqlDB.Close()
		return nil, fmt.Errorf("ping mysql: %w", err)
	}

	return db, nil
}

// Migrate 按文件名升序执行内嵌 SQL 迁移（建表均使用 IF NOT EXISTS，可重复执行）。
func Migrate(ctx context.Context, db *gorm.DB) error {
	entries, err := migrationFS.ReadDir("migrations")
	if err != nil {
		return fmt.Errorf("read migrations dir: %w", err)
	}

	// 只收集 .sql 文件并按文件名升序排序，确保迁移按编号顺序执行。
	names := make([]string, 0, len(entries))
	for _, e := range entries {
		if !e.IsDir() && strings.HasSuffix(e.Name(), ".sql") {
			names = append(names, e.Name())
		}
	}
	sort.Strings(names)

	sqlDB, err := db.DB()
	if err != nil {
		return fmt.Errorf("get sql.DB: %w", err)
	}

	// 逐个执行内嵌迁移文件，任一失败立即返回并指明具体文件名。
	for _, name := range names {
		raw, err := migrationFS.ReadFile("migrations/" + name)
		if err != nil {
			return fmt.Errorf("read migration %s: %w", name, err)
		}
		if _, err := sqlDB.ExecContext(ctx, string(raw)); err != nil {
			return fmt.Errorf("exec migration %s: %w", name, err)
		}
	}
	return nil
}

// Close 关闭底层 MySQL 连接池。
func Close(db *gorm.DB) error {
	if db == nil {
		return nil
	}
	sqlDB, err := db.DB()
	if err != nil {
		return err
	}
	return sqlDB.Close()
}
