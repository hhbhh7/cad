package handler

import (
	"strconv"

	"cad-screening/internal/middleware"
	"cad-screening/internal/model"
	"cad-screening/internal/pkg/response"
	"cad-screening/internal/service"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type PatientHandler struct {
	Svc *service.PatientService
}

func (h *PatientHandler) List(c *gin.Context) {
	ctx, err := loadAccessContext(h.Svc.DB, c)
	if err != nil {
		response.Fail(c, 401, "未授权")
		return
	}
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	size, _ := strconv.Atoi(c.DefaultQuery("page_size", "20"))
	kw := c.Query("keyword")
	list, total, err := h.Svc.List(page, size, kw, ctx)
	if err != nil {
		response.Fail(c, 500, err.Error())
		return
	}
	response.Page(c, list, total)
}

func (h *PatientHandler) Detail(c *gin.Context) {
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
	d, err := h.Svc.GetDetail(id, ctx)
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			response.Fail(c, 404, "患者不存在或无权访问")
			return
		}
		response.Fail(c, 500, err.Error())
		return
	}
	response.OK(c, d)
}

func (h *PatientHandler) Create(c *gin.Context) {
	ctx, err := loadAccessContext(h.Svc.DB, c)
	if err != nil {
		response.Fail(c, 401, "未授权")
		return
	}
	var p model.Patient
	if err := c.ShouldBindJSON(&p); err != nil {
		response.Fail(c, 400, "参数错误")
		return
	}
	if p.PatientNo == "" {
		response.Fail(c, 400, "患者编号必填")
		return
	}
	uid, _ := c.Get(middleware.CtxUserIDKey)
	if id, ok := uid.(int64); ok {
		p.CreatedBy = &id
	}
	if p.HospitalID == nil && ctx.HospitalID != nil {
		p.HospitalID = ctx.HospitalID
	}
	if err := h.Svc.Create(&p); err != nil {
		response.Fail(c, 500, err.Error())
		return
	}
	response.OK(c, p)
}

func (h *PatientHandler) Update(c *gin.Context) {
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
	var p model.Patient
	if err := c.ShouldBindJSON(&p); err != nil {
		response.Fail(c, 400, "参数错误")
		return
	}
	p.ID = id
	if err := h.Svc.Update(&p, ctx); err != nil {
		if err == gorm.ErrRecordNotFound {
			response.Fail(c, 404, "患者不存在或无权访问")
			return
		}
		response.Fail(c, 500, err.Error())
		return
	}
	response.OK(c, gin.H{"id": id})
}

func (h *PatientHandler) Delete(c *gin.Context) {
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
	if err := h.Svc.SoftDelete(id, ctx); err != nil {
		if err == gorm.ErrRecordNotFound {
			response.Fail(c, 404, "患者不存在或无权访问")
			return
		}
		response.Fail(c, 500, err.Error())
		return
	}
	response.OK(c, nil)
}

func (h *PatientHandler) SaveMedicalHistory(c *gin.Context) {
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
	if !h.Svc.CanAccessPatient(id, ctx) {
		response.Fail(c, 403, "无权访问该患者")
		return
	}
	var mh model.MedicalHistory
	if err := c.ShouldBindJSON(&mh); err != nil {
		response.Fail(c, 400, "参数错误")
		return
	}
	mh.PatientID = id
	var old model.MedicalHistory
	db := h.Svc.DB
	if err := db.Where("patient_id = ?", id).First(&old).Error; err == nil {
		mh.ID = old.ID
		mh.CreatedAt = old.CreatedAt
		if err := db.Save(&mh).Error; err != nil {
			response.Fail(c, 500, err.Error())
			return
		}
	} else {
		if err := db.Create(&mh).Error; err != nil {
			response.Fail(c, 500, err.Error())
			return
		}
	}
	response.OK(c, mh)
}

func (h *PatientHandler) SaveMedication(c *gin.Context) {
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
	if !h.Svc.CanAccessPatient(id, ctx) {
		response.Fail(c, 403, "无权访问该患者")
		return
	}
	var m model.Medication
	if err := c.ShouldBindJSON(&m); err != nil {
		response.Fail(c, 400, "参数错误")
		return
	}
	m.PatientID = id
	db := h.Svc.DB
	var old model.Medication
	if err := db.Where("patient_id = ?", id).First(&old).Error; err == nil {
		m.ID = old.ID
		m.CreatedAt = old.CreatedAt
		if err := db.Save(&m).Error; err != nil {
			response.Fail(c, 500, err.Error())
			return
		}
	} else {
		if err := db.Create(&m).Error; err != nil {
			response.Fail(c, 500, err.Error())
			return
		}
	}
	response.OK(c, m)
}
