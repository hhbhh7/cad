package handler

import (
	"strconv"

	"cad-screening/internal/middleware"
	"cad-screening/internal/pkg/response"
	"cad-screening/internal/service"

	"github.com/gin-gonic/gin"
)

type AdminUserHandler struct {
	Svc *service.UserService
}

func (h *AdminUserHandler) List(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	size, _ := strconv.Atoi(c.DefaultQuery("page_size", "20"))
	kw := c.Query("keyword")
	list, total, err := h.Svc.List(page, size, kw)
	if err != nil {
		response.Fail(c, 500, err.Error())
		return
	}
	response.Page(c, list, total)
}

func (h *AdminUserHandler) Create(c *gin.Context) {
	var req service.CreateUserReq
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, 400, "参数错误")
		return
	}
	u, err := h.Svc.Create(&req)
	if err != nil {
		response.Fail(c, 400, err.Error())
		return
	}
	response.OK(c, u)
}

func (h *AdminUserHandler) Update(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		response.Fail(c, 400, "无效 ID")
		return
	}
	var req service.UpdateUserReq
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, 400, "参数错误")
		return
	}
	if err := h.Svc.Update(id, &req); err != nil {
		response.Fail(c, 400, err.Error())
		return
	}
	response.OK(c, gin.H{"id": id})
}

func (h *AdminUserHandler) Delete(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		response.Fail(c, 400, "无效 ID")
		return
	}
	operatorID, _ := c.Get(middleware.CtxUserIDKey)
	oid, _ := operatorID.(int64)
	if err := h.Svc.SoftDelete(id, oid); err != nil {
		response.Fail(c, 400, err.Error())
		return
	}
	response.OK(c, nil)
}

func (h *AdminUserHandler) ResetPassword(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		response.Fail(c, 400, "无效 ID")
		return
	}
	var body struct {
		Password string `json:"password"`
	}
	if err := c.ShouldBindJSON(&body); err != nil || body.Password == "" {
		response.Fail(c, 400, "请提供新密码")
		return
	}
	if err := h.Svc.ResetPassword(id, body.Password); err != nil {
		response.Fail(c, 400, err.Error())
		return
	}
	response.OK(c, nil)
}
