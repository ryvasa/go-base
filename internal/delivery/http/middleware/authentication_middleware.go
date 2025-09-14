package middleware

import (
	"base-project/pkg/auth/token"
	"base-project/pkg/logrus"
	"base-project/utils"

	"github.com/gin-gonic/gin"
)

type AuthMiddleware struct {
	token token.Token
}

func NewAuthMiddleware(token token.Token) *AuthMiddleware {
	return &AuthMiddleware{token}
}

func (m *AuthMiddleware) Handle() gin.HandlerFunc {
	return func(c *gin.Context) {
		cookie, err := c.Cookie("access_token")
		if cookie == "" {
			logrus.Log.Error("no authorization header")
			utils.ErrorResponse(c, utils.NewUnauthorizedError("no authorization header"))
			c.Abort()
			return
		}

		claims, err := m.token.ExtractClaims(cookie)
		if err != nil {
			logrus.Log.Error("invalid token")
			utils.ErrorResponse(c, utils.NewUnauthorizedError("invalid token"))
			c.Abort()
			return
		}
		c.Set("user", claims)
		c.Next()
	}
}
