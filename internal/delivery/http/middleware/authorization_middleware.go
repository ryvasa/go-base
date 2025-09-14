package middleware

import (
	"base-project/pkg/logrus"
	"base-project/utils"
	"fmt"

	"github.com/casbin/casbin/v2"
	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
)

type AutzMiddleware struct {
	enforcer *casbin.Enforcer
}

func NewAutzMiddleware(enforcer *casbin.Enforcer) *AutzMiddleware {
	return &AutzMiddleware{enforcer: enforcer}
}

func (m *AutzMiddleware) Handle() gin.HandlerFunc {
	return func(c *gin.Context) {

		value, exists := c.Get("user")
		if !exists {
			logrus.Log.Error("no user found in context")
			utils.ErrorResponse(c, utils.NewUnauthorizedError("no user found in context"))
			c.Abort()
			return
		}
		claimsMap, ok := value.(jwt.MapClaims)
		if !ok {
			logrus.Log.Error("invalid claims type")
			utils.ErrorResponse(c, utils.NewUnauthorizedError("invalid claims type"))
			c.Abort()
			return
		}

		roleFloat := claimsMap["role"].(float64)
		role := fmt.Sprintf("%.0f", roleFloat)
		path := c.Request.URL.Path
		method := c.Request.Method
		fmt.Println(role, path, method)
		allowed, err := m.enforcer.Enforce(role, path, method)
		if err != nil {
			logrus.Log.Error("failed to enforce authorization")
			utils.ErrorResponse(c, utils.NewUnauthorizedError("Authorization check failed"))
			c.Abort()
			return
		}

		if !allowed {
			logrus.Log.Info("Insufficient permissions")
			utils.ErrorResponse(c, utils.NewForbiddenError("Insufficient permissions"))
			c.Abort()
			return
		}

		c.Next()
	}
}
