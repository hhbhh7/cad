package handler

import (
	"cad-screening/internal/middleware"
	"cad-screening/internal/model"
	"cad-screening/internal/service"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

func loadAccessContext(db *gorm.DB, c *gin.Context) (*service.AccessContext, error) {
	uidVal, ok := c.Get(middleware.CtxUserIDKey)
	if !ok {
		return nil, gorm.ErrRecordNotFound
	}
	uid, ok := uidVal.(int64)
	if !ok {
		return nil, gorm.ErrRecordNotFound
	}
	roleVal, _ := c.Get(middleware.CtxRoleKey)
	role, _ := roleVal.(int8)
	var u model.User
	if err := db.Select("hospital_id").First(&u, uid).Error; err != nil {
		return nil, err
	}
	return &service.AccessContext{
		Role:       role,
		UserID:     uid,
		HospitalID: u.HospitalID,
	}, nil
}
