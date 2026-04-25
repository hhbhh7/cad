package model

import "time"

//医院表
type Hospital struct {
	ID           int64     `gorm:"primaryKey;autoIncrement"`
	Name         string    `gorm:"type:varchar(200);not null;comment:医院名称"`
	Code         *string   `gorm:"type:varchar(50);uniqueIndex;comment:医院编码"`
	Address      *string   `gorm:"type:varchar(500);comment:地址"`
	ContactPhone *string   `gorm:"type:varchar(20);comment:联系电话"`
	CreatedAt    time.Time `gorm:"autoCreateTime"`
	UpdatedAt    time.Time `gorm:"autoUpdateTime"`
}

func (Hospital) TableName() string {
	return "hospital"
}
