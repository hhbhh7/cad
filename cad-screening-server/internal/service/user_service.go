package service

import (
	"errors"
	"time"

	"cad-screening/internal/model"

	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

type UserService struct {
	DB *gorm.DB
}

func (s *UserService) List(page, size int, keyword string) ([]model.User, int64, error) {
	if page < 1 {
		page = 1
	}
	if size < 1 || size > 100 {
		size = 20
	}
	q := s.DB.Model(&model.User{}).Where("deleted_at IS NULL")
	if keyword != "" {
		kw := "%" + keyword + "%"
		q = q.Where("username LIKE ? OR real_name LIKE ?", kw, kw)
	}
	var total int64
	if err := q.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	var list []model.User
	if err := q.Order("id DESC").Offset((page - 1) * size).Limit(size).Find(&list).Error; err != nil {
		return nil, 0, err
	}
	for i := range list {
		list[i].Password = ""
	}
	return list, total, nil
}

type CreateUserReq struct {
	Username   string  `json:"username"`
	Password   string  `json:"password"`
	RealName   *string `json:"real_name"`
	Role       int8    `json:"role"`
	HospitalID *int64  `json:"hospital_id"`
	Phone      *string `json:"phone"`
}

func (s *UserService) Create(req *CreateUserReq) (*model.User, error) {
	if req.Username == "" || req.Password == "" {
		return nil, errors.New("用户名和密码必填")
	}
	if req.Role < 1 || req.Role > 3 {
		return nil, errors.New("角色无效：1=管理员 2=医生 3=影像技师")
	}
	var n int64
	s.DB.Model(&model.User{}).Where("username = ? AND deleted_at IS NULL", req.Username).Count(&n)
	if n > 0 {
		return nil, errors.New("用户名已存在")
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		return nil, err
	}
	u := model.User{
		Username:   req.Username,
		Password:   string(hash),
		RealName:   req.RealName,
		Role:       req.Role,
		HospitalID: req.HospitalID,
		Phone:      req.Phone,
		Status:     1,
	}
	if err := s.DB.Create(&u).Error; err != nil {
		return nil, err
	}
	u.Password = ""
	return &u, nil
}

type UpdateUserReq struct {
	RealName   *string `json:"real_name"`
	Role       *int8   `json:"role"`
	HospitalID *int64  `json:"hospital_id"`
	Phone      *string `json:"phone"`
	Status     *int8   `json:"status"`
}

func (s *UserService) Update(id int64, req *UpdateUserReq) error {
	updates := map[string]interface{}{}
	if req.RealName != nil {
		updates["real_name"] = *req.RealName
	}
	if req.Role != nil {
		if *req.Role < 1 || *req.Role > 3 {
			return errors.New("角色无效")
		}
		updates["role"] = *req.Role
	}
	if req.HospitalID != nil {
		updates["hospital_id"] = *req.HospitalID
	}
	if req.Phone != nil {
		updates["phone"] = *req.Phone
	}
	if req.Status != nil {
		updates["status"] = *req.Status
	}
	if len(updates) == 0 {
		return nil
	}
	return s.DB.Model(&model.User{}).Where("id = ? AND deleted_at IS NULL", id).Updates(updates).Error
}

func (s *UserService) ResetPassword(id int64, newPassword string) error {
	if len(newPassword) < 6 {
		return errors.New("密码长度不能少于6位")
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(newPassword), bcrypt.DefaultCost)
	if err != nil {
		return err
	}
	return s.DB.Model(&model.User{}).Where("id = ? AND deleted_at IS NULL", id).
		Update("password", string(hash)).Error
}

func (s *UserService) SoftDelete(id, operatorID int64) error {
	if id == operatorID {
		return errors.New("不能删除自己的账号")
	}
	now := time.Now()
	result := s.DB.Model(&model.User{}).Where("id = ? AND deleted_at IS NULL", id).
		Update("deleted_at", now)
	if result.RowsAffected == 0 {
		return errors.New("用户不存在")
	}
	return result.Error
}
