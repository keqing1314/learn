package container

import (
	"learn/gin-demo/internal/service/order"
	"learn/gin-demo/internal/service/user"
)

type Container struct {
	User  *user.Handler
	Order *order.Handler
}

func NewContainer(
	userHandler *user.Handler,
	orderHandler *order.Handler,
) *Container {
	return &Container{
		User:  userHandler,
		Order: orderHandler,
	}
}
