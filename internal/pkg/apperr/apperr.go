package apperr

import (
	"errors"
	"fmt"
	"net/http"
)

// AppError 表示带 HTTP 状态码、稳定业务码与消息的结构化业务错误。
type AppError struct {
	HTTPStatus int
	Code       int
	Message    string
	Err        error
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
	CodeOK               = 0
	CodeBadRequest       = 10001
	CodeUnauthorized     = 10002
	CodeForbidden        = 10003
	CodeNotFound         = 10004
	CodeConflict         = 10005
	CodeTooManyRequests  = 10006
	CodeDuplicateRequest = 10007

	CodeUserExists        = 10101
	CodeInvalidCredential = 10102
	CodeTokenExpired      = 10103
	CodeTokenRevoked      = 10104

	CodeShowtimeNotFound  = 20001
	CodeSeatAlreadyHeld   = 20002
	CodeTooManySeats      = 20003
	CodeInvalidSeat       = 20004
	CodeSessionNotFound   = 20005
	CodeSessionNotOwned   = 20006
	CodeOrderStateInvalid = 30001
	CodePaymentInvalid    = 30002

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
