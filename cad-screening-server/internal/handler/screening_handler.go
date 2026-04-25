package handler

import (
	"strconv"

	"cad-screening/internal/middleware"
	"cad-screening/internal/pkg/response"
	"cad-screening/internal/service"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type ScreeningHandler struct {
	Svc *service.ScreeningService
}

type createScreeningReq struct {
	PatientID  int64  `json:"patient_id" binding:"required"`
	HospitalID *int64 `json:"hospital_id"`
}

func (h *ScreeningHandler) List(c *gin.Context) {
	ctx, err := loadAccessContext(h.Svc.DB, c)
	if err != nil {
		response.Fail(c, 401, "未授权")
		return
	}
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	size, _ := strconv.Atoi(c.DefaultQuery("page_size", "20"))
	var pid *int64
	if v := c.Query("patient_id"); v != "" {
		if x, err := strconv.ParseInt(v, 10, 64); err == nil {
			pid = &x
		}
	}
	var st *int8
	if v := c.Query("status"); v != "" {
		if x, err := strconv.ParseInt(v, 10, 8); err == nil {
			y := int8(x)
			st = &y
		}
	}
	list, total, err := h.Svc.List(page, size, pid, st, ctx)
	if err != nil {
		response.Fail(c, 500, err.Error())
		return
	}
	response.Page(c, list, total)
}

func (h *ScreeningHandler) Detail(c *gin.Context) {
	ctx, err := loadAccessContext(h.Svc.DB, c)
	if err != nil {
		response.Fail(c, 401, "未授权")
		return
	}
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		response.Fail(c, 400, "无效 ID")
		return
	}
	d, err := h.Svc.Get(id, ctx)
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			response.Fail(c, 404, "记录不存在或无权访问")
			return
		}
		response.Fail(c, 500, err.Error())
		return
	}
	response.OK(c, d)
}

func (h *ScreeningHandler) Create(c *gin.Context) {
	ctx, err := loadAccessContext(h.Svc.DB, c)
	if err != nil {
		response.Fail(c, 401, "未授权")
		return
	}
	var req createScreeningReq
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, 400, "参数错误")
		return
	}
	ps := &service.PatientService{DB: h.Svc.DB}
	if !ps.CanAccessPatient(req.PatientID, ctx) {
		response.Fail(c, 403, "无权为该患者创建筛查")
		return
	}
	uid, _ := c.Get(middleware.CtxUserIDKey)
	doctorID, _ := uid.(int64)
	rec, err := h.Svc.Create(req.PatientID, doctorID, req.HospitalID)
	if err != nil {
		response.Fail(c, 500, err.Error())
		return
	}
	response.OK(c, rec)
}

func (h *ScreeningHandler) SaveClinical(c *gin.Context) {
	ctx, err := loadAccessContext(h.Svc.DB, c)
	if err != nil {
		response.Fail(c, 401, "未授权")
		return
	}
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		response.Fail(c, 400, "无效 ID")
		return
	}
	if !h.Svc.CanAccessScreening(id, ctx) {
		response.Fail(c, 403, "无权操作该筛查")
		return
	}
	var body service.SaveClinicalPayload
	if err := c.ShouldBindJSON(&body); err != nil {
		response.Fail(c, 400, "参数错误: "+err.Error())
		return
	}
	if err := h.Svc.SaveClinical(id, &body); err != nil {
		response.Fail(c, 500, err.Error())
		return
	}
	response.OK(c, gin.H{"id": id})
}

func (h *ScreeningHandler) Submit(c *gin.Context) {
	ctx, err := loadAccessContext(h.Svc.DB, c)
	if err != nil {
		response.Fail(c, 401, "未授权")
		return
	}
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		response.Fail(c, 400, "无效 ID")
		return
	}
	if !h.Svc.CanAccessScreening(id, ctx) {
		response.Fail(c, 403, "无权提交该筛查")
		return
	}
	uid, _ := c.Get(middleware.CtxUserIDKey)
	operatorID, _ := uid.(int64)
	res, err := h.Svc.Submit(id, operatorID)
	if err != nil {
		response.Fail(c, 500, err.Error())
		return
	}
	response.OK(c, res)
}

// TaskStatus 查询某筛查的任务运行状态（前端轮询用）。
func (h *ScreeningHandler) TaskStatus(c *gin.Context) {
	ctx, err := loadAccessContext(h.Svc.DB, c)
	if err != nil {
		response.Fail(c, 401, "未授权")
		return
	}
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		response.Fail(c, 400, "无效 ID")
		return
	}
	if !h.Svc.CanAccessScreening(id, ctx) {
		response.Fail(c, 403, "无权访问")
		return
	}
	status := h.Svc.QueryTaskStatus(id)
	response.OK(c, gin.H{
		"screening_id": id,
		"task_id":      "predict-" + strconv.FormatInt(id, 10),
		"status":       status,
	})
}

func (h *ScreeningHandler) Review(c *gin.Context) {
	ctx, err := loadAccessContext(h.Svc.DB, c)
	if err != nil {
		response.Fail(c, 401, "未授权")
		return
	}
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		response.Fail(c, 400, "无效 ID")
		return
	}
	if !h.Svc.CanAccessScreening(id, ctx) {
		response.Fail(c, 403, "无权审核该筛查")
		return
	}
	var req struct {
		Pass    bool   `json:"pass"`
		Comment string `json:"comment"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, 400, "参数错误")
		return
	}
	uid, _ := c.Get(middleware.CtxUserIDKey)
	rid, _ := uid.(int64)
	if err := h.Svc.Review(id, rid, req.Pass, req.Comment); err != nil {
		response.Fail(c, 500, err.Error())
		return
	}
	response.OK(c, nil)
}
