package middleware

import (
	"strings"

	jwtutil "capstone/pkg/jwt"
	"capstone/pkg/response"

	"github.com/gin-gonic/gin"
)

// Auth validates a Bearer JWT. Claims are stored in the Gin context.
// This is a standalone version (no Redis blacklist) — auth-service owns that.
func Auth(secret string) gin.HandlerFunc {
	return func(c *gin.Context) {
		auth := c.GetHeader("Authorization")
		if !strings.HasPrefix(auth, "Bearer ") {
			response.Err(c, 401, "missing or malformed Authorization header")
			c.Abort()
			return
		}
		token := strings.TrimPrefix(auth, "Bearer ")
		claims, err := jwtutil.Parse(secret, token)
		if err != nil {
			response.Err(c, 401, "invalid or expired token")
			c.Abort()
			return
		}
		c.Set("userID", claims.UserID)
		c.Set("role", claims.Role)
		c.Set("claims", claims)
		c.Next()
	}
}

// RequireRole aborts with 403 if the caller's JWT role is not in the allowed list.
func RequireRole(roles ...string) gin.HandlerFunc {
	allowed := make(map[string]bool, len(roles))
	for _, r := range roles {
		allowed[r] = true
	}
	return func(c *gin.Context) {
		role, _ := c.Get("role")
		if !allowed[role.(string)] {
			response.Err(c, 403, "insufficient permissions")
			c.Abort()
			return
		}
		c.Next()
	}
}
