package errors

import (
	"fmt"
	"net/http"
)

// AppError 应用层错误，包含 HTTP 状态码和结构化错误信息。
type AppError struct {
	HTTPCode int    `json:"-"`       // HTTP 状态码
	Code    string `json:"code"`    // 错误标识，如 "NOT_FOUND"
	Message string `json:"message"` // 人类可读的错误描述
	Details any    `json:"details,omitempty"` // 附加详情
}

func (e *AppError) Error() string {
	return fmt.Sprintf("[%s] %s", e.Code, e.Message)
}

// NotFound 返回 404 错误。
func NotFound(entity string) *AppError {
	return &AppError{
		HTTPCode: http.StatusNotFound,
		Code:    "NOT_FOUND",
		Message: fmt.Sprintf("%s 不存在", entity),
	}
}

// BadRequest 返回 400 错误。
func BadRequest(msg string) *AppError {
	return &AppError{
		HTTPCode: http.StatusBadRequest,
		Code:    "BAD_REQUEST",
		Message: msg,
	}
}

// ValidationError 返回 422 校验错误。
func ValidationError(msg string, details any) *AppError {
	return &AppError{
		HTTPCode: http.StatusUnprocessableEntity,
		Code:    "VALIDATION_ERROR",
		Message: msg,
		Details: details,
	}
}

// Conflict 返回 409 冲突错误。
func Conflict(msg string) *AppError {
	return &AppError{
		HTTPCode: http.StatusConflict,
		Code:    "CONFLICT",
		Message: msg,
	}
}

// Internal 返回 500 内部错误。
func Internal(msg string) *AppError {
	return &AppError{
		HTTPCode: http.StatusInternalServerError,
		Code:    "INTERNAL_ERROR",
		Message: msg,
	}
}

// Unauthorized 返回 401 未认证错误。
func Unauthorized(msg string) *AppError {
	if msg == "" {
		msg = "未登录或令牌已过期"
	}
	return &AppError{
		HTTPCode: http.StatusUnauthorized,
		Code:     "UNAUTHORIZED",
		Message:  msg,
	}
}

// Forbidden 返回 403 无权限错误。
func Forbidden(msg string) *AppError {
	if msg == "" {
		msg = "无权限执行此操作"
	}
	return &AppError{
		HTTPCode: http.StatusForbidden,
		Code:     "FORBIDDEN",
		Message:  msg,
	}
}
