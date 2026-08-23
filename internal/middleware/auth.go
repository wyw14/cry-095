package middleware

import (
	"github.com/gin-gonic/gin"
	"net/http"
	"strings"
)

type Claims struct {
	UserID    string
	Roles     []string
	ExpiresAt int64
}
type TokenVerifier interface{ Verify(string) (Claims, error) }

const ClaimsKey = "claims"

func Authenticate(verifier TokenVerifier) gin.HandlerFunc {
	return func(c *gin.Context) {
		header := c.GetHeader("Authorization")
		if !strings.HasPrefix(header, "Bearer ") {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"code": "AUTH_REQUIRED", "message": "请先登录", "field_errors": gin.H{}, "request_id": c.GetString(RequestIDKey)})
			return
		}
		claims, err := verifier.Verify(strings.TrimPrefix(header, "Bearer "))
		if err != nil {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"code": "TOKEN_INVALID", "message": "登录凭据无效或已过期", "field_errors": gin.H{}, "request_id": c.GetString(RequestIDKey)})
			return
		}
		c.Set(ClaimsKey, claims)
		c.Next()
	}
}
func RequireRole(allowed ...string) gin.HandlerFunc {
	set := map[string]bool{}
	for _, r := range allowed {
		set[r] = true
	}
	return func(c *gin.Context) {
		claims, _ := c.Get(ClaimsKey)
		value, ok := claims.(Claims)
		if !ok {
			c.AbortWithStatus(http.StatusUnauthorized)
			return
		}
		for _, role := range value.Roles {
			if set[role] {
				c.Next()
				return
			}
		}
		c.AbortWithStatusJSON(http.StatusForbidden, gin.H{"code": "FORBIDDEN", "message": "没有执行该操作的权限", "field_errors": gin.H{}, "request_id": c.GetString(RequestIDKey)})
	}
}
