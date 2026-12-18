// Package response 封装统一的 JSON 响应结构与成功/错误响应输出方法。
package response

import (
	"context"

	"cinema/internal/pkg/apperr"
	"cinema/internal/pkg/logger"

	"github.com/cloudwego/hertz/pkg/app"
	"github.com/cloudwego/hertz/pkg/protocol/consts"
)

// Envelope 是所有接口统一的 JSON 响应信封（业务码 + 消息 + 数据 + request_id）。
type Envelope struct {
	Code      int    `json:"code"`                 // 业务码，0 表示成功
	Message   string `json:"message"`              // 提示信息
	Data      any    `json:"data,omitempty"`       // 业务数据，为空时省略字段
	RequestID string `json:"request_id,omitempty"` // 请求追踪 ID，便于日志关联排查
}

// OK 输出统一 200 成功响应包裹 data。
func OK(ctx context.Context, c *app.RequestContext, data any) {
	c.JSON(consts.StatusOK, Envelope{
		Code:      apperr.CodeOK,
		Message:   "ok",
		Data:      data,
		RequestID: logger.RequestIDFrom(ctx),
	})
}

// Created 输出统一 201 创建成功响应。
func Created(ctx context.Context, c *app.RequestContext, data any) {
	c.JSON(consts.StatusCreated, Envelope{
		Code:      apperr.CodeOK,
		Message:   "created",
		Data:      data,
		RequestID: logger.RequestIDFrom(ctx),
	})
}

// Accepted 输出统一 202 已接受响应（用于异步建单）。
func Accepted(ctx context.Context, c *app.RequestContext, data any) {
	c.JSON(consts.StatusAccepted, Envelope{
		Code:      apperr.CodeOK,
		Message:   "accepted",
		Data:      data,
		RequestID: logger.RequestIDFrom(ctx),
	})
}

// Error 把任意 error 转成 AppError 并按统一 JSON 信封写回客户端；
// 非 *AppError 类型的错误会被错误层统一视为 500，避免泄露内部细节。
func Error(ctx context.Context, c *app.RequestContext, err error) {
	ae := apperr.From(err)
	c.JSON(ae.HTTPStatus, Envelope{
		Code:      ae.Code,
		Message:   ae.Message,
		RequestID: logger.RequestIDFrom(ctx),
	})
}
