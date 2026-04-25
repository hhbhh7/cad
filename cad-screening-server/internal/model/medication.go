package model

import "time"

//药物治疗表
type Medication struct {
	ID               int64     `gorm:"primaryKey;autoIncrement" json:"id"`
	PatientID        int64     `gorm:"not null;uniqueIndex:uk_patient;comment:患者ID" json:"patient_id"`
	BetaBlockers     int8      `gorm:"type:tinyint;default:0;comment:β受体阻滞剂" json:"beta_blockers"`
	AceiOrArb        int8      `gorm:"type:tinyint;default:0;comment:ACEI/ARB" json:"acei_or_arb"`
	Mra              int8      `gorm:"type:tinyint;default:0;comment:MRA(醛固酮受体拮抗剂)" json:"mra"`
	Diuretics        int8      `gorm:"type:tinyint;default:0;comment:利尿剂" json:"diuretics"`
	Ccb              int8      `gorm:"type:tinyint;default:0;comment:CCB(钙通道阻滞剂)" json:"ccb"`
	Antiplatelet     int8      `gorm:"type:tinyint;default:0;comment:抗血小板药" json:"antiplatelet"`
	Anticoagulant    int8      `gorm:"type:tinyint;default:0;comment:抗凝药" json:"anticoagulant"`
	Statin           int8      `gorm:"type:tinyint;default:0;comment:他汀类" json:"statin"`
	Insulin          int8      `gorm:"type:tinyint;default:0;comment:胰岛素" json:"insulin"`
	OralHypoglycemic int8      `gorm:"type:tinyint;default:0;comment:口服降糖药" json:"oral_hypoglycemic"`
	Glp1             int8      `gorm:"type:tinyint;default:0;comment:GLP-1受体激动剂" json:"glp1"`
	CreatedAt        time.Time `gorm:"autoCreateTime" json:"created_at"`
	UpdatedAt        time.Time `gorm:"autoUpdateTime" json:"updated_at"`
}

func (Medication) TableName() string {
	return "medication"
}
