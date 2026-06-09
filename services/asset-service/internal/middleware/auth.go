package middleware

import (
	"strings"

	jwtutil "capstone/pkg/jwt"
	"capstone/pkg/response"

	"github.com/gin-gonic/gin"
)

func Auth(secret string) gin.HandlerFunc {
	return func(c *gin.Context) {
		auth := c.GetHeader("Authorization")
		if !strings.HasPrefix(auth, "Bearer ") {
			response.Err(c, 401, "missing or malformed Authorization header")
			c.Abort()
			return
		}
		claims, err := jwtutil.Parse(secret, strings.TrimPrefix(auth, "Bearer "))
		if err != nil {
			response.Err(c, 401, "invalid or expired token")
			c.Abort()
			return
		}
		c.Set("userID", claims.UserID)
		c.Set("role", claims.Role)
		c.Next()
	}
}
