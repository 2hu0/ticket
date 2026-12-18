// Package apperr 定义统一的业务错误类型与稳定错误码，供 handler/service 与响应层复用。
package apperr

import (
	"errors"
	"fmt"
	"net/http"
)

// AppError 表示带 HTTP 状态码、稳定业务码与消息的结构化业务错误。
type AppError struct {
	HTTPStatus int    // 返回给客户端的 HTTP 状态码
	Code       int    // 稳定业务错误码，客户端据此做分支处理
	Message    string // 可对外展示的错误描述
	Err        error  // 底层原始错误，仅用于日志和排查，不直接暴露给客户端
}

// Error 实现 error 接口，输出错误码与描述。
func (e *AppError) Error() string {
	if e.Err != nil {
		return fmt.Sprintf("[%d] %s: %v", e.Code, e.Message, e.Err)
	}
	return fmt.Sprintf("[%d] %s", e.Code, e.Message)
}

// Unwrap 返回底层错误以支持 errors.Is/As 链式判断。
func (e *AppError) Unwrap() error {
	return e.Err
}

// Stable business error codes (1xxxx: client/auth, 2xxxx: catalog/booking, 3xxxx: order/payment, 5xxxx: system).
const (
	CodeOK               = 0     // 成功
	CodeBadRequest       = 10001 // 参数错误
	CodeUnauthorized     = 10002 // 未认证
	CodeForbidden        = 10003 // 权限不足
	CodeNotFound         = 10004 // 资源不存在
	CodeConflict         = 10005 // 资源冲突
	CodeTooManyRequests  = 10006 // 触发限流
	CodeDuplicateRequest = 10007 // 重复请求

	// 用户与认证相关错误码
	CodeUserExists        = 10101 // 用户已存在
	CodeInvalidCredential = 10102 // 账号或密码错误
	CodeTokenExpired      = 10103 // Token 已过期
	CodeTokenRevoked      = 10104 // Token 已吊销

	// 影片/场次/选座相关错误码
	CodeShowtimeNotFound = 20001 // 场次不存在
	CodeSeatAlreadyHeld  = 20002 // 座位已被锁定或售出
	CodeTooManySeats     = 20003 // 超过单次可选座位上限
	CodeInvalidSeat      = 20004 // 非法座位号
	CodeSessionNotFound  = 20005 // 选座会话不存在
	CodeSessionNotOwned  = 20006 // 选座会话不属于当前用户
	// 订单与支付相关错误码
	CodeOrderStateInvalid = 30001 // 订单状态不允许当前操作
	CodePaymentInvalid    = 30002 // 支付结果校验失败

	// 系统内部错误码
	CodeInternal = 50000
)

// New 构造带 HTTP 状态码、业务码与消息的 AppError。
func New(httpStatus, code int, msg string) *AppError {
	return &AppError{HTTPStatus: httpStatus, Code: code, Message: msg}
}

// Wrap 构造包装底层错误的 AppError。
func Wrap(httpStatus, code int, msg string, err error) *AppError {
	return &AppError{HTTPStatus: httpStatus, Code: code, Message: msg, Err: err}
}

// BadRequest 返回 400 参数错误。
func BadRequest(msg string) *AppError {
	return New(http.StatusBadRequest, CodeBadRequest, msg)
}

// Unauthorized 返回 401 未认证错误。
func Unauthorized(msg string) *AppError {
	return New(http.StatusUnauthorized, CodeUnauthorized, msg)
}

// Forbidden 返回 403 权限不足错误。
func Forbidden(msg string) *AppError {
	return New(http.StatusForbidden, CodeForbidden, msg)
}

// NotFound 返回 404 资源不存在错误。
func NotFound(msg string) *AppError {
	return New(http.StatusNotFound, CodeNotFound, msg)
}

// Conflict 返回带自定义业务码的 409 冲突错误。
func Conflict(code int, msg string) *AppError {
	return New(http.StatusConflict, code, msg)
}

// TooManyRequests 返回 429 限流错误。
func TooManyRequests(msg string) *AppError {
	return New(http.StatusTooManyRequests, CodeTooManyRequests, msg)
}

// Internal 返回 500 内部错误并保留原始 error 供日志排查。
func Internal(err error) *AppError {
	return Wrap(http.StatusInternalServerError, CodeInternal, "internal server error", err)
}

// From 把任意 error 转换为 *AppError；非业务错误统一包装为 500。
func From(err error) *AppError {
	if err == nil {
		return nil
	}
	var ae *AppError
	if errors.As(err, &ae) {
		return ae
	}
	return Internal(err)
}
