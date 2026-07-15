package httpresp

import (
	"net/http"

	appErr "lite-baas/pkg/errors"

	"github.com/gin-gonic/gin"
)

// envelope 标准 JSON 响应封装
type envelope struct {
	Data  any `json:"data,omitempty"`
	Error any `json:"error,omitempty"`
	Meta  any `json:"meta,omitempty"`
}

// Success 返回 200 成功响应
func Success(c *gin.Context, data any) {
	c.JSON(http.StatusOK, envelope{Data: data})
}

// Created 返回 201 创建成功响应
func Created(c *gin.Context, data any) {
	c.JSON(http.StatusCreated, envelope{Data: data})
}

// SuccessWithMeta 返回 200 成功响应，带分页元数据
func SuccessWithMeta(c *gin.Context, data any, meta any) {
	c.JSON(http.StatusOK, envelope{Data: data, Meta: meta})
}

// NoContent 返回 204 空响应
func NoContent(c *gin.Context) {
	c.Status(http.StatusNoContent)
}

// RespondError 根据错误类型返回对应的 HTTP 状态码。
// 如果是 *AppError 则使用其状态码和结构化错误体，否则回退到 500。
func RespondError(c *gin.Context, err error) {
	if e, ok := err.(*appErr.AppError); ok {
		c.AbortWithStatusJSON(e.HTTPCode, envelope{
			Error: map[string]any{
				"code":    e.Code,
				"message": e.Message,
				"details": e.Details,
			},
		})
		return
	}
	// 未识别的错误，返回 500
	c.AbortWithStatusJSON(http.StatusInternalServerError, envelope{
		Error: map[string]any{
			"code":    "INTERNAL_ERROR",
			"message": err.Error(),
		},
	})
}
