package utils

import (
	"net/http"
	"wejh-go/app/utils/stateCode"

	"github.com/gin-gonic/gin"
)

func JsonResponse(c *gin.Context, httpStatusCode int, code int, msg string, data any) {
	c.JSON(httpStatusCode, gin.H{
		"code": code,
		"msg":  msg,
		"data": data,
	})
} // 输出统一 JSON 响应

// JsonSuccessResponse 返回成功json格式数据
func JsonSuccessResponse(c *gin.Context, data any) {
	JsonResponse(c, http.StatusOK, stateCode.OK, "OK", data)
} // 输出成功响应

// JsonErrorResponse 返回错误json格式数据
func JsonErrorResponse(c *gin.Context, code int, msg string) {
	JsonResponse(c, http.StatusOK, code, msg, nil)
} // 输出错误响应
