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
	Code      int    `json:"code"`
	Message   string `json:"message"`
	Data      any    `json:"data,omitempty"`
	RequestID string `json:"request_id,omitempty"`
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

// Error 把任意 error 转成 AppError 并按统一 JSON 信封写回客户端。
func Error(ctx context.Context, c *app.RequestContext, err error) {
	ae := apperr.From(err)
	c.JSON(ae.HTTPStatus, Envelope{
		Code:      ae.Code,
		Message:   ae.Message,
		RequestID: logger.RequestIDFrom(ctx),
	})
}
