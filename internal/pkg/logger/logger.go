// Package logger 封装 zap 日志初始化以及 request_id / trace_id 的上下文传递。
package logger

import (
	"context"
	"strings"

	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
)

// ctxKey 是 logger context 键的私有类型，避免 key 冲突。
type ctxKey string

const (
	requestIDKey ctxKey = "request_id" // 请求链路 ID 的 context key
	traceIDKey   ctxKey = "trace_id"   // 分布式追踪 ID 的 context key
)

// New 构造 zap 日志：prod 输出 JSON，dev 输出带颜色的可读控制台格式；非法级别回退 info。
func New(env, level string) (*zap.Logger, error) {
	// 根据环境选择编码格式：生产环境便于日志采集，开发环境便于人眼阅读。
	var cfg zap.Config
	if env == "prod" {
		cfg = zap.NewProductionConfig()
	} else {
		cfg = zap.NewDevelopmentConfig()
		cfg.EncoderConfig.EncodeLevel = zapcore.CapitalColorLevelEncoder
	}

	// 解析日志级别；传入非法级别时降级为 info，避免因配置错误导致服务无法启动。
	var lvl zapcore.Level
	if err := lvl.UnmarshalText([]byte(strings.ToLower(level))); err != nil {
		lvl = zapcore.InfoLevel
	}
	cfg.Level = zap.NewAtomicLevelAt(lvl)
	return cfg.Build()
}

// WithRequestID 把 request_id 写入 context 供结构化日志关联。
func WithRequestID(ctx context.Context, reqID string) context.Context {
	return context.WithValue(ctx, requestIDKey, reqID)
}

// WithTraceID 把 trace_id 写入 context 用于跨服务日志关联。
func WithTraceID(ctx context.Context, traceID string) context.Context {
	return context.WithValue(ctx, traceIDKey, traceID)
}

// RequestIDFrom 从 context 读取 request_id。
func RequestIDFrom(ctx context.Context) string {
	if v, ok := ctx.Value(requestIDKey).(string); ok {
		return v
	}
	return ""
}

// TraceIDFrom 从 context 读取 trace_id。
func TraceIDFrom(ctx context.Context) string {
	if v, ok := ctx.Value(traceIDKey).(string); ok {
		return v
	}
	return ""
}

// FromContext 返回附带 request_id / trace_id 字段的子 logger。
func FromContext(ctx context.Context, base *zap.Logger) *zap.Logger {
	if base == nil {
		base = zap.NewNop()
	}
	fields := make([]zap.Field, 0, 2)
	// 仅当 context 中存在对应 ID 时才附加字段，避免输出空字段。
	if rid := RequestIDFrom(ctx); rid != "" {
		fields = append(fields, zap.String("request_id", rid))
	}
	if tid := TraceIDFrom(ctx); tid != "" {
		fields = append(fields, zap.String("trace_id", tid))
	}
	if len(fields) == 0 {
		return base
	}
	return base.With(fields...)
}
