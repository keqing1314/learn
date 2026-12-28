package user

import (
	"learn/gin-demo/internal/response"
	"log"

	"github.com/gin-gonic/gin"
)

type Handler struct {
	Serv *Service
}

func NewHandler(serv *Service) *Handler {
	return &Handler{Serv: serv}
}

func (h *Handler) List(ctx *gin.Context) {
	list, err := h.Serv.List()
	if err != nil {
		response.Fail(ctx)
		return
	}

	response.Success(ctx, list)
}

func (h *Handler) Add(ctx *gin.Context) {
	var userInfo UserVo
	if err := ctx.ShouldBind(&userInfo); err != nil {
		log.Printf("参数绑定错误：%s", err.Error())
		response.Fail(ctx)
		return
	}

	if err := h.Serv.Add(userInfo); err != nil {
		log.Printf("查询失败：%s", err.Error())
		response.Fail(ctx)
		return
	}
	response.Success(ctx, true)
}

func (h *Handler) GetByUsername(ctx *gin.Context) {
	name := ctx.Query("username")
	log.Printf("参数username：%s", name)
	response.Success(ctx, h.Serv.GetByUsername(name))
}

func (h *Handler) Remove(ctx *gin.Context) {
	email := ctx.Query("email")
	h.Serv.Remove(email)
	response.Success(ctx, true)
}
