package news

import (
	"learn/cursor/internal/response"
	"strconv"

	"github.com/gin-gonic/gin"
)

type Handler struct {
	Serv *Service
}

func NewHandler(serv *Service) *Handler {
	return &Handler{Serv: serv}
}

func (h *Handler) Add(ctx *gin.Context) {
	var news News
	if err := ctx.ShouldBind(&news); err != nil {
		response.Fail(ctx, err.Error())
		return
	}

	if err := h.Serv.Add(ctx.Request.Context(), &news); err != nil {
		response.Fail(ctx, err.Error())
		return
	}

	response.Success(ctx, nil)
}

func (h *Handler) List(ctx *gin.Context) {
	size, _ := strconv.Atoi(ctx.DefaultQuery("size", "10"))
	cursorStr := ctx.Query("cursor")

	var status *int8
	if s := ctx.Query("status"); s != "" {
		v, err := strconv.ParseInt(s, 10, 8)
		if err != nil || !checkStatus(int8(v)) {
			response.Fail(ctx, ErrStatus.Error())
			return
		}
		st := int8(v)
		status = &st
	}

	res, err := h.Serv.List(ctx.Request.Context(), cursorStr, size, status)
	if err != nil {
		response.Fail(ctx, err.Error())
		return
	}

	response.Success(ctx, res)
}
