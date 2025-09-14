package route

import (
	"base-project/internal/delivery/http/handler"

	"github.com/gin-gonic/gin"
)

type UserRoute struct {
	handler handler.UserHandlerInterface
}

func NewUserRoute(handler handler.UserHandlerInterface) *UserRoute {
	return &UserRoute{handler}
}

func (r *UserRoute) Register(public, protected *gin.RouterGroup) {
	v1 := public.Group("/v1")
	v1.GET("/users", r.handler.GetAllUsers)
	v1.GET("/users/:id", r.handler.GetUserById)
	v1.PATCH("/users/:id", r.handler.UpdateUser)
	v1.DELETE("/users/:id", r.handler.DeleteUser)
}
