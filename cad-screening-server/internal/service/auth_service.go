package service

import (
	"errors"
	"time"

	"cad-screening/internal/model"
	"cad-screening/internal/pkg/jwtutil"

	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)


type AuthService struct {
	DB     *gorm.DB
	Secret string
	ExpH   int
}

type LoginResult struct {
	Token     string      `json:"token"`
	ExpiresIn int         `json:"expires_in"`
	User      *model.User `json:"user"`
}

// HospitalBrief 登录页可选医院（公开接口）
type HospitalBrief struct {
	ID   int64   `json:"id"`
	Name string  `json:"name"`
	Code *string `json:"code,omitempty"`
}

func (s *AuthService) ListHospitals() ([]HospitalBrief, error) {
	var list []model.Hospital
	if err := s.DB.Order("id").Find(&list).Error; err != nil {
		return nil, err
	}
	out := make([]HospitalBrief, 0, len(list))
	for _, h := range list {
		out = append(out, HospitalBrief{ID: h.ID, Name: h.Name, Code: h.Code})
	}
	return out, nil
}

// Login 校验用户名和密码，医院归属已绑定在账号上，无需登录时选择。
func (s *AuthService) Login(username, password string) (*LoginResult, error) {
	var u model.User
	if err := s.DB.Where("username = ? AND deleted_at IS NULL", username).First(&u).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("用户名或密码错误")
		}
		return nil, err
	}
	if u.Status != 1 {
		return nil, errors.New("账号已禁用")
	}
	if err := bcrypt.CompareHashAndPassword([]byte(u.Password), []byte(password)); err != nil {
		return nil, errors.New("用户名或密码错误")
	}
	exp := time.Duration(s.ExpH) * time.Hour
	token, err := jwtutil.Sign(s.Secret, u.ID, u.Username, u.Role, exp)
	if err != nil {
		return nil, err
	}
	u.Password = ""
	return &LoginResult{
		Token:     token,
		ExpiresIn: int(exp.Seconds()),
		User:      &u,
	}, nil
}
