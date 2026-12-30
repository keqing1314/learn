package news

import (
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/keqing1314/mews/internal/response"
)

type Handler struct {
	Serv *Service
}

func NewHandler(serv *Service) *Handler {
	return &Handler{Serv: serv}
}

// Add 创建新闻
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

// List 游标分页查询新闻列表
// 可选参数 status：不传表示全部，0 草稿，1 已发布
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

	// 使用ctx.Request.Context()将数据库操作和请求生命周期绑定
	// 请求结束或者取消，就可以同步取消数据操作，避免不必要的资源浪费
	res, err := h.Serv.List(ctx.Request.Context(), cursorStr, size, status)
	if err != nil {
		response.Fail(ctx, err.Error())
		return
	}
	response.Success(ctx, res)
}
