package model

import "time"

//既往病史表
type MedicalHistory struct {
	ID                 int64     `gorm:"primaryKey;autoIncrement" json:"id"`
	PatientID          int64     `gorm:"not null;uniqueIndex:uk_patient;comment:患者ID" json:"patient_id"`
	Hypertension       int8      `gorm:"type:tinyint;default:0;comment:高血压: 0=否, 1=是" json:"hypertension"`
	DiabetesMellitus   int8      `gorm:"type:tinyint;default:0;comment:糖尿病: 0=否, 1=是" json:"diabetes_mellitus"`
	Smoking            int8      `gorm:"type:tinyint;default:0;comment:吸烟: 0=否, 1=是" json:"smoking"`
	CerebralInfarction int8      `gorm:"type:tinyint;default:0;comment:脑梗塞: 0=否, 1=是" json:"cerebral_infarction"`
	HeartFailure       int8      `gorm:"type:tinyint;default:0;comment:心力衰竭: 0=否, 1=是" json:"heart_failure"`
	CreatedAt          time.Time `gorm:"autoCreateTime" json:"created_at"`
	UpdatedAt          time.Time `gorm:"autoUpdateTime" json:"updated_at"`
}

func (MedicalHistory) TableName() string {
	return "medical_history"
}
