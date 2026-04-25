package model

import "time"

//操作日志表
type OperationLog struct {
	ID         int64     `gorm:"primaryKey;autoIncrement"`
	UserID     *int64    `gorm:"index:idx_user;comment:操作人ID"`
	Module     *string   `gorm:"type:varchar(50);comment:模块"`
	Action     *string   `gorm:"type:varchar(50);comment:操作类型"`
	TargetType *string   `gorm:"type:varchar(50);comment:操作对象类型"`
	TargetID   *int64    `gorm:"comment:操作对象ID"`
	Detail     *string   `gorm:"type:text;comment:操作详情"`
	IP         *string   `gorm:"type:varchar(50);comment:IP地址"`
	CreatedAt  time.Time `gorm:"index:idx_time;autoCreateTime"`
}

func (OperationLog) TableName() string {
	return "operation_log"
}
