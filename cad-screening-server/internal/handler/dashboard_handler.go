package handler

import (
	"cad-screening/internal/pkg/response"
	"cad-screening/internal/service"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type DashboardHandler struct {
	Screening *service.ScreeningService
	DB        *gorm.DB
}

func (h *DashboardHandler) Stats(c *gin.Context) {
	ctx, err := loadAccessContext(h.DB, c)
	if err != nil {
		response.Fail(c, 401, "未授权")
		return
	}
	data, err := h.Screening.DashboardStats(ctx)
	if err != nil {
		response.Fail(c, 500, err.Error())
		return
	}
	response.OK(c, data)
}

