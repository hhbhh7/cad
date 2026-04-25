package middleware

import (
	"strings"

	"cad-screening/internal/pkg/jwtutil"
	"cad-screening/internal/pkg/response"

	"github.com/gin-gonic/gin"
)

const CtxUserIDKey = "user_id"
const CtxRoleKey = "role"
const CtxUsernameKey = "username"

func JWTAuth(secret string) gin.HandlerFunc {
	return func(c *gin.Context) {
		h := c.GetHeader("Authorization")
		if h == "" || !strings.HasPrefix(h, "Bearer ") {
			response.Fail(c, 401, "未登录或 token 无效")
			c.Abort()
			return
		}
		token := strings.TrimPrefix(h, "Bearer ")
		claims, err := jwtutil.Parse(secret, token)
		if err != nil {
			response.Fail(c, 401, "token 无效或已过期")
			c.Abort()
			return
		}
		c.Set(CtxUserIDKey, claims.UserID)
		c.Set(CtxRoleKey, claims.Role)
		c.Set(CtxUsernameKey, claims.Username)
		c.Next()
	}
}

func RequireRole(roles ...int8) gin.HandlerFunc {
	roleSet := make(map[int8]struct{}, len(roles))
	for _, r := range roles {
		roleSet[r] = struct{}{}
	}
	return func(c *gin.Context) {
		v, ok := c.Get(CtxRoleKey)
		if !ok {
			response.Fail(c, 403, "无权限")
			c.Abort()
			return
		}
		role, _ := v.(int8)
		if _, ok := roleSet[role]; !ok {
			response.Fail(c, 403, "需要更高权限")
			c.Abort()
			return
		}
		c.Next()
	}
}
