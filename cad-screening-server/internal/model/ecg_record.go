package model

import "time"

//心电图记录表
type EcgRecord struct {
	ID              int64      `gorm:"primaryKey;autoIncrement" json:"id"`
	PatientID       int64      `gorm:"not null;index:idx_patient;comment:患者ID" json:"patient_id"`
	ScreeningID     *int64     `gorm:"index:idx_screening;comment:关联筛查记录ID" json:"screening_id"`
	Hr              *int       `gorm:"type:int;comment:心率(次/分)" json:"hr"`
	PrInterval      *int       `gorm:"type:int;comment:P-R间期(ms)" json:"pr_interval"`
	QrsDuration     *int       `gorm:"type:int;comment:QRS时限(ms)" json:"qrs_duration"`
	QtInterval      *int       `gorm:"type:int;comment:QT间期(ms)" json:"qt_interval"`
	Rv5             *float64   `gorm:"type:decimal(4,2);comment:RV5(mV)" json:"rv5"`
	Sv1             *float64   `gorm:"type:decimal(4,2);comment:SV1(mV)" json:"sv1"`
	Rv5Sv1          *float64   `gorm:"type:decimal(4,2);comment:RV5+SV1(mV)" json:"rv5_sv1"`
	StSegmentChange int8       `gorm:"type:tinyint;default:0;comment:ST段改变: 0=无, 1=压低, 2=抬高" json:"st_segment_change"`
	PathologicQWave int8       `gorm:"type:tinyint;default:0;comment:病理性Q波: 0=否, 1=是" json:"pathologic_q_wave"`
	TWaveInversion  int8       `gorm:"type:tinyint;default:0;comment:T波倒置: 0=否, 1=是" json:"t_wave_inversion"`
	EcgDate         *time.Time `gorm:"type:date;comment:心电图日期" json:"ecg_date"`
	CreatedAt       time.Time  `gorm:"autoCreateTime" json:"created_at"`
	UpdatedAt       time.Time  `gorm:"autoUpdateTime" json:"updated_at"`
}

func (EcgRecord) TableName() string {
	return "ecg_record"
}
