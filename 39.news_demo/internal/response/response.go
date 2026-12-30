package response

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

type Response struct {
	Code int    `json:"code"`
	Msg  string `json:"message"`
	Data any    `json:"data"`
}

// 成功响应，接受gin.Context指针和data响应值
func Success(ctx *gin.Context, data any) {
	ctx.JSON(http.StatusOK, Response{
		Code: 0,
		Msg:  "Success!",
		Data: data,
	})
}

// 失败响应，接受gin.Context指针和msg错误提示
func Fail(ctx *gin.Context, msg string) {
	ctx.JSON(http.StatusOK, Response{
		Code: -1,
		Msg:  msg,
		Data: nil,
	})
}
