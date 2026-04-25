package handler

import (
	"cad-screening/internal/audit"
	"cad-screening/internal/pkg/response"
	"cad-screening/internal/service"

	"github.com/gin-gonic/gin"
)

type AuthHandler struct {
	Svc   *service.AuthService
	Audit *audit.Service
}

type loginReq struct {
	Username string `json:"username" binding:"required"`
	Password string `json:"password" binding:"required"`
}

func (h *AuthHandler) Login(c *gin.Context) {
	var req loginReq
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, 400, "参数错误：请填写用户名和密码")
		return
	}
	res, err := h.Svc.Login(req.Username, req.Password)
	if err != nil {
		// 登录失败也要审计（防止暴力破解）
		if h.Audit != nil {
			h.Audit.Log(&audit.Entry{
				Module:     "auth",
				Action:     "login_failed",
				TargetType: "session",
				IP:         c.ClientIP(),
				Detail:     map[string]any{"username": req.Username, "error": err.Error()},
			})
		}
		response.Fail(c, 1001, err.Error())
		return
	}
	// 登录成功
	if h.Audit != nil {
		var uid *int64
		if res != nil && res.User != nil {
			id := res.User.ID
			uid = &id
		}
		h.Audit.Log(&audit.Entry{
			UserID:     uid,
			Username:   req.Username,
			Module:     "auth",
			Action:     "login_succeeded",
			TargetType: "session",
			IP:         c.ClientIP(),
		})
	}
	response.OK(c, res)
}

// ListHospitals 登录前公开接口：下拉选择院区
func (h *AuthHandler) ListHospitals(c *gin.Context) {
	list, err := h.Svc.ListHospitals()
	if err != nil {
		response.Fail(c, 500, err.Error())
		return
	}
	response.OK(c, gin.H{"list": list})
}
