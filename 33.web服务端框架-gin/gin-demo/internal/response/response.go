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

func Success(ctx *gin.Context, data any) {
	ctx.JSON(http.StatusOK, Response{
		Code: 0,
		Msg:  "Success!",
		Data: data,
	})
}

func Fail(ctx *gin.Context) {
	ctx.JSON(http.StatusOK, Response{
		Code: -1,
		Msg:  "Failed!",
		Data: nil,
	})
}

func TooManyRequest(ctx *gin.Context) {
	ctx.JSON(http.StatusTooManyRequests, Response{
		Code: -1,
		Msg:  "Server too many request!",
		Data: nil,
	})
}
