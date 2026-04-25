package model

import "time"

//用户表
type User struct {
	ID         int64      `gorm:"primaryKey;autoIncrement" json:"id"`
	Username   string     `gorm:"type:varchar(50);not null;uniqueIndex;comment:用户名" json:"username"`
	Password   string     `gorm:"type:varchar(255);not null;comment:密码(bcrypt加密)" json:"-"`
	RealName   *string    `gorm:"type:varchar(50);comment:真实姓名" json:"real_name"`
	Role       int8       `gorm:"type:tinyint;not null;default:2;comment:角色: 1=管理员, 2=医生, 3=影像技师" json:"role"`
	HospitalID *int64     `gorm:"index:idx_hospital;comment:所属医院ID" json:"hospital_id"`
	Phone      *string    `gorm:"type:varchar(20);comment:手机号" json:"phone"`
	Status     int8       `gorm:"type:tinyint;not null;default:1;comment:状态: 0=禁用, 1=启用" json:"status"`
	CreatedAt  time.Time  `gorm:"autoCreateTime" json:"created_at"`
	UpdatedAt  time.Time  `gorm:"autoUpdateTime" json:"updated_at"`
	DeletedAt  *time.Time `gorm:"index;default:null;comment:软删除" json:"-"`
}

func (User) TableName() string {
	return "sys_user"
}
