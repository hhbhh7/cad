package seed

import (
	"log"

	"cad-screening/internal/model"

	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

// EnsureDefaults 默认医院 + 管理员 admin / admin123
func EnsureDefaults(db *gorm.DB) error {
	var n int64
	db.Model(&model.Hospital{}).Count(&n)
	if n == 0 {
		h := model.Hospital{Name: "默认中心医院", Code: strPtr("H001")}
		if err := db.Create(&h).Error; err != nil {
			return err
		}
		log.Println("已创建默认医院 H001")
	}

	db.Model(&model.User{}).Where("username = ?", "admin").Count(&n)
	if n > 0 {
		return nil
	}
	hash, err := bcrypt.GenerateFromPassword([]byte("admin123"), bcrypt.DefaultCost)
	if err != nil {
		return err
	}
	var hosp model.Hospital
	_ = db.First(&hosp).Error
	u := model.User{
		Username:   "admin",
		Password:   string(hash),
		RealName:   strPtr("系统管理员"),
		Role:       1,
		HospitalID: &hosp.ID,
		Status:     1,
	}
	if err := db.Create(&u).Error; err != nil {
		return err
	}
	log.Println("已创建默认管理员: 用户名 admin 密码 admin123")
	return nil
}

func strPtr(s string) *string { return &s }
