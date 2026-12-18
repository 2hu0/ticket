package config

import (
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"
)

// Config 保存所有从环境变量加载的运行时配置；Load 会在启动期完成默认值填充与合法性校验（Fail-Fast）。
type Config struct {
	Env             string
	Addr            string
	LogLevel        string
	ShutdownTimeout time.Duration

	// Data stores & messaging
	MySQLDSN      string
	RedisAddr     string
	RedisPassword string
	RedisDB       int
	KafkaBrokers  []string
	KafkaGroupID  string

	// Business & Auth
	JWTSecret       string
	AccessTokenTTL  time.Duration
	RefreshTokenTTL time.Duration
	HoldTTL         time.Duration
	MaxSeatsPerHold int
	PaymentSecret   string

	// Rate limit & observability
	RateLimitPerMin int
	OTLPEndpoint    string
	ServiceName     string
}

// Load 读取环境变量、应用本地默认值并校验关键配置，任何非法值都在启动期直接报错。
func Load() (Config, error) {
	cfg := Config{
		Env:             envOr("APP_ENV", "dev"),
		Addr:            envOr("ADDR", ":8080"),
		LogLevel:        envOr("LOG_LEVEL", "info"),
		MySQLDSN:        envOr("MYSQL_DSN", "cinema:cinema123@tcp(127.0.0.1:3306)/cinema?charset=utf8mb4&parseTime=True&loc=Local&multiStatements=true"),
		RedisAddr:       envOr("REDIS_ADDR", "127.0.0.1:6379"),
		RedisPassword:   os.Getenv("REDIS_PASSWORD"),
		KafkaBrokers:    splitCSV(envOr("KAFKA_BROKERS", "127.0.0.1:9092")),
		KafkaGroupID:    envOr("KAFKA_GROUP_ID", "cinema-order-consumer"),
		JWTSecret:       envOr("JWT_SECRET", "dev-cinema-jwt-secret-change-me"),
		PaymentSecret:   envOr("PAYMENT_SECRET", "dev-payment-webhook-secret"),
		OTLPEndpoint:    os.Getenv("OTLP_ENDPOINT"),
		ServiceName:     envOr("SERVICE_NAME", "cinema-booking-api"),
		MaxSeatsPerHold: 6,
		RateLimitPerMin: 60,
	}

	var err error
	if cfg.ShutdownTimeout, err = durationOr("SHUTDOWN_TIMEOUT", 10*time.Second); err != nil {
		return Config{}, fmt.Errorf("invalid SHUTDOWN_TIMEOUT: %w", err)
	}
	if cfg.AccessTokenTTL, err = durationOr("ACCESS_TOKEN_TTL", 30*time.Minute); err != nil {
		return Config{}, fmt.Errorf("invalid ACCESS_TOKEN_TTL: %w", err)
	}
	if cfg.RefreshTokenTTL, err = durationOr("REFRESH_TOKEN_TTL", 7*24*time.Hour); err != nil {
		return Config{}, fmt.Errorf("invalid REFRESH_TOKEN_TTL: %w", err)
	}
	if cfg.HoldTTL, err = durationOr("HOLD_TTL", 15*time.Minute); err != nil {
		return Config{}, fmt.Errorf("invalid HOLD_TTL: %w", err)
	}
	if cfg.HoldTTL <= 0 {
		return Config{}, fmt.Errorf("HOLD_TTL must be positive, got %s", cfg.HoldTTL)
	}
	if cfg.RedisDB, err = intOr("REDIS_DB", 0); err != nil {
		return Config{}, fmt.Errorf("invalid REDIS_DB: %w", err)
	}
	if cfg.MaxSeatsPerHold, err = intOr("MAX_SEATS_PER_HOLD", 6); err != nil || cfg.MaxSeatsPerHold <= 0 || cfg.MaxSeatsPerHold > 10 {
		return Config{}, fmt.Errorf("MAX_SEATS_PER_HOLD must be between 1 and 10")
	}
	if cfg.RateLimitPerMin, err = intOr("RATE_LIMIT_PER_MIN", 60); err != nil || cfg.RateLimitPerMin <= 0 {
		return Config{}, fmt.Errorf("RATE_LIMIT_PER_MIN must be positive")
	}

	if cfg.Env == "prod" && cfg.JWTSecret == "dev-cinema-jwt-secret-change-me" {
		return Config{}, fmt.Errorf("JWT_SECRET must be set in prod environment")
	}

	return cfg, nil
}

// envOr 读取环境变量；为空时返回默认值。
func envOr(key, fallback string) string {
	if v := strings.TrimSpace(os.Getenv(key)); v != "" {
		return v
	}
	return fallback
}

// durationOr 解析 time.Duration 类型环境变量。
func durationOr(key string, fallback time.Duration) (time.Duration, error) {
	v := strings.TrimSpace(os.Getenv(key))
	if v == "" {
		return fallback, nil
	}
	return time.ParseDuration(v)
}

// intOr 解析 int 类型环境变量。
func intOr(key string, fallback int) (int, error) {
	v := strings.TrimSpace(os.Getenv(key))
	if v == "" {
		return fallback, nil
	}
	return strconv.Atoi(v)
}

// splitCSV 把逗号分隔的配置拆成去空白的字符串切片。
func splitCSV(v string) []string {
	parts := strings.Split(v, ",")
	out := make([]string, 0, len(parts))
	for _, p := range parts {
		if s := strings.TrimSpace(p); s != "" {
			out = append(out, s)
		}
	}
	return out
}
