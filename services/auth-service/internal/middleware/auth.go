package middleware

import (
	"context"
	"strings"

	"capstone/auth-service/internal/service"
	jwtutil "capstone/pkg/jwt"
	"capstone/pkg/response"

	"github.com/gin-gonic/gin"
)

type contextKey string

const ClaimsKey contextKey = "claims"

// Auth validates the Bearer token and rejects blacklisted tokens.
func Auth(secret string, svc service.AuthService) gin.HandlerFunc {
	return func(c *gin.Context) {
		auth := c.GetHeader("Authorization")
		if !strings.HasPrefix(auth, "Bearer ") {
			response.Err(c, 401, "missing or malformed Authorization header")
			c.Abort()
			return
		}
		token := strings.TrimPrefix(auth, "Bearer ")

		blacklisted, err := svc.IsTokenBlacklisted(context.Background(), token)
		if err == nil && blacklisted {
			response.Err(c, 401, "token has been revoked")
			c.Abort()
			return
		}

		claims, err := jwtutil.Parse(secret, token)
		if err != nil {
			response.Err(c, 401, "invalid or expired token")
			c.Abort()
			return
		}

		c.Set("userID", claims.UserID)
		c.Set("role", claims.Role)
		c.Set("claims", claims)
		c.Set("token", token)
		c.Next()
	}
}

// RequireRole aborts with 403 if the caller's role is not in the allowed list.
func RequireRole(roles ...string) gin.HandlerFunc {
	allowed := make(map[string]bool)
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
