package middleware

import (
	"bytes"
	"io"
	"strings"

	"cad-screening/internal/audit"

	"github.com/gin-gonic/gin"
)

// Audit 自动审计中间件：
//  - 只记录写操作（POST/PUT/DELETE），GET 类读操作不入库
//  - 请求失败（status >= 400）也记录，便于排查误操作 / 恶意尝试
//  - module/action 从 URL 推断：/api/v1/patients → module=patient, action=create/update/delete
//
// 类比 Spring AOP 的 @Loggable 切面：Handler 无感知，统一由框架记录。
func Audit(svc *audit.Service) gin.HandlerFunc {
	return func(c *gin.Context) {
		method := c.Request.Method
		if method == "GET" || method == "OPTIONS" || method == "HEAD" {
			c.Next()
			return
		}

		// 复制 body 用于记录（避免消费掉原始 body）
		var bodySnap []byte
		if c.Request.Body != nil && c.Request.ContentLength > 0 && c.Request.ContentLength < 64*1024 {
			bodySnap, _ = io.ReadAll(c.Request.Body)
			c.Request.Body = io.NopCloser(bytes.NewReader(bodySnap))
		}

		c.Next()

		module, action, targetType := parseRoute(c.FullPath(), method)
		if module == "" {
			return // 未识别的路径不记录
		}

		uid, username := extractUser(c)
		entry := &audit.Entry{
			UserID:     uid,
			Username:   username,
			Module:     module,
			Action:     action,
			TargetType: targetType,
			IP:         c.ClientIP(),
			Detail: map[string]any{
				"path":   c.FullPath(),
				"status": c.Writer.Status(),
				"query":  c.Request.URL.RawQuery,
				"body":   truncate(string(bodySnap), 2048),
			},
		}
		// 路径里有 :id 时尝试解析
		if idStr := c.Param("id"); idStr != "" {
			if id, ok := parseInt64(idStr); ok {
				entry.TargetID = &id
			}
		}
		svc.Log(entry)
	}
}

// parseRoute 根据 Gin 路由模板 + 方法推断 module/action/target。
func parseRoute(fullPath, method string) (module, action, targetType string) {
	p := strings.TrimPrefix(fullPath, "/api/v1/")
	parts := strings.Split(p, "/")
	if len(parts) == 0 || parts[0] == "" {
		return "", "", ""
	}

	// 第一段作为模块
	first := parts[0]
	switch first {
	case "patients":
		module, targetType = "patient", "patient"
	case "screenings":
		module, targetType = "screening", "screening"
	case "auth":
		module, targetType = "auth", "session"
	case "admin":
		module, targetType = "user_admin", "user"
	case "upload":
		module, targetType = "upload", "file"
	default:
		module = first
		targetType = first
	}

	// 动作：方法 + 路径尾部细分
	last := parts[len(parts)-1]
	switch last {
	case "login":
		action = "login"
	case "submit":
		action = "submit_screening"
	case "review":
		action = "review_screening"
	case "clinical":
		action = "save_clinical"
	case "images":
		action = "upload_image"
	case "password":
		action = "reset_password"
	case "medical-history":
		action = "save_medical_history"
	case "medication":
		action = "save_medication"
	default:
		switch method {
		case "POST":
			action = "create"
		case "PUT", "PATCH":
			action = "update"
		case "DELETE":
			action = "delete"
		default:
			action = strings.ToLower(method)
		}
	}
	return
}

func extractUser(c *gin.Context) (*int64, string) {
	var uid *int64
	if v, ok := c.Get(CtxUserIDKey); ok {
		if id, ok := v.(int64); ok {
			uid = &id
		}
	}
	username := ""
	if v, ok := c.Get(CtxUsernameKey); ok {
		if s, ok := v.(string); ok {
			username = s
		}
	}
	return uid, username
}

func parseInt64(s string) (int64, bool) {
	var n int64
	for _, ch := range s {
		if ch < '0' || ch > '9' {
			return 0, false
		}
		n = n*10 + int64(ch-'0')
	}
	return n, true
}

func truncate(s string, max int) string {
	if len(s) <= max {
		return s
	}
	return s[:max] + "...(truncated)"
}
