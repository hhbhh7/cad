package model

import "time"

//实验室检查表

type LabExamination struct {
	ID          int64    `gorm:"primaryKey;autoIncrement" json:"id"`
	PatientID   int64    `gorm:"not null;index:idx_patient;comment:患者ID" json:"patient_id"`
	ScreeningID *int64   `gorm:"index:idx_screening;comment:关联筛查记录ID" json:"screening_id"`
	Wbc         *float64 `gorm:"type:decimal(5,2);comment:WBC白细胞(10^9/L)" json:"wbc"`
	Alb         *float64 `gorm:"type:decimal(5,2);comment:白蛋白ALB(g/L)" json:"alb"`
	Tc          *float64 `gorm:"type:decimal(5,2);comment:总胆固醇TC(mmol/L)" json:"tc"`
	Tg          *float64 `gorm:"type:decimal(5,2);comment:甘油三酯TG(mmol/L)" json:"tg"`
	LdlC        *float64 `gorm:"type:decimal(5,2);comment:低密度脂蛋白LDL-C(mmol/L)" json:"ldl_c"`
	HdlC        *float64 `gorm:"type:decimal(5,2);comment:高密度脂蛋白HDL-C(mmol/L)" json:"hdl_c"`
	Creatinine  *float64 `gorm:"type:decimal(6,1);comment:肌酐(umol/L)" json:"creatinine"`
	Fbg         *float64 `gorm:"type:decimal(5,2);comment:空腹血糖FBG(mmol/L)" json:"fbg"`
	// 血压属于每次就诊的检查结果，与筛查记录关联存储
	SBP       *int       `gorm:"type:int;comment:收缩压(mmHg)" json:"sbp"`
	DBP       *int       `gorm:"type:int;comment:舒张压(mmHg)" json:"dbp"`
	TestDate  *time.Time `gorm:"type:date;comment:检查日期" json:"test_date"`
	CreatedAt time.Time  `gorm:"autoCreateTime" json:"created_at"`
	UpdatedAt time.Time  `gorm:"autoUpdateTime" json:"updated_at"`
}

func (LabExamination) TableName() string {
	return "lab_test"
}
