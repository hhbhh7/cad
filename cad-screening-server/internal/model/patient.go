package model

import (
	"math"
	"time"
)

// 患者表
// 年龄不存储，查询时用 TIMESTAMPDIFF(YEAR, birth_date, NOW()) 实时计算。
// BMI 不存储，由 Weight 和 Height 实时计算，避免数据不一致。
// 血压(SBP/DBP)属于检查结果，随每次就诊变化，存储在 LabTest 表中。
type Patient struct {
	ID         int64      `gorm:"primaryKey;autoIncrement" json:"id"`
	PatientNo  string     `gorm:"type:varchar(50);not null;uniqueIndex;comment:患者编号" json:"patient_no"`
	Name       *string    `gorm:"type:varchar(100);comment:姓名(加密存储)" json:"name"`
	Gender     int8       `gorm:"type:tinyint;not null;comment:性别: 0=女, 1=男" json:"gender"`
	BirthDate  *time.Time `gorm:"type:date;comment:出生日期" json:"birth_date"`
	Weight     *float64   `gorm:"type:decimal(5,1);comment:体重(kg)" json:"weight"`
	Height     *float64   `gorm:"type:decimal(5,1);comment:身高(cm)" json:"height"`
	HospitalID *int64     `gorm:"index:idx_hospital;comment:来源医院" json:"hospital_id"`
	CreatedBy  *int64     `gorm:"comment:录入医生ID" json:"created_by"`
	CreatedAt  time.Time  `gorm:"autoCreateTime" json:"created_at"`
	UpdatedAt  time.Time  `gorm:"autoUpdateTime" json:"updated_at"`
	DeletedAt  *time.Time `gorm:"index;default:null" json:"-"`
}

// BMI 由 Weight(kg) 和 Height(cm) 实时计算，返回 nil 表示数据不完整。
func (p *Patient) BMI() *float64 {
	if p.Weight == nil || p.Height == nil || *p.Height == 0 {
		return nil
	}
	heightM := *p.Height / 100
	bmi := math.Round(*p.Weight/(heightM*heightM)*10) / 10
	return &bmi
}

// Age 由 BirthDate 实时计算当前周岁，返回 nil 表示出生日期未录入。
func (p *Patient) Age() *int {
	if p.BirthDate == nil {
		return nil
	}
	now := time.Now()
	years := now.Year() - p.BirthDate.Year()
	// 今年生日还未到则减一岁
	if now.Month() < p.BirthDate.Month() ||
		(now.Month() == p.BirthDate.Month() && now.Day() < p.BirthDate.Day()) {
		years--
	}
	return &years
}

func (Patient) TableName() string {
	return "patient"
}
