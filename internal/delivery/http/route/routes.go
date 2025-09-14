package route

import (
	"base-project/internal/delivery/http/handler"
	"base-project/internal/delivery/http/middleware"
	"base-project/pkg/auth/casbin"
	"base-project/pkg/auth/token"
	"base-project/pkg/env"

	"github.com/gin-gonic/gin"
	"github.com/sirupsen/logrus"
)

type Router interface {
	Register(public, protected *gin.RouterGroup)
}

func NewRouter(handlers *handler.Handlers) *gin.Engine {
	r := gin.New()

	env, err := env.LoadEnv()
	if err != nil {
		panic(err)
	}

	// Setup logger
	logger := logrus.New()
	logger.SetFormatter(&logrus.JSONFormatter{})

	// Setup recovery middleware
	r.Use(gin.Recovery())

	// Setup correlation middleware (must be first)
	correlationMiddleware := middleware.NewCorrelationMiddleware(logger)
	r.Use(correlationMiddleware.Handle())

	// Setup custom Gin logger with correlation ID (must be after correlation middleware)
	ginLoggerMiddleware := middleware.NewGinLoggerMiddleware(logger)
	r.Use(ginLoggerMiddleware.HandleMinimal())

	public := r.Group("/api")
	protected := r.Group("/api")

	// Setup middleware
	enforcer, err := casbin.Init(env.Casbin.ModelPath, env.Casbin.PolicyPath)
	if err != nil {
		panic(err)
	}

	tokenService := token.NewToken(env)
	authMiddleware := middleware.NewAuthMiddleware(tokenService)
	autzMiddleware := middleware.NewAutzMiddleware(enforcer)

	protected.Use(authMiddleware.Handle())
	protected.Use(autzMiddleware.Handle())

	routes := []Router{
		NewUserRoute(handlers.UserHandler),
		NewAuthRoute(handlers.AuthHandler),
	}

	// Register all routes
	for _, router := range routes {
		router.Register(public, protected)
	}

	r.GET("",
		func(c *gin.Context) {
			c.JSON(200, gin.H{"name": "user-service"})
		})

	return r
}
