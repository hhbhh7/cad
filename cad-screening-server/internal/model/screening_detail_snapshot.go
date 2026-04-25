package model

import "time"

//筛查详情快照表
type ScreeningDetailSnapshot struct {
	ID              int64     `gorm:"primaryKey;autoIncrement"`
	ScreeningID     int64     `gorm:"not null;uniqueIndex:uk_screening;comment:筛查记录ID"`
	ClinicalJSON    string    `gorm:"type:json;not null;comment:临床指标JSON快照(完整45项)"`
	ImageIDs        *string   `gorm:"type:json;comment:关联的图像ID列表"`
	AlgorithmInput  *string   `gorm:"type:json;comment:实际传给算法的输入参数JSON"`
	AlgorithmOutput *string   `gorm:"type:json;comment:算法返回的原始结果JSON"`
	CreatedAt       time.Time `gorm:"autoCreateTime"`
}

func (ScreeningDetailSnapshot) TableName() string {
	return "screening_detail_snapshot"
}
