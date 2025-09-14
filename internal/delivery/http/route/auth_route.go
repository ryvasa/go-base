package route

import (
	"base-project/internal/delivery/http/handler"

	"github.com/gin-gonic/gin"
)

type AuthRoute struct {
	handler handler.AuthHandlerInterface
}

func NewAuthRoute(handler handler.AuthHandlerInterface) *AuthRoute {
	return &AuthRoute{handler}
}

func (r *AuthRoute) Register(public, protected *gin.RouterGroup) {
	v1Public := public.Group("/v1/auth")
	v1Public.POST("/sign_up", r.handler.SignUp)
	v1Public.POST("/sign_in", r.handler.SignIn)

	v1Protected := protected.Group("/v1/auth")
	v1Protected.GET("/current_user", r.handler.GetCurrentUser)
	v1Protected.DELETE("/sign_out", r.handler.SignOut)
}
