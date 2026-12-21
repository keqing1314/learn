package order

import (
	"learn/gin-demo/internal/response"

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
